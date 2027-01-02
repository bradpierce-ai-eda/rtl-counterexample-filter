//go:build darwin && arm64 && cgo

package diagnosticcoordinator

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticfixture"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticworker"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/platform/darwin"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/publication"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

const cancellationOwnerEnv = "RTLFILTER_SINGLE_CANCEL_OWNER"

// Test executable re-execs the real worker and child role functions, but
// never the full assembled diagnostic coordinator or second worker.
// Every role is independently bounded; only the inspected test executable
// is accepted as the child profile. The outer RootRunner owns the group.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		var e error
		switch os.Args[1] {
		case "--diagnostic-worker":
			if len(os.Args) != 7 {
				e = errors.New("unexpected test worker arguments")
			} else {
				e = diagnosticworker.Run(ctx, diagnosticworker.Config{ID: os.Args[2], Directory: os.Args[3],
					Mode: os.Args[4], Executable: os.Args[5], ExecutableSHA256: os.Args[6]}, app.DefaultDiagnosticFactory)
			}
		case "--diagnostic-child":
			if len(os.Args) != 4 {
				e = errors.New("unexpected test child arguments")
			} else {
				e = diagnosticworker.RunChild(ctx, os.Args[2], os.Args[3])
			}
		default:
			cancel()
			os.Exit(m.Run())
		}
		cancel()
		if e != nil {
			_, _ = os.Stderr.WriteString(e.Error() + "\n")
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// This function runs within the separately owned group and uses the exact
// search dispatch/ack/cancel, collect, storage and cleanup code. One worker
// and its barrier child only; no replay, publication, caller control or
// assembled S1 matrix. It verifies lease/permit settlement via owner.Close.
func TestSingleCancellationOwnerFixture(t *testing.T) {
	if os.Getenv(cancellationOwnerEnv) != "yes" {
		return
	}
	if err := requireCoordinatorGroup(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := DigestExecutable(exe)
	if err != nil {
		t.Fatal(err)
	}
	c := Config{Directory: dir, Catalog: filepath.Join(dir, "catalog.json"), Executable: exe, ExecutableSHA256: hash, Scenario: "cancel"}
	suite, err := diagnosticfixture.Load(c.Catalog)
	if err != nil {
		t.Fatal(err)
	}
	origin := time.Now()
	q, err := wire.NewCoordinator(wire.ProducerClockAt(origin), suite.Batch, suite.Validator)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := diagnosticfixture.OpenPublication(ctx, dir, publication.ClockAt(origin), suite)
	if err != nil {
		t.Fatal(err)
	}
	ownerClosed := false
	defer func() {
		if !ownerClosed {
			if err := owner.Close(); err != nil {
				t.Error("unresolved owner obligations:", err)
			}
		}
	}()
	var slots []*slot
	r := Report{Scenario: "cancel", CoordinatorPID: os.Getpid()}
	cleaned := false
	defer func() {
		if !cleaned {
			cleanup(q, slots, &r)
		}
	}()
	cse := suite.Cases[0]
	if err = owner.Start(ctx, cse, 0); err != nil {
		t.Fatal(err)
	}
	dirPermit, err := owner.Budget().Reserve(ctx, local.Allocation{Directories: 1})
	if err != nil {
		t.Fatal(err)
	}
	s, startErr := startWorker(ctx, c, q, suite.Capability, "worker1", "barrier")
	if s != nil {
		slots = append(slots, s)
	}
	_, settleErr := dirPermit.Finish(ctx)
	if err = errors.Join(startErr, settleErr); err != nil {
		t.Fatal(err)
	}
	s.caseData = cse
	if err = poll(ctx, q, func(ev wire.QueueEvent) (bool, error) {
		if ev.Kind != "hello" || ev.WorkerID != s.obs.ID || ev.Err != nil {
			return false, errors.New("expected actual worker HELLO")
		}
		s.obs.HelloAccepted = true
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err = admit(ctx, q, cse); err != nil {
		t.Fatal(err)
	}
	tpl, lease, err := owner.SearchTemplate(ctx, cse, s.dir)
	if err != nil {
		t.Fatal(err)
	}
	s.lease = lease
	s.permit, err = owner.ReserveJob(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s.obs.SearchJob, err = q.Dispatch(s.obs.ID, core.Search, tpl)
	if err != nil {
		t.Fatal(err)
	}
	bctx, stopBarrier := context.WithTimeout(ctx, 4*time.Second)
	err = awaitSearchWrites(bctx, q, slots)
	if err == nil {
		_, err = waitBarrier(bctx, slots, "search", true, false)
	}
	if err == nil {
		err = bctx.Err()
	}
	stopBarrier()
	if err != nil {
		t.Fatal(err)
	}
	if err = q.Cancel(s.obs.ID, "cancelled"); err != nil {
		t.Fatal(err)
	}
	// Intentionally do not release this child; only real cancel-driven
	// direct-child cleanup can end the held job before its cutoff.
	if err = collect(ctx, c, q, owner, slots, &r, "search"); err != nil {
		t.Fatal(err)
	}
	if !r.UnsafeStop || !s.obs.UnsafeDone || s.obs.SearchDone || s.obs.SearchEvent != "cancelled_done" ||
		s.obs.SearchOutcome != "cancelled" || !s.obs.SearchCleanup || !s.obs.SearchPermitSettled ||
		!s.obs.SearchLeaseReleased || !s.obs.SearchSlotReleased || s.lease != nil || s.permit != nil ||
		s.search.Kind() != "" || r.DurableComplete != 0 || r.DurableNegative != 0 || !q.Quiescent() {
		t.Fatalf("actual unaccepted cancel or storage/IPC completion not established: %+v", s.obs)
	}
	for _, name := range []string{"release", "raw_trace.json"} {
		if _, err := os.Stat(filepath.Join(s.dir, s.obs.SearchJob, name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("cancelled child released or produced raw proposal", name, err)
		}
	}
	cleanup(q, slots, &r)
	cleaned = true
	if !s.obs.Reaped || s.obs.Error != "" || !q.Quiescent() {
		t.Fatalf("actual worker cleanup unresolved: %+v", s.obs)
	}
	if err = owner.Close(); err != nil {
		t.Fatal("storage owner cleanup unresolved", err)
	}
	ownerClosed = true
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	// Test-only receipt after owner and worker cleanup, outside producer work.
	if err = os.WriteFile(filepath.Join(dir, "single-cancel-receipt.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("single worker actual cancel, child and worker reaped, IPC/lease/permit settled, no proposal or publication")
}

func TestActualSingleWorkerCancellationAndLeaseClosure(t *testing.T) {
	if os.Getenv(cancellationOwnerEnv) != "" {
		t.Fatal("nested actual cancellation fixture")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	catalog, err := os.ReadFile("../../docs/examples-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	input := runner.StagedInput{Name: "catalog.json", Bytes: int64(len(catalog)), SHA256: diagnosticfixture.CatalogSHA}
	if err = darwin.StageInput(context.Background(), dir, input, catalog); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := DigestExecutable(exe)
	if err != nil {
		t.Fatal(err)
	}
	// This test purposefully does not invoke the assembled S1 CLI. The
	// lower owner root and worker each have one trusted fixture role.
	p := runner.Profile{Executable: exe, ExecutableSHA256: hash, Directory: dir,
		Args:         []string{"-test.run=^TestSingleCancellationOwnerFixture$", "-test.v"},
		Environment:  []string{cancellationOwnerEnv + "=yes", "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"},
		StagedInputs: []runner.StagedInput{input},
		CaptureBytes: 16384, MonitorInterval: 20 * time.Millisecond, MaxRSSBytes: 512 << 20}
	root, err := darwin.NewRoot(map[string]runner.Profile{"single-cancel-fixture": p})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	h, err := root.StartCoordinated(ctx, "single-cancel-fixture")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cc, done := context.WithTimeout(context.Background(), runner.CleanupAllowance)
		defer done()
		h.Cancel(cc)
	}()
	wctx, waitCancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer waitCancel()
	rep := h.Wait(wctx)
	t.Logf("actual single-worker owned group: root=%d reaped=%t complete=%s reason=%s code=%d unknown=%d max_interval=%v stdout=%q stderr=%q", rep.RootPID, rep.Reaped, rep.Cleanup, rep.Reason, rep.ExitCode, rep.Monitoring.UnknownSamples, rep.Monitoring.MaxInterval, rep.Stdout.Prefix, rep.Stderr.Prefix)
	if !rep.Done || !rep.Reaped || rep.Cleanup != runner.Complete || !rep.Stdout.EOF || !rep.Stderr.EOF ||
		rep.SignalError != "" || rep.Stdout.Overflow || rep.Stderr.Overflow || rep.ExitCode != 0 ||
		rep.Reason != "exited" || !rep.Monitoring.Known || rep.Monitoring.UnknownSamples != 0 || rep.Monitoring.MaxInterval > runner.MaxMonitorInterval {
		t.Fatal("actual independent owned group not positively qualified", rep.Monitoring.LastError)
	}
	b, err := os.ReadFile(filepath.Join(dir, "single-cancel-receipt.json"))
	if err != nil {
		t.Fatal(err)
	}
	var r Report
	if err = json.Unmarshal(b, &r); err != nil || len(r.Workers) != 1 || r.CoordinatorPID != rep.RootPID ||
		r.Workers[0].SearchOutcome != "cancelled" || !r.Workers[0].SearchCleanup || !r.Workers[0].Reaped ||
		!r.Workers[0].SearchPermitSettled || !r.Workers[0].SearchLeaseReleased || !r.Workers[0].SearchSlotReleased ||
		r.Workers[0].SearchDone || r.DurableComplete != 0 || r.DurableNegative != 0 || !r.UnsafeStop {
		t.Fatalf("missing actual cancellation obligations receipt: %s, %v", b, err)
	}
	t.Logf("independently reaped single worker and actual cancelled child: %s", b)
	cleanupPath := filepath.Join(dir, "worker1", r.Workers[0].SearchJob, "child-cleanup.json")
	if cb, e := os.ReadFile(cleanupPath); e != nil {
		t.Fatal(e)
	} else {
		t.Logf("actual direct-child cleanup receipt: %s", cb)
	}
}
