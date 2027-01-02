package core

import api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"

// DecodedResult is supplied only by the caller's qualified, current complete
// LF-frame and schema/normalization boundary. This type is not wire decoding,
// native observation or an authority to independently manufacture a result.
type DecodedResult struct {
	RunID, RequestID, CandidateID, AttemptID, ComparisonHash string
	ResultID, EvidenceID, CapabilityHash                     string
	Status, Reason, WitnessKind, WitnessHash                 string
	WitnessBytes                                             uint64
	Authority                                                api.Authority
	Deadline                                                 Micros
	Ready, ReplayElapsed                                     *Micros
}

type CallerBinding struct {
	RequestIdentity
	Authority                      api.Authority
	CapabilityHash                 string
	ProducerDeadline, CallerCutoff Micros
}

type callerObservation string

const (
	callerInvalid       callerObservation = "invalid"
	callerLate          callerObservation = "late"
	callerAlreadyClosed callerObservation = "closed"
	callerAuthorized    callerObservation = "accepted_authorized"
	callerReferenceOnly callerObservation = "accepted_reference_only"
	callerNoConclusion  callerObservation = "no_conclusion"
)

// acceptDecodedResult uses the retained caller single-assignment policy after
// matching typed current identities, expected authority and branch facts.
// computedResultID comes from independent canonicalization of the *received*
// complete frame, not a second hash asserted by a producer. acceptedElapsed is
// an observation in the caller's own clock, never a producer timestamp.
func (d callerDecision) acceptDecodedResult(frame DecodedResult, computedResultID string, binding CallerBinding, acceptedElapsed Micros) (callerDecision, callerObservation) {
	if d != pending {
		return d, callerAlreadyClosed
	}
	if !validID(binding.RunID) || !validID(binding.RequestID) || !validID(binding.CandidateID) || !validDigest(binding.AttemptID) || !validDigest(binding.ComparisonHash) ||
		frame.RunID != binding.RunID || frame.RequestID != binding.RequestID || frame.CandidateID != binding.CandidateID || frame.AttemptID != binding.AttemptID ||
		frame.ComparisonHash != binding.ComparisonHash || frame.Authority != binding.Authority || (binding.Authority != api.ExactReference && binding.Authority != api.ReferenceOnly) ||
		!validDigest(computedResultID) || frame.ResultID != computedResultID || frame.Deadline != binding.ProducerDeadline || frame.Deadline == 0 || frame.Deadline > 30000000 {
		return d, callerInvalid
	}
	if !BeforeCutoff(acceptedElapsed, binding.CallerCutoff) {
		return d, callerLate
	}
	switch frame.Status {
	case "NO_CONCLUSION":
		if !validNoConclusionReason(frame.Reason) || frame.Ready != nil || frame.EvidenceID != "" || frame.WitnessKind != "" || frame.WitnessHash != "" || frame.WitnessBytes != 0 || frame.CapabilityHash != "" || frame.ReplayElapsed != nil && *frame.ReplayElapsed > 30000000 {
			return d, callerInvalid
		}
		return d, callerNoConclusion
	case "MISMATCH_CONFIRMED":
		if frame.Reason != "" || !validDigest(frame.EvidenceID) || !validDigest(binding.CapabilityHash) || frame.CapabilityHash != binding.CapabilityHash ||
			frame.WitnessKind != "witness" || !validDigest(frame.WitnessHash) || frame.WitnessBytes < 1 || frame.WitnessBytes > 1<<20 || frame.Ready == nil || frame.ReplayElapsed == nil || *frame.ReplayElapsed > *frame.Ready {
			return d, callerInvalid
		}
		if !BeforeCutoff(*frame.Ready, frame.Deadline) {
			return d, callerLate
		}
		if binding.Authority == api.ReferenceOnly {
			return d, callerReferenceOnly
		}
		return d.accept(callerFacts{CompleteCurrentFrame: true, ConfirmedMismatch: true, AuthorizedRejection: true, ProducerReady: *frame.Ready,
			ProducerDeadline: frame.Deadline, CallerAccepted: acceptedElapsed, CallerCutoff: binding.CallerCutoff}), callerAuthorized
	default:
		return d, callerInvalid
	}
}

func validNoConclusionReason(reason string) bool {
	switch reason {
	case "budget_exhausted", "bounded_no_bug", "unsupported", "tool_failure", "invalid_witness", "replay_failure", "storage_failure", "cancelled":
		return true
	default:
		return false
	}
}

// CallerPolicy exposes the established single-decision state machine to the
// actual consuming boundary. One caller owns a policy; it is not goroutine safe.
// Neither a wire producer nor the returned observation can reset its decision.
type CallerPolicy struct {
	decision callerDecision
	binding  CallerBinding
}

type Decision string

const (
	DecisionPending    Decision = "pending"
	DecisionReject     Decision = "reject_current"
	DecisionFallback   Decision = "fallback"
	DecisionIncomplete Decision = "incomplete"
)

func NewCallerPolicy(binding CallerBinding) *CallerPolicy {
	return &CallerPolicy{binding: binding}
}

func (p *CallerPolicy) Decision() Decision {
	switch p.decision {
	case rejectCurrent:
		return DecisionReject
	case fallback:
		return DecisionFallback
	case incomplete:
		return DecisionIncomplete
	default:
		return DecisionPending
	}
}

// Observe uses the independently measured caller clock. It accepts only
// verified complete result fields produced by the consuming codec, and the
// canonical hash must have been computed from the received frame.
func (p *CallerPolicy) Observe(frame DecodedResult, computedID string, elapsed Micros) string {
	next, observation := p.decision.acceptDecodedResult(frame, computedID, p.binding, elapsed)
	p.decision = next
	return string(observation)
}

// Finish only permits fallback when cleanup is actually established and
// fallback time remains. It never reverses a closed decision.
func (p *CallerPolicy) Finish(cleanupEstablished, fallbackTimeAvailable bool) Decision {
	p.decision = p.decision.finish(cleanupEstablished, fallbackTimeAvailable)
	return p.Decision()
}
