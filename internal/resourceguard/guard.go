// Package resourceguard governs aggregate admission and explicitly incomplete
// resource observations. It never observes a native process, decides ownership,
// releases a lease, or authorizes a result. Native adapters supply affirmative
// facts; independently verified cleanup remains a separate requirement.
package resourceguard

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

const (
	EvidenceVersion     = 1
	AggregateLimitBytes = uint64(3 * 1024 * 1024 * 1024)
	MaxSampleInterval   = 100 * time.Millisecond
	MaxProofElapsed     = 5 * time.Millisecond
	MaxScopeTokens      = 256
)

// Metric identifies the source/units, not an interchangeable memory measure.
// Darwin sampled RSS can count shared pages multiply; Linux hierarchical
// cgroup charge can include cache and kernel memory. Neither establishes a
// continuous inclusive host bound.
type Metric string

const (
	MetricRSSBytes    Metric = "darwin-sampled-rss-bytes"
	MetricCgroupBytes Metric = "linux-cgroup-v2-charge-bytes"
)

// Coverage describes the current resource observation, not the validity of
// previously recorded incomplete observations.
type Coverage string

const (
	Complete             Coverage = "complete"
	TransitionIncomplete Coverage = "qualified-transition-incomplete"
	EssentialUnknown     Coverage = "essential-unknown"
)

// PressureStatus distinguishes a verified veto from missing required pressure
// information. If omitted, the compatibility PressureNormal bool may establish
// normal only; a false bool without explicit evidence is essential unknown.
type PressureStatus string

const (
	PressureNormalStatus   PressureStatus = "normal"
	PressureAbnormalStatus PressureStatus = "abnormal"
	PressureUnknownStatus  PressureStatus = "unknown"
)

type Fault string

const (
	FaultEssentialUnknown Fault = "essential-unknown"
	FaultObservedLimit    Fault = "observed-aggregate-limit"
	FaultAggregateCharge  Fault = "aggregate-charge"
	FaultPressureVeto     Fault = "pressure-veto"
	FaultCutoff           Fault = "work-cutoff"
)

type Config struct {
	// A smaller cap is permitted for a predeclared controlled negative fixture.
	LimitBytes uint64
	Metric     Metric
	// Original cutoff is immutable; no new work is allowed from this time.
	Cutoff time.Time
}

type Observation struct {
	// At is when the complete or bounded partial observation is available, on
	// the original monotonic clock. A late observation cannot backdate evidence.
	At           time.Time
	ProofElapsed time.Duration
	Coverage     Coverage

	// ObservedBytes is the complete total or positively observed partial
	// subtotal; do not fill missing current values with historical values.
	// BudgetBytes is a separate conservatively attributed aggregate charge,
	// including active/pending commitments, overhead, residual and headroom.
	ObservedBytes uint64
	BudgetBytes   uint64

	// Both must be affirmatively verified by native/host evidence. A boolean
	// is not a substitute for the adapter's independently qualified proof.
	PressureNormal bool
	PressureStatus PressureStatus
	OwnershipExact bool

	// Transitions identifies exact native-scope identities lacking current
	// measurements only after affirmative qualifying native phase and exact
	// custody/identity/roster proof. No generic startup or missing-read token.
	Transitions []string
	// Settled identifies previously held identities with actual required
	// closure (wait/reap, EOF and independent absence), or positively verified
	// first complete startup observation and authenticated pre-work gate.
	// Settlement alone does not supply a complete aggregate observation.
	Settled []string
}

// State is a bounded, versioned internal summary, not a public worker/witness
// wire format. Freeze remains true while any native hold remains outstanding.
// Complete coverage after an incomplete incident does not erase its history.
// Current means the last observation, never a guarantee between observations.
type State struct {
	Version    int
	Metric     Metric
	Units      string
	Source     string
	LimitBytes uint64
	Cutoff     time.Time
	Coverage   Coverage
	Unsafe     bool
	Frozen     bool
	Reason     string
	Fault      Fault
	// LastAttemptCoverage is the adapter's submitted class, not proof that
	// all required sources/ownership/policy checks actually succeeded.
	LastAttemptCoverage Coverage
	PressureNormal      bool
	PressureStatus      PressureStatus
	OwnershipExact      bool

	LastAt                 time.Time
	LastCompleteAt         time.Time
	EpisodeDeadline        time.Time
	EpisodeStart           time.Time
	EpisodeBaselineAt      time.Time
	LastIncompleteAt       time.Time
	LastCoverageRestoredAt time.Time
	// Retain summary of the last resolved episode after clearing current
	// pending fields; per-observation native provenance is adapter-owned.
	LastResolvedBaselineAt      time.Time
	LastResolvedEpisodeStart    time.Time
	LastResolvedEpisodeDeadline time.Time
	LastResolvedAt              time.Time

	Pending           []string
	CompleteSamples   uint64
	IncompleteSamples uint64
	UnknownSamples    uint64
	Episodes          uint64
	SettledCount      uint64
	ScopedHolds       uint64
	// Current observation and budget are separate, as are the observed
	// complete and partial peaks; the latter is only a subtotal.
	ObservedBytes     uint64
	BudgetBytes       uint64
	PeakCompleteBytes uint64
	PeakPartialBytes  uint64
	PeakBudgetBytes   uint64
	MaxSampleGap      time.Duration
	MaxProofElapsed   time.Duration
}

type hold struct {
	transition bool
	scoped     bool
}

// Guard serializes its state updates. It is NOT the native launch owner; the
// caller must serialize an admission decision together with actual reservation
// and launch/binding, preventing check-then-spawn races. CanAdmit by itself is
// only a policy check; callers may not use it to circumvent local scope guards,
// launch/reap/EOF ownership or original deadline checks.
type Guard struct {
	mu      sync.Mutex
	state   State
	pending map[string]hold
}

func New(cfg Config) (*Guard, error) {
	if cfg.LimitBytes == 0 || cfg.LimitBytes > AggregateLimitBytes {
		return nil, errors.New("resourceguard: invalid aggregate limit")
	}
	if cfg.Metric != MetricRSSBytes && cfg.Metric != MetricCgroupBytes {
		return nil, errors.New("resourceguard: unsupported metric")
	}
	if cfg.Cutoff.IsZero() {
		return nil, errors.New("resourceguard: missing original cutoff")
	}
	source := "Darwin native process RSS"
	if cfg.Metric == MetricCgroupBytes {
		source = "Linux cgroup v2 hierarchical memory charge"
	}
	return &Guard{state: State{
		Version: EvidenceVersion, Metric: cfg.Metric, Units: "bytes", Source: source, LimitBytes: cfg.LimitBytes,
		Cutoff: cfg.Cutoff, Frozen: true, Coverage: EssentialUnknown,
	}, pending: make(map[string]hold)}, nil
}

// Fail latches an essential-source failure where no valid current observation
// can be constructed. Later measurements/closure cannot reset the first
// fault. Submit a typed Observation to preserve a known measured/pressure veto.
func (g *Guard) Fail(reason string) error { return g.FailUnknown(reason) }

func (g *Guard) FailUnknown(reason string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.state.Unsafe {
		return g.failLocked("")
	}
	return g.unknownLocked(reason)
}

func (g *Guard) failLocked(reason string) error {
	if !g.state.Unsafe {
		g.state.Unsafe = true
		g.state.Frozen = true
		if reason == "" {
			reason = "unspecified unsafe observation"
		}
		g.state.Reason = reason
	}
	return fmt.Errorf("resourceguard unsafe: %s", g.state.Reason)
}

// PressureVeto records a last-moment independent pressure-only refusal
// without fabricating a fresh aggregate resource observation or changing
// the previous native sample timestamp/current/peak measurement history.
// A known abnormal reading is a typed veto; unknown, malformed, or a
// contradictory attempt to submit a normal reading as a veto fails closed.
// This method cannot establish complete current coverage or admit any work.
func (g *Guard) PressureVeto(status PressureStatus) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.state.Unsafe {
		return g.failLocked("")
	}
	g.state.PressureNormal = false
	g.state.Coverage = EssentialUnknown
	if status == PressureAbnormalStatus {
		g.state.PressureStatus = status
		return g.knownFaultLocked(FaultPressureVeto, "host pressure abnormal before admission")
	}
	g.state.PressureStatus = PressureUnknownStatus
	return g.unknownLocked("host pressure unknown or contradictory before admission")
}

func (g *Guard) unknownLocked(reason string) error {
	if !g.state.Unsafe {
		g.state.Coverage = EssentialUnknown
		g.state.UnknownSamples++
		g.state.Fault = FaultEssentialUnknown
	}
	return g.failLocked(reason)
}

func (g *Guard) knownFaultLocked(fault Fault, reason string) error {
	if !g.state.Unsafe {
		g.state.Fault = fault
	}
	return g.failLocked(reason)
}

func validToken(token string) bool {
	if len(token) == 0 || len(token) > MaxScopeTokens {
		return false
	}
	for _, r := range token {
		if r <= 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func tokenSet(tokens []string) (map[string]bool, error) {
	if len(tokens) > MaxScopeTokens {
		return nil, errors.New("too many scope tokens")
	}
	out := make(map[string]bool, len(tokens))
	for _, token := range tokens {
		if !validToken(token) || out[token] {
			return nil, errors.New("invalid or duplicate scope token")
		}
		out[token] = true
	}
	return out, nil
}

// HoldScope freezes new admissions/reuse for a verified scope-local failure.
// No aggregate failure is inferred from a scoped expected fault; it cannot
// claim positive work for that scope. The caller must cancel the affected
// scope, verify actual closure, and separately check the cleanup cutoff.
// The next fresh complete sample accompanying its settlement may reopen
// admission if the whole-run guard remains healthy.
func (g *Guard) HoldScope(token string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.state.Unsafe {
		return g.failLocked("")
	}
	h, exists := g.pending[token]
	if !validToken(token) || (!exists && len(g.pending) >= MaxScopeTokens) {
		return g.unknownLocked("invalid scoped hold")
	}
	if !h.scoped {
		g.state.ScopedHolds++
		h.scoped = true
		g.pending[token] = h
	}
	g.state.Frozen = true
	return nil
}

// Observe accepts a current native observation. A qualified incomplete sample
// is a policy-safe observation only within the one fixed incident window, with
// new admissions and reuse frozen; it does not become a complete measurement.
// No transition incident can renew itself or a still-unsettled prior incident.
func (g *Guard) Observe(o Observation) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	s := &g.state
	if s.Unsafe {
		return g.failLocked("")
	}
	if o.At.IsZero() || (!s.LastAt.IsZero() && o.At.Before(s.LastAt)) {
		return g.unknownLocked("missing or regressed observation time")
	}
	if !s.LastAt.IsZero() {
		gap := o.At.Sub(s.LastAt)
		if gap > s.MaxSampleGap {
			s.MaxSampleGap = gap
		}
		if gap > MaxSampleInterval {
			return g.unknownLocked("missed observation cadence")
		}
	}
	if !o.At.Before(s.Cutoff) {
		return g.knownFaultLocked(FaultCutoff, "original work cutoff reached")
	}
	// Even if this is a newly complete sample, a preceding incomplete
	// observation cannot acquire complete coverage at/after its deadline.
	if s.Coverage == TransitionIncomplete && !s.EpisodeDeadline.IsZero() &&
		!o.At.Before(s.EpisodeDeadline) {
		return g.unknownLocked("incomplete incident deadline reached")
	}
	priorCoverage := s.Coverage
	s.LastAt = o.At
	s.LastAttemptCoverage = o.Coverage
	// Until the new observation has passed its required checks, no previous
	// Complete sample can be represented as its current coverage.
	s.Coverage = EssentialUnknown
	s.PressureNormal = o.PressureNormal
	s.PressureStatus = o.PressureStatus
	if s.PressureStatus == "" {
		if o.PressureNormal {
			s.PressureStatus = PressureNormalStatus
		} else {
			s.PressureStatus = PressureUnknownStatus
		}
	}
	s.OwnershipExact = o.OwnershipExact
	s.ObservedBytes = o.ObservedBytes
	s.BudgetBytes = o.BudgetBytes
	if o.ProofElapsed > s.MaxProofElapsed {
		s.MaxProofElapsed = o.ProofElapsed
	}
	if o.BudgetBytes > s.PeakBudgetBytes {
		s.PeakBudgetBytes = o.BudgetBytes
	}
	switch o.Coverage {
	case Complete:
	case TransitionIncomplete:
		if s.Metric != MetricRSSBytes {
			return g.unknownLocked("incomplete native RSS transition not applicable to cgroup accounting")
		}
	case EssentialUnknown:
		return g.unknownLocked("essential resource observation unknown")
	default:
		return g.unknownLocked("unknown observation coverage")
	}
	// Conclusive partial bytes above cap suffice to stop, regardless of
	// missing portions of that subtotal. Budget is checked independently.
	if o.ObservedBytes > s.LimitBytes {
		return g.knownFaultLocked(FaultObservedLimit, "observed aggregate limit exceeded")
	}
	if o.BudgetBytes < o.ObservedBytes || o.BudgetBytes > s.LimitBytes {
		return g.knownFaultLocked(FaultAggregateCharge, "aggregate charge invalid or exceeds limit")
	}
	switch s.PressureStatus {
	case PressureNormalStatus:
		if !o.PressureNormal {
			return g.unknownLocked("contradictory normal pressure status")
		}
	case PressureAbnormalStatus:
		if o.PressureNormal {
			return g.unknownLocked("contradictory abnormal pressure status")
		}
		return g.knownFaultLocked(FaultPressureVeto, "host pressure abnormal")
	case PressureUnknownStatus:
		return g.unknownLocked("host pressure unknown")
	default:
		return g.unknownLocked("unrecognized pressure status")
	}
	if !o.OwnershipExact {
		return g.unknownLocked("native ownership/roster unknown")
	}
	if o.ProofElapsed < 0 || o.ProofElapsed > MaxProofElapsed {
		return g.unknownLocked("native proof duration outside bound")
	}
	active, err := tokenSet(o.Transitions)
	if err != nil {
		return g.unknownLocked(err.Error())
	}
	settled, err := tokenSet(o.Settled)
	if err != nil {
		return g.unknownLocked(err.Error())
	}
	for token := range settled {
		if _, ok := g.pending[token]; !ok || active[token] {
			return g.unknownLocked("settlement without pending nonactive identity")
		}
	}
	nextCount := len(g.pending) - len(settled)
	for token := range active {
		if _, ok := g.pending[token]; !ok {
			nextCount++
		}
	}
	if nextCount > MaxScopeTokens {
		return g.unknownLocked("too many pending identities")
	}
	switch o.Coverage {
	case Complete:
		if len(active) != 0 {
			return g.unknownLocked("complete sample contains incomplete transitions")
		}
		s.CompleteSamples++
		if o.ObservedBytes > s.PeakCompleteBytes {
			s.PeakCompleteBytes = o.ObservedBytes
		}
		if priorCoverage == TransitionIncomplete {
			s.LastCoverageRestoredAt = o.At
		}
		s.LastCompleteAt = o.At
	case TransitionIncomplete:
		if len(active) == 0 || s.LastCompleteAt.IsZero() {
			return g.unknownLocked("incomplete sample missing positive transition or prior complete baseline")
		}
		deadline := s.EpisodeDeadline
		if deadline.IsZero() {
			deadline = s.LastCompleteAt.Add(MaxSampleInterval)
			if s.Cutoff.Before(deadline) {
				deadline = s.Cutoff
			}
		}
		if !o.At.Before(deadline) {
			return g.unknownLocked("nonrenewable incomplete incident deadline reached")
		}
		if s.EpisodeDeadline.IsZero() {
			s.Episodes++
			s.EpisodeStart = o.At
			s.EpisodeBaselineAt = s.LastCompleteAt
			s.EpisodeDeadline = deadline
		}
		s.IncompleteSamples++
		s.LastIncompleteAt = o.At
		if o.ObservedBytes > s.PeakPartialBytes {
			s.PeakPartialBytes = o.ObservedBytes
		}
		for token := range active {
			h := g.pending[token]
			h.transition = true
			g.pending[token] = h
		}
	}
	for token := range settled {
		delete(g.pending, token)
		s.SettledCount++
	}
	s.Coverage = o.Coverage
	// A complete fresh sample ends the transition incident only after all
	// pending transition identities have positively settled. Separate local
	// holds also continue to freeze admissions until actual closure.
	transitionPending := false
	for _, h := range g.pending {
		if h.transition {
			transitionPending = true
			break
		}
	}
	if o.Coverage == Complete && !transitionPending && !s.EpisodeDeadline.IsZero() {
		s.LastResolvedBaselineAt = s.EpisodeBaselineAt
		s.LastResolvedEpisodeStart = s.EpisodeStart
		s.LastResolvedEpisodeDeadline = s.EpisodeDeadline
		s.LastResolvedAt = o.At
		s.EpisodeStart = time.Time{}
		s.EpisodeBaselineAt = time.Time{}
		s.EpisodeDeadline = time.Time{}
	}
	s.Frozen = len(g.pending) != 0 || o.Coverage != Complete
	return nil
}

// CanAdmit checks prospective aggregate charge and freshness. A normal
// admission refusal (e.g. no baseline, outstanding scope, prospective charge
// over limit) is not itself an observed aggregate violation. A stale/expired
// existing guard is sticky unsafe. Closure and reuse require this same check.
func (g *Guard) CanAdmit(now time.Time, budgetBytes uint64) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	s := &g.state
	if s.Unsafe {
		return g.failLocked("")
	}
	if now.IsZero() || (!s.LastAt.IsZero() && now.Before(s.LastAt)) {
		return g.unknownLocked("missing or regressed admission time")
	}
	if !now.Before(s.Cutoff) {
		return g.knownFaultLocked(FaultCutoff, "original work cutoff reached")
	}
	if s.LastAt.IsZero() {
		return errors.New("resourceguard: no complete observation baseline")
	}
	if now.Sub(s.LastAt) > MaxSampleInterval {
		return g.unknownLocked("stale observation at admission")
	}
	if s.Coverage == TransitionIncomplete && !now.Before(s.EpisodeDeadline) {
		return g.unknownLocked("incomplete incident deadline reached")
	}
	if s.Frozen || s.Coverage != Complete {
		return errors.New("resourceguard: unresolved observation or scope closure; admission frozen")
	}
	// Prospective admission must retain all current conservative charges.
	if budgetBytes == 0 || budgetBytes < s.BudgetBytes || budgetBytes > s.LimitBytes {
		return errors.New("resourceguard: prospective aggregate charge absent, regressed, or exceeds limit")
	}
	return nil
}

func (g *Guard) State() State {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := g.state
	out.Pending = make([]string, 0, len(g.pending))
	for token := range g.pending {
		out.Pending = append(out.Pending, token)
	}
	sort.Strings(out.Pending)
	return out
}
