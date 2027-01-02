// Package diagnosticrun exposes the compile-time synthetic S1 composition.
package diagnosticrun

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticcaller"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticcoordinator"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticfixture"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticworker"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
	"io"
	"os"
	"path/filepath"
	"time"
)

func Main(args []string, factory app.DiagnosticOperationFactory) error {
	if len(args) == 0 {
		return errors.New("S1 diagnostic only: --diagnostic-qualify <new-dir> <catalog> <native|managed-fixture> <scenario>")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	switch args[0] {
	case "--diagnostic-qualify":
		if len(args) != 5 {
			return errors.New("diagnostic qualification requires new dir, catalog, mode and scenario")
		}
		return qualify(ctx, args[1], args[2], args[3], args[4], factory)
	case "--diagnostic-coordinator":
		if len(args) != 5 {
			return errors.New("invalid coordinator role")
		}
		exe, e := os.Executable()
		if e != nil {
			return e
		}
		exe, e = filepath.EvalSymlinks(exe)
		if e != nil {
			return e
		}
		r, e := diagnosticcoordinator.Run(ctx, diagnosticcoordinator.Config{Directory: args[1], Catalog: args[2], Scenario: args[3], Executable: exe, ExecutableSHA256: args[4]})
		return errors.Join(e, diagnosticcoordinator.WriteReport(r))
	case "--diagnostic-worker":
		if len(args) != 6 || factory == nil {
			return errors.New("invalid worker role")
		}
		return diagnosticworker.Run(ctx, diagnosticworker.Config{ID: args[1], Directory: args[2], Mode: args[3], Executable: args[4], ExecutableSHA256: args[5]}, factory)
	case "--diagnostic-child":
		if len(args) != 3 {
			return errors.New("invalid harmless child role")
		}
		return diagnosticworker.RunChild(ctx, args[1], args[2])
	default:
		return errors.New("S1 diagnostic only; no operational RTL command")
	}
}

type Qualification struct {
	Scenario, Mode, ExecutableSHA256 string
	Outcome                          diagnosticcaller.Outcome
	Coordinator                      diagnosticcoordinator.Report
	CoordinatorReportObserved        bool
	Scope                            string
}

// qualify stages only the original frozen fixture catalog in a newly owned
// private directory. Expected caller identities come from that fixture, not
// from coordinator output. The caller cutoff is independent of the fixture's
// frozen producer deadline.
func qualify(ctx context.Context, dir, catalog, mode, scenario string, factory app.DiagnosticOperationFactory) error {
	q := Qualification{Scenario: scenario, Mode: mode, Scope: "not established"}
	if mode != "native" && mode != "managed-fixture" || !diagnosticcoordinator.IsScenario(scenario) || factory == nil {
		return errors.New("invalid synthetic qualification mode, scenario, or factory")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	q.ExecutableSHA256, err = diagnosticcoordinator.DigestExecutable(exe)
	if err != nil {
		return err
	}

	// Resolve the parent before creation. Refuse an existing target and never
	// reuse, truncate or traverse a prior fixture's working tree.
	dir, err = filepath.Abs(dir)
	if err != nil {
		return err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(dir))
	if err != nil {
		return err
	}
	dir = filepath.Join(parent, filepath.Base(dir))
	f, err := os.Open(catalog)
	if err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(f, runner.MaxCaptureBytes+1))
	err = errors.Join(err, f.Close())
	if err != nil {
		return err
	}
	if len(data) > runner.MaxCaptureBytes || fmt.Sprintf("%x", sha256.Sum256(data)) != diagnosticfixture.CatalogSHA {
		return errors.New("frozen catalog identity refused")
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		return err
	}
	const stagedName = "diagnostic-catalog.json"
	staged := filepath.Join(dir, stagedName)
	f, err = os.OpenFile(staged, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0400)
	if err != nil {
		return err
	}
	n, err := f.Write(data)
	err = errors.Join(err, f.Close())
	if err != nil || n != len(data) {
		return errors.Join(err, io.ErrShortWrite)
	}
	suite, err := diagnosticfixture.Load(staged)
	if err != nil {
		return err
	}
	if len(suite.Cases) != 2 {
		return errors.New("exactly two fixture caller bindings required")
	}
	c := diagnosticcaller.Config{
		Executable: exe, ExecutableSHA256: q.ExecutableSHA256,
		Directory: dir, Args: []string{"--diagnostic-coordinator", dir, staged, scenario, q.ExecutableSHA256},
		Environment:  []string{"GOMAXPROCS=2", "PATH=/usr/bin:/bin", "HOME=" + dir, "GORACE=atexit_sleep_ms=0"},
		StagedInputs: []runner.StagedInput{{Name: stagedName, Bytes: int64(len(data)), SHA256: diagnosticfixture.CatalogSHA}},
		Timeout:      12 * time.Second, WaitTimeout: 15 * time.Second, MaxRSSBytes: 3 << 30,
		ManagedFixture: mode == "managed-fixture",
	}
	if p := os.Getenv("RTLFILTER_DIAGNOSTIC_PRIVATE_CONFIG"); p != "" {
		c.Environment = append(c.Environment, "RTLFILTER_DIAGNOSTIC_PRIVATE_CONFIG="+p)
	}
	for _, fixture := range suite.Cases {
		bind := fixture.Caller
		bind.CallerCutoff = 11_500_000
		c.Expected = append(c.Expected, bind)
	}
	if scenario == "kill-coordinator" || scenario == "post-publish-kill" {
		c.CancelMarker = "coordinator-ready"
		c.CancelAfterAccepted = scenario == "post-publish-kill"
	}
	q.Outcome, err = diagnosticcaller.Run(ctx, c)
	var reportErr error
	if len(q.Outcome.Report.Stdout.Prefix) != 0 {
		decoder := json.NewDecoder(bytes.NewReader(q.Outcome.Report.Stdout.Prefix))
		decoder.DisallowUnknownFields()
		var extra any
		if decodeErr := decoder.Decode(&q.Coordinator); decodeErr != nil {
			reportErr = fmt.Errorf("coordinator report unreadable: %w", decodeErr)
		} else if decodeErr := decoder.Decode(&extra); !errors.Is(decodeErr, io.EOF) {
			reportErr = errors.New("coordinator stdout is not exactly one JSON receipt")
		} else {
			q.CoordinatorReportObserved = true
		}
	}
	err = errors.Join(err, reportErr, assess(&q, c.Expected))
	// Emit the actual receipt even on failed assertions or admission refusal.
	return errors.Join(err, json.NewEncoder(os.Stdout).Encode(q))
}

func assess(q *Qualification, expected []core.CallerBinding) error {
	out, r := q.Outcome, q.Coordinator
	rr := out.Report
	q.Scope = "unqualified: required evidence not established"
	if !rr.Done || rr.Cleanup != runner.Complete || !rr.Reaped ||
		!rr.Stdout.EOF || !rr.Stderr.EOF || rr.SignalError != "" || rr.Stdout.Overflow || rr.Stderr.Overflow {
		return errors.New("independent positive group cleanup and bounded capture required")
	}
	if out.FallbackSafe && !out.ResourcesEstablished {
		return errors.New("fallback cannot be safe without actual physical resource evidence")
	}
	if q.Mode == "managed-fixture" && (out.ResourcesEstablished || out.FallbackSafe) {
		return errors.New("managed fixture cannot establish physical host qualification")
	}
	if len(out.Callers) != 2 || len(expected) != 2 {
		return errors.New("two independent caller receipts required")
	}
	accepted := 0
	for i, caller := range out.Callers {
		if caller.RequestID != expected[i].RequestID || caller.ExtraObservation == "closed_policy_invariant_failed" {
			return errors.New("unexpected caller identity or receipt invariant failure")
		}
		if caller.Decision == core.DecisionReject {
			if !caller.AcceptedBeforeCleanup || caller.Observation != "accepted_authorized" || caller.ReceiveError != "" || caller.ExtraObservation != "" {
				return errors.New("unexpected basis for current caller acceptance")
			}
			accepted++
		}
	}
	report := q.CoordinatorReportObserved
	if report && (r.Scenario != q.Scenario || r.CoordinatorPID != rr.RootPID || rr.RootPID <= 0) {
		return errors.New("coordinator receipt not bound to independent launch")
	}
	if q.Scenario == "kill-coordinator" || q.Scenario == "post-publish-kill" {
		if !out.MarkerObserved || !out.CancelRequested {
			return errors.New("outer cancellation at actual fixture marker unestablished")
		}
		want := 0
		if q.Scenario == "post-publish-kill" {
			want = 1
		}
		if accepted != want || (want == 1 && out.Callers[0].Decision != core.DecisionReject) {
			return errors.New("outer cancellation did not preserve required caller decisions")
		}
		q.Scope = "controlled outer cancellation observed with complete group cleanup; no full S1 acceptance"
		return nil
	}
	if !report {
		return errors.New("coordinator report absent")
	}
	if len(r.Workers) != 2 || r.Workers[0].ID != "worker1" || r.Workers[1].ID != "worker2" ||
		r.Workers[0].PID <= 0 || r.Workers[1].PID <= 0 || r.Workers[0].PID == r.Workers[1].PID {
		return errors.New("distinct two-worker ownership not established")
	}
	if q.Scenario == "normal" {
		if rr.ExitCode != 0 || rr.Reason != "exited" || r.Error != "" || r.UnsafeStop || r.StoreRefused ||
			!r.SearchOverlap || !r.ReplayOverlap || r.DurableComplete != 2 || r.Offered != 3 ||
			r.Eligible != 2 || r.DurableNegative != 0 || !r.QueueFull || !r.Declined || accepted != 2 {
			return errors.New("normal assembled fixture requirements not established")
		}
		for _, w := range r.Workers {
			if !w.HelloAccepted || !w.SearchDone || !w.ReplayDone || !w.SearchCleanup || !w.ReplayCleanup || w.SearchEvent != "done" || w.SearchOutcome != "proposal" || w.ReplayEvent != "done" || w.ReplayOutcome != "observed" || !w.Reaped || w.Fault || w.UnsafeDone || w.Error != "" ||
				w.SearchChild <= 0 || w.ReplayChild <= 0 || w.SearchJob == "" || w.ReplayJob == "" {
				return errors.New("worker stage or reap evidence incomplete")
			}
		}
		if q.Mode == "native" {
			m := rr.Monitoring
			if !out.ResourcesEstablished || !m.Known || m.PeakMembers < 5 || m.PeakRSSLiveMembers < 5 {
				return errors.New("affirmative aggregate physical resource evidence with sampled two-worker overlap required")
			}
			q.Scope = "native synthetic normal two-worker fixture composition and aggregate resource observations; no RTL or full S1/S2 authority"
		} else {
			q.Scope = "managed synthetic normal two-worker fixture composition; no physical fit or full S1/S2 authority"
		}
		return nil
	}
	a, b := r.Workers[0], r.Workers[1]
	if q.Scenario == "wrong-identity" {
		// All three offers remain in the immutable denominator, but no
		// request, job, child or output is admitted on a bad HELLO.
		if rr.ExitCode != 0 || r.Error != "" || !r.UnsafeStop || !a.Fault || a.HelloAccepted ||
			a.HelloEvent != "worker_fault" || a.HelloError != wire.ErrWorkerBinding.Error() ||
			r.Offered != 3 || r.QueueFull || r.Declined || r.SearchOverlap || r.ReplayOverlap ||
			r.DurableComplete != 0 || r.DurableNegative != 0 || r.Eligible != 0 || accepted != 0 ||
			a.SearchJob != "" || b.SearchJob != "" || a.ReplayJob != "" || b.ReplayJob != "" ||
			a.SearchChild != 0 || b.SearchChild != 0 || a.ReplayChild != 0 || b.ReplayChild != 0 {
			return errors.New("exact wrong-capability HELLO refusal before any dispatch not established")
		}
		q.Scope = "wrong-capability HELLO refused before dispatch with owned group cleanup; no full S1 acceptance"
		return nil
	}
	if !a.HelloAccepted || !b.HelloAccepted || r.Offered != 3 || !r.SearchOverlap ||
		!r.QueueFull || !r.Declined || a.SearchChild <= 0 || b.SearchChild <= 0 ||
		a.SearchJob == "" || b.SearchJob == "" || a.SearchChild == b.SearchChild || a.SearchJob == b.SearchJob {
		return errors.New("negative fixture never reached two-worker overlap and complete offered/queue setup")
	}
	if q.Scenario == "bounded_no_bug" || q.Scenario == "tool_failure" {
		if rr.ExitCode != 0 || r.Error != "" || r.UnsafeStop || r.StoreRefused ||
			r.ReplayOverlap || r.DurableNegative != 1 || r.DurableComplete != 1 || r.Eligible != 1 || accepted != 1 ||
			a.SearchEvent != "done" || a.SearchOutcome != q.Scenario || !a.SearchCleanup || a.SearchDone ||
			a.ReplayJob != "" || a.Fault || a.UnsafeDone || !a.Reaped || a.Error != "" ||
			!b.SearchDone || !b.SearchCleanup || b.SearchOutcome != "proposal" ||
			!b.ReplayDone || !b.ReplayCleanup || b.ReplayOutcome != "observed" || !b.Reaped || b.Fault || b.UnsafeDone || b.Error != "" ||
			out.Callers[0].Decision == core.DecisionReject || out.Callers[0].Observation != "no_conclusion" || out.Callers[0].ReceiveError != "" ||
			out.Callers[1].Decision != core.DecisionReject {
			return errors.New("controlled current no-conclusion and healthy sibling terminal result not established")
		}
		q.Scope = "current no-conclusion durably delivered without rejection; healthy sibling completed replay and current caller acceptance; no full S1 acceptance"
		return nil
	}
	if q.Scenario == "store-failure" {
		if !r.ReplayOverlap || !r.StoreRefused || !r.UnsafeStop || r.DurableComplete != 1 || r.DurableNegative != 0 ||
			accepted != 1 || r.Eligible != 1 || out.Callers[0].Decision == core.DecisionReject ||
			out.Callers[1].Decision != core.DecisionReject || !a.ReplayCleanup || !b.ReplayCleanup || !b.ReplayDone {
			return errors.New("actual blocked-store refusal and healthy already-dispatched sibling completion not established")
		}
		q.Scope = "controlled unacknowledged store write refused; healthy already-dispatched sibling completed; owned group cleanup; no full S1 acceptance"
		return nil
	}
	if r.DurableComplete != 0 || r.DurableNegative != 0 || r.Eligible != 0 || accepted != 0 || !r.UnsafeStop || a.ReplayDone || b.ReplayDone {
		return errors.New("negative search must stop without durable completion or caller acceptance")
	}
	// A healthy sibling's current data cannot be used after uncertain
	// process ownership forces the globally stopped queue. Preserve the
	// actual search completion and direct cleanup, not a pretend terminal.
	if (b.SearchEvent != "done" && b.SearchEvent != "unsafe_done") || !b.SearchCleanup {
		return errors.New("healthy sibling search and direct-child cleanup not established")
	}
	switch q.Scenario {
	case "hang", "late":
		if a.SearchDone || a.SearchEvent != "trial_cutoff" {
			return errors.New("bounded unfinished worker control not observed")
		}
		q.Scope = "bounded unfinished search stopped with owned cleanup; healthy sibling search observed but no terminal; no actual late-frame proof or full S1 acceptance"
	case "cancel":
		if !a.UnsafeDone || a.SearchEvent != "cancelled_done" || a.SearchOutcome != "cancelled" ||
			!a.SearchCleanup || a.SearchDone || a.Fault || !a.Reaped || !b.Reaped ||
			b.SearchOutcome != "proposal" || b.Fault ||
			a.Error != "" || b.Error != "" || r.Error != "" ||
			!a.SearchPermitSettled || !a.SearchLeaseReleased || !a.SearchSlotReleased ||
			!b.SearchPermitSettled || !b.SearchLeaseReleased || !b.SearchSlotReleased {
			return errors.New("current cancelled stage stop and IPC/storage cleanup obligations not established")
		}
		q.Scope = "current cancelled search refused with owned cleanup; healthy sibling search observed but no terminal; no full S1 acceptance"
	default:
		errByScenario := map[string]string{
			"crash": io.EOF.Error(), "registration-window": io.EOF.Error(),
			"flood": wire.ErrLimit.Error(), "partial": wire.ErrFrame.Error(),
			"malformed": wire.ErrLexical.Error(), "stale": wire.ErrWorkerBinding.Error(),
		}
		want, supported := errByScenario[q.Scenario]
		if !supported || !a.Fault || a.SearchEvent != "worker_fault" || a.SearchError != want {
			return errors.New("scenario-specific worker transport refusal or disappearance not observed")
		}
		q.Scope = "specific current worker transport refused or disappeared; healthy sibling search observed; owned group cleanup but no healthy terminal or full S1 acceptance"
	}
	return nil
}

// WriteError is the top-level process exit mapping; receipt JSON stays on
// stdout while a concise error goes only to stderr.
func WriteError(w io.Writer, err error) int {
	if err == nil {
		return 0
	}
	_, _ = fmt.Fprintln(w, err)
	return 1
}
