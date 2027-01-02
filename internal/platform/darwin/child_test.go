//go:build darwin && arm64 && cgo

package darwin

import (
	"bytes"
	"context"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/lifecycle"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

func startScopedFixture(t *testing.T, mode string) (*ChildRunner, *ChildHandle, runner.Profile) {
	t.Helper()
	return startScopedFixtureWithLifecycle(t, mode, nil)
}
func startScopedFixtureWithLifecycle(t *testing.T, mode string, gate *lifecycle.Gate) (*ChildRunner, *ChildHandle, runner.Profile) {
	t.Helper()
	p := fixtureProfile(t, mode)
	var r *ChildRunner
	var err error
	if gate == nil {
		r, err = NewChild(map[string]runner.Profile{"fixture": p})
	} else {
		r, err = NewChildWithLifecycle(map[string]runner.Profile{"fixture": p}, gate)
	}
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	t.Cleanup(cancel)
	h, err := r.Start(ctx, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, done := context.WithTimeout(context.Background(), time.Second)
		defer done()
		report := h.Cancel(cleanup)
		if report.DirectChild != runner.Complete || !report.Reaped {
			t.Errorf("fixture direct cleanup unresolved: %+v", report)
		}
	})
	return r, h, p
}

func requireChildComplete(t *testing.T, report ChildReport) {
	t.Helper()
	t.Logf("child=%d direct=%s outerCheck=%t reason=%s reaped=%t exit=%d elapsed=%v samples=%d unknown=%d rss=%d samplingWall=%v",
		report.PID, report.DirectChild, report.OuterCheckRequired, report.Reason, report.Reaped, report.ExitCode,
		report.Elapsed, report.Monitoring.Samples, report.Monitoring.UnknownSamples, report.Monitoring.PeakRSSBytes, report.Monitoring.SamplingWall)
	if !report.Done || report.DirectChild != runner.Complete || !report.OuterCheckRequired ||
		!report.Reaped || !report.Stdout.EOF || !report.Stderr.EOF {
		t.Fatalf("incomplete direct-child observation: %+v", report)
	}
}

func TestScopedCancelPreservesSiblingAndRefusesWrongIdentity(t *testing.T) {
	owner, a, ap := startScopedFixture(t, "term-heartbeat")
	_, b, bp := startScopedFixture(t, "term-heartbeat")
	aMark, bMark := filepath.Join(ap.Directory, "heartbeat"), filepath.Join(bp.Directory, "heartbeat")
	aBefore, err := readUntil(aMark, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	bBefore, err := readUntil(bMark, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if a.pid == b.pid {
		t.Fatal("not two actual children")
	}
	ga, err := syscall.Getpgid(a.pid)
	if err != nil {
		t.Fatal(err)
	}
	gb, err := syscall.Getpgid(b.pid)
	if err != nil || ga != gb || ga != owner.group || ga == a.pid || ga == b.pid {
		t.Fatalf("unexpected inner group relationship: %d/%d", ga, gb)
	}
	// Deterministic mismatched birth tuple against a real owned direct
	// child (no attempt to signal an external/reused PID). A live sibling
	// and victim heartbeat after refusal independently show no signal ran.
	bad := a.id
	bad.usec++
	if err := signalChild(bad, syscall.SIGKILL); err == nil {
		t.Fatal("mismatched child birth identity conferred signal authority")
	} else {
		t.Logf("mismatched birth refused: %v", err)
	}
	if err := signalOwned(a.pid, syscall.SIGTERM); err == nil {
		t.Fatal("inner child PID conferred outer group signal authority")
	} else {
		t.Logf("unowned group refused: %v", err)
	}
	// Markers are independently changing files, not process-list guesses.
	time.Sleep(120 * time.Millisecond)
	aAfter, err := readUntil(aMark, time.Second)
	if err != nil || bytes.Equal(aBefore, aAfter) {
		t.Fatal("refused signal stopped real child")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := owner.Start(ctx, "fixture"); err == nil {
		t.Fatal("duplicate scoped admission")
	}
	cutoff, closeWait := context.WithCancel(context.Background())
	closeWait()
	if early := a.Wait(cutoff); early.Done || early.DirectChild != runner.Unknown || !early.OuterCheckRequired {
		t.Fatalf("independent cutoff fabricated cleanup: %+v", early)
	}
	start := time.Now()
	report := a.Cancel(ctx)
	requireChildComplete(t, report)
	if report.ExitCode == 0 || time.Since(start) > 750*time.Millisecond {
		t.Fatal("TERM-resistant child cancellation not bounded")
	}
	bAfter, err := readUntil(bMark, time.Second)
	if err != nil || bytes.Equal(bBefore, bAfter) {
		t.Fatal("sibling heartbeat did not progress through scoped cancel")
	}
	if exited, _, err := sampleChild(b.id); err != nil || exited {
		t.Fatal("useful sibling no longer live")
	}
	// A direct-child observation is deliberately insufficient to allow
	// the same owner to dispatch another child.
	if _, err := owner.Start(ctx, "fixture"); err == nil {
		t.Fatal("direct-child-only observation permitted reuse")
	}
	requireChildComplete(t, b.Cancel(ctx))
}

func TestScopedLaunchGapOuterRecovery(t *testing.T) {
	_, h, p := startFixture(t, "inner-gap-parent")
	created, err := readUntil(filepath.Join(p.Directory, "scoped-child-created"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(string(created))
	if err != nil {
		t.Fatal(err)
	}
	report := await(t, h)
	requireComplete(t, report)
	if report.RootPID == pid {
		t.Fatal("inner child equals outer anchor")
	}
	found := false
	for _, observed := range report.Monitoring.PeakMemberIDs {
		found = found || pid == observed
	}
	if !found {
		t.Fatal("independent unregistered scoped child omitted from native observations")
	}
	if report.Reason != "descendant_after_root_exit" && !(report.Reason == "native_observation_unavailable" && report.Monitoring.UnknownSamples > 0) {
		t.Fatalf("lost scoped child not diagnosed: %+v", report)
	}
}

func TestHostPressureObservationRefusesUnknown(t *testing.T) {
	// Deterministic classification checks; actual host probe below is not
	// replaced by a pressure constant. A denied read remains blocked.
	for _, tc := range []struct {
		raw           int
		known, normal bool
	}{
		{1, true, true}, {2, true, false}, {4, true, false}, {0, false, false}, {3, false, false}, {99, false, false},
	} {
		got := classifyPressure(tc.raw)
		if got.Known != tc.known || got.Normal != tc.normal {
			t.Fatalf("pressure level %d: %+v", tc.raw, got)
		}
	}
	actual := ObserveHostPressure()
	t.Logf("actual native pressure level=%d known=%t normal=%t diagnostic=%q", actual.Level, actual.Known, actual.Normal, actual.Diagnostic)
	if !actual.Known {
		if actual.Normal || actual.Diagnostic == "" {
			t.Fatalf("unknown host pressure admitted: %+v", actual)
		}
		t.Log("BLOCK: actual native host pressure unavailable; no product admission qualification")
		if err := RequireHostPressure(); err == nil {
			t.Fatal("actual unavailable prerequisite admitted")
		}
	}
}

func TestActualRootRSSBreach(t *testing.T) {
	p := fixtureProfile(t, "stubborn")
	p.MaxRSSBytes = 1 // deliberately tiny; independent expected refusal
	r, err := NewRoot(map[string]runner.Profile{"fixture": p})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	h, err := r.Start(ctx, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	report := await(t, h)
	requireComplete(t, report)
	if report.Reason != "rss_bound" || report.Monitoring.PeakRSSBytes <= p.MaxRSSBytes {
		t.Fatalf("actual native RSS bound not observed: %+v", report)
	}
	if next, err := r.Start(ctx, "fixture"); err == nil || next != nil {
		t.Fatal("owner admitted new work after observed RSS breach")
	}
}
