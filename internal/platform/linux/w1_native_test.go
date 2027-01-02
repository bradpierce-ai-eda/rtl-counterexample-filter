//go:build linux && (amd64 || arm64)

package linux

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
)

// nativeW1APreflight is unchanged complete resource evidence, not a new
// diagnostic-only acceptance rule. Any failed predicate or prerequisite is
// HOLD, not a successful exercise of the deliberately armed cancellation.
func nativeW1APreflight(t *testing.T, d *Domain, s *Scope, c *Child) Evidence {
	t.Helper()
	o, e := d.Observe()
	if e != nil {
		t.Fatalf("HOLD: W1A pre-injection original observation: %v", e)
	}
	if !o.NativeComplete || o.Guard.Coverage != resourceguard.Complete || !o.Guard.PressureNormal || !o.Guard.OwnershipExact || o.Guard.Unsafe || o.Guard.Frozen || o.U.Embargo || (o.U.State != UPriming && o.U.State != UNormal) || o.Finished.Sub(o.Started) > resourceguard.MaxProofElapsed || o.Finished.Before(o.Started) || o.Finished.IsZero() {
		t.Fatal("HOLD: W1A pre-injection complete original timing/resource authority not established")
	}
	if o.Inclusive.Peak > MaxWorkBytes || o.BudgetBytes > MaxWorkBytes || o.Guard.MaxProofElapsed > resourceguard.MaxProofElapsed {
		t.Fatal("HOLD: W1A pre-injection inclusive charge or timing envelope absent")
	}
	found := false
	for _, sample := range o.Scopes {
		if sample.LocalEvent {
			t.Fatalf("HOLD: pre-injection local fault: %s", sample.Path)
		}
		if sample.Path == s.path && len(sample.PIDs) == 1 && sample.PIDs[0] == c.cmd.Process.Pid && sample.Counters.Populated && sample.Counters.Current > 0 {
			found = true
		}
	}
	if !found {
		t.Fatal("HOLD: pre-injection actual one-child membership absent")
	}
	return o
}

// This fresh native witness uses the original scope handles and entirely
// separate scratch, not W1A's retained cancellation receipt or Domain's
// comprehensive-observer scratch. It runs while the actual Domain.mu is
// still held; recursive unpopulated does not establish wait/reap/EOF.
func nativeW1AEmpty(d *Domain, s *Scope, c *Child) error {
	var scratch [maxControlRead + 1]byte
	if e := same(d.mount, d.rel, d.rootFD); e != nil {
		return e
	}
	for _, scope := range []*Scope{d.work, s} {
		if e := same(d.root, scope.path, scope.fd); e != nil {
			return e
		}
		raw, e := readBoundControl(scope.fd, "cgroup.events", scratch[:])
		if e != nil {
			return e
		}
		events, e := pairs(raw, "populated")
		if e != nil || events["populated"] != 0 {
			return fmt.Errorf("exact scope not affirmatively empty: %s: %v", scope.path, e)
		}
		p, e := readBoundControl(scope.fd, "cgroup.procs", scratch[:])
		if e != nil || p != "" {
			return fmt.Errorf("nonempty or unknown process list: %s: %v", scope.path, e)
		}
		if e = same(d.root, scope.path, scope.fd); e != nil {
			return e
		}
	}
	limit, e := readBoundControl(d.work.fd, "pids.max", scratch[:])
	if e != nil || limit != "0" {
		return fmt.Errorf("new-birth fence absent: %s, %v", limit, e)
	}
	if e = same(d.root, d.work.path, d.work.fd); e != nil {
		return e
	}
	if e = same(d.mount, d.rel, d.rootFD); e != nil {
		return e
	}
	if exited, e := c.terminal(); e != nil || !exited {
		return fmt.Errorf("exact original child pidfd not terminal: %v", e)
	}
	return nil
}

// TestNativeW1IndependentCancel is a single, deliberately faulted receiving
// case for the W1A primitive only. It proves that the process-local prebound
// cancellation path can signal, fence and establish physical closure while
// the live comprehensive observer's actual domain lock remains unavailable.
// It does not implement or qualify automatic deadline publication, racing
// launches, owner loss, integrated W1, U qualification, W2 or operational fit.
func TestNativeW1IndependentCancel(t *testing.T) {
	if os.Getenv("RTLFILTER_LINUX_W1A_NATIVE") != "1" {
		t.Skip("NOT_RUN: W1A delegated Linux lane not explicitly selected")
	}
	if os.Getenv("RTLFILTER_LINUX_NATIVE_QUAL") != "1" || os.Getenv("RTLFILTER_LINUX_V_DIAGNOSTIC") != "" || os.Getenv("RTLFILTER_LINUX_V2_DIAGNOSTIC") != "" {
		t.Fatal("HOLD: W1A requires the existing exclusive delegated provider, no V/V2 diagnostic")
	}
	root := os.Getenv("RTLFILTER_LINUX_DELEGATED_ROOT")
	// Original fixture cutoff starts before native setup; no fresh cutoff
	// is granted for the deliberate fault. No added payload or host stress.
	cutoff := time.Now().Add(3 * time.Second)
	work := Limits{MemoryMax: 1024 << 20, MemoryHigh: 960 << 20, Tasks: 192}
	limits := Limits{MemoryMax: 128 << 20, MemoryHigh: 112 << 20, Tasks: 24}
	d, e := Open(Config{DelegatedRoot: root, Work: work, Profile: FixtureProfile{ID: "reviewed-direct-shape", HeadroomBytes: 64 << 20, Cutoff: cutoff}})
	if e != nil {
		t.Fatalf("HOLD: W1A delegated preflight: %v", e)
	}
	primitiveStarted, handlesReleased := false, false
	defer func() {
		if handlesReleased {
			return
		}
		// Before the one-shot primitive starts, legacy cleanup owns the
		// exact scope. Once it starts, do not initiate a competing group
		// KILL on an unresolved receipt; the independent external provider
		// closure gate must HOLD and stop the authenticated exact unit.
		if primitiveStarted {
			t.Error("HOLD: W1A independent cleanup incomplete; exact provider closure required, no competing work kill")
			return
		}
		if err := d.CancelAll(time.Now()); err != nil {
			t.Errorf("HOLD: W1A pre-injection aggregate cleanup: %v", err)
		}
		if err := d.ReleaseHandles(); err != nil {
			t.Errorf("HOLD: W1A pre-injection domain handles: %v", err)
		}
	}()
	scope, e := d.NewScope(nil, "coordinator", Coordinator, limits)
	if e != nil {
		t.Fatalf("HOLD: W1A original scope admission: %v", e)
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatalf("HOLD: W1A fixture executable: %v", e)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	expectedPath := filepath.Join(d.rel, scope.path)
	child, e := scope.Start(exe, []string{"-test.run=^TestNativeFixtureChild$"}, []string{"GOMAXPROCS=2", "RTLFILTER_FIXTURE_READY=" + ready, "RTLFILTER_FIXTURE_EXPECT=" + expectedPath, "RTLFILTER_FIXTURE_RESIST=1"}, false, 8192, cutoff)
	if e != nil || child == nil {
		t.Fatalf("HOLD: W1A original atomic launch: %v", e)
	}
	for {
		b, err := os.ReadFile(ready)
		if err == nil {
			if string(b) != expectedPath {
				t.Fatal("HOLD: W1A fixture readiness identity mismatch")
			}
			_ = nativeW1APreflight(t, d, scope, child)
			break
		}
		if !os.IsNotExist(err) || !time.Now().Add(CleanupAllowance).Before(cutoff) {
			t.Fatalf("HOLD: W1A TERM-resistant child readiness unavailable within original cutoff: %v", err)
		}
		_ = nativeW1APreflight(t, d, scope, child)
		time.Sleep(10 * time.Millisecond)
	}
	w, e := newW1Cancellation(root, d.rootFD, d.work.fd)
	if e != nil {
		t.Fatalf("HOLD: W1A independent exact cancellation capability: %v", e)
	}
	wClosed := false
	defer func() {
		if !wClosed {
			if err := w.close(); err != nil {
				t.Errorf("HOLD: W1A independent handles not closable: %v", err)
			}
		}
	}()
	if e = w.register(child.pidfd); e != nil {
		t.Fatalf("HOLD: W1A independent live pidfd registration: %v", e)
	}
	// Affirmatively account additional process-local handle setup and retain
	// the existing <=5ms full proof before deliberate injection.
	p := nativeW1APreflight(t, d, scope, child)
	if !time.Now().Add(CleanupAllowance).Before(cutoff) {
		t.Fatal("HOLD: W1A original cutoff leaves no full cleanup allowance")
	}
	t.Logf("W1A_PREINJECTION=PASS old_proof_ns=%d max_proof_ns=%d complete_samples=%d actual_live=1 budget_bytes=%d", p.Finished.Sub(p.Started), p.Guard.MaxProofElapsed, p.Guard.CompleteSamples, p.BudgetBytes)

	// Hold the actual observer mutex throughout the independent operation;
	// the channel releases only after the lock is held and fault timestamp
	// latched. Neither independent primitive nor fresh closure witness may
	// acquire d.mu. No active observer in this receiving-only fault test.
	d.mu.Lock()
	locked := true
	defer func() {
		if locked {
			d.mu.Unlock()
		}
	}()
	faultAt := time.Now()
	if !faultAt.Add(CleanupAllowance).Before(cutoff) || faultAt.Sub(p.Finished) > resourceguard.MaxSampleInterval {
		t.Fatal("HOLD: W1A deliberate fault must begin under original live cutoff and freshness")
	}
	primitiveStarted = true
	type outcome struct {
		receipt w1CancellationReceipt
		err     error
	}
	start, done := make(chan struct{}), make(chan outcome, 1)
	go func() { <-start; r, err := w.revoke(faultAt); done <- outcome{receipt: r, err: err} }()
	close(start)
	grace, verify, overall := cleanupCutoffs(faultAt)
	timer := time.NewTimer(time.Until(overall))
	defer timer.Stop()
	var result outcome
	select {
	case result = <-done:
	case <-timer.C:
		t.Fatal("HOLD: W1A cancellation did not complete with Domain.mu still held")
	}
	r := result.receipt
	if result.err != nil || !r.FaultAt.Equal(faultAt) || r.Registered != 1 || r.TermSent != 1 || r.Terminal != 1 || !r.FenceConfirmed || !r.KillSent || !r.Empty || r.FenceAt.Before(faultAt) || !r.FenceAt.Before(grace) || r.TermAt.Before(r.FenceAt) || !r.TermAt.Before(grace) || r.KillAt.Before(grace) || !r.KillAt.Before(verify) || r.EmptyAt.Before(r.KillAt) || !r.EmptyAt.Before(verify) || r.FinishedAt.Before(r.EmptyAt) || !r.FinishedAt.Before(overall) {
		t.Fatalf("HOLD: W1A independent action/closure receipt absent, late or incomplete: %+v %v", r, result.err)
	}
	if e = nativeW1AEmpty(d, scope, child); e != nil || !time.Now().Before(verify) {
		t.Fatalf("HOLD: W1A fresh independent original handles witness before +400ms: %v", e)
	}
	independentAt := time.Now()
	if !independentAt.Before(verify) {
		t.Fatal("HOLD: W1A independent native verification crossed original +400ms")
	}
	d.mu.Unlock()
	locked = false

	// The primitive has no production Domain integration in W1A. Explicitly
	// record the deliberate fixture's already-proved cancellation in legacy
	// state only for the existing exact owner wait/reap/EOF test. This is
	// not a test that real revocation/authority publication is wired.
	d.mu.Lock()
	_ = d.failAt(fmt.Errorf("W1A deliberately injected aggregate cancellation"), faultAt)
	d.work.cancelled, d.work.killUsed, scope.cancelled, child.termRequested = true, r.KillSent, true, true
	d.mu.Unlock()

	// No CancelAll or other duplicate group kill: collect actual owner
	// custody, wait and stream EOF after releasing the held observer lock.
	// Retain the original reservation; the changed pids.max is a deliberate
	// terminal fence, not a new accepted resource profile or reusable scope.
	var receipt Receipt
	for {
		d.mu.Lock()
		empty, eWork := d.work.closure()
		closed, eChild := scope.closure()
		if closed {
			receipt = scope.receiptLocked()
		}
		g := d.guard.State()
		retained := scope.reserved && d.unsafe != nil && g.Unsafe && g.Frozen && d.faultAt.Equal(faultAt)
		d.mu.Unlock()
		if eWork != nil || eChild != nil || !retained {
			t.Fatalf("HOLD: W1A exact owner custody/retention absent: %v, %v", eWork, eChild)
		}
		if empty && closed {
			break
		}
		if !time.Now().Before(overall) {
			t.Fatal("HOLD: W1A wait/reap/EOF did not join within original +500ms")
		}
		time.Sleep(time.Millisecond)
	}
	ownerAt := time.Now()
	var exitErr *exec.ExitError
	if !errors.As(receipt.WaitError, &exitErr) {
		t.Fatalf("HOLD: W1A actual child not observed killed: %v", receipt.WaitError)
	}
	status, ok := exitErr.Sys().(syscall.WaitStatus)
	if !ok || !status.Signaled() || status.Signal() != syscall.SIGKILL || !receipt.Exited || !receipt.Reaped || !receipt.Empty || !receipt.StdoutEOF || !receipt.StderrEOF || receipt.Stdout.Overflow || receipt.Stderr.Overflow || receipt.Stdout.Err != nil || receipt.Stderr.Err != nil || receipt.PositiveEligible || !ownerAt.Before(overall) {
		t.Fatalf("HOLD: W1A actual owner wait/reap/EOF/negative result missing or late: %+v", receipt)
	}
	// These final refusals test the deliberate fixture's sticky unsafe state,
	// not yet the unwired independent revocation/production launch race.
	if s, err := d.NewScope(nil, "post-revoke", Coordinator, limits); s != nil || err == nil {
		t.Fatal("HOLD: W1A fixture authorized new scope after deliberate aggregate fault")
	}
	if e := w.close(); e != nil {
		t.Fatalf("HOLD: W1A close independent handles: %v", e)
	}
	wClosed = true
	if e := d.ReleaseHandles(); e != nil {
		t.Fatalf("HOLD: W1A actual original owner handles: %v", e)
	}
	handlesReleased = true
	if !time.Now().Before(overall) || !time.Now().Before(cutoff) {
		t.Fatal("HOLD: W1A actual handle release crossed original deadline")
	}
	t.Logf("W1A_NATIVE_CLOCKS fault_offset_ns=%d fence_ns=%d term_ns=%d kill_ns=%d empty_ns=%d independent_ns=%d owner_ns=%d finished_ns=%d", faultAt.Sub(cutoff.Add(-3*time.Second)), r.FenceAt.Sub(faultAt), r.TermAt.Sub(faultAt), r.KillAt.Sub(faultAt), r.EmptyAt.Sub(faultAt), independentAt.Sub(faultAt), ownerAt.Sub(faultAt), time.Since(faultAt))
	t.Log("W1A_INDEPENDENT_CANCEL=PASS actual held Domain.mu through native fence/TERM/KILL/terminal/recursive-empty; original owner joined wait/reap/EOF; primitive-only, no integrated W1, autonomous expiry, owner loss or W2 claim")
}
