package resourceguard

import (
	"math"
	"reflect"
	"testing"
	"time"
)

type scenario struct {
	t    *testing.T
	g    *Guard
	base time.Time
}

func newScenario(t *testing.T, cutoff time.Duration) *scenario {
	t.Helper()
	now := time.Unix(1234, 0)
	g, err := New(Config{LimitBytes: 1000, Metric: MetricRSSBytes, Cutoff: now.Add(cutoff)})
	if err != nil {
		t.Fatal(err)
	}
	return &scenario{t, g, now}
}

func (s *scenario) sample(ms int, coverage Coverage, active, settled []string) Observation {
	return Observation{
		At: s.base.Add(time.Duration(ms) * time.Millisecond), ProofElapsed: time.Millisecond,
		Coverage: coverage, ObservedBytes: 500, BudgetBytes: 700,
		PressureNormal: true, OwnershipExact: true, Transitions: active, Settled: settled,
	}
}

func (s *scenario) observe(ms int, coverage Coverage, active, settled []string) {
	s.t.Helper()
	if err := s.g.Observe(s.sample(ms, coverage, active, settled)); err != nil {
		s.t.Fatal(err)
	}
}

func (s *scenario) admit(ms int, budget uint64, want bool) {
	s.t.Helper()
	err := s.g.CanAdmit(s.base.Add(time.Duration(ms)*time.Millisecond), budget)
	if (err == nil) != want {
		s.t.Fatalf("admit at %d: expected %v, got %v", ms, want, err)
	}
}

func TestConfigurationAndInclusiveCap(t *testing.T) {
	at := time.Unix(1234, 0)
	for _, cfg := range []Config{
		{LimitBytes: 0, Metric: MetricRSSBytes, Cutoff: at},
		{LimitBytes: AggregateLimitBytes + 1, Metric: MetricRSSBytes, Cutoff: at},
		{LimitBytes: 1, Metric: "rss-or-cgroup", Cutoff: at},
		{LimitBytes: 1, Metric: MetricRSSBytes},
	} {
		if _, err := New(cfg); err == nil {
			t.Fatalf("invalid config accepted: %+v", cfg)
		}
	}
	for _, metric := range []Metric{MetricRSSBytes, MetricCgroupBytes} {
		g, err := New(Config{LimitBytes: AggregateLimitBytes, Metric: metric, Cutoff: at.Add(time.Second)})
		if err != nil {
			t.Fatal(err)
		}
		if err := g.Observe(Observation{At: at, Coverage: Complete, PressureNormal: true, OwnershipExact: true,
			ObservedBytes: AggregateLimitBytes, BudgetBytes: AggregateLimitBytes}); err != nil {
			t.Fatal(err)
		}
		if err := g.CanAdmit(at, AggregateLimitBytes); err != nil {
			t.Fatalf("inclusive equality rejected on %s: %v", metric, err)
		}
		if err := g.CanAdmit(at, AggregateLimitBytes+1); err == nil {
			t.Fatal("prospective cap overflow accepted")
		}
		state := g.State()
		if state.Unsafe || state.Frozen || state.Metric != metric || state.Version != EvidenceVersion || state.PeakCompleteBytes != AggregateLimitBytes {
			t.Fatalf("wrong policy/record after ordinary prospective refusal: %+v", state)
		}
	}
}

func TestQualifiedTransitionStrictDeadlineAndHistoricalCoverage(t *testing.T) {
	s := newScenario(t, time.Second)
	s.admit(0, 700, false)
	if s.g.State().Unsafe {
		t.Fatal("no baseline is refusal, not proof of unsafe runtime")
	}
	s.observe(0, Complete, nil, nil)
	s.admit(0, 1000, true)
	s.observe(20, TransitionIncomplete, []string{"scope:1"}, nil)
	s.admit(20, 700, false)
	state := s.g.State()
	if state.Unsafe || !state.Frozen || state.Coverage != TransitionIncomplete || state.IncompleteSamples != 1 ||
		state.Episodes != 1 || state.CompleteSamples != 1 || !state.EpisodeDeadline.Equal(s.base.Add(100*time.Millisecond)) ||
		!state.EpisodeBaselineAt.Equal(s.base) || !state.EpisodeStart.Equal(s.base.Add(20*time.Millisecond)) ||
		!reflect.DeepEqual(state.Pending, []string{"scope:1"}) {
		t.Fatalf("bad explicit incomplete state: %+v", state)
	}
	s.observe(99, Complete, nil, []string{"scope:1"})
	s.admit(99, 700, true)
	state = s.g.State()
	if state.Unsafe || state.Frozen || state.Coverage != Complete || state.IncompleteSamples != 1 ||
		state.SettledCount != 1 || state.Episodes != 1 || state.CompleteSamples != 2 || state.UnknownSamples != 0 ||
		!state.EpisodeDeadline.IsZero() || !state.LastCompleteAt.Equal(s.base.Add(99*time.Millisecond)) ||
		!state.LastResolvedBaselineAt.Equal(s.base) || !state.LastResolvedEpisodeStart.Equal(s.base.Add(20*time.Millisecond)) ||
		!state.LastResolvedEpisodeDeadline.Equal(s.base.Add(100*time.Millisecond)) || !state.LastResolvedAt.Equal(s.base.Add(99*time.Millisecond)) {
		t.Fatalf("completed incident erased or still frozen: %+v", state)
	}
}

func TestStaggeredTransitionsCannotRenew(t *testing.T) {
	s := newScenario(t, time.Second)
	s.observe(0, Complete, nil, nil)
	s.observe(20, TransitionIncomplete, []string{"first"}, nil)
	s.observe(40, TransitionIncomplete, []string{"first", "other"}, nil)
	s.observe(60, Complete, nil, []string{"first"})
	s.admit(60, 700, false)
	// A current measured sample does not renew the original episode while
	// another exact native transition remains unsettled.
	s.observe(99, TransitionIncomplete, []string{"other", "third"}, nil)
	if err := s.g.Observe(s.sample(100, Complete, nil, []string{"other", "third"})); err == nil {
		t.Fatal("incomplete episode allowed to recover at equality")
	}
	state := s.g.State()
	if !state.Unsafe || !state.Frozen || state.Episodes != 1 || state.IncompleteSamples != 3 ||
		!state.EpisodeDeadline.Equal(s.base.Add(100*time.Millisecond)) {
		t.Fatalf("episode was renewed or fault missed: %+v", state)
	}
	s.admit(101, 700, false)
}

func TestMeasuredAgainButUnreapedOrStalledPipeStillFrozen(t *testing.T) {
	s := newScenario(t, time.Second)
	s.observe(0, Complete, nil, nil)
	s.observe(10, TransitionIncomplete, []string{"owner"}, nil)
	s.observe(30, Complete, nil, nil)
	s.observe(120, Complete, nil, nil) // current RSS restored within episode
	s.admit(120, 700, false)
	state := s.g.State()
	if state.Unsafe || !state.Frozen || state.Coverage != Complete ||
		!state.EpisodeDeadline.Equal(s.base.Add(100*time.Millisecond)) || len(state.Pending) != 1 {
		t.Fatalf("complete measurement must not substitute for wait/EOF/closure: %+v", state)
	}
	s.observe(130, Complete, nil, []string{"owner"})
	s.admit(130, 700, true)
	// A distinct incident now genuinely has a fresh complete baseline.
	s.observe(150, TransitionIncomplete, []string{"new-owner"}, nil)
	state = s.g.State()
	if state.Episodes != 2 || !state.EpisodeDeadline.Equal(s.base.Add(230*time.Millisecond)) {
		t.Fatalf("genuinely new incident missing: %+v", state)
	}
}

func TestAdditionalIncompleteAfterOriginalDeadlineIsUnsafe(t *testing.T) {
	s := newScenario(t, time.Second)
	s.observe(0, Complete, nil, nil)
	s.observe(20, TransitionIncomplete, []string{"owner"}, nil)
	s.observe(30, Complete, nil, nil)
	s.observe(110, Complete, nil, nil)
	if err := s.g.Observe(s.sample(111, TransitionIncomplete, []string{"second"}, nil)); err == nil {
		t.Fatal("pending previous episode wrongly renewed")
	}
}

func TestOriginalCutoffAndCadence(t *testing.T) {
	s := newScenario(t, 50*time.Millisecond)
	s.observe(0, Complete, nil, nil)
	s.observe(10, TransitionIncomplete, []string{"child"}, nil)
	if !s.g.State().EpisodeDeadline.Equal(s.base.Add(50 * time.Millisecond)) {
		t.Fatal("episode not bounded by original cutoff")
	}
	s.admit(49, 700, false) // frozen, not expired
	if s.g.State().Unsafe {
		t.Fatal("early freeze mistook work for unsafe")
	}
	s.admit(50, 700, false)
	if !s.g.State().Unsafe {
		t.Fatal("work/admission at original cutoff allowed")
	}

	s = newScenario(t, time.Second)
	s.observe(0, Complete, nil, nil)
	s.admit(100, 700, true)
	s.admit(101, 700, false)
	if !s.g.State().Unsafe {
		t.Fatal("stale complete baseline escaped sticky fault")
	}
	s = newScenario(t, time.Second)
	s.observe(0, Complete, nil, nil)
	if err := s.g.Observe(s.sample(101, Complete, nil, nil)); err == nil {
		t.Fatal("missed cadence accepted because later sample complete")
	}
}

func TestScopedFaultDoesNotBecomeAggregateFailureOrClosure(t *testing.T) {
	s := newScenario(t, time.Second)
	s.observe(0, Complete, nil, nil)
	if err := s.g.HoldScope("local-negative"); err != nil {
		t.Fatal(err)
	}
	s.observe(10, Complete, nil, nil)
	s.admit(10, 700, false)
	state := s.g.State()
	if state.Unsafe || !state.Frozen || state.ScopedHolds != 1 || state.Episodes != 0 {
		t.Fatalf("wrong scope-local fault semantics: %+v", state)
	}
	s.observe(20, Complete, nil, []string{"local-negative"})
	s.admit(20, 700, true)
	if s.g.State().ScopedHolds != 1 {
		t.Fatal("scoped fault failed to retain historical evidence")
	}
}

func TestEssentialAndLimitNegativesSticky(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Observation)
	}{
		{"essential unknown", func(o *Observation) { o.Coverage = EssentialUnknown }},
		{"unknown metric coverage", func(o *Observation) { o.Coverage = "unknown-coverage" }},
		{"unverified ownership", func(o *Observation) { o.OwnershipExact = false }},
		{"unknown or abnormal pressure", func(o *Observation) { o.PressureNormal = false }},
		{"negative proof duration", func(o *Observation) { o.ProofElapsed = -1 }},
		{"proof outside 5ms", func(o *Observation) { o.ProofElapsed = 5*time.Millisecond + 1 }},
		{"partial actual over cap", func(o *Observation) { o.ObservedBytes = 1001; o.BudgetBytes = 1001 }},
		{"budget over cap", func(o *Observation) { o.BudgetBytes = 1001 }},
		{"under-attributed charge", func(o *Observation) { o.BudgetBytes = 499 }},
		{"no qualifying identity", func(o *Observation) { o.Transitions = nil }},
		{"duplicate transition", func(o *Observation) { o.Transitions = []string{"child", "child"} }},
		{"invalid transition", func(o *Observation) { o.Transitions = []string{""} }},
		{"contradictory complete transition", func(o *Observation) { o.Coverage = Complete }},
		{"settlement without prior hold", func(o *Observation) { o.Settled = []string{"other"} }},
		{"time regression", func(o *Observation) { o.At = o.At.Add(-20 * time.Millisecond) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newScenario(t, time.Second)
			s.observe(0, Complete, nil, nil)
			o := s.sample(10, TransitionIncomplete, []string{"child"}, nil)
			tc.change(&o)
			if err := s.g.Observe(o); err == nil {
				t.Fatal("essential/limit fault accepted")
			}
			state := s.g.State()
			if !state.Unsafe || !state.Frozen || state.Reason == "" {
				t.Fatalf("fault not sticky: %+v", state)
			}
			if err := s.g.Observe(s.sample(20, Complete, nil, nil)); err == nil || s.g.State().Reason != state.Reason {
				t.Fatal("later healthy sample reset first fault")
			}
			s.admit(21, 700, false)
		})
	}
}

func TestIncompleteWithoutBaselineAndExpiryAtAdmission(t *testing.T) {
	s := newScenario(t, time.Second)
	if err := s.g.Observe(s.sample(1, TransitionIncomplete, []string{"child"}, nil)); err == nil {
		t.Fatal("startup without preceding complete sample accepted")
	}

	s = newScenario(t, time.Second)
	s.observe(0, Complete, nil, nil)
	s.observe(1, TransitionIncomplete, []string{"child"}, nil)
	s.admit(99, 700, false)
	if s.g.State().Unsafe {
		t.Fatal("frozen before incident expiry should not falsely report unsafe")
	}
	s.admit(100, 700, false)
	if !s.g.State().Unsafe {
		t.Fatal("admission failed to latch expired incident")
	}
}

func TestConservativeChargeNoFixedSplitOverflowOrDoubleUse(t *testing.T) {
	b := Budget{ProfileID: "fixture-v1", SharedBytes: 11, OuterBytes: 12, ResidualBytes: 13, HeadroomBytes: 14,
		Scopes: []ScopeCharge{
			{Scope: "first", ReserveBytes: 120, ObservedBytes: 100, RetainedBytes: 110},
			{Scope: "second", ReserveBytes: 30, ObservedBytes: 40, RetainedBytes: 35},
			{Scope: "third", ReserveBytes: 50, ObservedBytes: 60, RetainedBytes: 70},
		}}
	// 50 baseline + 120 reserve + 40 current + 70 retained.
	got, err := ChargeBudget(b)
	if err != nil || got != 280 {
		t.Fatalf("wrong disjoint charge: got %d, %v", got, err)
	}
	for _, bad := range []Budget{
		{HeadroomBytes: 1},
		{ProfileID: "ok"},
		{ProfileID: "ok", HeadroomBytes: 1, OuterBytes: math.MaxUint64},
		{ProfileID: "ok", HeadroomBytes: 1, Scopes: []ScopeCharge{{Scope: "x", ReserveBytes: 0}}},
		{ProfileID: "ok", HeadroomBytes: 1, Scopes: []ScopeCharge{{Scope: "x", ReserveBytes: 1}, {Scope: "x", ReserveBytes: 1}}},
		{ProfileID: "ok", HeadroomBytes: 1, Scopes: []ScopeCharge{{Scope: "x", ReserveBytes: math.MaxUint64}}},
	} {
		if _, err := ChargeBudget(bad); err == nil {
			t.Fatalf("invalid profile/charge accepted: %+v", bad)
		}
	}
}

func TestLinuxMetricCannotExcuseMissingCgroupChargeAsRSSGap(t *testing.T) {
	at := time.Unix(1234, 0)
	g, err := New(Config{LimitBytes: 1000, Metric: MetricCgroupBytes, Cutoff: at.Add(time.Second)})
	if err != nil {
		t.Fatal(err)
	}
	complete := Observation{At: at, Coverage: Complete, ObservedBytes: 500, BudgetBytes: 600, PressureNormal: true, OwnershipExact: true}
	if err := g.Observe(complete); err != nil {
		t.Fatal(err)
	}
	complete.At = at.Add(time.Millisecond)
	complete.Coverage = TransitionIncomplete
	complete.Transitions = []string{"child"}
	if err := g.Observe(complete); err == nil || !g.State().Unsafe || g.State().UnknownSamples != 1 {
		t.Fatal("missing required cgroup charge was misclassified as eligible native RSS phase")
	}
}

func TestPressureVetoVsUnknownAndNoStaleComplete(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  PressureStatus
		normal  bool
		fault   Fault
		unknown uint64
	}{
		{"known veto", PressureAbnormalStatus, false, FaultPressureVeto, 0},
		{"missing", "", false, FaultEssentialUnknown, 1},
		{"unknown", PressureUnknownStatus, false, FaultEssentialUnknown, 1},
		{"contradictory", PressureAbnormalStatus, true, FaultEssentialUnknown, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newScenario(t, time.Second)
			s.observe(0, Complete, nil, nil)
			o := s.sample(10, Complete, nil, nil)
			o.PressureStatus = tc.status
			o.PressureNormal = tc.normal
			if err := s.g.Observe(o); err == nil {
				t.Fatal("pressure veto/unknown accepted")
			}
			state := s.g.State()
			if state.Fault != tc.fault || state.UnknownSamples != tc.unknown || state.Coverage == Complete || !state.Unsafe {
				t.Fatalf("failed pressure sample left false complete or conflated known and unknown: %+v", state)
			}
		})
	}
	s := newScenario(t, time.Second)
	s.observe(0, Complete, nil, nil)
	if err := s.g.Fail("native source unavailable"); err == nil || s.g.State().Coverage != EssentialUnknown || s.g.State().UnknownSamples != 1 {
		t.Fatal("native failure retained stale complete")
	}
}

func TestPressureOnlyAdmissionVetoPreservesNativeSampleHistory(t *testing.T) {
	for _, status := range []PressureStatus{
		PressureAbnormalStatus, PressureUnknownStatus, PressureNormalStatus, "",
	} {
		t.Run(string(status), func(t *testing.T) {
			s := newScenario(t, time.Second)
			s.observe(0, Complete, nil, nil)
			before := s.g.State()
			if err := s.g.PressureVeto(status); err == nil {
				t.Fatal("pressure-only veto accepted")
			}
			after := s.g.State()
			if !after.Unsafe || !after.Frozen || after.Coverage != EssentialUnknown ||
				after.PressureNormal || !after.LastAt.Equal(before.LastAt) ||
				!after.LastCompleteAt.Equal(before.LastCompleteAt) ||
				after.CompleteSamples != before.CompleteSamples ||
				after.PeakCompleteBytes != before.PeakCompleteBytes ||
				after.ObservedBytes != before.ObservedBytes {
				t.Fatalf("veto created a false new sample or allowed work: %+v", after)
			}
			if status == PressureAbnormalStatus {
				if after.Fault != FaultPressureVeto || after.PressureStatus != status || after.UnknownSamples != 0 {
					t.Fatalf("known pressure veto mislabeled: %+v", after)
				}
			} else if after.Fault != FaultEssentialUnknown ||
				after.PressureStatus != PressureUnknownStatus || after.UnknownSamples != 1 {
				t.Fatalf("unknown/contradictory pressure veto mislabeled: %+v", after)
			}
			s.admit(1, 700, false)
		})
	}
}
