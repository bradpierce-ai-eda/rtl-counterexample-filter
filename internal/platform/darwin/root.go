//go:build darwin && arm64 && cgo

// Package darwin implements the initial qualified-mechanism candidate for
// outer caller ownership of a trusted, inherited Darwin process group.
package darwin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// RootRunner owns at most one outer group. It cannot be reused after an
// unresolved cleanup. It is not a scoped worker cancellation mechanism.
type RootRunner struct {
	profiles map[string]runner.Profile
	mu       sync.Mutex
	active   bool
}

var _ runner.Runner = (*RootRunner)(nil)

func NewRoot(profiles map[string]runner.Profile) (*RootRunner, error) {
	owned := make(map[string]runner.Profile, len(profiles))
	for name, profile := range profiles {
		if name == "" {
			return nil, fmt.Errorf("runner: empty profile identity")
		}
		if err := profile.Validate(); err != nil {
			return nil, err
		}
		owned[name] = profile.Owned()
	}
	if err := probe(); err != nil {
		return nil, fmt.Errorf("runner: native observation unavailable: %w", err)
	}
	return &RootRunner{profiles: owned}, nil
}

func (r *RootRunner) Start(ctx context.Context, profileID string) (runner.Handle, error) {
	profile, ok := r.profiles[profileID]
	if !ok {
		return nil, fmt.Errorf("runner: unknown configured profile")
	}
	if _, ok := ctx.Deadline(); !ok {
		return nil, fmt.Errorf("runner: bounded context required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	if r.active {
		r.mu.Unlock()
		return nil, fmt.Errorf("runner: prior group active or cleanup unresolved")
	}
	r.active = true
	r.mu.Unlock()
	handle, err := r.start(ctx, profile)
	if err != nil {
		r.release()
		return nil, err
	}
	return handle, nil
}

func (r *RootRunner) release() {
	r.mu.Lock()
	r.active = false
	r.mu.Unlock()
}

func (r *RootRunner) start(ctx context.Context, p runner.Profile) (*rootHandle, error) {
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
	// No shell and no inherited environment. These profiles are authored
	// composition data, not validated arbitrary user commands.
	cmd := exec.Command(p.Executable, p.Args...)
	cmd.Dir = p.Directory
	cmd.Env = p.Environment
	cmd.Stdout, cmd.Stderr = outWrite, errWrite
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := ctx.Err(); err != nil {
		outRead.Close()
		outWrite.Close()
		errRead.Close()
		errWrite.Close()
		return nil, err
	}
	start := time.Now()
	err = cmd.Start()
	outWrite.Close()
	errWrite.Close()
	if err != nil {
		outRead.Close()
		errRead.Close()
		return nil, err
	}
	// From the successful atomic spawn onward the direct child is ours and
	// unreaped. Create the supervisor before allowing caller registration.
	h := &rootHandle{
		cancel: make(chan struct{}),
		done:   make(chan struct{}),
		pid:    cmd.Process.Pid,
		start:  start,
	}
	overflow := make(chan struct{}, 1)
	out := make(chan runner.Stream, 1)
	stderr := make(chan runner.Stream, 1)
	go drain(outRead, p.CaptureBytes, overflow, out)
	go drain(errRead, p.CaptureBytes, overflow, stderr)
	go r.supervise(ctx, p, h, cmd, outRead, errRead, out, stderr, overflow)
	return h, nil
}

func drain(file *os.File, bound int, overflow chan<- struct{}, result chan<- runner.Stream) {
	defer file.Close()
	stream := runner.Stream{Prefix: make([]byte, 0, min(bound, 4096))}
	var buffer [4096]byte
	for {
		n, err := file.Read(buffer[:])
		if n > 0 {
			// Saturate rather than wrap on pathological endless output.
			if uint64(n) > ^uint64(0)-stream.Bytes {
				stream.Bytes = ^uint64(0)
			} else {
				stream.Bytes += uint64(n)
			}
			keep := min(n, bound-len(stream.Prefix))
			stream.Prefix = append(stream.Prefix, buffer[:keep]...)
			if keep < n && !stream.Overflow {
				stream.Overflow = true
				select {
				case overflow <- struct{}{}:
				default:
				}
			}
		}
		if err != nil {
			stream.EOF = errors.Is(err, io.EOF)
			result <- stream
			return
		}
	}
}

type rootHandle struct {
	cancel chan struct{}
	once   sync.Once
	done   chan struct{}
	report runner.Report // publish once, before close(done)
	pid    int
	start  time.Time
}

func (h *rootHandle) Wait(ctx context.Context) runner.Report {
	// Even an already-finished report is merely an observation; the domain
	// caller must check its original acceptance cutoff independently.
	select {
	case <-h.done:
		return h.report.Owned()
	default:
	}
	select {
	case <-h.done:
		return h.report.Owned()
	case <-ctx.Done():
		h.once.Do(func() { close(h.cancel) })
		return runner.Report{
			Cleanup: runner.Unknown, Reason: "independent_wait_cutoff",
			ExitCode: -1, RootPID: h.pid, Elapsed: time.Since(h.start),
		}
	}
}

func (h *rootHandle) Cancel(ctx context.Context) runner.Report {
	h.once.Do(func() { close(h.cancel) })
	return h.Wait(ctx)
}

// The direct child remains unreaped because this supervisor is the only
// reaper. Fresh waitid and group-list anchor proof precedes every signal.
func signalOwned(pid int, signal syscall.Signal) error {
	if _, err := observeExit(pid); err != nil {
		return err
	}
	ids, err := groupIDs(pid)
	if err != nil {
		return err
	}
	for _, member := range ids {
		if member == pid {
			return syscall.Kill(-pid, signal)
		}
	}
	return fmt.Errorf("runner: unreaped anchor not in observed group")
}

// supervise never starts an extra native polling command or a reaping wait
// goroutine. Failure to establish safe cleanup permanently holds the runner.
func (r *RootRunner) supervise(ctx context.Context, p runner.Profile, h *rootHandle, cmd *exec.Cmd,
	outFile, errFile *os.File, out, stderr <-chan runner.Stream, overflow <-chan struct{}) {
	defer close(h.done)
	defer outFile.Close()
	defer errFile.Close()

	report := runner.Report{Cleanup: runner.Unknown, ExitCode: -1, RootPID: h.pid}
	var termination time.Time
	var lastSample time.Time
	var termSent bool
	var killAt time.Time
	var outDone, errDone bool
	reason := ""
	requestStop := func(why string) {
		if termination.IsZero() {
			termination = time.Now()
			reason = why
		}
	}
	// Select cancellation once; avoid spinning on a permanently closed channel.
	ctxDone := ctx.Done()
	cancel := h.cancel
	ticker := time.NewTicker(min(10*time.Millisecond, p.MonitorInterval))
	defer ticker.Stop()
	finish := func() {
		report.Done = true
		report.Elapsed = time.Since(h.start)
		report.Reason = reason
		if report.Cleanup != runner.Complete {
			if report.Reason == "" {
				report.Reason = "unresolved_cleanup"
			}
		}
		h.report = report
	}

	var exited bool
	var current groupSample
	var observationGood bool
	for {
		// First drain completed stream observations. A pipe EOF is evidence,
		// never a substitute for descendant enumeration.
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
			requestStop("output_bound")
		default:
		}
		if (outDone && !report.Stdout.EOF) || (errDone && !report.Stderr.EOF) {
			requestStop("pipe_read_failed")
		}
		if report.Stdout.Overflow || report.Stderr.Overflow {
			requestStop("output_bound")
		}
		if err := ctx.Err(); err != nil {
			requestStop("context_cutoff")
			ctxDone = nil
		}
		select {
		case <-cancel:
			requestStop("cancelled")
			cancel = nil
		default:
		}

		currentTime := time.Now()
		if lastSample.IsZero() || currentTime.Sub(lastSample) >= p.MonitorInterval {
			if !lastSample.IsZero() {
				interval := currentTime.Sub(lastSample)
				report.Monitoring.MaxInterval = max(report.Monitoring.MaxInterval, interval)
				if interval > runner.MaxMonitorInterval {
					report.Monitoring.UnknownSamples++
					report.Monitoring.LastError = "essential sample interval missed"
					requestStop("monitor_sample_late")
				}
			}
			lastSample = currentTime
			samplingStart := time.Now()
			observedExit, exitErr := observeExit(h.pid)
			sample, groupErr := sampleGroup(h.pid, observedExit && exitErr == nil)
			// A failed anchor task/BSD observation can occur just before
			// waitid's exit fact becomes available. Resolve *only* the
			// owned anchor's transition in the same sample, bounded by a
			// short wait. Never retry away a missing descendant.
			var memberErr *memberSampleError
			if exitErr == nil && !observedExit &&
				errors.As(groupErr, &memberErr) && memberErr.pid == h.pid &&
				errors.Is(memberErr, syscall.ESRCH) {
				deadline := time.Now().Add(2 * time.Millisecond)
				for {
					nowExited, retryErr := observeExit(h.pid)
					if retryErr != nil {
						break
					}
					if nowExited {
						observedExit = true
						sample, groupErr = sampleGroup(h.pid, true)
						break
					}
					if !time.Now().Before(deadline) {
						break
					}
					time.Sleep(100 * time.Microsecond)
				}
			}

			report.Monitoring.SamplingWall += time.Since(samplingStart)
			report.Monitoring.Samples++
			observationGood = exitErr == nil && groupErr == nil
			if !observationGood {
				report.Monitoring.UnknownSamples++
				report.Monitoring.LastError = fmt.Sprint(errors.Join(exitErr, groupErr))
				report.Monitoring.Known = false
				requestStop("native_observation_unavailable")
			} else {
				exited = observedExit
				current = sample
				report.Monitoring.Known = report.Monitoring.UnknownSamples == 0
				report.Monitoring.PeakRSSBytes = max(report.Monitoring.PeakRSSBytes, sample.rss)
				if len(sample.ids) > report.Monitoring.PeakMembers {
					report.Monitoring.PeakMembers = len(sample.ids)
					report.Monitoring.PeakMemberIDs = sample.ids
				}
				if sample.rss > p.MaxRSSBytes {
					requestStop("rss_bound")
				}
				if exited && sample.anchorExited && sample.live != 0 {
					requestStop("descendant_after_root_exit")
				}
			}
		}

		if observationGood && exited && current.anchorExited && current.live == 0 &&
			outDone && errDone && report.Stdout.EOF && report.Stderr.EOF {
			// Wait only after complete native observations and both pipes EOF.
			// All process creation stays inside the owned group by trusted-design
			// assumption; no hostile arbitrary code is admitted.
			err := cmd.Wait()
			if cmd.ProcessState != nil {
				report.Reaped = true
				report.ExitCode = cmd.ProcessState.ExitCode()
				report.Cleanup = runner.Complete
				if reason == "" {
					if err != nil {
						reason = "nonzero_exit"
					} else {
						reason = "exited"
					}
				}
				// Positive cleanup is independent of telemetry safety.
				// Unknown telemetry or observed RSS over-bound must
				// still hold further admission on this owner.
				if report.Monitoring.Known && report.Monitoring.PeakRSSBytes <= p.MaxRSSBytes && report.SignalError == "" {
					r.release()
				}
			} else {
				reason = "wait_reap_unresolved"
			}
			finish()
			return
		}

		if !termination.IsZero() {
			since := time.Since(termination)
			if since >= runner.CleanupAllowance || (!killAt.IsZero() && time.Since(killAt) >= runner.TerminationGrace) {
				reason += ":cleanup_unresolved"
				finish()
				return
			}
			if !termSent {
				termSent = true
				if err := signalOwned(h.pid, syscall.SIGTERM); err != nil {
					report.SignalError = err.Error()
				}
			}
			if since >= runner.TerminationGrace && killAt.IsZero() {
				killAt = time.Now()
				if err := signalOwned(h.pid, syscall.SIGKILL); err != nil {
					report.SignalError += " KILL: " + err.Error()
				}
			}
		}

		select {
		case <-ticker.C:
		case <-ctxDone:
			ctxDone = nil
			requestStop("context_cutoff")
		case <-cancel:
			cancel = nil
			requestStop("cancelled")
		case <-overflow:
			requestStop("output_bound")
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
