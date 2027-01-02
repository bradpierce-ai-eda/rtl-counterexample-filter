//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"os"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

type brokerBudgetFixture struct {
	root   *RootRunner
	handle runner.Handle
	broker *NativeBroker
	scope  *ChildHandle
	anchor runner.Profile
	slot   runner.Profile
	ctx    context.Context
	group  int
}

func startBrokerBudgetFixture(t *testing.T, cap, slotCap uint64, pressure func() HostPressure) brokerBudgetFixture {
	t.Helper()
	base := fixtureProfile(t, "unused-broker-budget")
	ctx, cancel := context.WithTimeout(context.Background(), brokerFixtureLimit)
	t.Cleanup(cancel)
	deadline, _ := ctx.Deadline()
	anchor := brokerFixtureProfile(t, base, "anchor", deadline)
	anchor.MaxRSSBytes = cap
	slot := brokerFixtureProfile(t, base, "leaf-0", deadline)
	slot.MaxRSSBytes = slotCap
	reserved := brokerFixtureProfile(t, base, "leaf-1", deadline)
	reserved.MaxRSSBytes = slotCap
	owner, err := newRoot(map[string]runner.Profile{"anchor": anchor}, cap, pressure)
	if err != nil {
		t.Fatal(err)
	}
	h, b, err := owner.StartBrokered(ctx, "anchor", map[string]runner.Profile{"live": slot, "reserved": reserved})
	if h != nil {
		t.Cleanup(func() {
			cleanup, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			report := h.Cancel(cleanup)
			fourLogReport(t, "broker resource fixture fallback/original root observation", report)
			if report.Cleanup != runner.Complete {
				t.Error("broker resource fixture fallback cleanup unresolved")
			}
		})
	}
	if err != nil || h == nil || b == nil {
		t.Fatalf("broker budget fixture start failed: %v", err)
	}
	group := h.(*rootHandle).pid
	brokerReady(t, ctx, anchor, group)
	ch, err := b.StartSlot(ctx, "live")
	if err != nil || ch == nil {
		t.Fatalf("broker budget fixture actual live slot launch failed: %v", err)
	}
	brokerReady(t, ctx, slot, ch.pid)
	fourHeld(t, group, []int{group, ch.pid}, nil)
	return brokerBudgetFixture{root: owner, handle: h, broker: b, scope: ch, anchor: anchor, slot: slot, ctx: ctx, group: group}
}

// Independent held native readings: caller outside the group, live anchor,
// and exact registered live slot. No broker registry/receipt supplies these
// identities or current RSS values. Measurements are sequential samples.
func brokerBudgetCurrent(t *testing.T, f brokerBudgetFixture) (ownerRSS, groupRSS, slotRSS uint64) {
	t.Helper()
	fourHeld(t, f.group, []int{f.group, f.scope.pid}, nil)
	for _, pid := range []int{os.Getpid(), f.group, f.scope.pid} {
		group, err := syscall.Getpgid(pid)
		if err != nil || (pid == os.Getpid()) == (group == f.group) {
			t.Fatalf("broker budget independent group mismatch: pid=%d pgid=%d err=%v", pid, group, err)
		}
		task, taskErr := readGroupTask(pid)
		id, idErr := readGroupSysctl(pid)
		if taskErr != nil || idErr != nil || !validGroupIdentity(task.id, pid, group) ||
			!validGroupIdentity(id, pid, group) || !sameGroupBirth(task.id, id) || task.id.inexit || id.inexit ||
			task.id.state == groupZombieState || id.state == groupZombieState || task.rss == 0 {
			t.Fatalf("broker budget independent live current RSS unavailable: pid=%d task=%+v id=%+v errors=%v %v", pid, task, id, taskErr, idErr)
		}
		if pid == os.Getpid() {
			ownerRSS = task.rss
		} else {
			groupRSS += task.rss
			if pid == f.scope.pid {
				slotRSS = task.rss
			}
		}
	}
	if ownerRSS == 0 || groupRSS == 0 || slotRSS == 0 || ownerRSS+groupRSS > InitialTreeRSSLimit {
		t.Fatalf("invalid independent combined RSS: owner=%d group=%d slot=%d", ownerRSS, groupRSS, slotRSS)
	}
	t.Logf("independent held RSS: owner=%d group=%d slot=%d total=%d", ownerRSS, groupRSS, slotRSS, ownerRSS+groupRSS)
	return ownerRSS, groupRSS, slotRSS
}

func requireBrokerBudgetStop(t *testing.T, f brokerBudgetFixture, report runner.Report, reason string) {
	t.Helper()
	fourLogReport(t, "broker resource trial original observation", report)
	requireComplete(t, report)
	m := report.Monitoring
	if report.Reason != reason || report.ExitCode == 0 || report.SignalError != "" ||
		!m.BrokerOwned || !m.BrokerUnsafe || m.BrokerSlots != 2 || m.BrokerLaunched != 1 || m.BrokerReaped != 1 ||
		m.BrokerPeakOwnerRSS == 0 || m.BrokerPeakTotalRSS == 0 ||
		!slices.Contains(m.PeakMemberIDs, f.group) || !slices.Contains(m.PeakMemberIDs, f.scope.pid) {
		t.Fatalf("broker resource breach not affirmatively observed and stopped: want=%q report=%+v", reason, report)
	}
	// A resource/admission breach is not a successful scoped outcome.
	// Still require positive actual scoped reap and both capture EOFs.
	s := f.scope.Wait(f.ctx)
	t.Logf("broker resource stopped scope: %+v stdout=%q stderr=%q", s, s.Stdout.Prefix, s.Stderr.Prefix)
	if !s.Done || s.PID != f.scope.pid || s.DirectChild != runner.Complete || !s.Reaped ||
		!s.Stdout.EOF || !s.Stderr.EOF || !s.OuterCheckRequired || s.ExitCode == 0 {
		t.Fatalf("broker resource stop did not positively clean actual scope: %+v", s)
	}
	for _, pid := range []int{f.scope.pid, f.group} {
		if err := confirmGroupAbsent(pid); err != nil {
			t.Fatalf("broker resource stop claimed complete but PID %d not independently absent: %v", pid, err)
		}
	}
	// The unsafe owner must remain permanently held even after complete
	// actual cleanup and restoration of the controlled resource source.
	f.root.mu.Lock()
	retained := f.root.active
	f.root.mu.Unlock()
	if !retained {
		t.Fatal("broker resource fault released root owner latch")
	}
	if err := f.ctx.Err(); err != nil {
		t.Fatalf("broker resource refusal probe lost original valid cutoff: %v", err)
	}
	if h, err := f.broker.StartSlot(f.ctx, "reserved"); h != nil || err == nil {
		t.Fatal("unsafe broker admitted previously unused configured slot")
	}
	if h, err := f.root.Start(f.ctx, "anchor"); h != nil || err == nil {
		t.Fatal("unsafe broker root permitted owner reuse")
	}
}

func TestBrokerPressureUnknownWithActualLiveSlot(t *testing.T) {
	var unknown atomic.Bool
	pressure := func() HostPressure {
		if unknown.Load() {
			return classifyPressure(0)
		}
		return controlledNormalPressure()
	}
	f := startBrokerBudgetFixture(t, InitialTreeRSSLimit, brokerFixtureScopeRSS, pressure)
	births := fourHeld(t, f.group, []int{f.group, f.scope.pid}, nil)
	time.Sleep(75 * time.Millisecond)
	fourHeld(t, f.group, []int{f.group, f.scope.pid}, births)
	unknown.Store(true)
	report := f.handle.Wait(f.ctx)
	unknown.Store(false) // restoring the source must not restore admission
	if !report.Pressure.Required || report.Pressure.AllNormal || report.Pressure.UnknownSamples == 0 {
		t.Fatalf("controlled unknown pressure did not positively trigger a broker stop: %+v", report)
	}
	requireBrokerBudgetStop(t, f, report, "host_pressure_unknown")
}

func TestBrokerCombinedCallerRSSBound(t *testing.T) {
	// Calibrate the synthetic threshold in a separate positively live
	// fixture, before the target starts. No choice after the target run.
	cal := startBrokerBudgetFixture(t, InitialTreeRSSLimit, brokerFixtureScopeRSS, controlledNormalPressure)
	var peakTotal, peakSlot uint64
	for range 3 {
		owner, group, slot := brokerBudgetCurrent(t, cal)
		peakTotal = max(peakTotal, owner+group)
		peakSlot = max(peakSlot, slot)
		time.Sleep(30 * time.Millisecond)
	}
	fourMark(t, cal.slot.Directory, "progress", "yes")
	if pid := fourIDs(t, fourNotice(t, cal.ctx, cal.slot.Directory, "progress-observed"), 1)[0]; pid != cal.scope.pid {
		t.Fatal("broker calibration actual scoped progress mismatch")
	}
	fourMark(t, cal.slot.Directory, "release", "yes")
	brokerScopeReport(t, "calibration", cal.scope.pid, cal.scope.Wait(cal.ctx), false)
	fourMark(t, cal.anchor.Directory, "release", "yes")
	calReport := cal.handle.Wait(cal.ctx)
	fourLogReport(t, "broker resource calibration original observation", calReport)
	requireComplete(t, calReport)
	if calReport.ExitCode != 0 || calReport.Reason != "exited" || !calReport.Pressure.AllNormal ||
		!calReport.Monitoring.Known || calReport.Monitoring.BrokerUnsafe ||
		calReport.Monitoring.BrokerLaunched != 1 || calReport.Monitoring.BrokerReaped != 1 {
		t.Fatalf("broker resource calibration did not qualify its held live path: %+v", calReport)
	}
	for _, pid := range []int{cal.group, cal.scope.pid} {
		if err := confirmGroupAbsent(pid); err != nil {
			t.Fatalf("broker calibration PID %d not independently absent: %v", pid, err)
		}
	}

	// A fixed modest 32 MiB mapped/caller-only touched interval increases
	// actual measured RSS without changing group member count. This is a
	// lower-component stop-threshold fixture, not the physical fit target.
	const touched = 32 << 20
	const headroom = 16 << 20
	const syntheticCeiling = 512 << 20
	cap := peakTotal + headroom
	slotCap := peakSlot + (8 << 20)
	if cap > syntheticCeiling || slotCap > brokerFixtureScopeRSS || 2*slotCap >= cap {
		t.Fatalf("broker combined-cap calibration not suitable for bounded synthetic target: baseline=%d cap=%d slotCap=%d", peakTotal, cap, slotCap)
	}
	t.Logf("fixed synthetic cap before target run: held combined maximum=%d cap=%d scope cap=%d extra caller touch=%d", peakTotal, cap, slotCap, touched)
	f := startBrokerBudgetFixture(t, cap, slotCap, controlledNormalPressure)
	ownerBefore, groupBefore, _ := brokerBudgetCurrent(t, f)
	if ownerBefore+groupBefore > cap {
		t.Fatalf("target already breached before controlled caller-only touch: owner=%d group=%d cap=%d", ownerBefore, groupBefore, cap)
	}
	mem, err := syscall.Mmap(-1, 0, touched, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := syscall.Munmap(mem); err != nil {
			t.Error(err)
		}
	}()
	for i := 0; i < len(mem); i += 4096 {
		mem[i] = byte(i/4096%251 + 1)
	}
	// Confirm a substantial actual caller RSS increase independently.
	// Group cleanup may already be under way; do not require dead group
	// participants to remain live solely for this second observation.
	ownerAfter, ownerErr := readGroupTask(os.Getpid())
	if ownerErr != nil || ownerAfter.rss <= ownerBefore+(4<<20) {
		t.Fatalf("fixed caller touch did not independently produce material RSS growth: before=%d after=%+v err=%v", ownerBefore, ownerAfter, ownerErr)
	}
	t.Logf("independent caller-only touch RSS before=%d after=%d", ownerBefore, ownerAfter.rss)
	report := f.handle.Wait(f.ctx)
	runtime.KeepAlive(mem)
	m := report.Monitoring
	// Require actual positive combined current observation above cap;
	// an unknown sample, partial charge or group-only breach is not this
	// positive controlled stop. Controlled pressure is independent.
	if !report.Pressure.Required || !report.Pressure.AllNormal || m.BrokerPeakTotalRSS <= cap ||
		m.BrokerPeakTotalRSS <= m.PeakRSSBytes || m.BrokerPeakTotalRSS <= m.BrokerPeakOwnerRSS ||
		m.PeakRSSBytes > cap || m.BrokerPeakOwnerRSS <= ownerBefore+(4<<20) {
		t.Fatalf("actual combined caller RSS bound not demonstrated: cap=%d before owner=%d group=%d report=%+v", cap, ownerBefore, groupBefore, report)
	}
	requireBrokerBudgetStop(t, f, report, "rss_bound")
}
