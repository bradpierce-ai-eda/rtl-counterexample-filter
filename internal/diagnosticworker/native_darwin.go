//go:build darwin && arm64 && cgo

package diagnosticworker

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/lifecycle"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/platform/darwin"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

func supportedPlatform() bool { return true }
func validateOuterGroup() error {
	pg, err := syscall.Getpgid(os.Getpid())
	if err != nil || pg <= 1 || pg != os.Getppid() {
		return errors.New("worker not in independently created coordinator group")
	}
	return nil
}
func nativeChild(ctx context.Context, c Config, dir, mode string) (retErr error) {
	if err := validateOuterGroup(); err != nil {
		return errors.Join(errCleanup, err)
	}
	gate, err := lifecycle.OpenInherited()
	if err != nil {
		return errors.Join(errCleanup, err)
	}
	if gate == nil {
		return errors.Join(errCleanup, errors.New("required root lifecycle binding missing"))
	}
	defer func() {
		if e := gate.Close(); e != nil {
			retErr = errors.Join(retErr, errCleanup, e)
		}
	}()
	if mode == "registration-kill" || mode == "registration-window" {
		// Deliberate controlled unregistered-launch fault. Unlike ordinary
		// ChildRunner execution, this fixture exits before a child identity
		// handle exists. The externally owned coordinator group is the only
		// cleanup authority; do not signal a marker PID.
		cmd := exec.Command(c.Executable, "--diagnostic-child", dir, mode)
		cmd.Dir = dir
		cmd.Env = []string{"GOMAXPROCS=2"}
		if _, err := lifecycle.Start(ctx, cmd, gate); err != nil {
			// Any successful but unsafe unregistered launch remains under
			// outer group cleanup authority, as in this controlled fault.
			return errors.Join(errCleanup, err)
		}
		if err := waitMarker(ctx, filepath.Join(dir, "ready")); err != nil {
			return errors.Join(errCleanup, err)
		}
		if err := waitMarker(ctx, filepath.Join(dir, "release")); err != nil {
			return err
		}
		return errInjectedExit
	}
	p := runner.Profile{Executable: c.Executable, ExecutableSHA256: c.ExecutableSHA256, Directory: dir, Args: []string{"--diagnostic-child", dir, mode},
		Environment: []string{"GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}, CaptureBytes: 4096, MonitorInterval: 20 * time.Millisecond, MaxRSSBytes: 256 << 20}
	r, err := darwin.NewChildWithLifecycle(map[string]runner.Profile{"fixture": p}, gate)
	if err != nil {
		return errors.Join(errCleanup, err)
	}
	h, err := r.Start(ctx, "fixture")
	if err != nil {
		if errors.Is(err, lifecycle.ErrCoordination) {
			return errors.Join(errCleanup, err)
		}
		return err
	}
	if mode == "crash" {
		if err := waitMarker(ctx, filepath.Join(dir, "ready")); err != nil {
			return errors.Join(errCleanup, err)
		}
		if err := waitMarker(ctx, filepath.Join(dir, "release")); err != nil {
			return err
		}
		return errInjectedExit
	}
	// A wait cutoff independent from the child job includes only the
	// qualified direct-child cleanup allowance, never renews tool work.
	d, _ := ctx.Deadline()
	wctx, cancel := context.WithDeadline(context.Background(), d.Add(runner.CleanupAllowance))
	defer cancel()
	rep := h.Wait(wctx)
	// Close before publishing any positive local receipt. Close failure
	// remains unsafe and must not be converted into an ordinary negative.
	if closeErr := gate.Close(); closeErr != nil {
		rep.Monitoring.Known = false
		rep.Monitoring.UnknownSamples++
		rep.LifecycleError = errors.Join(errors.New(rep.LifecycleError), closeErr).Error()
	}
	if err := jsonFile(filepath.Join(dir, "child-cleanup.json"), map[string]any{
		"pid": rep.PID, "done": rep.Done, "reaped": rep.Reaped, "direct_child": rep.DirectChild,
		"outer_check_required": rep.OuterCheckRequired, "reason": rep.Reason, "exit_code": rep.ExitCode,
		"signal_error": rep.SignalError, "stdout_eof": rep.Stdout.EOF, "stderr_eof": rep.Stderr.EOF,
		"output_overflow":  rep.Stdout.Overflow || rep.Stderr.Overflow,
		"monitoring_known": rep.Monitoring.Known, "peak_rss_bytes": rep.Monitoring.PeakRSSBytes,
		"samples": rep.Monitoring.Samples, "unknown_samples": rep.Monitoring.UnknownSamples,
		"max_interval_ns":               rep.Monitoring.MaxInterval,
		"owner_exit_reconciled_samples": rep.OwnerExitReconciledSamples,
		"lifecycle_required":            rep.LifecycleRequired, "lifecycle_launch": rep.LifecycleLaunch,
		"lifecycle_reap": rep.LifecycleReap, "lifecycle_error": rep.LifecycleError}); err != nil {
		return err
	}
	if !rep.Done || !rep.Reaped || rep.DirectChild != runner.Complete || !rep.OuterCheckRequired ||
		!rep.LifecycleRequired || !rep.LifecycleLaunch || !rep.LifecycleReap || rep.LifecycleError != "" ||
		rep.SignalError != "" || !rep.Stdout.EOF || !rep.Stderr.EOF || rep.Stdout.Overflow || rep.Stderr.Overflow ||
		!rep.Monitoring.Known || rep.Monitoring.UnknownSamples != 0 || rep.Monitoring.Samples == 0 ||
		rep.Monitoring.MaxInterval > runner.MaxMonitorInterval || rep.Monitoring.PeakRSSBytes > p.MaxRSSBytes {
		return errCleanup
	}
	if rep.ExitCode != 0 || rep.Reason != "exited" {
		return errChildRefused
	}
	return ctx.Err()
}
