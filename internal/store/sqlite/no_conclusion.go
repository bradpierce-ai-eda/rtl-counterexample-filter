package sqlite

import (
	"context"
	"errors"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

// CommitCurrentNoConclusion accepts only the strict owned result record bound
// to this admitted attempt and original deadline. A durable negative intent
// does not establish live ACK, eligibility, handoff or caller acceptance.
func (s *Store) CommitCurrentNoConclusion(ctx context.Context, current CurrentAttempt, record wire.Record) (Ack, error) {
	if _, present := record.Root().Field("replay_us"); present {
		return Ack{}, errors.New("negative result must not assert replay timing in this path")
	}
	observation, err := wire.InspectResult(record, resultBinding(current, ""))
	if err != nil || observation.Status != "NO_CONCLUSION" || observation.HasReadiness {
		return Ack{}, errors.New("inconsistent current no-conclusion result")
	}
	body, err := wire.DecisionBody(record)
	if err != nil {
		return Ack{}, err
	}
	return s.commitDecision(ctx, nil, Intent{Attempt: current.ID, DecisionID: observation.DecisionID,
		Body: body, Status: observation.Status, Reason: observation.Reason, CutoffUS: current.CutoffUS}, &current, nil)
}

func resultBinding(current CurrentAttempt, capability string) wire.ResultBinding {
	return wire.ResultBinding{
		RunID: current.Run, RequestID: current.Request, CandidateID: current.Candidate,
		AttemptID: current.ID, ComparisonHash: current.Comparison, Authority: current.Authority,
		CapabilityHash: capability, DeadlineUS: uint64(current.CutoffUS),
	}
}
