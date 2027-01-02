package linux

import (
	"math"
	"testing"
	"time"
	"unsafe"
)

// V1A deterministic arithmetic and transaction checks on the actual numeric
// recorder. No live cgroup access or native qualification. Resourceguard's
// private deterministic clock seam separately tests exact acceptance bounds.
func vTestPrepare(r *vRecorder, start time.Time, index int) error {
	r.begin(start, vContextPreStart, index)
	vTestPhases(r, start)
	return r.prepare(start.Add(900*time.Microsecond), index)
}

func vTestPhases(r *vRecorder, start time.Time) {
	r.count(vCountIdentity, 1)
	r.phase(vPhaseRoster, start.Add(100*time.Microsecond))
	r.count(vCountRoster, 2)
	r.phase(vPhaseInclusive, start.Add(200*time.Microsecond))
	r.count(vCountBound, 14)
	r.count(vCountRead, 28)
	r.count(vCountEOF, 14)
	r.phase(vPhaseAncestors, start.Add(300*time.Microsecond))
	r.count(vCountAncestor, 5)
	r.phase(vPhaseScopes, start.Add(400*time.Microsecond))
	r.scopeBegin(1, 2, start.Add(410*time.Microsecond))
	r.count(vCountScope, 1)
	r.count(vCountMembership, 1)
	r.count(vCountMembers, 1)
	r.scopeEnd(start.Add(430 * time.Microsecond))
	r.scopeBegin(2, 3, start.Add(440*time.Microsecond))
	r.count(vCountScope, 1)
	r.count(vCountMembership, 1)
	r.count(vCountMembers, 2)
	r.scopeEnd(start.Add(480 * time.Microsecond))
	r.phase(vPhaseHost, start.Add(500*time.Microsecond))
	r.psi(start.Add(510*time.Microsecond), start.Add(515*time.Microsecond))
	r.phase(vPhaseRecheck, start.Add(600*time.Microsecond))
	r.count(vCountIdentity, 2)
	r.phase(vPhaseOuter, start.Add(700*time.Microsecond))
	r.phase(vPhasePolicy, start.Add(800*time.Microsecond))
}

func vTestPhaseSum(r vRecord) int64 {
	var sum int64
	for _, ns := range r.PhaseNS {
		sum += ns
	}
	return sum
}

func TestVRecorderExactPartitionAndCommit(t *testing.T) {
	if n := unsafe.Sizeof(vRecord{}); n > 256 || 4096*n > 1<<20 {
		t.Fatalf("record layout exceeds reviewed bound: size=%d", n)
	}
	origin := time.Now()
	r := newVRecorder(origin)
	if len(r.records) != 4096 {
		t.Fatalf("recorder capacity=%d", len(r.records))
	}
	start := origin.Add(time.Millisecond)
	if err := vTestPrepare(r, start, 0); err != nil || r.accepted != 0 {
		t.Fatalf("prepare must not publish an accepted diagnostic: accepted=%d err=%v", r.accepted, err)
	}
	// Exact final guard endpoint, not callback preparation endpoint.
	finish := start.Add(5 * time.Millisecond)
	r.accept(finish)
	if r.accepted != 1 || r.hasRejected {
		t.Fatalf("one successful staged acceptance expected, accepted=%d reject=%t", r.accepted, r.hasRejected)
	}
	first := r.records[0]
	if first.Index != 0 || first.Status != vStatusAccepted || first.Context != vContextPreStart || first.Phase != vPhasePolicy || first.Invalid || first.StartNS != int64(time.Millisecond) || first.EndNS != int64(6*time.Millisecond) || first.EndNS-first.StartNS != int64(5*time.Millisecond) || first.EndNS-first.StartNS != vTestPhaseSum(first) || !first.HasPSIStart || !first.HasPSIEnd || first.PSIStartNS != first.StartNS+int64(510*time.Microsecond) || first.PSIEndNS != first.StartNS+int64(515*time.Microsecond) {
		t.Fatalf("exact first proof interval or disposition not retained: %+v", first)
	}
	for i, ns := range first.PhaseNS {
		want := int64(100 * time.Microsecond)
		if vPhase(i) == vPhasePolicy {
			want = int64(4200 * time.Microsecond)
		}
		if ns != want {
			t.Fatalf("phase %d got %dns want %dns", i, ns, want)
		}
	}
	if first.MaxScopeNS != int64(40*time.Microsecond) || first.MaxScopeOrdinal != 2 || first.MaxScopeRole != 3 || first.Counts[vCountIdentity] != 3 || first.Counts[vCountRoster] != 2 || first.Counts[vCountBound] != 14 || first.Counts[vCountRead] != 28 || first.Counts[vCountEOF] != 14 || first.Counts[vCountError] != 0 || first.Counts[vCountAncestor] != 5 || first.Counts[vCountScope] != 2 || first.Counts[vCountMembership] != 2 || first.Counts[vCountMembers] != 3 {
		t.Fatalf("actual operation counters or nested maximum corrupted: %+v", first)
	}
	// Prior record must not alias the next; exact 100ms cadence still judged by guard.
	start = finish.Add(95 * time.Millisecond)
	if e := vTestPrepare(r, start, 1); e != nil {
		t.Fatal(e)
	}
	r.accept(start.Add(5 * time.Millisecond))
	if r.accepted != 2 || r.records[0] != first || r.records[1].Index != 1 || r.records[1].EndNS-first.EndNS != int64(100*time.Millisecond) {
		t.Fatalf("record identity/cadence mapping corrupted: first=%+v next=%+v", first, r.records[1])
	}
}

func TestVRecorderRejectedTransactionAndPartialPhase(t *testing.T) {
	origin := time.Now()
	r := newVRecorder(origin)
	start := origin.Add(time.Millisecond)
	if err := vTestPrepare(r, start, 0); err != nil {
		t.Fatal(err)
	}
	r.accept(start.Add(time.Millisecond))
	first := r.records[0]
	start = origin.Add(10 * time.Millisecond)
	if err := vTestPrepare(r, start, 1); err != nil || r.accepted != 1 {
		t.Fatalf("prepare of next proof: %d %v", r.accepted, err)
	}
	// The guard rejects after recorder staging: no complete slot published.
	r.reject(start.Add(5*time.Millisecond + time.Nanosecond))
	rejected := r.rejected
	if r.accepted != 1 || !r.hasRejected || r.records[0] != first || rejected.Invalid || rejected.Index != 1 || rejected.Status != vStatusRejected || rejected.Phase != vPhasePolicy || rejected.EndNS-rejected.StartNS != int64(5*time.Millisecond+time.Nanosecond) || rejected.EndNS-rejected.StartNS != vTestPhaseSum(rejected) {
		t.Fatalf("late refusal did not preserve exact attempt and accepted history: %+v", rejected)
	}
	// First refusal cannot be overwritten even by cleanup observations.
	start = start.Add(10 * time.Millisecond)
	if err := vTestPrepare(r, start, 1); err == nil {
		t.Fatal("first rejection did not stop further trace acceptance")
	}
	r.reject(start.Add(time.Millisecond))
	if r.rejected != rejected || r.accepted != 1 {
		t.Fatal("first rejection or earlier accepted history overwritten")
	}

	p := newVRecorder(origin)
	start = origin.Add(time.Millisecond)
	p.begin(start, vContextPostStart, 0)
	p.count(vCountIdentity, 1)
	p.phase(vPhaseRoster, start.Add(100*time.Microsecond))
	p.count(vCountRoster, 1)
	p.count(vCountError, 1)
	p.reject(start.Add(150 * time.Microsecond))
	got := p.rejected
	if !p.hasRejected || p.accepted != 0 || got.Invalid || got.Context != vContextPostStart || got.Status != vStatusRejected || got.Phase != vPhaseRoster || got.PhaseNS[vPhaseIdentity] != int64(100*time.Microsecond) || got.PhaseNS[vPhaseRoster] != int64(50*time.Microsecond) || got.Counts[vCountError] != 1 || got.EndNS-got.StartNS != vTestPhaseSum(got) {
		t.Fatalf("early rejection did not preserve partial proof: %+v", got)
	}
	for i := vPhaseInclusive; i < vPhaseCount; i++ {
		if got.PhaseNS[i] != 0 {
			t.Fatalf("unvisited phase %d invented duration", i)
		}
	}
}

func TestVRecorderRefusesInvalidState(t *testing.T) {
	origin := time.Now()
	start := origin.Add(time.Millisecond)
	for _, tc := range []struct {
		name    string
		begin   time.Time
		ordinal int
		ctx     vContext
	}{
		{"missing-start", time.Time{}, 0, vContextObserve},
		{"start-prior-to-origin", origin.Add(-time.Nanosecond), 0, vContextObserve},
		{"start-without-monotonic-clock", start.Round(0), 0, vContextObserve},
		{"wrong-join-index", start, 1, vContextObserve},
		{"invalid-context", start, 0, vContext(0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newVRecorder(origin)
			r.begin(tc.begin, tc.ctx, tc.ordinal)
			vTestPhases(r, start)
			vTestRefuse(t, r, start.Add(time.Millisecond), 0)
		})
	}
	for _, tc := range []struct {
		name string
		edit func(*vRecorder, time.Time)
	}{
		{"duplicate-start", func(r *vRecorder, start time.Time) { r.begin(start, vContextObserve, 0) }},
		{"zero-phase-clock", func(r *vRecorder, start time.Time) { r.phase(vPhaseRoster, time.Time{}) }},
		{"nonmonotonic-phase-clock", func(r *vRecorder, start time.Time) { r.phase(vPhaseRoster, start.Add(time.Microsecond).Round(0)) }},
		{"regressed-phase-clock", func(r *vRecorder, start time.Time) { r.phase(vPhaseRoster, start.Add(-time.Nanosecond)) }},
		{"skipped-phase", func(r *vRecorder, start time.Time) { r.phase(vPhaseInclusive, start.Add(time.Microsecond)) }},
		{"counter-overflow", func(r *vRecorder, start time.Time) { r.count(vCountRead, math.MaxUint32); r.count(vCountRead, 1) }},
		{"unknown-counter", func(r *vRecorder, start time.Time) { r.count(vCountCount, 1) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newVRecorder(origin)
			r.begin(start, vContextObserve, 0)
			tc.edit(r, start)
			vTestPhases(r, start)
			vTestRefuse(t, r, start.Add(time.Millisecond), 0)
		})
	}
	for _, tc := range []struct {
		name   string
		finish time.Time
		join   int
	}{
		{"missing-preparation-clock", time.Time{}, 0},
		{"regressed-preparation-clock", start.Add(799 * time.Microsecond), 0},
		{"wrong-preparation-join", start.Add(time.Millisecond), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newVRecorder(origin)
			r.begin(start, vContextObserve, 0)
			vTestPhases(r, start)
			vTestRefuse(t, r, tc.finish, tc.join)
		})
	}
	r := newVRecorder(origin)
	r.begin(start, vContextObserve, 0)
	vTestRefuse(t, r, start.Add(time.Millisecond), 0)
}

func vTestRefuse(t *testing.T, r *vRecorder, at time.Time, index int) {
	t.Helper()
	if err := r.prepare(at, index); err == nil || r.accepted != 0 {
		t.Fatalf("invalid proof staged: %d %v", r.accepted, err)
	}
	r.reject(at)
	if r.accepted != 0 || !r.hasRejected || !r.rejected.Invalid || r.rejected.Status != vStatusRejected {
		t.Fatalf("invalid attempt not retained: %+v", r.rejected)
	}
}

func TestVRecorderRetainsUnfinishedScopeWithoutInventingMaximum(t *testing.T) {
	origin := time.Now()
	start := origin.Add(time.Millisecond)
	r := newVRecorder(origin)
	r.begin(start, vContextCancel, 0)
	for i := vPhaseRoster; i <= vPhaseScopes; i++ {
		r.phase(i, start.Add(time.Duration(i)*time.Microsecond))
	}
	r.scopeBegin(1, 2, start.Add(5*time.Microsecond))
	r.count(vCountScope, 1)
	r.scopeEnd(start.Add(10 * time.Microsecond))
	r.scopeBegin(2, 3, start.Add(11*time.Microsecond))
	r.count(vCountScope, 1)
	r.reject(start.Add(20 * time.Microsecond))
	v := r.rejected
	if !r.hasRejected || r.accepted != 0 || v.Invalid || v.Phase != vPhaseScopes || v.ScopeInProgressOrdinal != 2 || v.ScopeInProgressRole != 3 || v.MaxScopeOrdinal != 1 || v.MaxScopeRole != 2 || v.MaxScopeNS != int64(5*time.Microsecond) || v.EndNS-v.StartNS != vTestPhaseSum(v) {
		t.Fatalf("partial scope incorrectly promoted to complete maximum: %+v", v)
	}
}

func TestVRecorderBoundAndNoAllocationPerAttempt(t *testing.T) {
	origin := time.Now()
	r := newVRecorder(origin)
	if allocs := testing.AllocsPerRun(100, func() {
		i := r.accepted
		start := origin.Add(time.Duration(i+1) * time.Millisecond)
		if err := vTestPrepare(r, start, i); err != nil {
			panic(err)
		}
		r.accept(start.Add(time.Millisecond))
	}); allocs != 0 {
		t.Fatalf("new diagnostic record allocated inside proof: %g allocations per attempt", allocs)
	}
	first := r.records[0]
	for r.accepted < len(r.records) {
		i := r.accepted
		start := origin.Add(time.Duration(i+1) * time.Millisecond)
		if err := vTestPrepare(r, start, i); err != nil {
			t.Fatalf("record %d unavailable before capacity: %v", i, err)
		}
		r.accept(start.Add(time.Millisecond))
	}
	last := r.records[len(r.records)-1]
	start := origin.Add(time.Duration(r.accepted+1) * time.Millisecond)
	if err := vTestPrepare(r, start, r.accepted); err == nil {
		t.Fatal("trace capacity exhaustion did not refuse")
	}
	r.reject(start.Add(time.Millisecond))
	if !r.hasRejected || r.rejected.Status != vStatusRejected || !r.rejected.Invalid || r.accepted != 4096 || r.records[0] != first || r.records[len(r.records)-1] != last {
		t.Fatalf("capacity refusal overwrote fixed trace: count=%d reject=%+v", r.accepted, r.rejected)
	}
}

func TestVRecorderRejectsRegressedNestedScopeClock(t *testing.T) {
	origin := time.Now()
	start := origin.Add(time.Millisecond)
	for _, tc := range []struct {
		name   string
		finish func(*vRecorder, time.Time)
	}{
		{"later-scope-begins-before-prior-end", func(r *vRecorder, start time.Time) {
			r.scopeBegin(2, 3, start.Add(9*time.Microsecond))
			r.scopeEnd(start.Add(15 * time.Microsecond))
			r.phase(vPhaseHost, start.Add(16*time.Microsecond))
		}},
		{"host-phase-begins-before-scope-end", func(r *vRecorder, start time.Time) { r.phase(vPhaseHost, start.Add(9*time.Microsecond)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newVRecorder(origin)
			r.begin(start, vContextObserve, 0)
			for i := vPhaseRoster; i <= vPhaseScopes; i++ {
				r.phase(i, start.Add(time.Duration(i)*time.Microsecond))
			}
			r.scopeBegin(1, 2, start.Add(5*time.Microsecond))
			r.count(vCountScope, 1)
			r.scopeEnd(start.Add(10 * time.Microsecond))
			tc.finish(r, start)
			for i := vPhaseRecheck; i < vPhaseCount; i++ {
				r.phase(i, start.Add(time.Duration(i+20)*time.Microsecond))
			}
			vTestRefuse(t, r, start.Add(time.Millisecond), 0)
		})
	}
}
