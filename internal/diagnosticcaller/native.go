//go:build darwin && arm64 && cgo

package diagnosticcaller

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/docs"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/platform/darwin"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

type receiver struct {
	policy       *wire.Caller
	cutoff       time.Time
	read, writer *os.File
}

type arrival struct {
	index                     int
	observation, receiveError string
	decision                  core.Decision
	at                        time.Time
}

type extraFrame struct {
	index       int
	observation string
}

func newReceiver(bind core.CallerBinding, clock wire.CallerClock, origin time.Time) (*receiver, error) {
	c, err := wire.NewCaller(clock, bind)
	if err != nil {
		return nil, err
	}
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cutoff := origin.Add(time.Duration(bind.CallerCutoff) * time.Microsecond)
	if err := r.SetReadDeadline(cutoff); err != nil {
		r.Close()
		w.Close()
		return nil, err
	}
	return &receiver{policy: c, cutoff: cutoff, read: r, writer: w}, nil
}

func (r *receiver) close() {
	_ = r.writer.Close()
	_ = r.read.Close()
}

// OpenResultWriter exclusively consumes the exact preassigned inherited
// write descriptor of this trusted diagnostic coordinator. Call before
// spawning worker descendants; set CLOEXEC to prevent result ownership
// leaking into any re-exec. An arbitrary request cannot choose a descriptor.
var claimedResultWriters [2]atomic.Bool

func OpenResultWriter(index int) (*os.File, error) {
	if index < 0 || index >= 2 || os.Getenv(fmt.Sprintf("%s%d", resultEnvPrefix, index)) != fmt.Sprint(3+index) {
		return nil, errors.New("missing assigned diagnostic result pipe")
	}
	if !claimedResultWriters[index].CompareAndSwap(false, true) {
		return nil, errors.New("assigned diagnostic result pipe already consumed")
	}
	fd := 3 + index
	var st syscall.Stat_t
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFL, 0)
	if errno != 0 || flags&syscall.O_ACCMODE != syscall.O_WRONLY || syscall.Fstat(fd, &st) != nil ||
		st.Mode&syscall.S_IFMT != syscall.S_IFIFO {
		return nil, errors.New("assigned diagnostic result pipe refused")
	}
	syscall.CloseOnExec(fd)
	// exec duplicates the transferred descriptor as blocking; explicitly
	// restore nonblocking before NewFile so Go can enforce pipe deadlines.
	if err := syscall.SetNonblock(fd, true); err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	f := os.NewFile(uintptr(fd), "assigned diagnostic result pipe")
	if f == nil {
		_ = syscall.Close(fd)
		return nil, errors.New("assigned pipe unavailable")
	}
	// Probe bounded writes before returning actual live descriptor.
	if err := f.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func (r *receiver) receive(index int, v *wire.Validator, first chan<- arrival, extra chan<- extraFrame) {
	reader := wire.NewFrameReader(r.read)
	observation, err := r.policy.Receive(reader, v)
	a := arrival{index: index, observation: observation, decision: r.policy.Decision(), at: time.Now()}
	if err != nil {
		a.receiveError = err.Error()
	}
	first <- a
	// Exactly one candidate receipt. Observe any additional complete
	// frame only as a closed/refused event, never as another decision.
	ex := extraFrame{index: index}
	if err == nil {
		_, err = reader.ReadRecordBefore(v, "result", r.cutoff)
		if err == nil {
			if r.policy.Decision() != core.DecisionPending {
				closed, closeErr := r.policy.Receive(reader, v)
				if closed != "closed" || closeErr != nil {
					ex.observation = "closed_policy_invariant_failed"
				} else {
					ex.observation = "additional_frame_closed"
				}
			} else {
				ex.observation = "additional_frame_refused"
			}
		} else if !errors.Is(err, io.EOF) {
			ex.observation = "additional_frame_unaccepted"
		}
	}
	extra <- ex
}

func cleanupEstablished(r runner.Report) bool {
	return r.Done && r.Cleanup == runner.Complete && r.Reaped &&
		r.Stdout.EOF && r.Stderr.EOF && r.SignalError == ""
}

func physicalResources(c Config, r runner.Report) bool {
	if c.ManagedFixture || !cleanupEstablished(r) || !r.Monitoring.Known ||
		r.Monitoring.Samples == 0 || r.Monitoring.UnknownSamples != 0 ||
		!r.Monitoring.LifecycleFenceRequired || !r.Monitoring.LifecycleFenceRemoved ||
		r.Monitoring.LifecycleFenceHeldSamples == 0 || r.Monitoring.LifecycleFenceErrorSamples != 0 ||
		r.Monitoring.MaxInterval > runner.MaxMonitorInterval ||
		r.Monitoring.PeakRSSBytes > c.MaxRSSBytes ||
		r.Monitoring.ReconciledPartialRSSMax > c.MaxRSSBytes ||
		r.Monitoring.PeakExitMixedRSSBytes > c.MaxRSSBytes ||
		r.Monitoring.ObservedPartialRSSMax > c.MaxRSSBytes ||
		!r.Pressure.Required || r.Pressure.Samples == 0 ||
		!r.Pressure.AllNormal || r.Pressure.UnknownSamples != 0 ||
		r.Pressure.NonNormalSamples != 0 {
		return false
	}
	// The original observation does not establish that follow-on work is
	// admissible now; also require fresh normal pressure.
	p := darwin.ObserveHostPressure()
	return p.Known && p.Normal
}

func markerPath(c Config) (string, error) {
	if c.CancelMarker == "" {
		return "", nil
	}
	n := c.CancelMarker
	if filepath.Base(n) != n || n == "." || n == ".." || strings.ContainsAny(n, "/\\\x00") || len(n) > 64 {
		return "", errors.New("invalid diagnostic cancellation marker")
	}
	path := filepath.Join(c.Directory, n)
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return "", errors.New("cancellation marker already exists or cannot be checked")
	}
	return path, nil
}

func observedMarker(path string) (bool, error) {
	if path == "" {
		return false, nil
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() || info.Size() > 6 || info.Mode().Perm()&0077 != 0 {
		return false, errors.New("malformed cancellation marker")
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return false, err
	}
	defer f.Close()
	after, err := f.Stat()
	if err != nil || !os.SameFile(info, after) {
		return false, errors.New("cancellation marker changed")
	}
	raw, err := io.ReadAll(io.LimitReader(f, 7))
	if err != nil {
		return false, err
	}
	if string(raw) == "ready\n" {
		return true, nil
	}
	// A private owner may be between creation and complete write.
	if len(raw) < 6 && strings.HasPrefix("ready\n", string(raw)) {
		return false, nil
	}
	return false, errors.New("unexpected cancellation marker content")
}

// Run creates the independent caller clock before admission. The exact
// same executable is supplied by trusted composition; all descendants are
// expected to inherit the root runner's anchored process group. On an
// unknown resource or cleanup result no useful follow-on work is authorized.
func Run(ctx context.Context, c Config) (out Outcome, retErr error) {
	origin := time.Now()
	clock := wire.StartCallerClock()
	out.CallerDisposition = string(core.DecisionIncomplete)
	if ctx == nil || c.Timeout <= 0 || c.Timeout > 30*time.Second || c.WaitTimeout < c.Timeout ||
		c.WaitTimeout > time.Minute || c.WaitTimeout-c.Timeout < runner.CleanupAllowance ||
		c.MaxRSSBytes == 0 || c.MaxRSSBytes > darwin.InitialTreeRSSLimit || len(c.Expected) > 2 ||
		(c.CancelAfterAccepted && (len(c.Expected) == 0 || c.CancelMarker == "")) {
		return out, errors.New("invalid bounded diagnostic caller configuration")
	}
	marker, err := markerPath(c)
	if err != nil {
		return out, err
	}
	waitDeadline := origin.Add(c.WaitTimeout)
	if deadline, ok := ctx.Deadline(); ok && deadline.Before(waitDeadline) {
		waitDeadline = deadline
	}
	if !time.Now().Before(waitDeadline) {
		return out, context.DeadlineExceeded
	}
	// The outer wait bound survives cancellation of a hung coordinator.
	waitCtx, stopWait := context.WithDeadline(context.Background(), waitDeadline)
	defer stopWait()
	workCtx, stopWork := context.WithDeadline(ctx, origin.Add(c.Timeout))
	defer stopWork()
	env := append([]string(nil), c.Environment...)
	for _, e := range env {
		if strings.HasPrefix(e, resultEnvPrefix) {
			return out, errors.New("caller result path is not externally supplied")
		}
	}
	receivers := make([]*receiver, 0, len(c.Expected))
	defer func() {
		for _, r := range receivers {
			r.close()
		}
	}()
	seen := map[string]bool{}
	resultWriters := make([]*os.File, 0, len(c.Expected))
	for i, b := range c.Expected {
		if b.RequestID == "" || seen[b.RequestID] || b.CallerCutoff == 0 ||
			uint64(b.CallerCutoff) > uint64(c.WaitTimeout.Microseconds()) ||
			origin.Add(time.Duration(b.CallerCutoff)*time.Microsecond).After(waitDeadline) {
			return out, errors.New("invalid distinct bounded caller bindings")
		}
		seen[b.RequestID] = true
		r, err := newReceiver(b, clock, origin)
		if err != nil {
			return out, err
		}
		receivers = append(receivers, r)
		resultWriters = append(resultWriters, r.writer)
		env = append(env, fmt.Sprintf("%s%d=%d", resultEnvPrefix, i, 3+i))
		out.Callers = append(out.Callers, CallerOutcome{RequestID: b.RequestID, Decision: core.DecisionIncomplete})
	}
	v, err := wire.NewValidator([]byte(docs.SchemaV1()))
	if err != nil {
		return out, err
	}
	p := runner.Profile{Executable: c.Executable, ExecutableSHA256: c.ExecutableSHA256,
		Args: append([]string(nil), c.Args...), Environment: env, Directory: c.Directory,
		StagedInputs:      append([]runner.StagedInput(nil), c.StagedInputs...),
		StagedDirectories: append([]string(nil), c.StagedDirectories...),
		CaptureBytes:      runner.MaxCaptureBytes, MonitorInterval: 20 * time.Millisecond, MaxRSSBytes: c.MaxRSSBytes}
	var root *darwin.RootRunner
	if c.ManagedFixture {
		root, err = darwin.NewRoot(map[string]runner.Profile{"coordinator": p})
	} else {
		root, err = darwin.NewAdmittedRoot(map[string]runner.Profile{"coordinator": p}, c.MaxRSSBytes)
	}
	if err != nil {
		return out, err
	}
	h, err := root.StartWithResultPipes(workCtx, "coordinator", resultWriters)
	// The caller retains read ends only after child creation; EOF is not cleanup.
	for _, w := range resultWriters {
		_ = w.Close()
	}
	if err != nil {
		out.AdmissionRefused = strings.Contains(err.Error(), "host pressure not qualified")
		return out, err
	}
	first := make(chan arrival, len(receivers))
	extra := make(chan extraFrame, len(receivers))
	for i, r := range receivers {
		go r.receive(i, v, first, extra)
	}
	waited := make(chan runner.Report, 1)
	go func() { waited <- h.Wait(waitCtx) }()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	got := make([]bool, len(receivers))
	firstAt := make([]time.Time, len(receivers))
	accepted := false
	completionTime := time.Time{}
	record := func(a arrival) {
		if got[a.index] {
			return
		}
		got[a.index] = true
		firstAt[a.index] = a.at
		o := &out.Callers[a.index]
		o.Observation, o.ReceiveError, o.Decision = a.observation, a.receiveError, a.decision
		if a.decision == core.DecisionReject {
			accepted = true
		}
	}
observe:
	for {
		select {
		case a := <-first:
			record(a)
		case r := <-waited:
			out.Report = r
			completionTime = time.Now()
			break observe
		case <-ticker.C:
			if !out.MarkerObserved {
				yes, err := observedMarker(marker)
				if err != nil {
					retErr = err
					out.CancelRequested = true
					out.Report = h.Cancel(waitCtx)
					completionTime = time.Now()
					break observe
				}
				out.MarkerObserved = yes
			}
			if out.MarkerObserved && (!c.CancelAfterAccepted || accepted) {
				out.CancelRequested = true
				out.Report = h.Cancel(waitCtx)
				completionTime = time.Now()
				break observe
			}
		}
	}
	// The independent waiter and explicit cancellation may both observe
	// the same one-shot report. Always join the waiter; never use a second
	// observation to upgrade the cancellation result after its cutoff.
	if out.CancelRequested {
		<-waited
	}
	// Closing the caller-owned rendezvous does not assert that descendants
	// exited. Positive root-group cleanup is a separate fact.
	clean := cleanupEstablished(out.Report)
	if !clean {
		for _, r := range receivers {
			_ = r.read.Close()
		}
	}
	// All receiver reads were deadline-bound independently and are now
	// complete or interrupted. Join before mutating each caller policy.
	for i := 0; i < len(receivers); i++ {
		e := <-extra
		out.Callers[e.index].ExtraObservation = e.observation
	}
	missing := 0
	for _, seen := range got {
		if !seen {
			missing++
		}
	}
	for range missing {
		record(<-first)
	}
	out.ResourcesEstablished = physicalResources(c, out.Report)
	out.FallbackSafe = out.ResourcesEstablished && ctx.Err() == nil && time.Now().Before(waitDeadline)
	for i, r := range receivers {
		o := &out.Callers[i]
		o.AcceptedBeforeCleanup = o.Decision == core.DecisionReject && firstAt[i].Before(completionTime)
		fallback := out.FallbackSafe && time.Now().Before(r.cutoff)
		o.Decision = r.policy.Finish(clean, fallback)
		if i == 0 {
			out.CallerDisposition = string(o.Decision)
		} else if out.CallerDisposition != string(o.Decision) {
			out.CallerDisposition = "mixed"
		}
	}
	if len(receivers) == 0 {
		policy := core.NewCallerPolicy(core.CallerBinding{})
		out.CallerDisposition = string(policy.Finish(clean, out.FallbackSafe))
	}
	return out, retErr
}
