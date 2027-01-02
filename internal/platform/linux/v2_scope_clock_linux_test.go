//go:build linux && (amd64 || arm64)

package linux

import (
	"syscall"
	"testing"
	"time"
)

// Actual ordinary receiving check of clock and helper state; no delegated
// cgroup, payload spawn, sleep, schedule tuning, or native-fit inference.
func v2TestEnterActualScope() *vRecorder {
	origin := time.Now()
	r := newVRecorder(origin)
	r.v2Enabled = true
	r.begin(time.Now(), vContextObserve, 0)
	for p := vPhaseRoster; p <= vPhaseScopes; p++ {
		r.phase(p, time.Now())
	}
	return r
}

func TestV2ActualThreadClockScope(t *testing.T) {
	r := v2TestEnterActualScope()
	defer v2ScopeAbort(r)
	if e := v2ScopeBegin(r); e != nil {
		t.Fatal(e)
	}
	m := r.current.V2
	if m.Flags != v2Pin|v2StartKnown || m.TIDStart == 0 || uint32(syscall.Gettid()) != m.TIDStart || m.CPUStartNS < 0 {
		t.Fatalf("pin/clock start evidence absent: %+v", m)
	}
	r.scopeBegin(1, 2, time.Now())
	r.count(vCountScope, 1)
	cpu, e := threadCPUTimeNS()
	if e != nil || cpu < m.CPUStartNS || uint32(syscall.Gettid()) != m.TIDStart {
		t.Fatalf("intermediate thread clock regressed or thread changed: %d %v", cpu, e)
	}
	r.scopeEnd(time.Now())
	if e := v2ScopeEnd(r); e != nil {
		t.Fatal(e)
	}
	end := r.current.V2
	if end.CPUEndNS < cpu || end.TIDEnd != m.TIDStart || end.Flags != v2Pin|v2StartKnown|v2EndKnown|v2Unlocked {
		t.Fatalf("pin/clock completion evidence absent: %+v", end)
	}
	v2ScopeAbort(r)
	if r.current.V2 != end {
		t.Fatal("duplicate abort changed the successful measurement")
	}
	r.phase(vPhaseHost, time.Now())
	psi := time.Now()
	r.psi(psi, time.Now())
	for p := vPhaseRecheck; p < vPhaseCount; p++ {
		r.phase(p, time.Now())
	}
	if e := r.prepare(time.Now(), 0); e != nil {
		t.Fatalf("real nested clock measurement failed record transaction: %v (%+v)", e, r.current)
	}
	r.accept(time.Now())
	if r.accepted != 1 || r.records[0].V2 != end || !r.records[0].v2Complete() {
		t.Fatal("completed native clock measurement did not join V record")
	}
}

func TestV2ActualThreadClockEarlyAbort(t *testing.T) {
	r := v2TestEnterActualScope()
	// Mirrors the actual native defer order: no extra end CPU sample on
	// an unfinished/failed sweep. Partial known evidence is retained.
	defer v2ScopeAbort(r)
	v2ScopeAbort(r)
	if r.current.V2 != (v2ScopeRecord{}) {
		t.Fatal("abort without pin fabricated evidence")
	}
	if e := v2ScopeBegin(r); e != nil {
		t.Fatal(e)
	}
	r.scopeBegin(1, 2, time.Now())
	r.count(vCountScope, 1)
	v2ScopeAbort(r)
	aborted := r.current.V2
	if aborted.Flags != v2Pin|v2StartKnown|v2Unlocked || aborted.TIDStart == 0 ||
		aborted.UnlockAfterNS < aborted.StartAfterNS || aborted.EndBeforeNS != 0 || aborted.EndAfterNS != 0 ||
		aborted.CPUEndNS != 0 || aborted.TIDEnd != 0 {
		t.Fatalf("balanced early abort fabricated end CPU evidence: %+v", aborted)
	}
	v2ScopeAbort(r)
	if r.current.V2 != aborted {
		t.Fatal("repeated early abort changed the partial measurement")
	}
	r.reject(time.Now())
	if r.accepted != 0 || !r.hasRejected || r.rejected.Status != vStatusRejected || r.rejected.V2 != aborted ||
		r.rejected.Invalid || r.rejected.ScopeInProgressOrdinal != 1 || r.rejected.v2Complete() {
		t.Fatalf("partial actual-clock refusal promoted or lost: %+v", r.rejected)
	}
}
