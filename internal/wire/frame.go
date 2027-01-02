package wire

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"time"
)

const (
	// MaxFrameBytes includes the mandatory LF.
	MaxFrameBytes = MaxRecordBytes
	frameBuffer   = 32 << 10
)

var ErrFrame = errors.New("invalid or incomplete v1 frame")
var ErrFrameTimeout = errors.New("v1 frame deadline reached or unavailable")

type readDeadlineSetter interface{ SetReadDeadline(time.Time) error }
type writeDeadlineSetter interface{ SetWriteDeadline(time.Time) error }

// FrameReader has one stream owner. After a framing failure, the reader
// cannot be reused. The runner owns cancellation/timeouts and cleanup of a
// stream that fails to complete. A complete frame still requires validation.
type FrameReader struct {
	stream    *bufio.Reader
	failed    error
	deadlines readDeadlineSetter
	file      *os.File // actual pipe ownership only when explicitly transferred
}

func NewFrameReader(stream io.Reader) *FrameReader {
	deadlines, _ := stream.(readDeadlineSetter)
	file, _ := stream.(*os.File)
	return &FrameReader{stream: bufio.NewReaderSize(stream, frameBuffer), deadlines: deadlines, file: file}
}

func (r *FrameReader) fail(err error) ([]byte, error) {
	r.failed = err
	return nil, err
}

func (r *FrameReader) ReadFrame() ([]byte, error) {
	if r.failed != nil {
		return nil, r.failed
	}
	var frame []byte
	for {
		chunk, err := r.stream.ReadSlice('\n')
		if len(chunk) > MaxFrameBytes-len(frame) {
			return r.fail(ErrLimit)
		}
		// Avoid geometric append growth, extra copies, and an allocation
		// with capacity beyond the frame cap. A small complete frame only
		// needs its returned owned copy.
		if frame == nil {
			capacity := len(chunk)
			if err == bufio.ErrBufferFull {
				capacity = MaxFrameBytes
			}
			frame = make([]byte, 0, capacity)
		}
		frame = append(frame, chunk...)
		switch err {
		case nil:
			payload := frame[:len(frame)-1]
			if !validFramePayload(payload) {
				return r.fail(ErrFrame)
			}
			return payload, nil
		case bufio.ErrBufferFull:
			// An exactly full frame without a delimiter cannot be completed
			// within the limit. Do not wait for one more byte.
			if len(frame) >= MaxFrameBytes {
				return r.fail(ErrLimit)
			}
		case io.EOF:
			if len(frame) == 0 {
				return nil, io.EOF
			}
			return r.fail(ErrFrame)
		default:
			if errors.Is(err, os.ErrDeadlineExceeded) {
				return r.fail(ErrFrameTimeout)
			}
			return r.fail(ErrFrame)
		}
	}
}

// ReadRecordBefore is the bounded receiving path for a deadline-capable
// stream (such as an actual OS pipe). The owner supplies its own original
// absolute monotonic deadline. A timeout permanently poisons this reader.
// A complete frame that finishes validation after the cutoff is too late.
func (r *FrameReader) ReadRecordBefore(v *Validator, kind string, cutoff time.Time) (Record, error) {
	payload, err := r.readFrameBefore(cutoff)
	if err != nil {
		return Record{}, err
	}
	record, err := v.Validate(kind, payload)
	if err != nil {
		r.failed = err
	}
	if err != nil {
		return Record{}, err
	}
	if !time.Now().Before(cutoff) {
		r.failed = ErrFrameTimeout
		return Record{}, r.failed
	}
	return record, nil
}

// readFrameBefore receives the bounded unchanged LF payload; its caller
// may need actual byte identity before semantic/schema conversion.
func (r *FrameReader) readFrameBefore(cutoff time.Time) ([]byte, error) {
	if r.failed != nil {
		return nil, r.failed
	}
	if cutoff.IsZero() || !time.Now().Before(cutoff) || r.deadlines == nil || r.deadlines.SetReadDeadline(cutoff) != nil {
		return r.fail(ErrFrameTimeout)
	}
	payload, err := r.ReadFrame()
	if err != nil {
		return nil, err
	}
	if !time.Now().Before(cutoff) {
		return r.fail(ErrFrameTimeout)
	}
	return payload, nil
}

// ReadRecord is the receiving path that both frames and validates the role.
// Any malformed record poisons this stream rather than resynchronizing.
func (r *FrameReader) ReadRecord(v *Validator, kind string) (Record, error) {
	payload, err := r.ReadFrame()
	if err != nil {
		return Record{}, err
	}
	record, err := v.Validate(kind, payload)
	if err != nil {
		r.failed = err
		return Record{}, err
	}
	return record, nil
}

func validFramePayload(payload []byte) bool {
	// LF is removed by reader; CRLF is not a valid transport delimiter.
	// Other JSON whitespace is subject to the lexical parser.
	trimmed := bytes.TrimSpace(payload)
	return len(trimmed) >= 2 && trimmed[0] == '{' && trimmed[len(trimmed)-1] == '}' &&
		payload[len(payload)-1] != '\r' && bytes.IndexByte(payload, '\n') < 0
}

// WriteFrame writes one compact object-shaped payload and its LF. The
// caller supplies bytes from the validated/encoded record, owns the one
// writer and its timeout, and abandons the stream on any write failure.
func WriteFrame(stream io.Writer, payload []byte) error {
	if len(payload) >= MaxFrameBytes {
		return ErrLimit
	}
	if !validFramePayload(payload) || bytes.IndexByte(payload, '\r') >= 0 {
		return ErrFrame
	}
	if err := writeComplete(stream, payload); err != nil {
		return err
	}
	return writeComplete(stream, []byte{'\n'})
}

// WriteFrame emits the owned structural record in the compact v1 framing.
func (r Record) WriteFrame(stream io.Writer) error {
	payload, err := r.JSON()
	if err != nil {
		return err
	}
	return WriteFrame(stream, payload)
}

func writeComplete(stream io.Writer, data []byte) error {
	n, err := stream.Write(data)
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return ErrFrameTimeout
	}
	if err != nil || n != len(data) {
		return ErrFrame
	}
	return nil
}

// DeadlineWriter is single-owner, permanently poisoned on any failed write.
// On timeout the peer may have received some or all bytes; this error does
// not establish absence of delivery or authorize resending a result.
type DeadlineWriter struct {
	stream    io.Writer
	deadlines writeDeadlineSetter
	failed    error
}

func NewDeadlineWriter(stream io.Writer) *DeadlineWriter {
	deadlines, _ := stream.(writeDeadlineSetter)
	return &DeadlineWriter{stream: stream, deadlines: deadlines}
}

func (w *DeadlineWriter) WriteRecordBefore(record Record, cutoff time.Time) error {
	if w.failed != nil {
		return w.failed
	}
	if cutoff.IsZero() || !time.Now().Before(cutoff) || w.deadlines == nil || w.deadlines.SetWriteDeadline(cutoff) != nil {
		w.failed = ErrFrameTimeout
		return w.failed
	}
	if err := record.WriteFrame(w.stream); err != nil {
		w.failed = err
		return err
	}
	if !time.Now().Before(cutoff) {
		w.failed = ErrFrameTimeout
		return w.failed
	}
	return nil
}
