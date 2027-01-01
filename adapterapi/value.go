// Package adapterapi holds the portable adapter-facing domain values.
// Runtime adapter contracts will be bound when the consuming seams qualify.
package adapterapi

import "fmt"

const MaxWidth = 4096

// BinaryValue is an exact two-state normalized RTL value, MSB first. Its
// unexported immutable string preserves leading zeros. The zero value is
// invalid; unknown observations cannot be converted to a BinaryValue.
type BinaryValue struct {
	bits string
}

func NewBinaryValue(width int, bits string) (BinaryValue, error) {
	if width < 1 || width > MaxWidth || len(bits) != width {
		return BinaryValue{}, fmt.Errorf("binary value width must be 1..%d and match bit length", MaxWidth)
	}
	for i := range len(bits) {
		if bits[i] != '0' && bits[i] != '1' {
			return BinaryValue{}, fmt.Errorf("nonbinary value at string position %d", i)
		}
	}
	return BinaryValue{bits: bits}, nil
}

func (v BinaryValue) Width() int   { return len(v.bits) }
func (v BinaryValue) Bits() string { return v.bits }

// Bit indexes from normalized bit zero (least-significant bit).
func (v BinaryValue) Bit(index int) (byte, bool) {
	if index < 0 || index >= len(v.bits) {
		return 0, false
	}
	return v.bits[len(v.bits)-1-index], true
}

// PackedRange holds the admitted v1 source-range endpoints and signedness.
// The zero Go value is invalid, so a scalar range is explicitly constructed.
type PackedRange struct {
	left, right   int
	signed, valid bool
}

func NewPackedRange(left, right int, signed bool) (PackedRange, error) {
	if left < 0 || left >= MaxWidth || right < 0 || right >= MaxWidth {
		return PackedRange{}, fmt.Errorf("packed range endpoints must be 0..%d", MaxWidth-1)
	}
	return PackedRange{left: left, right: right, signed: signed, valid: true}, nil
}

func (r PackedRange) Width() int {
	if !r.valid {
		return 0
	}
	if r.left >= r.right {
		return r.left - r.right + 1
	}
	return r.right - r.left + 1
}

func (r PackedRange) Signed() bool { return r.signed }

// SourceIndex maps normalized bit zero to the right endpoint, not the
// numerically smallest endpoint. Signedness does not alter the mapping.
func (r PackedRange) SourceIndex(bit int) (int, bool) {
	if bit < 0 || bit >= r.Width() {
		return 0, false
	}
	if r.left >= r.right {
		return r.right + bit, true
	}
	return r.right - bit, true
}

// ObservedValue preserves four-state observations separately from input bits.
// It never guesses a binary value for x/z; Binary returns false for unknowns.
// Lower-case x and z follow the frozen v1 interchange profile.
type ObservedValue struct {
	bits string
}

func NewObservedValue(width int, bits string) (ObservedValue, error) {
	if width < 1 || width > MaxWidth || len(bits) != width {
		return ObservedValue{}, fmt.Errorf("observed value width must be 1..%d and match bit length", MaxWidth)
	}
	for i := range len(bits) {
		switch bits[i] {
		case '0', '1', 'x', 'z':
		default:
			return ObservedValue{}, fmt.Errorf("invalid observed value at string position %d", i)
		}
	}
	return ObservedValue{bits: bits}, nil
}

func (v ObservedValue) Width() int   { return len(v.bits) }
func (v ObservedValue) Bits() string { return v.bits }
func (v ObservedValue) Binary() (BinaryValue, bool) {
	value, err := NewBinaryValue(v.Width(), v.bits)
	return value, err == nil
}

// Endpoints preserves actual source range direction including nonzero offsets.
func (r PackedRange) Endpoints() (left, right int, ok bool) {
	return r.left, r.right, r.valid
}
