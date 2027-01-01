package adapterapi

import (
	"strings"
	"testing"
)

func TestExactBinaryValues(t *testing.T) {
	for _, n := range []int{1, 5, 64, 65, 4096} {
		bits := strings.Repeat("0", n-1) + "1"
		v, err := NewBinaryValue(n, bits)
		if err != nil || v.Width() != n || v.Bits() != bits {
			t.Fatalf("width %d: exact value lost: %v", n, err)
		}
		if got, ok := v.Bit(0); !ok || got != '1' {
			t.Fatalf("width %d: bit zero not least significant", n)
		}
		if _, ok := v.Bit(n); ok {
			t.Fatal("out-of-range bit accepted")
		}
	}
	for _, tc := range []struct {
		width int
		bits  string
	}{
		{0, ""}, {1, "00"}, {2, "1"}, {2, "0x"}, {1, "z"}, {3, "0b1"},
		{2, "-1"}, {1, "２"}, {4097, strings.Repeat("1", 4097)},
	} {
		if _, err := NewBinaryValue(tc.width, tc.bits); err == nil {
			t.Errorf("accepted invalid width %d/bit length %d", tc.width, len(tc.bits))
		}
	}
	var zero BinaryValue
	if _, ok := zero.Bit(0); ok {
		t.Fatal("zero value accepted")
	}
}

func TestNormalizedSourceIndex(t *testing.T) {
	for _, tc := range []struct {
		left, right, bit, source int
		signed                   bool
	}{
		{7, 0, 0, 0, false}, {0, 7, 0, 7, false}, {7, 0, 2, 2, true},
		{0, 7, 2, 5, true}, {3, 6, 1, 5, false}, {6, 3, 1, 4, false},
		{0, 0, 0, 0, false},
	} {
		r, err := NewPackedRange(tc.left, tc.right, tc.signed)
		if err != nil {
			t.Fatal(err)
		}
		i, ok := r.SourceIndex(tc.bit)
		if !ok || i != tc.source || r.Signed() != tc.signed {
			t.Fatalf("range [%d:%d] bit %d gave %d (ok=%v), want %d", tc.left, tc.right, tc.bit, i, ok, tc.source)
		}
		if _, ok := r.SourceIndex(r.Width()); ok {
			t.Fatal("out-of-range source index")
		}
	}
	for _, bounds := range [][2]int{{-1, 0}, {0, -1}, {4096, 0}, {0, 4096}} {
		if _, err := NewPackedRange(bounds[0], bounds[1], false); err == nil {
			t.Fatal("invalid range accepted")
		}
	}
	var zero PackedRange
	if _, ok := zero.SourceIndex(0); ok {
		t.Fatal("implicit scalar accepted")
	}
}

func TestObservedValueDistinctFromBinary(t *testing.T) {
	for _, s := range []string{"0", "1", "0001", "x", "z", "01xz"} {
		v, err := NewObservedValue(len(s), s)
		if err != nil || v.Bits() != s || v.Width() != len(s) {
			t.Fatalf("observation %q lost: %v", s, err)
		}
		b, known := v.Binary()
		wantKnown := s == "0" || s == "1" || s == "0001"
		if known != wantKnown || known && b.Bits() != s || !known && b.Width() != 0 {
			t.Fatalf("bad known conversion of %q", s)
		}
	}
	for _, s := range []string{"", "X", "Z", "2", "0b01", "01\n"} {
		if _, err := NewObservedValue(len(s), s); err == nil {
			t.Fatalf("invalid observation accepted: %q", s)
		}
	}
	if _, known := (ObservedValue{}).Binary(); known {
		t.Fatal("zero observation converted to known binary")
	}
}
