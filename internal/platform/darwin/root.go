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
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/lifecycle"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// RootRunner owns at most one outer group. It cannot be reused after an
// unresolved cleanup. It is not a scoped worker cancellation mechanism.
type RootRunner struct {
	profiles map[string]runner.Profile
	mu       sync.Mutex
	active   bool
	pressure func() HostPressure // nil only for isolated lower process primitives
}

var _ runner.Runner = (*RootRunner)(nil)

// Charge historical measurements independently of whether a complete current
// observation succeeds. They must not be incorporated into PeakRSSBytes.
func recordExitEvidence(m *runner.Monitoring, sample groupSample) {
	m.ObservedPartialRSSMax = max(m.ObservedPartialRSSMax, sample.observedPartialRSS)
	if sample.exiting != 0 || sample.priorExiting != 0 {
		m.ExitingSamples++
		m.PeakExitRSSBytes = max(m.PeakExitRSSBytes, sample.exitRSS, sample.priorExitRSS)
		mixed := sample.priorExitMixedRSS
		if sample.exiting != 0 {
			mixed = max(mixed, sample.rss)
		}
		m.PeakExitMixedRSSBytes = max(m.PeakExitMixedRSSBytes, mixed)
		m.MaxExitSnapshotAge = max(m.MaxExitSnapshotAge, sample.maxExitAge)
	}
}

// Only a complete current group observation can be known. An exiting
// non-zombie is not eligible for zero RSS or completion.
func currentGroupObservation(sample groupSample, groupErr error) error {
	if groupErr == nil && sample.exiting != 0 {
		return errors.New("historical exit RSS observed; current group RSS unresolved")
	}
	return groupErr
}

// NewRoot qualifies the lower process primitives independently of host
// admission. Normal composition must use NewAdmittedRoot, not this fixture
// boundary.
func NewRoot(profiles map[string]runner.Profile) (*RootRunner, error) {
	return newRoot(profiles, 0, nil)
}

// InitialTreeRSSLimit is the reviewed initial Mac profile's monitored tree
// stop threshold, NOT a hard process-memory limit. A larger value requires
// profile review rather than silently expanding this target.
const InitialTreeRSSLimit = 3 << 30

// NewAdmittedRoot configures the outer caller's aggregate monitored stop
// threshold and required native host-pressure observations. Each configured
// profile must be bounded by the target. Actual pressure is checked at Start,
// never inferred from construction or a previous Mac receipt.
func NewAdmittedRoot(profiles map[string]runner.Profile, aggregateRSS uint64) (*RootRunner, error) {
	return newRoot(profiles, aggregateRSS, ObserveHostPressure)
}

// The observer parameter is intentionally unexported: tests may exercise
// real process stop/cleanup with controlled pressure transitions, but normal
// configured admission always supplies the actual native observer.
func newRoot(profiles map[string]runner.Profile, aggregateRSS uint64, observer func() HostPressure) (*RootRunner, error) {
	if len(profiles) == 0 || (observer != nil && (aggregateRSS == 0 || aggregateRSS > InitialTreeRSSLimit)) {
		return nil, fmt.Errorf("runner: invalid outer monitored resource profile")
	}
	owned := make(map[string]runner.Profile, len(profiles))
	for name, profile := range profiles {
		if name == "" {
			return nil, fmt.Errorf("runner: empty profile identity")
		}
		if err := profile.Validate(); err != nil {
			return nil, err
		}
		if observer != nil && profile.MaxRSSBytes > aggregateRSS {
			return nil, fmt.Errorf("runner: profile exceeds outer monitored RSS threshold")
		}
		owned[name] = profile.Owned()
	}
	if err := probe(); err != nil {
		return nil, fmt.Errorf("runner: native observation unavailable: %w", err)
	}
	return &RootRunner{profiles: owned, pressure: observer}, nil
}

func (r *RootRunner) checkPressure() error {
	if r.pressure == nil {
		return nil
	}
	p := r.pressure()
	if !p.Known || !p.Normal {
		return fmt.Errorf("runner: host pressure not qualified: %s", p.Diagnostic)
	}
	return nil
}

func (r *RootRunner) samplePressure(m *runner.PressureMonitoring) string {
	if r.pressure == nil {
		return ""
	}
	m.Samples++
	p := r.pressure()
	reason := ""
	if !p.Known {
		m.UnknownSamples++
		reason = "host_pressure_unknown"
	} else if !p.Normal {
		m.NonNormalSamples++
		reason = "host_pressure_abnormal"
	}
	if reason != "" {
		m.LastDiagnostic = p.Diagnostic
		if m.LastDiagnostic == "" {
			m.LastDiagnostic = reason
		}
	}
	m.AllNormal = m.UnknownSamples == 0 && m.NonNormalSamples == 0
	return reason
}

func (r *RootRunner) Start(ctx context.Context, profileID string) (runner.Handle, error) {
	return r.startProfile(ctx, profileID, nil, false, nil)
}

// StartCoordinated is restricted to trusted cooperative participants.
func (r *RootRunner) StartCoordinated(ctx context.Context, profileID string) (runner.Handle, error) {
	return r.startProfile(ctx, profileID, nil, true, nil)
}

// StartWithResultPipes is the trusted assembled diagnostic caller's
// one-owner transfer of at most two actual caller-created result pipe
// write ends (child FDs 3 and 4). The caller retains and closes its copies
// after Start returns, even on failure. Existing stdout/err bounded capture,
// native group supervision and actual pressure admission remain unchanged.
// These are not arbitrary inherited descriptors or a request-controlled path.
func (r *RootRunner) StartWithResultPipes(ctx context.Context, profileID string, outputs []*os.File) (runner.Handle, error) {
	if err := checkResultPipes(outputs); err != nil {
		return nil, err
	}
	return r.startProfile(ctx, profileID, append([]*os.File(nil), outputs...), true, nil)
}

// StartBrokered owns a trusted anchor and immutable direct-parented scopes.
// The owning caller's RSS is included under the unchanged aggregate cap.
func (r *RootRunner) StartBrokered(ctx context.Context, anchorProfile string, slots map[string]runner.Profile) (runner.Handle, *NativeBroker, error) {
	return r.startBrokerPolicy(ctx, anchorProfile, slots, false, 0, 0)
}

// StartQualifiedBrokered selects the revised P1 evidence contract for
// lower-component qualification. It does not connect application workers.
func (r *RootRunner) StartQualifiedBrokered(ctx context.Context, anchorProfile string, slots map[string]runner.Profile, headroom, anchorReserve uint64) (runner.Handle, *NativeBroker, error) {
	return r.startBrokerPolicy(ctx, anchorProfile, slots, true, headroom, anchorReserve)
}
func (r *RootRunner) startBrokerPolicy(ctx context.Context, anchorProfile string, slots map[string]runner.Profile, revised bool, headroom, anchorReserve uint64) (runner.Handle, *NativeBroker, error) {
	p, ok := r.profiles[anchorProfile]
	if !ok || r.pressure == nil || ctx == nil {
		return nil, nil, errors.New("broker requires configured anchor, pressure admission and bounded context")
	}
	b, err := newNativeBrokerPolicy(ctx, slots, p.MaxRSSBytes, revised, headroom, anchorReserve)
	if err != nil {
		return nil, nil, err
	}
	h, err := r.startProfile(ctx, anchorProfile, nil, false, b)
	if err != nil {
		return nil, nil, err
	}
	return h, b, nil
}

func checkResultPipes(outputs []*os.File) error {
	if len(outputs) > 2 {
		return fmt.Errorf("runner: at most two diagnostic result pipes")
	}
	var infos []os.FileInfo
	for _, output := range outputs {
		if output == nil {
			return fmt.Errorf("runner: missing result pipe")
		}
		info, err := output.Stat()
		if err != nil || info.Mode()&os.ModeNamedPipe == 0 {
			return fmt.Errorf("runner: actual result pipe required")
		}
		for _, prior := range infos {
			if os.SameFile(info, prior) {
				return fmt.Errorf("runner: duplicate result pipe")
			}
		}
		raw, err := output.SyscallConn()
		if err != nil {
			return fmt.Errorf("runner: result pipe unavailable")
		}
		valid := false
		err = raw.Control(func(fd uintptr) {
			flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, fd, syscall.F_GETFL, 0)
			valid = errno == 0 && flags&syscall.O_ACCMODE == syscall.O_WRONLY && flags&syscall.O_NONBLOCK != 0
		})
		if err != nil || !valid {
			return fmt.Errorf("runner: nonblocking result write pipe required")
		}
		infos = append(infos, info)
	}
	return nil
}

func (r *RootRunner) startProfile(ctx context.Context, profileID string, outputs []*os.File, coordinated bool, broker *NativeBroker) (runner.Handle, error) {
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
	handle, err := r.start(ctx, profile, outputs, coordinated, broker)
	if err != nil {
		if !errors.Is(err, lifecycle.ErrCoordination) {
			r.release()
		}
		return nil, err
	}
	return handle, nil
}

func (r *RootRunner) release() {
	r.mu.Lock()
	r.active = false
	r.mu.Unlock()
}

func (r *RootRunner) start(ctx context.Context, p runner.Profile, outputs []*os.File, coordinated bool, broker *NativeBroker) (_ *rootHandle, retErr error) {
	if err := r.checkPressure(); err != nil {
		return nil, err
	}
	if err := verifyProfile(ctx, p); err != nil {
		return nil, err
	}
	if err := checkResultPipes(outputs); err != nil {
		return nil, err
	}

	// Reserved composition data may only originate here. One tiny
	// private inode and directory per outer run, outside job storage.
	for _, e := range p.Environment {
		if e == lifecycle.EnvName || strings.HasPrefix(e, lifecycle.EnvName+"=") {
			return nil, fmt.Errorf("runner: reserved lifecycle environment")
		}
	}
	var gate *lifecycle.Gate
	transferred := false
	if coordinated {
		d, err := os.MkdirTemp("", "rtl-lifecycle-")
		if err != nil {
			return nil, err
		}
		gate, err = lifecycle.Create(d)
		if err != nil {
			if removeErr := os.Remove(d); removeErr != nil {
				return nil, errors.Join(err, lifecycle.ErrCoordination, removeErr)
			}
			return nil, err
		}
		defer func() {
			if !transferred {
				// Never unlink a changed capability or hide residual metadata.
				if e := gate.Close(); e != nil {
					retErr = errors.Join(retErr, lifecycle.ErrCoordination, e)
					return
				}
				if e := os.Remove(gate.Binding().Path); e != nil {
					retErr = errors.Join(retErr, lifecycle.ErrCoordination, e)
					return
				}
				if e := os.Remove(d); e != nil {
					retErr = errors.Join(retErr, lifecycle.ErrCoordination, e)
				}
			}
		}()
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
	cmd.Env = append([]string(nil), p.Environment...)
	if gate != nil {
		cmd.Env = append(cmd.Env, lifecycle.Env(gate.Binding()))
	}
	cmd.Stdout, cmd.Stderr = outWrite, errWrite
	cmd.ExtraFiles = outputs
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := ctx.Err(); err != nil {
		outRead.Close()
		outWrite.Close()
		errRead.Close()
		errWrite.Close()
		return nil, err
	}
	// Recheck actual admission immediately before atomic native creation:
	// hashing/staging verification may have consumed substantial time.
	if err := r.checkPressure(); err != nil || ctx.Err() != nil {
		outRead.Close()
		outWrite.Close()
		errRead.Close()
		errWrite.Close()
		if err != nil {
			return nil, err
		}
		return nil, ctx.Err()
	}
	if broker != nil && broker.p1 != nil {
		// Pre-spawn current caller proof, trusted anchor reserve and
		// independently normal pressure, after all staging/profile work.
		if e := broker.p1Prelaunch(); e != nil {
			outRead.Close()
			outWrite.Close()
			errRead.Close()
			errWrite.Close()
			return nil, e
		}
		if e := r.checkPressure(); e != nil || ctx.Err() != nil {
			outRead.Close()
			outWrite.Close()
			errRead.Close()
			errWrite.Close()
			if e != nil {
				return nil, e
			}
			return nil, ctx.Err()
		}
		if e := broker.p1.guard.CanAdmit(time.Now(), broker.p1Budget()); e != nil {
			outRead.Close()
			outWrite.Close()
			errRead.Close()
			errWrite.Close()
			return nil, e
		}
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
		cancel:           make(chan struct{}),
		done:             make(chan struct{}),
		pid:              cmd.Process.Pid,
		start:            start,
		pressureRequired: r.pressure != nil,
	}
	overflow := make(chan struct{}, 1)
	out := make(chan runner.Stream, 1)
	stderr := make(chan runner.Stream, 1)
	go drain(outRead, p.CaptureBytes, overflow, out)
	go drain(errRead, p.CaptureBytes, overflow, stderr)
	transferred = true
	if broker != nil {
		// Retain the actual spawned anchor even if its binding fails.
		id, obs, birthErr := bindChild(h.pid, h.pid)
		broker.init(h.pid, id, obs, birthErr)
	}
	go r.supervise(ctx, p, h, cmd, outRead, errRead, out, stderr, overflow, gate, broker)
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
	cancel           chan struct{}
	once             sync.Once
	done             chan struct{}
	report           runner.Report // publish once, before close(done)
	pid              int
	start            time.Time
	pressureRequired bool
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
			Pressure: runner.PressureMonitoring{Required: h.pressureRequired},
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
	outFile, errFile *os.File, out, stderr <-chan runner.Stream, overflow <-chan struct{}, gate *lifecycle.Gate, broker *NativeBroker) {
	defer close(h.done)
	var requests <-chan brokerRequest
	if broker != nil {
		requests = broker.requests
		defer close(broker.done)
		defer broker.closeAdmission()
	}
	defer outFile.Close()
	defer errFile.Close()
	watch := newGroupExitWatch(h.pid)
	defer watch.close()

	report := runner.Report{Cleanup: runner.Unknown, ExitCode: -1, RootPID: h.pid, Pressure: runner.PressureMonitoring{Required: r.pressure != nil}}
	report.Monitoring.LifecycleFenceRequired = gate != nil
	var termination time.Time
	var lastSample time.Time
	var termSent bool
	var killAt time.Time
	if broker != nil {
		report.Monitoring.BrokerOwned = true
		report.Monitoring.BrokerSlots = len(broker.profiles)
	}
	var outDone, errDone bool
	reason := ""
	requestStop := func(why string) {
		if broker != nil {
			broker.closeAdmission()
		}
		if termination.IsZero() {
			termination = time.Now()
			reason = why
		}
	}
	// A missed essential observation is distinct from positive process
	// cleanup. Include initial launch delay, time spent inside a sample,
	// and the age of the last observation at completion.
	markGap := func(interval time.Duration) {
		report.Monitoring.MaxInterval = max(report.Monitoring.MaxInterval, interval)
		if interval <= runner.MaxMonitorInterval {
			return
		}
		report.Monitoring.UnknownSamples++
		report.Monitoring.Known = false
		report.Monitoring.LastError = "essential sample interval missed"
		if broker != nil {
			broker.markUnsafe(errors.New(report.Monitoring.LastError))
			broker.p1Fail(errors.New(report.Monitoring.LastError))
			report.Monitoring.BrokerUnsafe = true
			if report.Monitoring.BrokerFirstError == "" {
				report.Monitoring.BrokerFirstError = report.Monitoring.LastError
			}
		}
		if report.Pressure.Required {
			report.Pressure.UnknownSamples++
			report.Pressure.AllNormal = false
			report.Pressure.LastDiagnostic = "essential pressure coverage interval missed"
		}
		requestStop("monitor_sample_late")
	}
	// Select cancellation once; avoid spinning on a permanently closed channel.
	ctxDone := ctx.Done()
	cancel := h.cancel
	ticker := time.NewTicker(min(10*time.Millisecond, p.MonitorInterval))
	defer ticker.Stop()
	gateClosed := false
	markFenceError := func(e error) {
		report.Monitoring.LifecycleFenceErrorSamples++
		report.Monitoring.UnknownSamples++
		report.Monitoring.Known = false
		report.Monitoring.LastError = e.Error()
		requestStop("lifecycle_fence_unavailable")
	}
	closeGate := func() {
		if gate == nil || gateClosed {
			return
		}
		gateClosed = true
		b := gate.Binding()
		if e := gate.Close(); e != nil {
			markFenceError(e)
			return
		}
		// Unresolved group: keep the inode. Never recursively remove.
		if report.Cleanup == runner.Complete && report.Monitoring.LifecycleFenceErrorSamples == 0 {
			if e := os.Remove(b.Path); e != nil {
				markFenceError(e)
				return
			}
			if e := os.Remove(filepath.Dir(b.Path)); e != nil {
				markFenceError(e)
			} else {
				report.Monitoring.LifecycleFenceRemoved = true
			}
		}
	}
	markBrokerError := func(err error) {
		broker.markUnsafe(err)
		broker.p1Fail(err)
		if !report.Monitoring.BrokerUnsafe {
			report.Monitoring.UnknownSamples++
		}
		report.Monitoring.BrokerUnsafe = true
		report.Monitoring.Known = false
		if err != nil {
			report.Monitoring.LastError = err.Error()
			if report.Monitoring.BrokerFirstError == "" {
				report.Monitoring.BrokerFirstError = err.Error()
			}
		}
		requestStop("broker_native_observation_unavailable")
	}
	updateBroker := func() {
		if broker == nil {
			return
		}
		report.Monitoring.BrokerLaunched = broker.launched
		report.Monitoring.BrokerReaped = broker.reaped
		if unsafe, fault, _ := broker.state(); unsafe && !report.Monitoring.BrokerUnsafe {
			markBrokerError(errors.New(fault))
		}
	}
	finish := func() {
		updateBroker()
		if broker != nil && report.Cleanup != runner.Complete {
			markBrokerError(errors.New("broker group cleanup unresolved"))
		}
		closeGate()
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
	takeSample := func() bool {
		currentTime := time.Now()
		updateBroker()
		if lastSample.IsZero() {
			markGap(currentTime.Sub(h.start))
		} else {
			markGap(currentTime.Sub(lastSample))
		}
		lastSample = currentTime
		samplingStart := time.Now()
		pressureReason := r.samplePressure(&report.Pressure)
		pressureStatus := resourceguard.PressureNormalStatus
		if pressureReason != "" {
			requestStop(pressureReason)
			if pressureReason == "host_pressure_abnormal" {
				pressureStatus = resourceguard.PressureAbnormalStatus
			} else {
				pressureStatus = resourceguard.PressureUnknownStatus
			}
			// P1 retains typed pressure status in its independent guard
			// observation below; historical path stays unchanged.
			if broker != nil && broker.p1 == nil {
				markBrokerError(errors.New(pressureReason))
			}
		}
		var releaseFence func() error
		if gate != nil {
			release, busy, e := gate.TryObserve()
			if e != nil {
				markFenceError(e)
			} else if busy {
				// One nonblocking attempt; all native evidence still required.
				report.Monitoring.LifecycleFenceBusySamples++
			} else {
				report.Monitoring.LifecycleFenceHeldSamples++
				releaseFence = release
			}
		}
		var observedExit bool
		var exitErr, groupErr error
		var sample groupSample
		var p1proof p1GroupProof
		p1Active := broker != nil && broker.p1 != nil && !report.Monitoring.BrokerUnsafe
		if p1Active {
			p1proof, groupErr = observeP1Group(h.pid, broker.owned, broker.p1.phase, broker.held, nativeP1BrokerReads())
			sample = p1proof.sample
			if groupErr == nil {
				for _, pid := range sample.brokerHeld {
					broker.held[pid] = true
				}
				if len(sample.brokerTerminals) != 0 {
					report.Monitoring.BrokerTerminalSamples++
				}
				observedExit = sample.anchorExited
			}
		} else if broker != nil && !report.Monitoring.BrokerUnsafe {
			observedExit, exitErr = observeExit(h.pid)
			if exitErr == nil && broker.held[h.pid] && !observedExit {
				exitErr = errors.New("broker anchor contradicts held exit")
			}
			if observedExit && exitErr == nil {
				broker.held[h.pid] = true
			}
			sample, groupErr = sampleBrokerGroup(h.pid, broker.owned)
			if groupErr == nil {
				terminal := make(map[int]bool, len(sample.brokerTerminals))
				for _, pid := range sample.brokerTerminals {
					terminal[pid] = true
				}
				for pid, held := range broker.held {
					if held && !terminal[pid] {
						groupErr = fmt.Errorf("broker group contradicts held terminal pid=%d", pid)
						break
					}
				}
				if groupErr == nil && exitErr == nil {
					for _, pid := range sample.brokerHeld {
						broker.held[pid] = true
					}
					if len(sample.brokerTerminals) != 0 {
						report.Monitoring.BrokerTerminalSamples++
					}
					observedExit = sample.anchorExited
				}
			}
			if exitErr != nil || groupErr != nil {
				markBrokerError(errors.Join(exitErr, groupErr))
				sample.observedPartialRSS = max(sample.observedPartialRSS, sample.rss)
			}
		} else {
			observedExit, exitErr = observeExit(h.pid)
			sample, groupErr = sampleGroupNative(h.pid, observedExit && exitErr == nil, watch)
			// A failed anchor task/BSD observation can occur just before
			// waitid's exit fact becomes available. Resolve *only* the
			// owned anchor's transition in the same sample, bounded by a
			// short wait. Non-anchor disappearance is handled only by
			// sampleGroup's bounded full-membership replacement proof.
			// Only an initial direct anchor error qualifies, never a nested
			// failure within the non-anchor replacement proof.
			memberErr, initialMemberErr := groupErr.(*memberSampleError)
			if exitErr == nil && !observedExit &&
				initialMemberErr && memberErr.pid == h.pid &&
				errors.Is(memberErr, syscall.ESRCH) {
				deadline := time.Now().Add(2 * time.Millisecond)
				for {
					nowExited, retryErr := observeExit(h.pid)
					if retryErr != nil {
						break
					}
					if nowExited {
						observedExit = true
						recordExitEvidence(&report.Monitoring, sample)
						sample, groupErr = sampleGroupNative(h.pid, true, watch)
						break
					}
					if !time.Now().Before(deadline) {
						break
					}
					time.Sleep(100 * time.Microsecond)
				}
			}
		}
		if broker != nil {
			ownerRSS, ownerErr := broker.ownerRSS()
			if ownerErr != nil {
				markBrokerError(ownerErr)
			}
			m := &report.Monitoring
			if ownerErr == nil {
				m.BrokerPeakOwnerRSS = max(m.BrokerPeakOwnerRSS, ownerRSS)
			}
			if ownerErr == nil && exitErr == nil && groupErr == nil && sample.exiting == 0 && len(sample.brokerTransitions) == 0 && !m.BrokerUnsafe {
				m.BrokerPeakTotalRSS = max(m.BrokerPeakTotalRSS, addRSS(sample.rss, ownerRSS))
			}
			// Never add per-scope maxima as though simultaneous. Charge the
			// largest actual group, historical or prior scope observation
			// together with measured caller RSS.
			partial := max(sample.rss, sample.observedPartialRSS, sample.reconciledPartialRSS, sample.priorExitMixedRSS, sample.exitRSS, sample.priorExitRSS, broker.priorScopeRSS,
				m.PeakRSSBytes, m.ObservedPartialRSSMax, m.ReconciledPartialRSSMax, m.PeakExitMixedRSSBytes)
			m.BrokerPeakPartialRSS = max(m.BrokerPeakPartialRSS, addRSS(partial, max(ownerRSS, m.BrokerPeakOwnerRSS)))
			if p1Active {
				_, pe := broker.p1Observe(p1proof, ownerRSS, pressureStatus, errors.Join(exitErr, groupErr, ownerErr))
				if pe != nil {
					groupErr = errors.Join(groupErr, pe)
					markBrokerError(pe)
				}
			}
			if m.BrokerPeakTotalRSS > p.MaxRSSBytes || m.BrokerPeakPartialRSS > p.MaxRSSBytes {
				requestStop("rss_bound")
				markBrokerError(errors.New("broker aggregate RSS with owning caller exceeds bound"))
			}
		}

		if releaseFence != nil {
			if e := releaseFence(); e != nil {
				markFenceError(e)
			}
		}
		sampleWall := time.Since(samplingStart)
		report.Monitoring.SamplingWall += sampleWall
		markGap(sampleWall)
		report.Monitoring.Samples++
		recordExitEvidence(&report.Monitoring, sample)
		if sample.eventObserved {
			report.Monitoring.ExitEventSamples++
		}
		if groupErr == nil && sample.monotonicProof {
			report.Monitoring.MonotonicProofSamples++
			report.Monitoring.MonotonicRemovedMembers += uint64(sample.monotonicRemoved)
		}
		if groupErr == nil && sample.zombies != 0 {
			report.Monitoring.ZombieSamples++
		}
		if report.Monitoring.PeakExitMixedRSSBytes > p.MaxRSSBytes ||
			report.Monitoring.ObservedPartialRSSMax > p.MaxRSSBytes {
			requestStop("rss_bound")
		}
		groupErr = currentGroupObservation(sample, groupErr)
		phaseIncomplete := p1Active && groupErr == nil && len(sample.brokerTransitions) != 0
		observationGood = exitErr == nil && groupErr == nil && !phaseIncomplete
		if phaseIncomplete {
			// Explicit revised coverage; do not claim complete RSS, and
			// do not treat the positive phase proof as an essential unknown.
			report.Monitoring.Known = false
			report.Monitoring.ObservedPartialRSSMax = max(report.Monitoring.ObservedPartialRSSMax, sample.rss)
		} else if !observationGood {
			report.Monitoring.UnknownSamples++
			report.Monitoring.LastError = fmt.Sprint(errors.Join(exitErr, groupErr))
			report.Monitoring.Known = false
			requestStop("native_observation_unavailable")
		} else {
			exited = observedExit
			current = sample
			report.Monitoring.Known = report.Monitoring.UnknownSamples == 0 && (broker == nil || broker.p1 == nil || broker.p1.receipt.ObservedPhaseSamples == 0)
			if sample.reconciledDisappearance {
				report.Monitoring.ReconciledDisappearances++
				report.Monitoring.ReconciledMembershipWaits += sample.reconciledMembershipWaits
				report.Monitoring.ReconciledPartialRSSMax = max(report.Monitoring.ReconciledPartialRSSMax, sample.reconciledPartialRSS)
			}
			if sample.rss > report.Monitoring.PeakRSSBytes {
				report.Monitoring.PeakRSSBytes = sample.rss
				report.Monitoring.PeakRSSLargestMemberBytes = sample.largestRSS
				report.Monitoring.PeakRSSMemberIDs = sample.ids
				report.Monitoring.PeakRSSLiveMembers = sample.live
			}
			if len(sample.ids) > report.Monitoring.PeakMembers {
				report.Monitoring.PeakMembers = len(sample.ids)
				report.Monitoring.PeakMemberIDs = sample.ids
			}
			if sample.rss > p.MaxRSSBytes || sample.reconciledPartialRSS > p.MaxRSSBytes {
				requestStop("rss_bound")
			}
			if exited && sample.anchorExited && sample.live != 0 {
				requestStop("descendant_after_root_exit")
			}
		}
		updateBroker()
		return observationGood && (report.Monitoring.Known || (p1Active && report.Monitoring.UnknownSamples == 0 && !broker.p1.guard.State().Unsafe)) &&
			(!report.Pressure.Required || report.Pressure.AllNormal) &&
			(broker == nil || !report.Monitoring.BrokerUnsafe)
	}
	brokerPressure := func() error {
		if pressureReason := r.samplePressure(&report.Pressure); pressureReason != "" {
			requestStop(pressureReason)
			if broker.p1 != nil {
				status := resourceguard.PressureUnknownStatus
				if pressureReason == "host_pressure_abnormal" {
					status = resourceguard.PressureAbnormalStatus
				}
				_ = broker.p1.guard.PressureVeto(status)
				broker.publishP1()
			}
			markBrokerError(errors.New(pressureReason))
			return errors.New(pressureReason)
		}
		return nil
	}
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

		updateBroker()
		if lastSample.IsZero() || time.Since(lastSample) >= p.MonitorInterval {
			takeSample()
		}

		finalEvidence := observationGood && exited && current.anchorExited && current.live == 0 &&
			outDone && errDone && report.Stdout.EOF && report.Stderr.EOF
		if finalEvidence && broker != nil {
			broker.closeAdmission()
			_, _, settled := broker.state()
			finalEvidence = len(broker.children) == 0 && len(broker.owned) == 1 && broker.launched == broker.reaped && settled
			if finalEvidence {
				// Obtain fresh group proof after admission closes and actual
				// direct-child reaps and scope reports have settled.
				takeSample()
				finalEvidence = observationGood && exited && current.anchorExited && current.live == 0 && len(current.ids) == 1 && current.ids[0] == h.pid
			}
		}
		if finalEvidence {
			// The final positive observation may have been collected earlier
			// than the last EOF notification; check its actual age before
			// allowing reuse or asserting known coverage.
			markGap(time.Since(lastSample))
			// Wait only after complete native observations and both pipes EOF.
			// All process creation stays inside the owned group by trusted-design
			// assumption; no hostile arbitrary code is admitted.
			err := cmd.Wait()
			if cmd.ProcessState != nil {
				report.Reaped = true
				report.ExitCode = cmd.ProcessState.ExitCode()
				report.Cleanup = runner.Complete
				if broker != nil {
					if e := confirmGroupAbsent(h.pid); e != nil {
						report.Cleanup = runner.Unknown
						markBrokerError(e)
					}
					if broker.p1 != nil {
						for _, file := range []*os.File{outFile, errFile} {
							if e := file.Close(); e != nil && !errors.Is(e, os.ErrClosed) {
								markBrokerError(e)
							}
						}
						if pressureReason := r.samplePressure(&report.Pressure); pressureReason != "" {
							status := resourceguard.PressureUnknownStatus
							if pressureReason == "host_pressure_abnormal" {
								status = resourceguard.PressureAbnormalStatus
							}
							_ = broker.p1.guard.PressureVeto(status)
							broker.publishP1()
						}
						if pe := broker.p1Final(report.Pressure.AllNormal); pe != nil {
							markBrokerError(pe)
						}
					}
					if (!report.Monitoring.Known && !(broker.p1 != nil && report.Monitoring.UnknownSamples == 0 && !broker.p1.guard.State().Unsafe)) || !report.Pressure.AllNormal || report.SignalError != "" || report.Monitoring.BrokerPeakTotalRSS == 0 || report.Monitoring.BrokerPeakOwnerRSS == 0 {
						markBrokerError(errors.New("broker final monitoring or signal disposition unsafe"))
					}
				}
				closeGate()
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
				if report.Cleanup == runner.Complete && (report.Monitoring.Known || (broker != nil && broker.p1 != nil && report.Monitoring.UnknownSamples == 0 && !broker.p1.guard.State().Unsafe && !broker.p1.guard.State().Frozen)) &&
					(broker == nil || !report.Monitoring.BrokerUnsafe && report.Monitoring.BrokerPeakTotalRSS <= p.MaxRSSBytes && report.Monitoring.BrokerPeakPartialRSS <= p.MaxRSSBytes) &&
					report.Monitoring.PeakRSSBytes <= p.MaxRSSBytes &&
					report.Monitoring.ReconciledPartialRSSMax <= p.MaxRSSBytes &&
					report.Monitoring.PeakExitMixedRSSBytes <= p.MaxRSSBytes &&
					report.Monitoring.ObservedPartialRSSMax <= p.MaxRSSBytes && report.SignalError == "" &&
					(!report.Pressure.Required || report.Pressure.AllNormal) {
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
		case req := <-requests:
			reaped := broker.reaped
			broker.handle(req, takeSample, brokerPressure, requestStop)
			updateBroker()
			if broker.reaped != reaped {
				observationGood = false
				// Invalidate the pre-reap sample, without resetting the
				// monitoring clock or relaxation of the original cutoff.
				takeSample()
			}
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
