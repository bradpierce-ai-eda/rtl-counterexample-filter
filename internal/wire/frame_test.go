package wire

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRealPipeSplitAndAdjacentFrames(t *testing.T) {
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close()
	defer write.Close()
	// Deadline bounds the test if framing unexpectedly deadlocks.
	limit := time.Now().Add(5 * time.Second)
	if err := read.SetReadDeadline(limit); err != nil {
		t.Fatal(err)
	}
	if err := write.SetWriteDeadline(limit); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		defer write.Close()
		for _, chunk := range []string{`{"x"`, `:"line\nend"}`, "\n{\"x\":1}\n"} {
			if _, err := io.WriteString(write, chunk); err != nil {
				result <- err
				return
			}
		}
		result <- nil
	}()
	framer := NewFrameReader(chunkedPipe{read})
	for _, want := range []string{`{"x":"line\nend"}`, `{"x":1}`} {
		got, err := framer.ReadFrame()
		if err != nil || string(got) != want {
			t.Fatalf("frame: %s %v", got, err)
		}
	}
	if data, err := framer.ReadFrame(); !errors.Is(err, io.EOF) || data != nil {
		t.Fatal("expected clean EOF")
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func TestFrameNegativeAndPoison(t *testing.T) {
	for _, raw := range []string{"\n", "{}\r\n", "log line\n", "{}", "   \n", " []\n", `{"a":` + "\n" + "0}\n"} {
		framer := NewFrameReader(strings.NewReader(raw))
		if got, err := framer.ReadFrame(); !errors.Is(err, ErrFrame) || got != nil {
			t.Fatalf("accepted malformed frame %q: %v", raw, err)
		}
		if got, err := framer.ReadFrame(); !errors.Is(err, ErrFrame) || got != nil {
			t.Fatal("framer resumed after fault")
		}
	}
	framer := NewFrameReader(strings.NewReader("{\"x\":1,}\n"))
	raw, err := framer.ReadFrame()
	if err != nil {
		t.Fatal("framing should not replace lexical checks", err)
	}
	if _, err := parseObject(raw); err == nil {
		t.Fatal("malformed object accepted after lexical check")
	}
}

func TestFrameSizeAndFlood(t *testing.T) {
	// Frame cap includes the final delimiter.
	valid := []byte(`{"s":"` + strings.Repeat("x", MaxFrameBytes-9) + "\"}\n")
	if len(valid) != MaxFrameBytes {
		t.Fatalf("invalid boundary fixture len %d", len(valid))
	}
	reader := NewFrameReader(bytes.NewReader(valid))
	if got, err := reader.ReadFrame(); err != nil || !bytes.Equal(got, valid[:len(valid)-1]) {
		t.Fatalf("maximum complete frame: %v", err)
	}
	flood := &countingFlood{}
	reader = NewFrameReader(flood)
	if got, err := reader.ReadFrame(); !errors.Is(err, ErrLimit) || got != nil {
		t.Fatalf("unterminated flood not bounded: %v", err)
	}
	if flood.read > MaxFrameBytes {
		t.Fatalf("read beyond frame limit: %d", flood.read)
	}
	if got, err := reader.ReadFrame(); !errors.Is(err, ErrLimit) || got != nil {
		t.Fatal("flood reader reused")
	}
	if flood.read > MaxFrameBytes {
		t.Fatal("read resumed after flood")
	}
	var output bytes.Buffer
	if err := WriteFrame(&output, valid[:len(valid)-1]); err != nil || !bytes.Equal(output.Bytes(), valid) {
		t.Fatalf("maximum emitted frame: %v", err)
	}
	output.Reset()
	if err := WriteFrame(&output, bytes.Repeat([]byte{'x'}, MaxFrameBytes)); !errors.Is(err, ErrLimit) || output.Len() != 0 {
		t.Fatal("oversized write began")
	}
}

type countingFlood struct {
	read int
}

func (r *countingFlood) Read(dst []byte) (int, error) {
	for i := range dst {
		dst[i] = 'x'
	}
	r.read += len(dst)
	return len(dst), nil
}

func TestPartialWriteAndBadDelimiter(t *testing.T) {
	var output bytes.Buffer
	for _, raw := range []string{"", "{}", "{\r}", "{\n}"} {
		output.Reset()
		err := WriteFrame(&output, []byte(raw))
		if raw == "{}" {
			if err != nil || output.String() != "{}\n" {
				t.Fatal("valid frame write")
			}
			continue
		}
		if !errors.Is(err, ErrFrame) || output.Len() != 0 {
			t.Fatalf("bad payload accepted: %q", raw)
		}
	}
	if err := WriteFrame(shortWriter{}, []byte("{}")); !errors.Is(err, ErrFrame) {
		t.Fatal("partial write treated as success")
	}
}

type shortWriter struct{}

func (shortWriter) Write(data []byte) (int, error) {
	return len(data) - 1, nil
}

type chunkedPipe struct {
	file *os.File
}

func (p chunkedPipe) Read(dst []byte) (int, error) {
	// Force split reads even if the kernel coalesces the actual writes.
	if len(dst) > 3 {
		dst = dst[:3]
	}
	return p.file.Read(dst)
}

func TestFusedRecordValidationPoisonsStream(t *testing.T) {
	schema, examples, _ := fixtures(t)
	v := validatorFor(t, schema)
	valid, err := v.Validate("request", examples.Accept[0])
	if err != nil {
		t.Fatal(err)
	}
	var stream bytes.Buffer
	stream.WriteString(`{"kind":"request","schema_version":1,}` + "\n")
	if err := valid.WriteFrame(&stream); err != nil {
		t.Fatal(err)
	}
	r := NewFrameReader(&stream)
	for range 2 {
		if record, err := r.ReadRecord(v, "request"); !errors.Is(err, ErrLexical) || record.Kind() != "" {
			t.Fatal("bad record allowed resynchronization")
		}
	}
	stream.Reset()
	if err := valid.WriteFrame(&stream); err != nil {
		t.Fatal(err)
	}
	if record, err := NewFrameReader(&stream).ReadRecord(v, "request"); err != nil || record.Kind() != "request" {
		t.Fatal("fused path refused valid record", err)
	}
}

func TestRealPipeFlood(t *testing.T) {
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close()
	defer write.Close()
	limit := time.Now().Add(5 * time.Second)
	if err := read.SetReadDeadline(limit); err != nil {
		t.Fatal(err)
	}
	if err := write.SetWriteDeadline(limit); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		chunk := bytes.Repeat([]byte{'x'}, frameBuffer)
		for {
			if _, err := write.Write(chunk); err != nil {
				result <- err
				return
			}
		}
	}()
	r := NewFrameReader(read)
	data, err := r.ReadFrame()
	if !errors.Is(err, ErrLimit) || data != nil {
		t.Fatalf("expected real pipe flood limit, got %v", err)
	}
	// Caller must tear down the poisoned stream, rather than keep draining
	// an unbounded producer. Closing read makes the actual writer return.
	if err := read.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err == nil {
		t.Fatal("flood write unexpectedly succeeded after closing read")
	}
}
