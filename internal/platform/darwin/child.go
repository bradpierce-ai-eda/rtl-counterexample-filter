//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/lifecycle"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// ChildRunner is a scoped direct-child supervisor in an outer group. The
// legacy constructor owns an inherited-group child directly; the broker
// constructor delegates native creation, observation, signals and reaping to
// the outer direct owner. Neither path signals a group or unrelated sibling.
// Reaping a direct child cannot certify safe group cleanup; the outer caller
// supplies that evidence.
type ChildRunner struct {
	profiles map[string]runner.Profile
	group    int
	gate     *lifecycle.Gate // independently opened, caller-owned
	broker   *NativeBroker   // outer actor is sole native lifecycle owner when set
	slot     string          // trusted, single-use broker scope/profile name
	mu       sync.Mutex
	active   bool
}

// NewChild is the unfenced scoped owner for isolated lower-component
// qualification. It does not qualify the cooperative operational lifecycle.
func NewChild(profiles map[string]runner.Profile) (*ChildRunner, error) {
	return newChild(profiles, nil)
}

// NewChildWithLifecycle requires an independently opened gate bound to
// the trusted outer group. The caller keeps it open through supervision;
// a nil gate must never silently downgrade an operational owner.
func NewChildWithLifecycle(profiles map[string]runner.Profile, gate *lifecycle.Gate) (*ChildRunner, error) {
	if gate == nil {
		return nil, fmt.Errorf("runner: operational child lifecycle gate required")
	}
	return newChild(profiles, gate)
}

func newChild(profiles map[string]runner.Profile, gate *lifecycle.Gate) (*ChildRunner, error) {
	owned := make(map[string]runner.Profile, len(profiles))
	for name, p := range profiles {
		if name == "" {
			return nil, fmt.Errorf("runner: empty child profile")
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		owned[name] = p.Owned()
	}
	if err := probe(); err != nil {
		return nil, err
	}
	group, err := syscall.Getpgid(os.Getpid())
	if err != nil || group <= 0 {
		return nil, fmt.Errorf("runner: inherited group unavailable: %v", err)
	}
	return &ChildRunner{profiles: owned, group: group, gate: gate}, nil
}

// newBrokerChild is internal to a trusted broker; no caller can attach to
// an arbitrary native PID or select an arbitrary command. The broker
// validates and reserves the profile/slot before native creation.
func newBrokerChild(p runner.Profile, group int, broker *NativeBroker, slot string) *ChildRunner {
	if broker == nil || slot == "" {
		// An invalid broker configuration is not a legacy child owner.
		return &ChildRunner{}
	}
	return &ChildRunner{
		profiles: map[string]runner.Profile{slot: p.Owned()}, group: group, broker: broker, slot: slot,
	}
}

func (r *ChildRunner) requiresLifecycle() bool {
	return r.gate != nil || r.broker != nil
}

// ChildReport deliberately has no group-cleanup claim. DirectChild applies
// only to the unreaped child created by this runner. Outer observation is
// required before broader resource/admission decisions, even on child success.
type ChildReport struct {
	P1ScopedRSSFault   bool // native actor independently recorded scoped violation
	Done               bool
	DirectChild        runner.Cleanup
	OuterCheckRequired bool
	Reason             string
	SignalError        string
	PID                int // observation only
	ExitCode           int
	Reaped             bool
	Stdout, Stderr     runner.Stream
	Monitoring         runner.Monitoring // direct-child RSS only
	// Direct-owner WNOWAIT resolved an actual typed absence/zombie or
	// a single signalling ESRCH. This is not a group proof or RSS value.
	OwnerExitReconciledSamples uint64
	P1PhaseIncompleteSamples   uint64 // not a complete lifetime RSS claim
	// Fencing coordinates launch/reap only; these fields are not native
	// process identity, current RSS or cleanup authority.
	LifecycleRequired, LifecycleLaunch, LifecycleReap bool
	LifecycleError                                    string
	Elapsed                                           time.Duration
}

func (r ChildReport) owned() ChildReport {
	report := runner.Report{Stdout: r.Stdout, Stderr: r.Stderr, Monitoring: r.Monitoring}.Owned()
	r.Stdout, r.Stderr, r.Monitoring = report.Stdout, report.Stderr, report.Monitoring
	return r
}

type ChildHandle struct {
	id                childIdentity // minted only for a direct owned child
	pid               int
	start             time.Time
	cancel, done      chan struct{}
	requiresLifecycle bool
	once              sync.Once
	report            ChildReport
}

func (h *ChildHandle) Wait(ctx context.Context) ChildReport {
	select {
	case <-h.done:
		return h.report.owned()
	default:
	}
	select {
	case <-h.done:
		return h.report.owned()
	case <-ctx.Done():
		h.once.Do(func() { close(h.cancel) })
		return ChildReport{DirectChild: runner.Unknown, OuterCheckRequired: true, Reason: "independent_wait_cutoff", PID: h.pid, ExitCode: -1, Elapsed: time.Since(h.start), LifecycleRequired: h.requiresLifecycle}
	}
}

func (h *ChildHandle) Cancel(ctx context.Context) ChildReport {
	h.once.Do(func() { close(h.cancel) })
	return h.Wait(ctx)
}

func (r *ChildRunner) release() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active = false
}

// Start checks the immutable configured profile before spawning a new direct
// child in the inherited group. A failed launch before native creation is
// distinguishable from one with unknown post-launch observation.
func (r *ChildRunner) Start(ctx context.Context, name string) (*ChildHandle, error) {
	p, ok := r.profiles[name]
	if !ok {
		return nil, fmt.Errorf("runner: unknown configured child profile")
	}
	if _, ok := ctx.Deadline(); !ok {
		return nil, fmt.Errorf("runner: bounded child context required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if r.broker != nil {
		if r.gate != nil || r.group <= 1 || r.slot == "" || name != r.slot {
			return nil, fmt.Errorf("runner: invalid broker child scope")
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
	} else {
		if r.slot != "" {
			return nil, fmt.Errorf("runner: broker child scope has no native owner")
		}
		group, err := syscall.Getpgid(os.Getpid())
		if err != nil || group != r.group {
			return nil, fmt.Errorf("runner: inherited group changed")
		}
	}
	r.mu.Lock()
	if r.active {
		r.mu.Unlock()
		return nil, fmt.Errorf("runner: direct-child owner already used or cleanup unresolved")
	}
	r.active = true
	r.mu.Unlock()
	h, err := r.start(ctx, p)
	if err != nil {
		r.release()
	}
	return h, err
}

func (r *ChildRunner) start(ctx context.Context, p runner.Profile) (*ChildHandle, error) {
	if err := verifyProfile(ctx, p); err != nil {
		return nil, err
	}
	outRead, outWrite, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	errRead, errWrite, err := os.Pipe()
	if err != nil {
		outRead.Close()
		outWrite.Close()
		return nil, err
	}
	closeReaders := func() { outRead.Close(); errRead.Close() }
	defer outWrite.Close()
	defer errWrite.Close()
	cmd := exec.Command(p.Executable, p.Args...)
	cmd.Dir, cmd.Env = p.Directory, p.Environment
	cmd.Stdout, cmd.Stderr = outWrite, errWrite
	// Legacy children inherit this process's group. Broker-owned children
	// join the existing trusted anchor group from outside it; Setpgid with
	// that exact anchor does not create a new/nested group.
	if r.broker != nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: r.group}
	}
	if err := ctx.Err(); err != nil {
		closeReaders()
		return nil, err
	}
	start := time.Now()
	var (
		started          bool
		launchErr        error
		id               childIdentity
		birthObservation childObservation
		birthErr         error
		birthWall        time.Duration
	)
	if r.broker != nil {
		// Launch returns only after the actor has either rejected creation
		// or retained the actual direct child before any other actor operation.
		res := r.broker.launch(ctx, r.slot, cmd)
		started, launchErr = res.started, res.launchErr
		id, birthObservation, birthErr, birthWall = res.id, res.observation, res.birthErr, res.birthWall
	} else {
		started, launchErr = lifecycle.Start(ctx, cmd, r.gate)
		if started {
			birthStart := time.Now()
			id, birthObservation, birthErr = bindChild(cmd.Process.Pid, r.group)
			birthWall = time.Since(birthStart)
		}
	}
	if !started {
		closeReaders()
		if launchErr == nil {
			launchErr = fmt.Errorf("runner: process was not started")
		}
		return nil, launchErr
	}
	// An unlock/validation failure after a successful spawn must return
	// an owned handle and a failed qualification, never lose the child.
	// Successful spawn immediately establishes direct-child ownership.
	// Even identity observation failure returns a live owner handle and
	// an unresolved cleanup report rather than losing a created child.
	birthEnd := time.Now()
	h := &ChildHandle{id: id, pid: cmd.Process.Pid, start: start, cancel: make(chan struct{}), done: make(chan struct{}), requiresLifecycle: r.requiresLifecycle()}
	overflow := make(chan struct{}, 1)
	out, stderr := make(chan runner.Stream, 1), make(chan runner.Stream, 1)
	outWrite.Close()
	errWrite.Close()
	go drain(outRead, p.CaptureBytes, overflow, out)
	go drain(errRead, p.CaptureBytes, overflow, stderr)
	go r.superviseChild(ctx, p, h, cmd, birthObservation, birthErr, birthWall, birthEnd.Sub(start), launchErr, outRead, errRead, out, stderr, overflow)
	return h, nil
}

func (r *ChildRunner) superviseChild(ctx context.Context, p runner.Profile, h *ChildHandle, cmd *exec.Cmd,
	birthObservation childObservation, birthErr error, birthWall, launchGap time.Duration, launchErr error,
	outFile, errFile *os.File, out, stderr <-chan runner.Stream, overflow <-chan struct{}) {
	defer func() {
		if r.broker != nil {
			// Scope completion follows actual pipe closure, performed
			// by the later-registered defers, and final report publication.
			r.broker.scopeDone(r.slot, h.report.owned())
		}
		close(h.done)
	}()
	defer func() {
		if e := outFile.Close(); e != nil && !errors.Is(e, os.ErrClosed) && r.broker != nil && r.broker.p1 != nil {
			h.report.LifecycleError += e.Error() + "; "
			h.report.Monitoring.Known = false
			h.report.Monitoring.UnknownSamples++
		}
	}()
	defer func() {
		if e := errFile.Close(); e != nil && !errors.Is(e, os.ErrClosed) && r.broker != nil && r.broker.p1 != nil {
			h.report.LifecycleError += e.Error() + "; "
			h.report.Monitoring.Known = false
			h.report.Monitoring.UnknownSamples++
		}
	}()
	report := ChildReport{PID: h.pid, ExitCode: -1, DirectChild: runner.Unknown, OuterCheckRequired: true,
		LifecycleRequired: r.requiresLifecycle(), LifecycleLaunch: r.requiresLifecycle() && launchErr == nil}
	ctxDone, cancel := ctx.Done(), h.cancel
	reason := ""
	var stopping, killAt, lastSample time.Time
	// The original job deadline and existing cleanup/grace windows
	// bound actor operations (and legacy reap fence acquisition). Use
	// the same cutoff for every operation, never restart a timer.
	operationContext := func() (context.Context, context.CancelFunc) {
		deadline, _ := ctx.Deadline()
		if !stopping.IsZero() {
			deadline = deadline.Add(runner.CleanupAllowance)
			if d := stopping.Add(runner.CleanupAllowance); d.Before(deadline) {
				deadline = d
			}
			if d := killAt.Add(runner.TerminationGrace); !killAt.IsZero() && d.Before(deadline) {
				deadline = d
			}
		}
		return context.WithDeadline(context.Background(), deadline)
	}
	stop := func(why string) {
		if stopping.IsZero() {
			stopping = time.Now()
			reason = why
			if r.broker != nil && r.broker.p1 != nil {
				holdCtx, release := operationContext()
				e := r.broker.hold(holdCtx, r.slot, cmd, h.id)
				release()
				if e != nil {
					r.broker.markUnsafe(e)
					report.LifecycleError += e.Error() + "; "
					report.Monitoring.UnknownSamples++
					report.Monitoring.Known = false
					report.Monitoring.LastError = e.Error()
				}
			}
		}
	}
	fault := func(err error) {
		report.Monitoring.UnknownSamples++
		report.Monitoring.Known = false
		report.Monitoring.LastError = err.Error()
		stop("native_child_observation_unavailable")
	}
	markGap := func(interval time.Duration) {
		report.Monitoring.MaxInterval = max(report.Monitoring.MaxInterval, interval)
		if interval > runner.MaxMonitorInterval {
			fault(fmt.Errorf("essential child sample interval missed"))
		}
	}
	// Charge all positive task reads, including the launch/birth proof and
	// reads made while authorizing a signal. If a proof subsequently fails,
	// retain its observed partial RSS and keep the whole coverage unknown.
	recordSample := func(obs childObservation, err error) {
		report.Monitoring.Samples++
		if obs.p1ScopeLimit {
			report.P1ScopedRSSFault = true
			stop("rss_bound")
		}
		if obs.transition {
			report.P1PhaseIncompleteSamples++
		}
		if err == nil && obs.exited && obs.reconciled {
			report.OwnerExitReconciledSamples++
		}
		if obs.rss > 0 {
			if err != nil {
				report.Monitoring.ObservedPartialRSSMax = max(report.Monitoring.ObservedPartialRSSMax, obs.rss)
			} else {
				if obs.rss > report.Monitoring.PeakRSSBytes {
					report.Monitoring.PeakRSSBytes = obs.rss
					report.Monitoring.PeakRSSLargestMemberBytes = obs.rss
					report.Monitoring.PeakRSSMemberIDs = []int{h.pid}
					report.Monitoring.PeakRSSLiveMembers = 1
				}
				report.Monitoring.PeakMembers = 1
			}
			if obs.rss > p.MaxRSSBytes {
				stop("rss_bound")
			}
		}
		if err != nil {
			fault(err)
		}
		// A positive terminal fact alone does not qualify a lifetime
		// with no positive live task measurement or any unknown sample.
		report.Monitoring.Known = report.Monitoring.UnknownSamples == 0 && report.Monitoring.PeakRSSBytes > 0 && report.P1PhaseIncompleteSamples == 0
	}
	coordFault := func(err error) {
		report.LifecycleError += err.Error() + "; "
		fault(err)
	}
	if launchErr != nil {
		coordFault(fmt.Errorf("direct child lifecycle launch: %w", launchErr))
	}
	markGap(launchGap)
	report.Monitoring.SamplingWall += birthWall
	markGap(birthWall)
	recordSample(birthObservation, birthErr)
	defer func() {
		report.Done = true
		report.Reason = reason
		report.Elapsed = time.Since(h.start)
		h.report = report
	}()
	var outDone, errDone, exited, termAttempted bool
	ticker := time.NewTicker(min(10*time.Millisecond, p.MonitorInterval))
	defer ticker.Stop()
	for {
		select {
		case stream := <-out:
			report.Stdout = stream
			outDone = true
			out = nil
		default:
		}
		select {
		case stream := <-stderr:
			report.Stderr = stream
			errDone = true
			stderr = nil
		default:
		}
		select {
		case <-overflow:
			stop("output_bound")
		default:
		}
		if report.Stdout.Overflow || report.Stderr.Overflow {
			stop("output_bound")
		}
		if outDone && !report.Stdout.EOF || errDone && !report.Stderr.EOF {
			stop("pipe_read_failed")
		}
		if ctx.Err() != nil {
			stop("context_cutoff")
			ctxDone = nil
		}
		select {
		case <-cancel:
			stop("cancelled")
			cancel = nil
		default:
		}
		now := time.Now()
		if lastSample.IsZero() || now.Sub(lastSample) >= p.MonitorInterval {
			if lastSample.IsZero() {
				markGap(now.Sub(h.start))
			} else {
				markGap(now.Sub(lastSample))
			}
			lastSample = now
			measurement := time.Now()
			// The direct owner can observe and reap the actual spawned child
			// even after a failed birth proof, but it can never infer current
			// live RSS or confer signal authority from that exit fact.
			var obs childObservation
			var err error
			if r.broker != nil {
				sampleCtx, release := operationContext()
				obs, err = r.broker.sample(sampleCtx, r.slot, cmd, h.id)
				release()
			} else if birthErr != nil {
				obs.exited, err = observeExit(h.pid)
			} else {
				obs, err = sampleOwnedChild(h.id)
			}
			sampleWall := time.Since(measurement)
			report.Monitoring.SamplingWall += sampleWall
			markGap(sampleWall)
			recordSample(obs, err)
			exited = obs.exited && err == nil
		}
		if exited && outDone && errDone && report.Stdout.EOF && report.Stderr.EOF {
			markGap(time.Since(lastSample))
			// The original job deadline and existing cleanup/grace windows
			// bound fence acquisition. Positive direct-owner WNOWAIT and
			// EOF precede this call. Even a denied fence must not prevent
			// reaping the actual owned child; record the unsafe transition.
			reapCtx, release := operationContext()
			var err error
			if r.broker != nil {
				err = r.broker.reap(reapCtx, r.slot, cmd)
			} else {
				err = lifecycle.Reap(reapCtx, cmd, r.gate)
			}
			release()
			coordErr := errors.Is(err, lifecycle.ErrCoordination)
			report.LifecycleReap = r.gate != nil && !coordErr
			if r.broker != nil {
				// A broker must have affirmatively completed the native
				// reap; an unprocessed/failed request cannot confer proof.
				if cmd.ProcessState == nil {
					coordErr = true
					if err == nil {
						err = fmt.Errorf("broker reap returned no process state")
					}
				}
				report.LifecycleReap = !coordErr
			}
			if coordErr {
				coordFault(fmt.Errorf("direct child lifecycle reap: %w", err))
			}
			markGap(time.Since(lastSample))
			if cmd.ProcessState != nil {
				report.Reaped = true
				report.ExitCode = cmd.ProcessState.ExitCode()
				report.DirectChild = runner.Complete
				if reason == "" {
					if err != nil {
						reason = "nonzero_exit"
					} else {
						reason = "exited"
					}
				}
				// Single-use owner: even known direct-child reaping
				// is not sufficient to permit broader reuse/admission.

			} else {
				reason = "child_reap_unresolved"
			}
			return
		}
		if !stopping.IsZero() {
			if time.Since(stopping) >= runner.CleanupAllowance || (!killAt.IsZero() && time.Since(killAt) >= runner.TerminationGrace) {
				reason += ":child_cleanup_unresolved"
				return
			}
			attemptSignal := func(sig syscall.Signal, prefix string) {
				measurement := time.Now()
				var res childSignalObservation
				if r.broker != nil {
					signalCtx, release := operationContext()
					res = r.broker.signal(signalCtx, r.slot, cmd, h.id, sig)
					release()
				} else {
					res = signalOwnedChild(h.id, sig)
				}
				elapsed := time.Since(measurement)
				report.Monitoring.SamplingWall += elapsed
				markGap(elapsed)
				recordSample(res.sample, res.sampleErr)
				if res.sampleErr == nil && res.sample.exited {
					exited = true
				}
				if res.sampleErr != nil {
					report.SignalError += prefix + res.sampleErr.Error()
				}
				if res.signalErr != nil {
					report.SignalError += prefix + res.signalErr.Error()
				}
			}
			if !exited && !termAttempted {
				termAttempted = true
				attemptSignal(syscall.SIGTERM, "")
			}
			if !exited && time.Since(stopping) >= runner.TerminationGrace && killAt.IsZero() {
				killAt = time.Now()
				attemptSignal(syscall.SIGKILL, " KILL: ")
			}
		}
		select {
		case <-ticker.C:
		case <-ctxDone:
			ctxDone = nil
			stop("context_cutoff")
		case <-cancel:
			cancel = nil
			stop("cancelled")
		case <-overflow:
			stop("output_bound")
		case stream := <-out:
			report.Stdout = stream
			outDone = true
			out = nil
		case stream := <-stderr:
			report.Stderr = stream
			errDone = true
			stderr = nil
		}
	}
}
