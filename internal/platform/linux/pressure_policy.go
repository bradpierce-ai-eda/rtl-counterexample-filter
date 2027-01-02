package linux

import (
	"fmt"
	"math"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
)

// U is a fixed policy, not a configurable replacement for Pressure.Normal.
// Evaluate the exact S predicate and retain its raw diagnostic unchanged.
const (
	UPolicyID      = "linux-psi-u1"
	UWindow        = 2 * time.Second
	USomeBudgetUS  = 100000
	UFullBudgetUS  = 20000
	UQuietInterval = 100 * time.Millisecond
	UAnchorMaxAge  = UWindow + 250*time.Millisecond
	uBucketWidth   = 10 * time.Millisecond
	uHistorySize   = 256
)

type UPressureState string

const (
	UPriming          UPressureState = "S-strict-priming"
	UNormal           UPressureState = "U-normal"
	UShortEmbargo     UPressureState = "U-short-burst-embargo"
	URecoveryEmbargo  UPressureState = "U-recovery-embargo"
	UHardVeto         UPressureState = "hard-veto"
	UEssentialUnknown UPressureState = "essential-unknown"
)

// UObservation contains the raw same-read pressure and complete proof clocks.
type UObservation struct {
	Pressure                    Pressure
	PSIReadStart, PSIReadEnd    time.Time
	ProofStarted, ProofFinished time.Time
	RelevantCutoff              time.Time
	Uncharged                   uint64
}

type UPressureVerdict struct {
	State                                                UPressureState
	Ready, Embargo                                       bool
	ShortError                                           *HostPressureError
	RollingValid                                         bool
	RollingSomeUS, RollingFullUS                         uint64
	Anchor, Current, Previous                            UObservation
	PriorPressure                                        Pressure
	FaultAt, IncidentStart, IncidentDeadline, RecoveryAt time.Time
	Err                                                  error
}

// Ring entries represent the first actual accepted observation per bucket,
// including across a pressure episode. No extrapolated/synthetic samples.
type uHistorySlot struct {
	valid  bool
	bucket int64
	obs    UObservation
}

type uPressureProgress struct {
	ready                                       bool
	state                                       UPressureState
	incidentStart, incidentDeadline, recoveryAt time.Time
}

// Zero value starts S-strict priming. The domain owner serializes Evaluate,
// Finalize, Commit and Report with all other proof/authority operations.
type UPressurePolicy struct {
	history    [uHistorySize]uHistorySlot
	origin     time.Time
	prev       UObservation
	progress   uPressureProgress
	generation uint64
	report     UPressureVerdict
}

type UPressureCandidate struct {
	Verdict    UPressureVerdict
	owner      *UPressurePolicy
	generation uint64
	next       uPressureProgress
	origin     time.Time
	bucket     int64
	writeSlot  bool
	finalized  bool
}

func (p *UPressurePolicy) Report() UPressureVerdict { return p.report }

func uHasMono(t time.Time) bool { return t != t.Round(0) }

func uValidTimes(prior Pressure, prev, o UObservation) error {
	// Production supplies monotonic time.Now samples throughout. Pure tests
	// may use one consistent synthetic wall clock; mixed domains are invalid.
	times := []time.Time{prior.At, o.ProofStarted, o.PSIReadStart,
		o.PSIReadEnd, o.Pressure.At, o.ProofFinished, o.RelevantCutoff}
	if !prev.ProofFinished.IsZero() {
		times = append(times, prev.PSIReadStart, prev.PSIReadEnd, prev.ProofFinished)
	}
	mono := uHasMono(prior.At)
	for _, t := range times {
		if t.IsZero() || uHasMono(t) != mono {
			return fmt.Errorf("absent or inconsistent clock domain in U pressure proof")
		}
	}
	if o.ProofStarted.Before(prior.At) ||
		o.PSIReadStart.Before(o.ProofStarted) ||
		o.PSIReadEnd.Before(o.PSIReadStart) ||
		o.Pressure.At.Before(o.PSIReadEnd) ||
		o.ProofFinished.Before(o.Pressure.At) {
		return fmt.Errorf("unordered U pressure proof/read brackets")
	}
	if o.ProofFinished.Sub(o.ProofStarted) > resourceguard.MaxProofElapsed {
		return fmt.Errorf("U complete proof exceeded elapsed bound")
	}
	if !o.ProofFinished.Before(o.RelevantCutoff) {
		return fmt.Errorf("U proof reached original cutoff")
	}
	if !prev.ProofFinished.IsZero() {
		if prior != prev.Pressure || o.ProofStarted.Before(prev.ProofFinished) ||
			!o.PSIReadStart.After(prev.PSIReadStart) ||
			o.ProofFinished.Sub(prev.ProofFinished) > resourceguard.MaxSampleInterval {
			return fmt.Errorf("U previous proof mismatch, overlap or stale complete cadence")
		}
	}
	return nil
}

func uValidPressure(p Pressure) bool {
	for _, x := range [...]float64{p.Some.Avg10, p.Some.Avg60, p.Some.Avg300, p.Full.Avg10, p.Full.Avg60, p.Full.Avg300} {
		if math.IsNaN(x) || math.IsInf(x, 0) || x < 0 || x > 100 {
			return false
		}
	}
	return true
}

// The earlier known time is used for faults; an active episode retains its
// original clock, even if a later cutoff or different hard violation occurs.
func (c *UPressureCandidate) reject(state UPressureState, err error) {
	v := &c.Verdict
	v.State, v.Embargo, v.Err = state, true, err
	if c.owner != nil {
		v.Ready = c.owner.progress.ready
	}
	v.FaultAt = earliestTime(v.Current.ProofStarted, v.Current.RelevantCutoff, v.IncidentStart)
	if !v.Previous.ProofFinished.IsZero() {
		v.FaultAt = earliestTime(v.FaultAt, v.Previous.ProofFinished.Add(resourceguard.MaxSampleInterval))
	}
	c.finalized = false
}

// observationAnchor scans the bounded retained history, never the current
// candidate, and selects latest eligible actual read-end. An absence during
// priming is not a fabricated baseline.
func (p *UPressurePolicy) observationAnchor(current UObservation) (UObservation, bool, error) {
	if p.prev.ProofFinished.IsZero() {
		if !p.origin.IsZero() || p.progress.ready {
			return UObservation{}, false, fmt.Errorf("U previous history absent")
		}
		return UObservation{}, false, nil
	}
	if p.origin.IsZero() || p.origin.After(p.prev.PSIReadEnd) {
		return UObservation{}, false, fmt.Errorf("U retained history origin invalid")
	}
	previousBucket := int64(p.prev.PSIReadEnd.Sub(p.origin) / uBucketWidth)
	last := p.history[previousBucket%uHistorySize]
	if !last.valid || last.bucket != previousBucket {
		return UObservation{}, false, fmt.Errorf("U previous retained bucket missing")
	}
	target := p.prev.PSIReadStart.Add(-UWindow)
	var anchor UObservation
	for i := range p.history {
		s := &p.history[i]
		if !s.valid {
			continue
		}
		d := s.obs.PSIReadEnd.Sub(p.origin)
		if s.bucket < 0 || s.bucket%uHistorySize != int64(i) || d < 0 ||
			int64(d/uBucketWidth) != s.bucket ||
			s.obs.PSIReadEnd.After(p.prev.PSIReadEnd) ||
			uHasMono(s.obs.PSIReadEnd) != uHasMono(current.PSIReadEnd) ||
			s.obs.ProofFinished.Before(s.obs.PSIReadEnd) ||
			s.obs.ProofFinished.After(p.prev.ProofFinished) ||
			s.obs.PSIReadEnd.Before(s.obs.PSIReadStart) ||
			s.obs.Pressure.Some.TotalUS > p.prev.Pressure.Some.TotalUS ||
			s.obs.Pressure.Full.TotalUS > p.prev.Pressure.Full.TotalUS {
			return UObservation{}, false, fmt.Errorf("U inconsistent retained pressure history")
		}
		if !s.obs.PSIReadEnd.After(target) &&
			(anchor.PSIReadEnd.IsZero() || s.obs.PSIReadEnd.After(anchor.PSIReadEnd)) {
			anchor = s.obs
		}
	}
	if anchor.PSIReadEnd.IsZero() {
		if p.progress.ready || !p.origin.After(target) {
			return UObservation{}, false, fmt.Errorf("U eligible pressure history missing")
		}
		return UObservation{}, false, nil
	}
	if current.PSIReadEnd.Sub(anchor.PSIReadEnd) > UAnchorMaxAge {
		return UObservation{}, false, fmt.Errorf("U pressure anchor exceeds conservative age")
	}
	return anchor, true, nil
}

func (p *UPressurePolicy) Evaluate(prior Pressure, obs UObservation) UPressureCandidate {
	q := p.progress
	c := UPressureCandidate{owner: p, generation: p.generation, next: q, origin: p.origin}
	v := &c.Verdict
	*v = UPressureVerdict{State: UPriming, Ready: q.ready, Previous: p.prev, Current: obs,
		PriorPressure: prior, IncidentStart: q.incidentStart, IncidentDeadline: q.incidentDeadline, RecoveryAt: q.recoveryAt}
	raw := obs.Pressure.Normal(prior, obs.Uncharged)
	if raw != nil {
		v.ShortError, _ = raw.(*HostPressureError)
	}
	if err := uValidTimes(prior, p.prev, obs); err != nil {
		c.reject(UEssentialUnknown, err)
		return c
	}
	if !uValidPressure(prior) || !uValidPressure(obs.Pressure) {
		c.reject(UEssentialUnknown, fmt.Errorf("invalid U raw pressure average"))
		return c
	}
	const short = PressureSomeInterval | PressureFullInterval
	const unknown = pressureBaselineClauses | PressureHeadroomOverflow
	if raw != nil {
		if v.ShortError == nil || v.ShortError.Clauses&unknown != 0 {
			c.reject(UEssentialUnknown, raw)
			return c
		}
		if v.ShortError.Clauses&^short != 0 {
			c.reject(UHardVeto, raw)
			return c
		}
	}
	if !q.incidentStart.IsZero() && (!q.ready || q.incidentDeadline.IsZero() ||
		q.incidentDeadline.Sub(q.incidentStart) != UQuietInterval ||
		(q.state != UShortEmbargo && q.state != URecoveryEmbargo)) {
		c.reject(UEssentialUnknown, fmt.Errorf("incoherent U incident state"))
		return c
	}
	anchor, found, err := p.observationAnchor(obs)
	if err != nil {
		c.reject(UEssentialUnknown, err)
		return c
	}
	if found {
		if obs.Pressure.Some.TotalUS < anchor.Pressure.Some.TotalUS ||
			obs.Pressure.Full.TotalUS < anchor.Pressure.Full.TotalUS {
			c.reject(UEssentialUnknown, fmt.Errorf("U anchor counter regression"))
			return c
		}
		v.Anchor, v.RollingValid = anchor, true
		v.RollingSomeUS = obs.Pressure.Some.TotalUS - anchor.Pressure.Some.TotalUS
		v.RollingFullUS = obs.Pressure.Full.TotalUS - anchor.Pressure.Full.TotalUS
		if v.RollingSomeUS > USomeBudgetUS || v.RollingFullUS > UFullBudgetUS {
			c.reject(UHardVeto, fmt.Errorf("U rolling pressure ceiling exceeded: some=%dus full=%dus", v.RollingSomeUS, v.RollingFullUS))
			return c
		}
		v.Ready, c.next.ready = true, true
	}

	if !v.Ready {
		if raw != nil {
			c.reject(UHardVeto, raw)
			return c
		}
		v.State, c.next.state = UPriming, UPriming
	} else {
		switch q.state {
		case UShortEmbargo:
			if raw != nil || !obs.ProofFinished.Before(q.incidentDeadline) {
				c.reject(UHardVeto, fmt.Errorf("U next proof failed to establish short recovery before original incident deadline: %v", raw))
				return c
			}
			v.State, v.Embargo, v.RecoveryAt = URecoveryEmbargo, true, obs.ProofFinished
			c.next.state, c.next.recoveryAt = URecoveryEmbargo, obs.ProofFinished
		case URecoveryEmbargo:
			if raw != nil {
				c.reject(UHardVeto, fmt.Errorf("U short pressure recurred during recovery: %w", raw))
				return c
			}
			if q.recoveryAt.IsZero() || q.recoveryAt.After(p.prev.ProofFinished) {
				c.reject(UEssentialUnknown, fmt.Errorf("U recovery origin invalid"))
				return c
			}
			v.State, v.Embargo, c.next.state = URecoveryEmbargo, true, URecoveryEmbargo
			if obs.ProofFinished.Sub(q.recoveryAt) >= UQuietInterval {
				c.releaseRecovery()
			}
		case "", UPriming, UNormal:
			if raw == nil {
				v.State, c.next.state = UNormal, UNormal
			} else {
				// No previous complete history is ever borrowed for U entry.
				if !q.ready {
					// Every priming observation must remain strictly S-normal,
					// including the first anchor-eligible current observation.
					c.reject(UHardVeto, raw)
					return c
				}
				v.IncidentStart = p.prev.PSIReadStart
				v.IncidentDeadline = v.IncidentStart.Add(UQuietInterval)
				if v.IncidentStart.IsZero() || !obs.ProofFinished.Before(v.IncidentDeadline) {
					c.reject(UHardVeto, fmt.Errorf("U first short pressure observation at/after original incident deadline: %w", raw))
					return c
				}
				v.State, v.Embargo = UShortEmbargo, true
				c.next.state, c.next.incidentStart, c.next.incidentDeadline =
					UShortEmbargo, v.IncidentStart, v.IncidentDeadline
			}
		default:
			c.reject(UEssentialUnknown, fmt.Errorf("invalid U committed pressure state"))
			return c
		}
	}

	// Only a bounded one-slot update is staged, with no ring copy/allocation.
	if c.origin.IsZero() {
		c.origin = obs.PSIReadEnd
	}
	d := obs.PSIReadEnd.Sub(c.origin)
	if d < 0 || d == time.Duration(math.MaxInt64) || p.generation == math.MaxUint64 {
		c.reject(UEssentialUnknown, fmt.Errorf("U history clock/generation overflow"))
		return c
	}
	c.bucket = int64(d / uBucketWidth)
	slot := p.history[c.bucket%uHistorySize]
	if slot.valid && slot.bucket > c.bucket {
		c.reject(UEssentialUnknown, fmt.Errorf("U history bucket regression"))
		return c
	}
	if slot.valid && slot.bucket != c.bucket && !v.Anchor.PSIReadEnd.IsZero() &&
		slot.obs.PSIReadEnd.Equal(v.Anchor.PSIReadEnd) {
		c.reject(UEssentialUnknown, fmt.Errorf("U necessary anchor would be lost"))
		return c
	}
	c.writeSlot = !slot.valid || slot.bucket != c.bucket
	return c
}

func (c *UPressureCandidate) releaseRecovery() {
	c.Verdict.State, c.Verdict.Embargo = UNormal, false
	c.next = uPressureProgress{ready: true, state: UNormal}
	// Verdict keeps the completed episode clocks for audit.
}

// Finalize is part of the complete proof, not a second observation. It may be
// repeated using the actual later endpoint before Commit; never move the original
// incident clock or accept a late proof. No policy mutation occurs here.
func (c *UPressureCandidate) Finalize(at time.Time) error {
	v := &c.Verdict
	if v.Err != nil {
		return v.Err
	}
	if c.owner == nil || c.generation != c.owner.generation ||
		at.IsZero() || uHasMono(at) != uHasMono(v.Current.ProofFinished) ||
		at.Before(v.Current.ProofFinished) {
		c.reject(UEssentialUnknown, fmt.Errorf("U candidate final endpoint invalid or stale"))
		return v.Err
	}
	v.Current.ProofFinished = at
	if err := uValidTimes(v.PriorPressure, v.Previous, v.Current); err != nil {
		c.reject(UEssentialUnknown, err)
		return v.Err
	}
	q := c.owner.progress
	if (v.State == UShortEmbargo || q.state == UShortEmbargo) &&
		!at.Before(v.IncidentDeadline) {
		c.reject(UHardVeto, fmt.Errorf("U complete proof reached original incident deadline"))
		return v.Err
	}
	if q.state == UShortEmbargo && v.State == URecoveryEmbargo {
		// Repeated finalization updates the origin only to the true completion
		// of this first recovery proof, never to the start of a subsequent one.
		v.RecoveryAt, c.next.recoveryAt = at, at
	}
	// Preserve the evaluated disposition through final guard validation. If
	// the quiet threshold first crosses during that validation, retain
	// embargo for this proof and release on the next complete timely proof.

	c.finalized = true
	return nil
}

// Commit atomically advances only fully validated accepted observations.
// The serialized domain owns the separate full guard/settlement validation.
func (p *UPressurePolicy) Commit(c UPressureCandidate) error {
	if c.owner != p || c.generation != p.generation || !c.finalized || c.Verdict.Err != nil {
		return fmt.Errorf("U pressure candidate not finalized, stale or rejected")
	}
	if c.writeSlot {
		p.history[c.bucket%uHistorySize] = uHistorySlot{valid: true, bucket: c.bucket, obs: c.Verdict.Current}
	}
	p.origin, p.prev, p.progress, p.report = c.origin, c.Verdict.Current, c.next, c.Verdict
	p.generation++
	return nil
}

// Stage is the domain's transactional bridge to the shared guard: all fallible
// history decisions and the one-slot update occur before its final clock read.
// The caller holds the domain lock, so no observer can see the provisional
// state. Exactly one returned callback must be called: rollback on any later
// guard rejection or finish with the actual independently checked completion
// timestamp. Finish performs only bounded endpoint stamping, never policy
// evaluation or a new promise of eligibility.
func (p *UPressurePolicy) Stage(c UPressureCandidate) (finish func(time.Time), rollback func(), err error) {
	oldOrigin, oldPrev, oldProgress, oldReport, oldGeneration := p.origin, p.prev, p.progress, p.report, p.generation
	index := c.bucket % uHistorySize
	if index < 0 {
		return nil, nil, fmt.Errorf("invalid U staged history bucket")
	}
	oldSlot := p.history[index]
	if err := p.Commit(c); err != nil {
		return nil, nil, err
	}
	active := true
	finish = func(at time.Time) {
		if !active {
			return
		}
		active = false
		p.prev.ProofFinished = at
		p.report.Current.ProofFinished = at
		if oldProgress.state == UShortEmbargo && p.progress.state == URecoveryEmbargo {
			p.progress.recoveryAt, p.report.RecoveryAt = at, at
		}
		if c.writeSlot {
			p.history[index].obs.ProofFinished = at
		}
	}
	rollback = func() {
		if !active {
			return
		}
		active = false
		p.origin, p.prev, p.progress, p.report, p.generation = oldOrigin, oldPrev, oldProgress, oldReport, oldGeneration
		if c.writeSlot {
			p.history[index] = oldSlot
		}
	}
	return finish, rollback, nil
}
