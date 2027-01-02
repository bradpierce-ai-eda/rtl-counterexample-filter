package wire

import (
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
)

// CallerClock is captured once by the independent caller/driver before
// offering work. All of that caller's invocation bindings use the same
// origin; creating a receiving policy later does not renew the run clock.
type CallerClock struct{ origin time.Time }

func StartCallerClock() CallerClock { return CallerClock{origin: time.Now()} }

// Caller receives complete result LF frames from its own invocation using
// one pre-established monotonic clock and immutable binding. The caller still owns real resource cleanup.
type Caller struct {
	origin, cutoff time.Time
	policy         *core.CallerPolicy
}

func NewCaller(clock CallerClock, binding core.CallerBinding) (*Caller, error) {
	if clock.origin.IsZero() || binding.CallerCutoff == 0 || binding.CallerCutoff > 3600000000 {
		return nil, ErrCurrentBinding
	}
	return &Caller{origin: clock.origin, cutoff: clock.origin.Add(time.Duration(binding.CallerCutoff) * time.Microsecond),
		policy: core.NewCallerPolicy(binding)}, nil
}

func (c *Caller) Decision() core.Decision {
	return c.policy.Decision()
}

// Receive reads the actual bounded complete frame, canonicalizes the
// received decision body, converts exact fields and, only then, timestamps
// acceptance using its own clock. Producer readiness never extends cutoff.
func (c *Caller) Receive(r *FrameReader, validator *Validator) (string, error) {
	if c.policy.Decision() != core.DecisionPending {
		return "closed", nil
	}
	record, err := r.ReadRecordBefore(validator, "result", c.cutoff)
	if err != nil {
		return "", err
	}
	computedID, err := DecisionIdentity(record)
	if err != nil {
		return "", err
	}
	m, err := object(record, "result")
	if err != nil {
		return "", err
	}
	f := core.DecodedResult{
		RunID: str(m, "run_id"), RequestID: str(m, "request_id"), CandidateID: str(m, "candidate_id"),
		AttemptID: str(m, "attempt_id"), ComparisonHash: str(m, "comparison_hash"), ResultID: str(m, "result_id"),
		Status: str(m, "status"), Authority: api.Authority(str(m, "authority")), Deadline: core.Micros(num(m, "deadline_us")),
	}
	if m["replay_us"] != nil {
		elapsed := core.Micros(num(m, "replay_us"))
		f.ReplayElapsed = &elapsed
	}
	switch f.Status {
	case "NO_CONCLUSION":
		f.Reason = str(m, "reason")
	case "MISMATCH_CONFIRMED":
		w := obj(m, "witness")
		f.EvidenceID, f.CapabilityHash = str(m, "evidence_id"), str(m, "capability_hash")
		f.WitnessKind, f.WitnessHash, f.WitnessBytes = str(w, "kind"), str(w, "sha256"), num(w, "bytes")
		ready := core.Micros(num(m, "ready_us"))
		f.Ready = &ready
	}
	elapsed := core.Micros(time.Since(c.origin).Microseconds())
	return c.policy.Observe(f, computedID, elapsed), nil
}

func (c *Caller) Finish(cleanupEstablished, fallbackTimeAvailable bool) core.Decision {
	return c.policy.Finish(cleanupEstablished, fallbackTimeAvailable)
}
