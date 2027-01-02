// Package diagnosticcoordinator connects the actual S1 synthetic-only
// diagnostic workers. No arbitrary RTL or production verdict entry exists.
package diagnosticcoordinator

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticcaller"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticfixture"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/lifecycle"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/publication"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/sqlite"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

type Config struct{ Directory, Catalog, Executable, ExecutableSHA256, Scenario string }
type WorkerObservation struct {
	ID                                                           string
	PID                                                          int
	SearchChild, ReplayChild                                     int
	SearchJob, ReplayJob                                         string
	SearchDone, ReplayDone, Fault, UnsafeDone, Reaped            bool
	Error                                                        string
	HelloAccepted                                                bool
	HelloEvent, HelloError                                       string
	SearchEvent, SearchError, SearchOutcome                      string
	ReplayEvent, ReplayError, ReplayOutcome                      string
	SearchCleanup, ReplayCleanup                                 bool
	SearchPermitSettled, SearchLeaseReleased, SearchSlotReleased bool
}
type Report struct {
	Scenario                                            string
	CoordinatorPID                                      int
	Workers                                             []WorkerObservation
	SearchOverlap, ReplayOverlap                        bool
	DurableComplete, DurableNegative, Offered, Eligible int
	QueueFull, Declined, UnsafeStop, StoreRefused       bool
	Error                                               string
}
type ownedWaitResult struct {
	err    error
	reaped bool
}
type slot struct {
	obs             WorkerObservation
	lifecycleUnsafe bool
	dir             string
	wait            <-chan ownedWaitResult
	caseData        *diagnosticfixture.Case
	search, replay  wire.Record
	lease           *sqlite.Lease
	permit          *local.Permit
	published       publication.Observation
	negative        bool
	result          *os.File
}

func DigestExecutable(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() < 1 || st.Size() > 256<<20 {
		return "", errors.New("diagnostic executable identity unavailable")
	}
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, (256<<20)+1))
	if e != nil || n != st.Size() {
		return "", errors.New("diagnostic executable changed")
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func IsScenario(s string) bool {
	switch s {
	case "normal", "crash", "hang", "flood", "malformed", "partial", "stale", "late", "wrong-identity", "cancel", "store-failure", "kill-coordinator", "post-publish-kill", "registration-window", "bounded_no_bug", "tool_failure":
		return true
	}
	return false
}
func faultMode(s string) string {
	switch s {
	case "crash", "hang", "flood", "malformed", "partial", "stale", "late", "wrong-identity", "registration-window", "bounded_no_bug":
		return s
	case "tool_failure":
		return "failure"
	}
	return "barrier"
}
func startWorker(ctx context.Context, c Config, q *wire.Coordinator, cap core.QualifiedCapability, id, mode string) (*slot, error) {
	dir := filepath.Join(c.Directory, id)
	if e := os.Mkdir(dir, 0700); e != nil {
		return nil, e
	}
	fromR, fromW, e := os.Pipe()
	if e != nil {
		return nil, e
	}
	toR, toW, e := os.Pipe()
	if e != nil {
		fromR.Close()
		fromW.Close()
		return nil, e
	}
	cmd := exec.Command(c.Executable, "--diagnostic-worker", id, dir, mode, c.Executable, c.ExecutableSHA256)
	cmd.Dir = dir
	// The existing owned root fixture also suppresses the race detector
	// artificial exit delay; the actual bounded cleanup allowance is unchanged.
	cmd.Env = []string{"GOMAXPROCS=2", "PATH=/usr/bin:/bin", "HOME=" + dir, "GORACE=atexit_sleep_ms=0"}
	if p := os.Getenv("RTLFILTER_DIAGNOSTIC_PRIVATE_CONFIG"); p != "" {
		cmd.Env = append(cmd.Env, "RTLFILTER_DIAGNOSTIC_PRIVATE_CONFIG="+p)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = toR, fromW, os.Stderr
	// Each slot's direct owner uses an independently opened descriptor,
	// including its separate wait goroutine. Missing binding is not opt-out.
	gate, e := lifecycle.OpenInherited()
	if e == nil && gate == nil {
		e = errors.New("required root lifecycle binding missing")
	}
	if e != nil {
		fromR.Close()
		fromW.Close()
		toR.Close()
		toW.Close()
		return nil, e
	}
	cmd.Env = append(cmd.Env, lifecycle.Env(gate.Binding()))
	started, startErr := lifecycle.Start(ctx, cmd, gate)
	if !started {
		_ = gate.Close()
		e = startErr
		fromR.Close()
		fromW.Close()
		toR.Close()
		toW.Close()
		return nil, e
	}
	_ = toR.Close()
	_ = fromW.Close()
	wait := make(chan ownedWaitResult, 1)
	go func() {
		// This is the existing owned waiter, now with a positive held
		// exit before the short reap. No fresh work or cleanup deadline.
		deadline, _ := ctx.Deadline()
		wctx, cancel := context.WithDeadline(context.Background(), deadline.Add(runner.CleanupAllowance))
		defer cancel()
		err := lifecycle.Wait(wctx, cmd, gate)
		if closeErr := gate.Close(); closeErr != nil {
			err = errors.Join(err, lifecycle.ErrCoordination, closeErr)
		}
		wait <- ownedWaitResult{err: err, reaped: cmd.ProcessState != nil}
	}()
	s := &slot{obs: WorkerObservation{ID: id, PID: cmd.Process.Pid}, dir: dir, wait: wait}
	// The independently owned outer process group covers the create-to-register gap.
	if startErr != nil {
		fromR.Close()
		toW.Close()
		s.obs.Error = startErr.Error()
		s.lifecycleUnsafe = true
		return s, startErr
	}
	if e = q.AttachWorker(id, fromR, toW, cap, 4000000); e != nil {
		fromR.Close()
		toW.Close()
		return s, e
	}
	return s, nil
}
func poll(ctx context.Context, q *wire.Coordinator, consume func(wire.QueueEvent) (bool, error)) error {
	t := time.NewTicker(time.Millisecond)
	defer t.Stop()
	for {
		done := false
		for _, ev := range q.Poll() {
			ok, e := consume(ev)
			if e != nil {
				return e
			}
			done = done || ok
		}
		if done {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
}
func admit(ctx context.Context, q *wire.Coordinator, c *diagnosticfixture.Case) error {
	r, w, e := os.Pipe()
	if e != nil {
		return e
	}
	defer r.Close()
	defer w.Close()
	if e = q.BeginIngress(wire.NewFrameReader(r), c.Binding); e != nil {
		return e
	}
	if dl, ok := ctx.Deadline(); ok {
		if e = w.SetWriteDeadline(dl); e != nil {
			return e
		}
	}
	if e = wire.WriteFrame(w, c.Raw); e != nil {
		return e
	}
	return poll(ctx, q, func(ev wire.QueueEvent) (bool, error) {
		if ev.Kind == "worker_fault" || ev.Kind == "ingress_refused" {
			return false, fmt.Errorf("%s: %w", ev.Kind, ev.Err)
		}
		if ev.Kind == "admitted" {
			if ev.RequestID != c.Binding.Identity.RequestID {
				return false, errors.New("ingress association changed")
			}
			return true, nil
		}
		return false, nil
	})
}
func cleanup(q *wire.Coordinator, slots []*slot, r *Report) {
	q.StopDispatch()
	until := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(until) {
		_ = q.Poll()
		all := true
		for _, s := range slots {
			if s.obs.Reaped {
				continue
			}
			select {
			case w := <-s.wait:
				s.obs.Reaped = w.reaped
				if !w.reaped {
					r.UnsafeStop = true
				}
				if w.err != nil {
					s.obs.Error = w.err.Error()
					if errors.Is(w.err, lifecycle.ErrCoordination) {
						r.UnsafeStop = true
					}
				}
			default:
				all = false
			}
		}
		if all && q.Quiescent() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	for _, s := range slots {
		if s.permit != nil {
			s.permit.Hold()
		}
		if !s.obs.Reaped || s.lifecycleUnsafe || !q.Quiescent() || s.lease != nil || s.permit != nil {
			r.UnsafeStop = true
		}
		r.Workers = append(r.Workers, s.obs)
	}
}
func readReady(s *slot, job string) (int, error) {
	p := filepath.Join(s.dir, job, "ready")
	fi, e := os.Lstat(p)
	if e != nil {
		return 0, e
	}
	if fi.Mode().IsRegular() && fi.Size() == 0 {
		// O_EXCL creates the marker before its bounded single write.
		// An empty marker is not readiness: keep waiting within the barrier deadline.
		return 0, os.ErrNotExist
	}
	if !fi.Mode().IsRegular() || fi.Size() > 128 {
		return 0, errors.New("invalid child ready receipt")
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return 0, e
	}
	pid, e := strconv.Atoi(strings.TrimSpace(string(b)))
	if e != nil || pid < 2 || pid == s.obs.PID || pid == os.Getpid() {
		return 0, errors.New("invalid child PID")
	}
	if e = observeMember(pid); e != nil {
		return 0, e
	}
	return pid, nil
}
func mark(path string) error {
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	_, e = f.WriteString("ready\n")
	return errors.Join(e, f.Close())
}
func release(s *slot, job string) error { return mark(filepath.Join(s.dir, job, "release")) }
func waitBarrier(ctx context.Context, slots []*slot, phase string, holdAll, holdSecond bool) (bool, error) {
	if len(slots) < 1 || len(slots) > 2 {
		return false, errors.New("unexpected active barrier count")
	}
	discovered := make([]int, len(slots))
	for {
		for i, s := range slots {
			if discovered[i] != 0 {
				continue
			}
			job := s.obs.SearchJob
			if phase == "replay" {
				job = s.obs.ReplayJob
			}
			p, e := readReady(s, job)
			if e == nil {
				discovered[i] = p
			}
			if e != nil && !errors.Is(e, os.ErrNotExist) {
				return false, e
			}
		}
		allReady := true
		for _, pid := range discovered {
			if pid == 0 {
				allReady = false
			}
		}
		if allReady {
			if len(discovered) == 2 && (discovered[0] == discovered[1] || discovered[0] == slots[1].obs.PID || discovered[1] == slots[0].obs.PID) {
				return false, errors.New("distinct child identity not established")
			}
			for i, p := range discovered {
				if p == slots[i].obs.PID {
					return false, errors.New("child and worker identity collision")
				}
				if e := observeMember(p); e != nil {
					return false, e
				}
				if phase == "search" {
					slots[i].obs.SearchChild = p
				} else {
					slots[i].obs.ReplayChild = p
				}
			}
			for i, s := range slots {
				if holdAll || holdSecond && i == 1 {
					continue
				}
				job := s.obs.SearchJob
				if phase == "replay" {
					job = s.obs.ReplayJob
				}
				if e := release(s, job); e != nil {
					return false, e
				}
			}
			return len(discovered) == 2, nil
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
}
func finishPermit(s *slot) error {
	if s.permit == nil {
		return errors.New("missing stage capacity reservation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_, e := s.permit.Finish(ctx)
	if e == nil {
		s.permit = nil
	}
	return e
}

// The current operation's physical write must be observed by the queue
// owner before a cancel write is eligible. A child ready marker is not
// that physical IPC completion. Use only the already-bounded search barrier
// context; no hidden second write, renewed cutoff or wait-budget increase.
// With the controlled cancel children held at their barriers, any other
// event before the two job-write receipts is a refusal, not a lost result.
type pendingSearchWrites map[string]*slot

func expectSearchWrites(slots []*slot) (pendingSearchWrites, error) {
	expected := make(pendingSearchWrites, len(slots))
	for _, s := range slots {
		if s == nil || s.caseData == nil || s.obs.ID == "" || s.obs.SearchJob == "" || expected[s.obs.ID] != nil {
			return nil, errors.New("invalid expected search write")
		}
		expected[s.obs.ID] = s
	}
	if len(expected) == 0 {
		return nil, errors.New("no expected search writes")
	}
	return expected, nil
}

func (expected pendingSearchWrites) observe(ev wire.QueueEvent) (bool, error) {
	s := expected[ev.WorkerID]
	if s == nil || ev.Kind != "write_complete" || ev.RequestID != s.caseData.Binding.Identity.RequestID ||
		ev.JobID != s.obs.SearchJob || ev.Err != nil || ev.Candidate.Kind() != "" || ev.ObservedOutcome != "" {
		return false, errors.New("not an exact expected search write completion")
	}
	delete(expected, ev.WorkerID)
	return len(expected) == 0, nil
}

func awaitSearchWrites(ctx context.Context, q *wire.Coordinator, slots []*slot) error {
	expected, err := expectSearchWrites(slots)
	if err != nil {
		return err
	}
	if err = poll(ctx, q, func(ev wire.QueueEvent) (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		return expected.observe(ev)
	}); err != nil {
		return err
	}
	return ctx.Err()
}

// A positive direct-child stop is not necessarily a successful tool exit.
// Only a matched, actual cancelled_done with the observed cancelled outcome
// permits the controlled signalled cancellation receipt; other stops still
// require a normal successful child exit. Resource/pipe/signal faults never
// establish a releasable stage. All receipts still require outer ownership
// and actual group cleanup; none implies safe group admission.
func checkCleanup(s *slot, phase string, ev wire.QueueEvent, pid int) error {
	job := ev.JobID
	if s == nil || pid <= 1 || job == "" || ev.WorkerID != s.obs.ID || ev.Err != nil ||
		(ev.Kind != "done" && ev.Kind != "unsafe_done" && ev.Kind != "late_done" && ev.Kind != "cancelled_done") ||
		s.caseData == nil || ev.RequestID != s.caseData.Binding.Identity.RequestID ||
		!((phase == "search" && job == s.obs.SearchJob && pid == s.obs.SearchChild) ||
			(phase == "replay" && job == s.obs.ReplayJob && pid == s.obs.ReplayChild)) {
		return errors.New("child cleanup not bound to current worker and job")
	}
	p := filepath.Join(s.dir, job, "child-cleanup.json")
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() || st.Size() < 1 || st.Size() > 4096 {
		return errors.New("missing bounded child cleanup record")
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return e
	}
	var rec struct {
		PID                int           `json:"pid"`
		Done               bool          `json:"done"`
		Reaped             bool          `json:"reaped"`
		DirectChild        string        `json:"direct_child"`
		OuterCheckRequired bool          `json:"outer_check_required"`
		Reason             string        `json:"reason"`
		ExitCode           *int          `json:"exit_code"`
		SignalError        *string       `json:"signal_error"`
		StdoutEOF          bool          `json:"stdout_eof"`
		StderrEOF          bool          `json:"stderr_eof"`
		OutputOverflow     *bool         `json:"output_overflow"`
		MonitoringKnown    bool          `json:"monitoring_known"`
		PeakRSSBytes       *uint64       `json:"peak_rss_bytes"`
		Samples            uint64        `json:"samples"`
		UnknownSamples     *uint64       `json:"unknown_samples"`
		MaxIntervalNS      time.Duration `json:"max_interval_ns"`
		LifecycleRequired  bool          `json:"lifecycle_required"`
		LifecycleLaunch    bool          `json:"lifecycle_launch"`
		LifecycleReap      bool          `json:"lifecycle_reap"`
		LifecycleError     *string       `json:"lifecycle_error"`
	}
	if e = json.Unmarshal(b, &rec); e != nil || rec.PID != pid || !rec.Done || !rec.Reaped ||
		rec.DirectChild != "complete" || !rec.OuterCheckRequired || rec.ExitCode == nil ||
		rec.SignalError == nil || *rec.SignalError != "" || !rec.StdoutEOF || !rec.StderrEOF ||
		rec.OutputOverflow == nil || *rec.OutputOverflow || !rec.MonitoringKnown ||
		!rec.LifecycleRequired || !rec.LifecycleLaunch || !rec.LifecycleReap ||
		rec.LifecycleError == nil || *rec.LifecycleError != "" ||
		rec.PeakRSSBytes == nil || *rec.PeakRSSBytes > 256<<20 || rec.Samples == 0 ||
		rec.UnknownSamples == nil || *rec.UnknownSamples != 0 || rec.MaxIntervalNS <= 0 || rec.MaxIntervalNS > runner.MaxMonitorInterval {
		return errors.New("direct child cleanup not positively established")
	}
	if ev.Kind == "cancelled_done" {
		if ev.ObservedOutcome == "cancelled" && ev.Candidate.Kind() == "" &&
			*rec.PeakRSSBytes > 0 &&
			(rec.Reason == "context_cutoff" || rec.Reason == "cancelled") && *rec.ExitCode == -1 {
			return nil
		}
		return errors.New("matched actual cancelled direct child stop not established")
	}
	if rec.Reason != "exited" || *rec.ExitCode != 0 {
		return errors.New("successful direct child exit or matched cancelled stop required")
	}
	return nil
}
func run(ctx context.Context, c Config, r *Report) (retErr error) {
	if !IsScenario(c.Scenario) || c.Directory != filepath.Clean(c.Directory) || !filepath.IsAbs(c.Directory) {
		return errors.New("unsupported diagnostic configuration")
	}
	if e := requireCoordinatorGroup(); e != nil {
		return e
	}
	h, e := DigestExecutable(c.Executable)
	if e != nil || h != c.ExecutableSHA256 {
		return errors.New("same executable digest mismatch")
	}
	var outputs [2]*os.File
	for i := range outputs {
		f, e := diagnosticcaller.OpenResultWriter(i)
		if e != nil {
			return e
		}
		outputs[i] = f
		defer f.Close()
	}
	suite, e := diagnosticfixture.Load(c.Catalog)
	if e != nil {
		return e
	}
	origin := time.Now()
	ctx, cancel := context.WithDeadline(ctx, origin.Add(30*time.Second))
	defer cancel()
	q, e := wire.NewCoordinator(wire.ProducerClockAt(origin), suite.Batch, suite.Validator)
	if e != nil {
		return e
	}
	owner, e := diagnosticfixture.OpenPublication(ctx, c.Directory, publication.ClockAt(origin), suite)
	if e != nil {
		return e
	}
	defer func() { retErr = errors.Join(retErr, owner.Close()) }()
	slots := []*slot{}
	defer func() { r.Offered = len(q.Observations()); cleanup(q, slots, r) }()
	if len(suite.Cases) != 2 {
		return errors.New("exactly two diagnostic cases required")
	}
	for _, cse := range suite.Cases {
		if e = owner.Start(ctx, cse, 0); e != nil {
			return e
		}
	}
	for i, id := range []string{"worker1", "worker2"} {
		mode := "barrier"
		if i == 0 {
			mode = faultMode(c.Scenario)
		}
		dirPermit, e := owner.Budget().Reserve(ctx, local.Allocation{Directories: 1})
		if e != nil {
			return e
		}
		s, e := startWorker(ctx, c, q, suite.Capability, id, mode)
		_, settleErr := dirPermit.Finish(ctx)
		e = errors.Join(e, settleErr)
		if s != nil {
			s.result = outputs[i]
			slots = append(slots, s)
		}
		if e != nil {
			return e
		}
	}
	hello := map[string]bool{}
	e = poll(ctx, q, func(ev wire.QueueEvent) (bool, error) {
		if ev.Kind == "worker_fault" {
			for _, s := range slots {
				if s.obs.ID == ev.WorkerID {
					s.obs.Fault = true
					s.obs.HelloEvent = ev.Kind
					if ev.Err != nil {
						s.obs.HelloError = ev.Err.Error()
					}
				}
			}
			r.UnsafeStop = true
			return false, fmt.Errorf("worker hello: %w", ev.Err)
		}
		if ev.Kind == "hello" {
			hello[ev.WorkerID] = true
			for _, s := range slots {
				if s.obs.ID == ev.WorkerID {
					s.obs.HelloAccepted = true
					s.obs.HelloEvent = ev.Kind
				}
			}
		}
		return len(hello) == 2, nil
	})
	if e != nil {
		if c.Scenario == "wrong-identity" && slots[0].obs.Fault && !slots[0].obs.HelloAccepted && errors.Is(e, wire.ErrWorkerBinding) {
			return reconcile(suite, q, slots, r)
		}
		return e
	}
	if c.Scenario == "wrong-identity" {
		return errors.New("wrong HELLO was admitted")
	}
	if slots[0].obs.PID == slots[1].obs.PID {
		return errors.New("worker PID collision")
	}
	for i, cse := range suite.Cases {
		slots[i].caseData = cse
		if e = admit(ctx, q, cse); e != nil {
			return e
		}
	}
	if q.Waiting() != 2 {
		return errors.New("expected two filled waiting slots")
	}
	if _, ok := suite.Batch.Offer("diagnostic_declined"); ok {
		rfd, wfd, err := os.Pipe()
		if err != nil {
			return err
		}
		// Capacity refusal precedes physical read/identity assimilation.
		// The distinct third offered row remains visible to reconciliation.
		binding := suite.Cases[0].Binding
		binding.Identity.RequestID = "diagnostic_declined"
		binding.Identity.CandidateID = "diagnostic_declined_candidate"
		err = q.BeginIngress(wire.NewFrameReader(rfd), binding)
		rfd.Close()
		wfd.Close()
		if !errors.Is(err, wire.ErrQueueFull) {
			return errors.New("full queue did not refuse actual third ingress")
		}
		if e = q.Decline("diagnostic_declined"); e != nil {
			return e
		}
		r.QueueFull = true
		r.Declined = true
	}
	for _, s := range slots {
		tpl, lease, e := owner.SearchTemplate(ctx, s.caseData, s.dir)
		if e != nil {
			return e
		}
		s.lease = lease
		s.permit, e = owner.ReserveJob(ctx)
		if e != nil {
			return e
		}
		s.obs.SearchJob, e = q.Dispatch(s.obs.ID, core.Search, tpl)
		if e != nil {
			return e
		}
	}
	bctx, bcancel := context.WithTimeout(ctx, 4*time.Second)
	if c.Scenario == "cancel" {
		e = awaitSearchWrites(bctx, q, slots)
		if e != nil {
			bcancel()
			r.UnsafeStop = true
			return e
		}
	}
	r.SearchOverlap, e = waitBarrier(bctx, slots, "search", c.Scenario == "kill-coordinator" || c.Scenario == "cancel", false)
	if e == nil && c.Scenario == "cancel" {
		e = bctx.Err()
	}
	bcancel()
	if e != nil {
		return e
	}
	if c.Scenario == "kill-coordinator" {
		if e = mark(filepath.Join(c.Directory, "coordinator-ready")); e != nil {
			return e
		}
		<-ctx.Done()
		return ctx.Err()
	}
	if c.Scenario == "cancel" {
		if e = q.Cancel(slots[0].obs.ID, "cancelled"); e != nil {
			r.UnsafeStop = true
			return e
		}
		// Only the healthy sibling is released. The cancelled child
		// remains held, ensuring a real matched cancel-driven stop,
		// never a successful child that merely raced the cancel frame.
		if e = release(slots[1], slots[1].obs.SearchJob); e != nil {
			return e
		}
	}
	if e = collect(ctx, c, q, owner, slots, r, "search"); e != nil {
		return e
	}
	if r.UnsafeStop || c.Scenario == "cancel" {
		return reconcile(suite, q, slots, r)
	}
	replaySlots := []*slot{}
	for _, s := range slots {
		if !s.obs.SearchDone {
			continue
		}
		replaySlots = append(replaySlots, s)
		tpl, e := s.caseData.ReplayTemplate(s.search, s.obs.ID, s.obs.SearchJob)
		if e != nil {
			return e
		}
		s.permit, e = owner.ReserveJob(ctx)
		if e != nil {
			return e
		}
		s.obs.ReplayJob, e = q.Dispatch(s.obs.ID, core.Replay, tpl)
		if e != nil {
			return e
		}
	}
	bctx, bcancel = context.WithTimeout(ctx, 4*time.Second)
	r.ReplayOverlap, e = waitBarrier(bctx, replaySlots, "replay", false, c.Scenario == "post-publish-kill")
	bcancel()
	if e != nil {
		return e
	}
	if e = collect(ctx, c, q, owner, replaySlots, r, "replay"); e != nil {
		return e
	}
	if !r.UnsafeStop && c.Scenario == "normal" && r.DurableComplete != 2 {
		return errors.New("diagnostic publications missing")
	}
	return reconcile(suite, q, slots, r)
}

// recordStage retains the actual queue observation, independently of the
// worker's eventual exit error. A reported candidate is usable only after
// current checked transport and positive direct-child cleanup.
func recordStage(s *slot, phase string, ev wire.QueueEvent) (string, error) {
	var event, eventError string
	outcome := ev.ObservedOutcome
	event = ev.Kind
	if ev.Err != nil {
		eventError = ev.Err.Error()
	}
	if ev.Candidate.Kind() != "" {
		b, err := ev.Candidate.JSON()
		if err != nil {
			return "", err
		}
		var body struct {
			Outcome string `json:"outcome"`
		}
		if err = json.Unmarshal(b, &body); err != nil || body.Outcome == "" || (outcome != "" && outcome != body.Outcome) {
			return "", errors.New("missing current worker outcome")
		}
		outcome = body.Outcome
	}
	if phase == "search" {
		s.obs.SearchEvent, s.obs.SearchError, s.obs.SearchOutcome = event, eventError, outcome
	} else {
		s.obs.ReplayEvent, s.obs.ReplayError, s.obs.ReplayOutcome = event, eventError, outcome
	}
	return outcome, nil
}

func releaseLease(ctx context.Context, s *slot) error {
	if s.lease == nil {
		return nil
	}
	if err := s.lease.Release(ctx); err != nil {
		return err
	}
	s.lease = nil
	return nil
}

// Called only after a matching completed stage and positive direct-child
// cleanup. Storage reservation finish is an independent physical inventory;
// the reader lease cannot be dropped while the search may still consume it.
// Release of the wire slot follows both obligations, never vice versa.
func settleStage(ctx context.Context, s *slot, phase string) error {
	if phase == "search" && s.lease == nil {
		return errors.New("missing search reader lease")
	}
	if err := finishPermit(s); err != nil {
		return err
	}
	if phase == "search" {
		s.obs.SearchPermitSettled = true
		if err := releaseLease(ctx, s); err != nil {
			return err
		}
		s.obs.SearchLeaseReleased = true
	}
	return nil
}

func releaseStage(q *wire.Coordinator, s *slot, phase string, finish bool) error {
	if err := q.ReleaseStage(s.obs.ID, true, finish); err != nil {
		return err
	}
	if phase == "search" {
		s.obs.SearchSlotReleased = true
	}
	return nil
}

func controlledNegative(scenario string, s *slot, phase, outcome string) bool {
	return phase == "search" && s.obs.ID == "worker1" &&
		(scenario == "bounded_no_bug" && outcome == "bounded_no_bug" || scenario == "tool_failure" && outcome == "tool_failure")
}

func collect(ctx context.Context, c Config, q *wire.Coordinator, owner *diagnosticfixture.Owner, slots []*slot, r *Report, phase string) error {
	seen := map[string]bool{}
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	// Actual stage deadline stays in the wire queue. This independent trial
	// bound refuses unsafe continuation earlier on hung fixture processes.
	trial := time.Now().Add(6 * time.Second)
	var faultAt time.Time
	for len(seen) < len(slots) {
		for _, ev := range q.Poll() {
			if ev.Kind == "write_complete" || ev.Kind == "hello" {
				continue
			}
			var s *slot
			idx := -1
			for i, w := range slots {
				if w.obs.ID == ev.WorkerID {
					s = w
					idx = i
					break
				}
			}
			if s == nil {
				continue
			}
			switch ev.Kind {
			case "worker_fault":
				if _, err := recordStage(s, phase, ev); err != nil {
					return err
				}
				s.obs.Fault = true
				seen[s.obs.ID] = true
				r.UnsafeStop = true
				if faultAt.IsZero() {
					faultAt = time.Now()
				}
			case "done", "unsafe_done", "cancelled_done", "late_done":
				if seen[s.obs.ID] {
					return errors.New("duplicate stage completion")
				}
				seen[s.obs.ID] = true
				pid := s.obs.SearchChild
				if phase == "replay" {
					pid = s.obs.ReplayChild
				}
				outcome, err := recordStage(s, phase, ev)
				if err != nil {
					return err
				}
				good := checkCleanup(s, phase, ev, pid) == nil
				if phase == "search" {
					s.obs.SearchCleanup = good
				} else {
					s.obs.ReplayCleanup = good
				}
				if good {
					if e := settleStage(ctx, s, phase); e != nil {
						r.UnsafeStop = true
						return e
					}
				} else {
					r.UnsafeStop = true
					if s.permit != nil {
						s.permit.Hold()
					}
				}
				if ev.Kind != "done" || ev.Candidate.Kind() == "" || !good {
					s.obs.UnsafeDone = true
					r.UnsafeStop = true
					if faultAt.IsZero() {
						faultAt = time.Now()
					}
					if good {
						if e := releaseStage(q, s, phase, true); e != nil {
							return e
						}
					}
					continue
				}
				if controlledNegative(c.Scenario, s, phase, outcome) {
					if s.result == nil {
						return errors.New("missing negative result writer")
					}
					out, e := owner.PublishNegative(ctx, s.caseData, wire.NoConclusionReason(outcome), wire.NewDeadlineWriter(s.result))
					s.result.Close()
					if e != nil || !out.ACKObserved || out.Delivery != "complete" || out.MetadataErr != nil {
						return errors.Join(e, out.MetadataErr, errors.New("controlled negative handoff unacknowledged"))
					}
					s.published, s.negative = out, true
					r.DurableNegative++
					if e = releaseStage(q, s, phase, true); e != nil {
						return e
					}
					continue
				}
				if phase == "search" {
					if outcome != "proposal" {
						return errors.New("unexpected search outcome")
					}
					s.search = ev.Candidate
					s.obs.SearchDone = true
					if e := releaseStage(q, s, phase, false); e != nil {
						return e
					}
				} else {
					s.replay = ev.Candidate
					s.obs.ReplayDone = true
					f := s.result
					if f == nil {
						return errors.New("missing actual independently owned result writer")
					}
					w := wire.NewDeadlineWriter(f)
					var unblock func() error
					var e error
					if c.Scenario == "store-failure" && idx == 0 {
						unblock, e = owner.BlockWrites(ctx)
						if e != nil {
							f.Close()
							return e
						}
					}
					out, e := owner.PublishObserved(ctx, s.caseData, s.search, s.replay, s.dir, s.obs.ID, s.obs.SearchJob, s.dir, s.obs.ID, s.obs.ReplayJob, w)
					if unblock != nil {
						unblocked := unblock()
						f.Close()
						if unblocked != nil || !errors.Is(e, publication.ErrUnacknowledged) || out.ACKObserved || out.Delivery != "" {
							return errors.New("competing DB write did not yield required unacknowledged refusal")
						}
						r.StoreRefused = true
						r.UnsafeStop = true
						if e = releaseStage(q, s, phase, true); e != nil {
							return e
						}
						continue
					}
					s.published = out
					f.Close()
					if e != nil {
						return e
					}
					if !out.ACKObserved || out.Delivery != "complete" {
						return errors.New("durable handoff unacknowledged")
					}
					r.DurableComplete++
					if e = releaseStage(q, s, phase, true); e != nil {
						return e
					}
					if c.Scenario == "post-publish-kill" && idx == 0 {
						if e = mark(filepath.Join(c.Directory, "coordinator-ready")); e != nil {
							return e
						}
						<-ctx.Done()
						return ctx.Err()
					}
				}
			}
		}
		if (!faultAt.IsZero() && time.Since(faultAt) > 1200*time.Millisecond) || time.Now().After(trial) {
			r.UnsafeStop = true
			for _, s := range slots {
				if !seen[s.obs.ID] {
					if _, err := recordStage(s, phase, wire.QueueEvent{Kind: "trial_cutoff"}); err != nil {
						return err
					}
				}
			}
			break
		}
		select {
		case <-ctx.Done():
			r.UnsafeStop = true
			return ctx.Err()
		case <-ticker.C:
		}
	}
	return nil
}
func reconcile(suite *diagnosticfixture.Suite, q *wire.Coordinator, slots []*slot, r *Report) error {
	rows := q.Observations()
	r.Offered = len(rows)
	for i := range rows {
		for _, s := range slots {
			if s.caseData != nil && s.caseData.Binding.Identity.RequestID == rows[i].RequestID && s.published.ACKObserved && s.published.Delivery == "complete" {
				rows[i].Disposition = core.Terminal
				rows[i].Handoff = "complete"
				if s.negative {
					rows[i].ProducerStatus = "NO_CONCLUSION"
				} else {
					ready := core.Micros(s.published.ReadyUS)
					rows[i].Ready = &ready
					rows[i].ProducerStatus = "MISMATCH_CONFIRMED"
				}
			}
		}
	}
	summary, e := suite.Batch.Reconcile(rows)
	r.Eligible = summary.DeliveredEligible
	return e
}
func Run(ctx context.Context, c Config) (Report, error) {
	r := Report{Scenario: c.Scenario, CoordinatorPID: os.Getpid()}
	e := run(ctx, c, &r)
	if e != nil {
		r.Error = e.Error()
	}
	return r, e
}
func WriteReport(r Report) error { return json.NewEncoder(os.Stdout).Encode(r) }
