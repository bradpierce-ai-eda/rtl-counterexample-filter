// Package core owns shared correctness policy. This lower component checks
// publication and caller timing; it is not the comparison/replay validator.
package core

// Micros is elapsed time in one specified monotonic clock domain.
type Micros uint64

// BeforeCutoff requires a nonzero deadline. Never subtract times in different
// domains; equality is already too late.
func BeforeCutoff(elapsed, deadline Micros) bool {
	return deadline != 0 && elapsed < deadline
}

// OfferDeadline derives the original deadline from the producer's release
// offset and the job budget, clipped by the original run cutoff. It does not
// accept an admission or dequeue time. Zero means no available interval.
func OfferDeadline(release, budget, runCutoff Micros) Micros {
	if budget == 0 || !BeforeCutoff(release, runCutoff) {
		return 0
	}
	if budget >= runCutoff-release {
		return runCutoff
	}
	return release + budget
}

// publicationFacts are coordinator-side prerequisites, not flags from a
// search or replay adapter. Tests do not establish the mechanisms producing
// these facts. Acknowledged must mean actual ACK, not recovered commit time.
type publicationFacts struct {
	CurrentAttempt       bool
	ReplayValidated      bool
	ArtifactsDurable     bool
	EvidenceACK          bool
	IntentACK            bool
	TerminalClosed       bool
	PriorDeliveryUnknown bool
	Elapsed, Deadline    Micros
}

type publicationDisposition uint8

const (
	withhold publicationDisposition = iota
	unresolved
	closed
	readyToArbitrate
)

// publicationEligibility only answers whether to attempt current readiness
// arbitration. It cannot construct or deliver a mismatch result. Persisted
// records alone do not imply acknowledgment, eligibility or caller receipt.
func publicationEligibility(f publicationFacts) publicationDisposition {
	if f.PriorDeliveryUnknown {
		return unresolved
	}
	if f.TerminalClosed {
		return closed
	}
	if !f.CurrentAttempt || !f.ReplayValidated || !f.ArtifactsDurable ||
		!f.EvidenceACK || !f.IntentACK || !BeforeCutoff(f.Elapsed, f.Deadline) {
		return withhold
	}
	return readyToArbitrate
}

// Caller decision state is single assignment. Timing is relative to the
// caller's own origin, independently of producer readiness timing.
type callerDecision uint8

const (
	pending callerDecision = iota
	rejectCurrent
	fallback
	incomplete
)

type callerFacts struct {
	// CompleteCurrentFrame includes the receiving codec's validation and
	// exact invocation/attempt/decision identity match. Not arbitrary bytes.
	CompleteCurrentFrame bool
	ConfirmedMismatch    bool
	AuthorizedRejection  bool
	ProducerReady        Micros
	ProducerDeadline     Micros
	CallerAccepted       Micros
	CallerCutoff         Micros
}

// accept returns the existing terminal decision unchanged. A current frame
// is not sufficient for rejection without explicit authority and both time
// boundaries. The caller still owns actual acceptance and resource cleanup.
func (d callerDecision) accept(f callerFacts) callerDecision {
	if d != pending {
		return d
	}
	if f.CompleteCurrentFrame && f.ConfirmedMismatch && f.AuthorizedRejection &&
		BeforeCutoff(f.ProducerReady, f.ProducerDeadline) &&
		BeforeCutoff(f.CallerAccepted, f.CallerCutoff) {
		return rejectCurrent
	}
	return pending
}

// finish is called once at the caller's independent decision boundary. A
// fallback must not be started in the presence of unresolved process/resource
// hazards or after the overall workflow budget is exhausted.
func (d callerDecision) finish(cleanupEstablished, fallbackTimeAvailable bool) callerDecision {
	if d != pending {
		return d
	}
	if cleanupEstablished && fallbackTimeAvailable {
		return fallback
	}
	return incomplete
}
