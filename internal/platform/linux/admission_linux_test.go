//go:build linux && (amd64 || arm64)

package linux

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
)

func TestOuterStatusChargeRequiresAffirmativeFields(t *testing.T) {
	raw := "Uid:\t1000\t1000\t1000\t1000\nVmRSS:\t321 kB\nVmPTE:\t25 kB\nVmSwap:\t17 kB\n"
	if n, e := statusCharge(raw, 1000); e != nil || n != (321+25+17)*1024 {
		t.Fatalf("charge=%d error=%v", n, e)
	}
	for _, bad := range []string{
		strings.ReplaceAll(raw, "VmRSS:\t321 kB", "VmRSS:\t0 kB"),
		strings.ReplaceAll(raw, "VmPTE:\t25 kB\n", ""),
		strings.ReplaceAll(raw, "VmSwap:\t17 kB", "VmSwap:\t17 MB"),
		strings.ReplaceAll(raw, "Uid:\t1000\t1000\t1000\t1000", "Uid:\t1000\t1000\t0\t1000"),
		raw + "VmSwap:\t17 kB\n",
		strings.ReplaceAll(raw, "321 kB", "18446744073709551615 kB"),
	} {
		if _, e := statusCharge(bad, 1000); e == nil {
			t.Fatalf("accepted malformed or unowned status: %q", bad)
		}
	}
}

func TestHostRefusalLocalHighDiagnostic(t *testing.T) {
	prior := Pressure{At: time.Now(), AvailableBytes: 4 << 30}
	current := prior
	current.At = prior.At.Add(10 * time.Millisecond)
	current.Some.Avg10 = 1.1
	noHigh := ScopeEvidence{Path: "work/slot-0/tool", Role: Tool, LocalHigh: LocalHighEvidence{Prior: 3, Current: 3, Known: true}}
	high := ScopeEvidence{Path: "work/slot-1/tool", Role: Tool, LocalHigh: LocalHighEvidence{Prior: 2, Current: 7, Known: true}}
	otherHigh := ScopeEvidence{Path: "work/slot-1/worker", Role: Worker, LocalHigh: LocalHighEvidence{Prior: 0, Current: 1, Known: true}}
	missing := ScopeEvidence{Path: "work/slot-2/tool", Role: Tool}
	reset := ScopeEvidence{Path: "work/slot-2/worker", Role: Worker, LocalHigh: LocalHighEvidence{Prior: 2, Current: 1, Known: true}}
	tooMany := make([]ScopeEvidence, MaxScopes+1)
	for i := range tooMany {
		tooMany[i] = high
	}
	for _, tc := range []struct {
		name        string
		complete    bool
		unavailable bool
		samples     []ScopeEvidence
		expected    int
		want        []string
		forbid      []string
	}{
		{"no event", true, false, []ScopeEvidence{noHigh}, 1, []string{"local_memory_high=NONE", "local_high_count=0"}, []string{"local_memory_high=OBSERVED"}},
		{"coincident events", true, false, []ScopeEvidence{noHigh, high, otherHigh}, 3, []string{"local_memory_high=OBSERVED", "local_high_count=2", `path="work/slot-1/tool" role=tool prior=2 current=7`, `path="work/slot-1/worker" role=worker prior=0 current=1`, "not contemporaneous stall or causal attribution"}, []string{`path="work/slot-0/tool"`}},
		{"partial", false, false, []ScopeEvidence{high}, 2, []string{"native_snapshot_complete=false", "scope_samples=1/2", "local_memory_high=UNKNOWN"}, []string{"local_memory_high=OBSERVED", "local_memory_high=NONE"}},
		{"missing", true, false, []ScopeEvidence{high, missing}, 2, []string{"local_memory_high=UNKNOWN"}, []string{"local_memory_high=OBSERVED", "local_memory_high=NONE"}},
		{"reset", true, false, []ScopeEvidence{high, reset}, 2, []string{"local_memory_high=UNKNOWN"}, []string{"local_memory_high=OBSERVED", "local_memory_high=NONE"}},
		{"over cap with matching count", true, false, tooMany, MaxScopes + 1, []string{"local_memory_high=UNKNOWN"}, []string{"local_memory_high=OBSERVED", "local_memory_high=NONE"}},
		{"host unavailable", false, true, []ScopeEvidence{high}, 1, []string{"host memory pressure unavailable", "native_snapshot_complete=false", "local_memory_high=UNKNOWN"}, []string{"local_memory_high=OBSERVED", "local_memory_high=NONE"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cause := current.Normal(prior, 0)
			var typed *HostPressureError
			if !errors.As(cause, &typed) {
				t.Fatal("expected actual typed host refusal")
			}
			if tc.unavailable {
				cause = errors.New("test host read failed")
			}
			// Exercise the same aggregate failure path used before any local
			// hold. No positive evidence in this test authorizes local-only action.
			now := time.Now()
			cutoff := now.Add(time.Second)
			g, e := resourceguard.New(resourceguard.Config{LimitBytes: MaxWorkBytes, Metric: resourceguard.MetricCgroupBytes, Cutoff: cutoff})
			if e != nil {
				t.Fatal(e)
			}
			d := &Domain{guard: g, profile: FixtureProfile{Cutoff: cutoff}}
			known := now.Add(-time.Millisecond)
			out := Evidence{NativeComplete: tc.complete, Scopes: append([]ScopeEvidence(nil), tc.samples...)}
			diagnostic := newHostPressureDiagnostic(cause, out, tc.expected, tc.unavailable)
			// A caller's independent observation slice must not alias the
			// retained diagnostic, even before its first formatting.
			out.Scopes[0].LocalHigh = LocalHighEvidence{Prior: 0, Current: 999, Known: true}
			out.Scopes[0].Path = "mutated"
			err := d.failAt(diagnostic, known)
			state := g.State()
			if err == nil || !errors.Is(err, cause) || !d.faultAt.Equal(known) || !state.Unsafe || !state.Frozen || state.ScopedHolds != 0 || state.Coverage != resourceguard.EssentialUnknown {
				t.Fatalf("host refusal did not remain aggregate unsafe: state=%+v err=%v", state, err)
			}
			message := err.Error()
			if !strings.Contains(message, "local_high_baseline=scope_creation") || strings.Contains(message, "mutated") || strings.Contains(message, "current=999") {
				t.Fatalf("missing/aliased baseline evidence: %s", message)
			}
			for _, want := range tc.want {
				if !strings.Contains(message, want) {
					t.Fatalf("missing %q: %s", want, message)
				}
			}
			for _, forbid := range tc.forbid {
				if strings.Contains(message, forbid) {
					t.Fatalf("unexpected %q: %s", forbid, message)
				}
			}
			if !tc.unavailable && !errors.As(err, &typed) {
				t.Fatal("host predicate error was lost")
			}
			// The original rendered receipt cannot be altered through either
			// the exported sample or the typed error available to a caller.
			typed.Current.Some.Avg10 = 2.5
			if d.unsafe.Error() != message || state.Reason != message {
				t.Fatal("retained diagnostic changed after fault")
			}
		})
	}
}

// Synthetic guard decision test; no actual process or host proof claimed.
func TestUResultAuthorityAndExpiredEmbargo(t *testing.T) {
	now := time.Now()
	cutoff := now.Add(time.Second)
	g, e := resourceguard.New(resourceguard.Config{LimitBytes: MaxWorkBytes, Metric: resourceguard.MetricCgroupBytes, Cutoff: cutoff, PressurePolicy: resourceguard.PressurePolicyLinuxU1})
	if e != nil {
		t.Fatal(e)
	}
	d := &Domain{guard: g, profile: FixtureProfile{Cutoff: cutoff}}
	s := &Scope{d: d, path: "work/scope", cutoff: cutoff, child: &Child{closed: true, receipt: Receipt{Exited: true, Reaped: true, Empty: true, StdoutEOF: true, StderrEOF: true}}}
	d.scopes = map[string]*Scope{s.path: s}
	observe := func(state UPressureState, disposition resourceguard.PressureDisposition, normal, embargo bool, settled ...string) {
		t.Helper()
		started := time.Now()
		status := resourceguard.PressureNormalStatus
		if !normal {
			status = resourceguard.PressureAbnormalStatus
		}
		at := time.Now()
		v, e := g.ObserveTimed(resourceguard.Observation{At: at, ProofElapsed: at.Sub(started), Coverage: resourceguard.Complete, ObservedBytes: 1, BudgetBytes: 2, PressureNormal: normal, PressureStatus: status, PressureDisposition: disposition, OwnershipExact: true, Settled: settled}, started, cutoff, func(time.Time) error { return nil })
		if e != nil {
			t.Fatal(e)
		}
		d.uLast = UPressureVerdict{State: state, Embargo: embargo, Ready: state != UPriming, Current: UObservation{ProofFinished: v.LastAt, RelevantCutoff: cutoff}}
	}
	observe(UPriming, resourceguard.PressurePriming, true, false)
	observe(UNormal, resourceguard.PressureUNormal, true, false)
	if !s.positiveResultLocked() {
		t.Fatal("fresh normal verified closure refused")
	}
	if e = g.HoldScope("other"); e != nil {
		t.Fatal(e)
	}
	if s.positiveResultLocked() {
		t.Fatal("unrelated hold authorized positive")
	}
	observe(UShortEmbargo, resourceguard.PressureShortEmbargo, false, true)
	if r := s.Receipt(); r.PositiveEligible || !r.Reaped || !r.StdoutEOF {
		t.Fatal("embargo hid facts or authorized positive")
	}
	if e = g.CanAdmit(time.Now(), 2); e == nil || g.State().Unsafe {
		t.Fatal("complete embargo admitted or unsafe")
	}
	observe(URecoveryEmbargo, resourceguard.PressureRecoveryEmbargo, true, true)
	if s.positiveResultLocked() {
		t.Fatal("recovery is not result authority")
	}
	observe(UNormal, resourceguard.PressureUNormal, true, false)
	if s.positiveResultLocked() {
		t.Fatal("recovery clearing released unrelated hold")
	}
	observe(UNormal, resourceguard.PressureUNormal, true, false, "other")
	if !s.positiveResultLocked() {
		t.Fatal("new normal settlement should allow positive")
	}
	s.reserved = true
	if s.positiveResultLocked() {
		t.Fatal("unsettled scope authorized")
	}
	s.reserved = false
	observe(UShortEmbargo, resourceguard.PressureShortEmbargo, false, true)
	t0 := time.Now().Add(-101 * time.Millisecond)
	d.uLast.IncidentStart = t0
	d.uLast.IncidentDeadline = t0.Add(100 * time.Millisecond)
	if e = d.embargoRefusalLocked(); e == nil || d.unsafe == nil || !d.faultAt.Equal(t0) || !g.State().Unsafe {
		t.Fatalf("expired refusal did not latch original clock: %s %v", d.faultAt, e)
	}
}
