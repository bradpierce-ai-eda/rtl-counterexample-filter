package core

import (
	"fmt"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

// SideExecutionIdentity is issued independently to the actual trusted replay
// mechanism. It is not recovered from observer output or candidate text.
type SideExecutionIdentity struct {
	ObserverHash, InvocationID, SimulatorBuild string
}

type ReplayIdentity struct {
	CapabilityHash       string
	Reference, Candidate SideExecutionIdentity
}

// ObservedDifference contains only a concrete target bit pair from the typed
// observations. It is NOT a public confirmation: actual native independent
// observation/eligibility, trusted artifact publication and acknowledged SQL
// evidence+intent, current eligibility, deadline and delivery remain required.
type ObservedDifference struct {
	Target               api.Target
	Reference, Candidate byte
}

// CheckReplay evaluates the complete typed record against the already-checked
// prefix and independently bound original invocations. Neither tool status,
// an output bit by itself, nor a synthetic fixture is qualifying evidence.
func (p *CheckedPrefix) CheckReplay(obs api.ReplayObservation, expected ReplayIdentity) (ObservedDifference, error) {
	if p == nil || p.request == nil || !validDigest(expected.CapabilityHash) ||
		!validSideIdentity(expected.Reference) || !validSideIdentity(expected.Candidate) ||
		expected.Reference.InvocationID == expected.Candidate.InvocationID {
		return ObservedDifference{}, fmt.Errorf("replay_failure: missing independent replay binding")
	}
	id := p.request.identity
	if obs.RunID != id.RunID || obs.RequestID != id.RequestID || obs.AttemptID != id.AttemptID || obs.ComparisonHash != id.ComparisonHash ||
		obs.CapabilityHash != expected.CapabilityHash || obs.PrefixHash != p.digest || obs.Target != p.target {
		return ObservedDifference{}, fmt.Errorf("replay_failure: stale or mismatched replay identity")
	}
	ref, err := p.checkSide(obs.Reference, expected.Reference, true)
	if err != nil {
		return ObservedDifference{}, fmt.Errorf("replay_failure: reference: %w", err)
	}
	cand, err := p.checkSide(obs.Candidate, expected.Candidate, false)
	if err != nil {
		return ObservedDifference{}, fmt.Errorf("replay_failure: candidate: %w", err)
	}
	port := p.request.ports[p.target.Output]
	if !requiredBitDiff(ref, cand, port.RequiredMask, p.target.Bit) {
		return ObservedDifference{}, fmt.Errorf("replay_failure: no concrete required target bit difference")
	}
	rb, _ := ref.Bit(p.target.Bit)
	cb, _ := cand.Bit(p.target.Bit)
	return ObservedDifference{Target: p.target, Reference: rb, Candidate: cb}, nil
}

func validSideIdentity(id SideExecutionIdentity) bool {
	return validDigest(id.ObserverHash) && validID(id.InvocationID) && validDigest(id.SimulatorBuild)
}

func (p *CheckedPrefix) checkSide(side api.ObservationSide, expected SideExecutionIdentity, reference bool) (api.BinaryValue, error) {
	req, id := p.request.request, p.request.identity
	context, reviewHash, review := id.CandidateHash, id.CandidateReviewHash, req.CandidateReview
	if reference {
		context, reviewHash, review = id.ReferenceHash, id.ReferenceReviewHash, req.ReferenceReview
	}
	if side.ContextHash != context || side.ReviewHash != reviewHash || side.ObserverHash != expected.ObserverHash ||
		side.InvocationID != expected.InvocationID || side.SimulatorBuild != expected.SimulatorBuild ||
		side.Completion != "complete" || side.ExitCode == nil || *side.ExitCode != 0 || len(side.Samples) != len(p.values) {
		return api.BinaryValue{}, fmt.Errorf("scope/provenance or incomplete original replay")
	}
	inputs, outputs, inventory := map[string]int{}, map[string]int{}, map[string]int{}
	for _, port := range req.Comparison.Ports {
		path, _ := sidePort(port, reference)
		if port.Direction == api.Input {
			inputs[path] = port.Width
		} else {
			outputs[path] = port.Width
		}
	}
	for _, signal := range review.Signals {
		inventory[signal.Path] = signal.Width
	}
	var targetValue api.BinaryValue
	for i, sample := range side.Samples {
		wantNS := 1
		if req.Comparison.Mode == api.Sequential {
			wantNS = 10*i + 3
		}
		if sample.Index != i || sample.Event != p.target.Event || sample.SimNS != wantNS {
			return api.BinaryValue{}, fmt.Errorf("sample time/order/event")
		}
		in, err := observedSet(sample.Inputs, inputs)
		if err != nil {
			return api.BinaryValue{}, err
		}
		out, err := observedSet(sample.Outputs, outputs)
		if err != nil {
			return api.BinaryValue{}, err
		}
		signals, err := observedSet(sample.Signals, inventory)
		if err != nil {
			return api.BinaryValue{}, err
		}
		for _, port := range req.Comparison.Ports {
			path, _ := sidePort(port, reference)
			if port.Direction == api.Input {
				if in[path] != p.values[i][port.Name] {
					return api.BinaryValue{}, fmt.Errorf("observer input differs from legal prefix")
				}
			} else if alias, present := signals[path]; present && alias != out[path] {
				return api.BinaryValue{}, fmt.Errorf("output and inventory alias disagree")
			}
		}
		if req.Comparison.Schedule != nil && i < req.Comparison.Schedule.ResetCycles {
			for _, signal := range review.Signals {
				if signal.Role == api.StateSignal && signal.Reset != signals[signal.Path] {
					return api.BinaryValue{}, fmt.Errorf("post-edge state reset mismatch")
				}
			}
		}
		if i == p.target.Step {
			path, _ := sidePort(p.request.ports[p.target.Output], reference)
			targetValue = out[path]
		}
	}
	return targetValue, nil
}

// The v1 admitted inventory and mapped observations must all be known exactly
// once at every prescribed sample, including the first reset edge. Failure
// preserves the fact of uncertainty; x/z never become a binary value.
func observedSet(bindings []api.ObservedBinding, expected map[string]int) (map[string]api.BinaryValue, error) {
	if len(bindings) != len(expected) {
		return nil, fmt.Errorf("incomplete observed set")
	}
	owned := make(map[string]api.BinaryValue, len(expected))
	for _, binding := range bindings {
		width := expected[binding.Path]
		value, known := binding.Value.Binary()
		if width < 1 || !known || value.Width() != width || owned[binding.Path].Width() != 0 {
			return nil, fmt.Errorf("unknown, duplicate or mismatched observation")
		}
		owned[binding.Path] = value
	}
	return owned, nil
}
