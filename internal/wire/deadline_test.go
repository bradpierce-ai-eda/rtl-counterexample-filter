package wire

import (
	"bytes"
	"errors"
	"os"
	"testing"
	"time"
)

func openTestPipe(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
	return r, w
}

func checkTimeoutBound(t *testing.T, cutoff time.Time, err error) {
	t.Helper()
	if !errors.Is(err, ErrFrameTimeout) {
		t.Fatalf("want timeout, got %v", err)
	}
	now := time.Now()
	if now.Before(cutoff) {
		t.Fatal("timeout observed before actual deadline")
	}
	if now.After(cutoff.Add(5 * time.Second)) {
		t.Fatal("deadline operation did not return within qualification bound")
	}
}

func TestDeadlineReadRealPipe(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	record := checkedRecord(t, v, "result", examples.Accept[6])
	payload, err := record.JSON()
	if err != nil {
		t.Fatal(err)
	}
	// Complete adjacent frames arrive on the same real pipe. Each receive
	// gets its own original cutoff, never a timeout reset after each fragment.
	r, w := openTestPipe(t)
	output := NewDeadlineWriter(w)
	cutoff := time.Now().Add(2 * time.Second)
	if err := output.WriteRecordBefore(record, cutoff); err != nil {
		t.Fatal(err)
	}
	if err := output.WriteRecordBefore(record, cutoff); err != nil {
		t.Fatal(err)
	}
	reader := NewFrameReader(r)
	for i := 0; i < 2; i++ {
		got, err := reader.ReadRecordBefore(v, "result", cutoff)
		if err != nil || got.Kind() != "result" {
			t.Fatalf("complete OS pipe record: %v", err)
		}
	}
	// Peer deliberately stays open after a complete JSON object *without LF*.
	// EOF is not needed to terminate the wait: actual native pipe deadline is.
	r2, w2 := openTestPipe(t)
	if _, err := w2.Write(payload); err != nil {
		t.Fatal(err)
	}
	late := NewFrameReader(r2)
	cutoff = time.Now().Add(120 * time.Millisecond)
	got, err := late.ReadRecordBefore(v, "result", cutoff)
	checkTimeoutBound(t, cutoff, err)
	if got.Kind() != "" {
		t.Fatal("partial record returned")
	}
	if _, err := w2.Write([]byte{'\n'}); err != nil {
		t.Fatal(err)
	}
	if got, err := late.ReadRecordBefore(v, "result", time.Now().Add(time.Second)); !errors.Is(err, ErrFrameTimeout) || got.Kind() != "" {
		t.Fatal("late delimiter resynchronized a poisoned stream")
	}
}

func TestDeadlineWriteBackpressure(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	record := checkedRecord(t, v, "result", examples.Accept[6])
	r, w := openTestPipe(t)
	// Fill an actual pipe with no reader. This fault fixture proves the OS
	// rejected further writes, independent of the platform's pipe capacity.
	first := time.Now().Add(120 * time.Millisecond)
	if err := w.SetWriteDeadline(first); err != nil {
		t.Fatal(err)
	}
	n, err := w.Write(bytes.Repeat([]byte{'x'}, 4<<20))
	if n <= 0 || n >= 4<<20 || !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("pipe saturation not observed: bytes=%d err=%v", n, err)
	}
	output := NewDeadlineWriter(w)
	cutoff := time.Now().Add(120 * time.Millisecond)
	err = output.WriteRecordBefore(record, cutoff)
	checkTimeoutBound(t, cutoff, err)
	_ = r.Close() // Even after native reader disappearance, no retry.
	if err := output.WriteRecordBefore(record, time.Now().Add(time.Second)); !errors.Is(err, ErrFrameTimeout) {
		t.Fatalf("write poison lost: %v", err)
	}
}

func TestDeadlineUnavailableOrAlreadyClosed(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	record := checkedRecord(t, v, "result", examples.Accept[6])
	payload, err := record.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	buf.Write(payload)
	buf.WriteByte('\n')
	noDeadline := NewFrameReader(&buf)
	if _, err := noDeadline.ReadRecordBefore(v, "result", time.Now().Add(time.Second)); !errors.Is(err, ErrFrameTimeout) {
		t.Fatal("nondeadline stream accepted")
	}
	r, w := openTestPipe(t)
	out := NewDeadlineWriter(w)
	if err := out.WriteRecordBefore(record, time.Now().Add(-time.Millisecond)); !errors.Is(err, ErrFrameTimeout) {
		t.Fatal("expired write accepted")
	}
	if _, err := NewFrameReader(r).ReadRecordBefore(v, "result", time.Now().Add(-time.Millisecond)); !errors.Is(err, ErrFrameTimeout) {
		t.Fatal("expired read accepted")
	}
}
