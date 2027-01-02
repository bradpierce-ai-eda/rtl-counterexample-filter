package wire

import "errors"

var (
	ErrResultBinding = errors.New("result does not match current invocation")
	ErrResultTiming  = errors.New("confirmed result outside producer readiness boundary")
)

// ResultBinding belongs to the receiving invocation before any frame arrives.
// An adapter's returned fields cannot establish the expected identities.
type ResultBinding struct {
	RunID, RequestID, CandidateID string
	AttemptID, ComparisonHash     string
	Authority, CapabilityHash     string
	DeadlineUS                    uint64
}

// ResultObservation is a complete, structurally validated current result
// observation. In particular it is not a record of caller acceptance, permission
// to reject, evidence of an acknowledged transaction, or a real replay proof.
type ResultObservation struct {
	Status, Reason, DecisionID string
	EvidenceID, WitnessSHA256  string
	ReadyUS, ReplayUS          uint64
	HasReadiness               bool
}

func InspectResult(record Record, expect ResultBinding) (ResultObservation, error) {
	root, err := object(record, "result")
	if err != nil {
		return ResultObservation{}, err
	}
	for _, binding := range []struct{ field, expected string }{
		{"run_id", expect.RunID}, {"request_id", expect.RequestID}, {"candidate_id", expect.CandidateID},
		{"attempt_id", expect.AttemptID}, {"comparison_hash", expect.ComparisonHash}, {"authority", expect.Authority},
	} {
		if binding.expected == "" || root[binding.field] != binding.expected {
			return ResultObservation{}, ErrResultBinding
		}
	}
	if expect.DeadlineUS == 0 || root["deadline_us"] != expect.DeadlineUS {
		return ResultObservation{}, ErrResultBinding
	}
	decision, err := DecisionIdentity(record)
	if err != nil || root["result_id"] != decision {
		return ResultObservation{}, ErrResultBinding
	}
	out := ResultObservation{Status: root["status"].(string), DecisionID: decision}
	if out.Status == "NO_CONCLUSION" {
		out.Reason = root["reason"].(string)
		return out, nil
	}
	if out.Status != "MISMATCH_CONFIRMED" || expect.CapabilityHash == "" || root["capability_hash"] != expect.CapabilityHash {
		return ResultObservation{}, ErrResultBinding
	}
	ready, ok := root["ready_us"].(uint64)
	replay, replayOK := root["replay_us"].(uint64)
	if !ok || !replayOK || ready >= expect.DeadlineUS || replay > ready {
		return ResultObservation{}, ErrResultTiming
	}
	witness, err := mapField(root, "witness")
	if err != nil {
		return ResultObservation{}, err
	}
	out.EvidenceID = root["evidence_id"].(string)
	out.WitnessSHA256 = witness["sha256"].(string)
	out.HasReadiness = true
	out.ReadyUS = ready
	out.ReplayUS = replay
	return out, nil
}
