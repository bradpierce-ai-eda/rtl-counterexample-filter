package core

import (
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"testing"
)

func TestRequiredBitDiff(t *testing.T) {
	value := func(bits string) adapterapi.BinaryValue {
		t.Helper()
		v, err := adapterapi.NewBinaryValue(len(bits), bits)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, tc := range []struct {
		ref, cand, mask string
		index           int
		want            bool
	}{
		{"00101", "00100", "00001", 0, true},
		{"00101", "00100", "11110", 0, false},
		{"00101", "00100", "11111", 4, false},
		{"00101", "10101", "10000", 4, true},
		{"00101", "0101", "11111", 0, false},
		{"00101", "00100", "1", 0, false},
		{"00101", "00100", "11111", 5, false},
		{"00101", "00100", "11111", -1, false},
	} {
		got := requiredBitDiff(value(tc.ref), value(tc.cand), value(tc.mask), tc.index)
		if got != tc.want {
			t.Errorf("%+v: got %v", tc, got)
		}
	}
}
