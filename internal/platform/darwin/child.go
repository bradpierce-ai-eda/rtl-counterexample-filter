//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// ChildRunner is the scoped direct-child owner in an *inherited* outer group.
// It never signals the group or an unrelated sibling. Reaping a direct child
// cannot certify safe group cleanup; the outer caller supplies that evidence.
type ChildRunner struct {
	profiles map[string]runner.Profile
	group    int
	mu       sync.Mutex
	active   bool
}

func NewChild(profiles map[string]runner.Profile) (*ChildRunner, error) {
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
	return &ChildRunner{profiles: owned, group: group}, nil
}

// ChildReport deliberately has no group-cleanup claim. DirectChild applies
// only to the unreaped child created by this runner. Outer observation is
// required before broader resource/admission decisions, even on child success.
type ChildReport struct {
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
	Elapsed            time.Duration
}

func (r ChildReport) owned() ChildReport {
	report := runner.Report{Stdout: r.Stdout, Stderr: r.Stderr, Monitoring: r.Monitoring}.Owned()
	r.Stdout, r.Stderr, r.Monitoring = report.Stdout, report.Stderr, report.Monitoring
	return r
}

type ChildHandle struct {
	id           childIdentity // minted only for a direct owned child
	pid          int
	start        time.Time
	cancel, done chan struct{}
	once         sync.Once
	report       ChildReport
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
		return ChildReport{DirectChild: runner.Unknown, OuterCheckRequired: true, Reason: "independent_wait_cutoff", PID: h.pid, ExitCode: -1, Elapsed: time.Since(h.start)}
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
	group, err := syscall.Getpgid(os.Getpid())
	if err != nil || group != r.group {
		return nil, fmt.Errorf("runner: inherited group changed")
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
	// SysProcAttr intentionally absent: no new/nested group.
	if err := ctx.Err(); err != nil {
		closeReaders()
		return nil, err
	}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		closeReaders()
		return nil, err
	}
	// Successful spawn immediately establishes direct-child ownership.
	// Even identity observation failure returns a live owner handle and
	// an unresolved cleanup report rather than losing a created child.
	id, birthErr := bindChild(cmd.Process.Pid, r.group)
	h := &ChildHandle{id: id, pid: cmd.Process.Pid, start: start, cancel: make(chan struct{}), done: make(chan struct{})}
	overflow := make(chan struct{}, 1)
	out, stderr := make(chan runner.Stream, 1), make(chan runner.Stream, 1)
	outWrite.Close()
	errWrite.Close()
	go drain(outRead, p.CaptureBytes, overflow, out)
	go drain(errRead, p.CaptureBytes, overflow, stderr)
	go r.superviseChild(ctx, p, h, cmd, birthErr, outRead, errRead, out, stderr, overflow)
	return h, nil
}

func (r *ChildRunner) superviseChild(ctx context.Context, p runner.Profile, h *ChildHandle, cmd *exec.Cmd,
	birthErr error, outFile, errFile *os.File, out, stderr <-chan runner.Stream, overflow <-chan struct{}) {
	defer close(h.done)
	defer outFile.Close()
	defer errFile.Close()
	report := ChildReport{PID: h.pid, ExitCode: -1, DirectChild: runner.Unknown, OuterCheckRequired: true}
	ctxDone, cancel := ctx.Done(), h.cancel
	reason := ""
	var stopping, killAt, lastSample time.Time
	stop := func(why string) {
		if stopping.IsZero() {
			stopping = time.Now()
			reason = why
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
	if birthErr != nil {
		fault(birthErr)
	}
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
			report.Monitoring.Samples++
			measurement := time.Now()
			// Direct-owner waitid remains useful after failed birth
			// observation. Never obtain signal authority from exit alone.
			observedExit, err := observeExit(h.pid)
			if err == nil {
				exited = observedExit
				if !exited && birthErr == nil {
					var rss uint64
					exited, rss, err = sampleChild(h.id)
					if err == nil {
						report.Monitoring.Known = report.Monitoring.UnknownSamples == 0
						if rss > report.Monitoring.PeakRSSBytes {
							report.Monitoring.PeakRSSBytes = rss
							report.Monitoring.PeakRSSLargestMemberBytes = rss
							report.Monitoring.PeakRSSMemberIDs = []int{h.pid}
							report.Monitoring.PeakRSSLiveMembers = 1
						}
						report.Monitoring.PeakMembers = 1
						if rss > p.MaxRSSBytes {
							stop("rss_bound")
						}
					}
				}
			}
			sampleWall := time.Since(measurement)
			report.Monitoring.SamplingWall += sampleWall
			markGap(sampleWall)
			if err != nil {
				fault(err)
				exited = false
			}
		}
		if exited && outDone && errDone && report.Stdout.EOF && report.Stderr.EOF {
			markGap(time.Since(lastSample))
			err := cmd.Wait()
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
			if !termAttempted {
				termAttempted = true
				if err := signalChild(h.id, syscall.SIGTERM); err != nil {
					report.SignalError = err.Error()
				}
			}
			if time.Since(stopping) >= runner.TerminationGrace && killAt.IsZero() {
				killAt = time.Now()
				if err := signalChild(h.id, syscall.SIGKILL); err != nil {
					report.SignalError += " KILL: " + err.Error()
				}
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
