package core

import (
	"fmt"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

// CheckedPrefix is a complete legal proposed input prefix up to one required
// target bit. It binds to the exact checked request and a separately computed
// canonical prefix digest. Neither a proposal nor its digest is confirmation.
type CheckedPrefix struct {
	request *CheckedRequest
	values  []map[string]api.BinaryValue
	target  api.Target
	digest  string
}

// CheckPrefix expects the canonical prefix identity from the trusted
// consuming wire/projection seam, not a reported worker digest. It validates
// all legal inputs, schedule, target and conditional validity without trusting
// adapter claims or trimming a later invalid step.
func (r *CheckedRequest) CheckPrefix(steps []api.Step, target api.Target, expectedDigest string) (*CheckedPrefix, error) {
	if r == nil || r.ports == nil || !validDigest(expectedDigest) || len(steps) < 1 || len(steps) > r.request.Budget.Depth || len(steps) > 256 {
		return nil, fmt.Errorf("invalid_witness: absent request/identity or prefix length")
	}
	cmp := r.request.Comparison
	if target.Step != len(steps)-1 {
		return nil, fmt.Errorf("invalid_witness: target not final sample")
	}
	if cmp.Mode == api.Combinational {
		if len(steps) != 1 || target.Event != api.CombSettled {
			return nil, fmt.Errorf("invalid_witness: comb schedule")
		}
	} else if target.Event != api.PostRisingSettled || target.Step < cmp.Schedule.FirstCheck {
		return nil, fmt.Errorf("invalid_witness: sequential target schedule")
	}
	port := r.ports[target.Output]
	if bit, ok := port.RequiredMask.Bit(target.Bit); port.Direction != api.Output || !ok || bit != '1' {
		return nil, fmt.Errorf("invalid_witness: target is not a required output bit")
	}
	nInputs := 0
	for _, p := range r.ports {
		if p.Direction == api.Input {
			nInputs++
		}
	}
	values := make([]map[string]api.BinaryValue, len(steps))
	for i, step := range steps {
		if step.Index != i || len(step.Inputs) != nInputs {
			return nil, fmt.Errorf("invalid_witness: step order or incomplete input set")
		}
		inputs := make(map[string]api.BinaryValue, nInputs)
		for _, binding := range step.Inputs {
			p := r.ports[binding.Port]
			if p.Direction != api.Input || binding.Value.Width() != p.Width || inputs[binding.Port].Width() != 0 {
				return nil, fmt.Errorf("invalid_witness: missing, duplicate or wrong-width input")
			}
			inputs[binding.Port] = binding.Value
		}
		if cmp.Schedule != nil {
			wantReset := "0"
			if i < cmp.Schedule.ResetCycles {
				wantReset = "1"
			}
			if inputs[cmp.Schedule.Clock].Bits() != "1" || inputs[cmp.Schedule.Reset].Bits() != wantReset {
				return nil, fmt.Errorf("invalid_witness: clock or reset prefix")
			}
		}
		if !predicatesHold(cmp.Legal, inputs) {
			return nil, fmt.Errorf("invalid_witness: illegal prefix sample")
		}
		values[i] = inputs
	}
	if !predicatesHold(cmp.Valid, values[target.Step]) {
		return nil, fmt.Errorf("invalid_witness: invalid target event")
	}
	return &CheckedPrefix{request: r, values: values, target: target, digest: expectedDigest}, nil
}

func predicatesHold(predicates []api.Predicate, inputs map[string]api.BinaryValue) bool {
	for _, p := range predicates {
		if inputs[p.Port] != p.Equals {
			return false
		}
	}
	return true
}

// CheckBoundPrefix checks the comparison binding before consuming the
// normalized proposal's prefix. A legal prefix from a different comparison
// cannot acquire the current request identity by being passed to this seam.
func (r *CheckedRequest) CheckBoundPrefix(runID, attemptID, comparisonHash string, steps []api.Step, target api.Target, prefixHash string) (*CheckedPrefix, error) {
	if r == nil || r.identity.RunID != runID || r.identity.AttemptID != attemptID || r.identity.ComparisonHash != comparisonHash {
		return nil, fmt.Errorf("invalid_witness: proposal comparison binding")
	}
	return r.CheckPrefix(steps, target, prefixHash)
}
