package core

import "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"

// requiredBitDiff checks only a specified normalized output bit from two
// concrete binary values. It cannot establish legality, validity, required
// complete observation prerequisites, current replay completion or readiness.
func requiredBitDiff(ref, candidate, mask adapterapi.BinaryValue, index int) bool {
	if ref.Width() != candidate.Width() || ref.Width() != mask.Width() {
		return false
	}
	required, ok := mask.Bit(index)
	if !ok || required != '1' {
		return false
	}
	r, rok := ref.Bit(index)
	c, cok := candidate.Bit(index)
	return rok && cok && r != c
}
