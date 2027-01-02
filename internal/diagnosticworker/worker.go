package diagnosticworker

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

type Config struct {
	ID, Directory, Mode, Executable, ExecutableSHA256 string
}

var (
	errInjectedExit = errors.New("injected diagnostic worker exit")
	errCleanup      = errors.New("unresolved diagnostic child cleanup")
	errChildRefused = errors.New("diagnostic child failed")
)

type incoming struct {
	record wire.Record
	err    error
}

func pipeDup(fd int, name string) (*os.File, error) {
	d, err := syscall.Dup(fd)
	if err != nil {
		return nil, err
	}
	syscall.CloseOnExec(d)
	if err = syscall.SetNonblock(d, true); err != nil {
		_ = syscall.Close(d)
		return nil, err
	}
	f := os.NewFile(uintptr(d), name)
	if f == nil {
		_ = syscall.Close(d)
		return nil, errors.New("diagnostic pipe unavailable")
	}
	s, err := f.Stat()
	if err != nil || s.Mode()&os.ModeNamedPipe == 0 {
		_ = f.Close()
		return nil, errors.New("diagnostic transport must be an actual pipe")
	}
	if err = f.SetDeadline(time.Now().Add(time.Second)); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}
func sameJob(a, b jobMessage) bool {
	return a.Worker == b.Worker && a.Run == b.Run && a.Attempt == b.Attempt && a.Comparison == b.Comparison && a.Job == b.Job
}
func readIncoming(ctx context.Context, f *os.File, v *wire.Validator, ch chan<- incoming, finished chan<- struct{}) {
	defer close(finished)
	reader := wire.NewFrameReader(f)
	d, _ := ctx.Deadline()
	for {
		r, e := reader.ReadRecordBefore(v, "worker", d)
		select {
		case ch <- incoming{r, e}:
		case <-ctx.Done():
			return
		}
		if e != nil {
			return
		}
	}
}
func injectFault(out *os.File, mode string, deadline time.Time) error {
	if err := out.SetWriteDeadline(deadline); err != nil {
		return err
	}
	switch mode {
	case "partial":
		_, err := out.Write([]byte("{\"kind\":\"worker\""))
		return errors.Join(err, errInjectedExit)
	case "malformed":
		_, err := out.Write([]byte("{not valid json}\n"))
		return errors.Join(err, errInjectedExit)
	case "flood":
		data := bytes.Repeat([]byte("x"), 32<<10)
		for n := 0; n <= wire.MaxFrameBytes; n += len(data) {
			if _, err := out.Write(data); err != nil {
				return errors.Join(err, errInjectedExit)
			}
		}
		return errInjectedExit
	}
	return nil
}

// Run is the long-lived same-binary worker role. Every job uses an actual
// bounded pipe, checked fixture capability/current request and (on the
// target native platform) one owned harmless child. Cleanup evidence is
// only direct-child scope; the outer group owner remains authoritative.
func Run(ctx context.Context, c Config, factory app.DiagnosticOperationFactory) error {
	if !supportedPlatform() {
		return validateOuterGroup()
	}
	if ctx == nil || ctx.Err() != nil || factory == nil || !safeID(c.ID) || !supportedMode(c.Mode) {
		return errors.New("diagnostic worker configuration refused")
	}
	deadline, bounded := ctx.Deadline()
	if !bounded {
		return errors.New("bounded worker context required")
	}
	if err := validateOuterGroup(); err != nil {
		return err
	}
	if err := privateDir(c.Directory); err != nil {
		return err
	}
	wd, err := os.Getwd()
	if err != nil || wd != c.Directory {
		return errors.New("worker private directory mismatch")
	}
	if err = ensureExecutable(ctx, c); err != nil {
		return err
	}
	v, err := wire.NewBundledValidator()
	if err != nil {
		return err
	}
	capability, h, err := ExpectedCapability(c.ID)
	if err != nil {
		return err
	}
	// Obtain the effective declaration from the actual selected factory. The
	// checked registration refuses missing/wrong identity or private denial.
	startCtx, stopStart := context.WithTimeout(ctx, 3*time.Second)
	_, observed, err := open(startCtx, factory)
	stopStart()
	if err != nil {
		return app.ErrAdmission
	}
	actualHello, err := hello(v, c.ID, observed)
	if err != nil {
		return err
	}
	actualHash, err := wire.HelloCapabilityIdentity(actualHello)
	if err != nil || actualHash != capability.Hash {
		return app.ErrIdentity
	}
	in, err := pipeDup(0, "diagnostic-worker-input")
	if err != nil {
		return err
	}
	out, err := pipeDup(1, "diagnostic-worker-output")
	if err != nil {
		_ = in.Close()
		return err
	}
	defer out.Close()
	workCtx, stop := context.WithCancel(ctx)
	ch := make(chan incoming, 1)
	readerDone := make(chan struct{})
	go readIncoming(workCtx, in, v, ch, readerDone)
	defer func() { stop(); _ = in.Close(); <-readerDone }()
	writer := wire.NewDeadlineWriter(out)
	if c.Mode == "wrong-identity" {
		observed.ConfigurationHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		actualHello, err = hello(v, c.ID, observed)
		if err != nil {
			return err
		}
	}
	if err = writer.WriteRecordBefore(actualHello, deadline); err != nil {
		return err
	}
	if c.Mode == "wrong-identity" {
		return errInjectedExit
	}
	var inSeq uint64
	outSeq := uint64(1)
	seen := map[string]bool{}
	var last jobMessage
	for {
		var msg incoming
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg = <-ch:
		}
		if errors.Is(msg.err, io.EOF) {
			return nil
		}
		if msg.err != nil {
			return msg.err
		}
		j, err := decodeJob(msg.record)
		if err != nil {
			return err
		}
		if j.Worker != c.ID || j.Seq != inSeq || !safeID(j.Job) {
			return wire.ErrWorkerBinding
		}
		inSeq++
		// A matched cancel received after its matching done is not allowed
		// to reach or cancel a future job. It consumes only its sequence.
		if j.Message == "cancel" && last.Job != "" && sameJob(j, last) {
			last = jobMessage{}
			continue
		}
		if j.Message != "job" || seen[j.Job] || len(seen) >= 1024 {
			return wire.ErrWorkerBinding
		}
		seen[j.Job] = true
		req, id, err := checked(v, j)
		if err != nil {
			return err
		}
		if err = wire.CheckHelloCapability(h, req, capability, core.Operation(j.Action)); err != nil {
			return err
		}
		jobCtx, jobCancel := context.WithTimeout(workCtx, time.Duration(j.Remaining)*time.Microsecond)
		jobDir := filepath.Join(c.Directory, j.Job)
		if err = os.Mkdir(jobDir, 0700); err != nil {
			jobCancel()
			return err
		}
		mode := c.Mode
		if len(seen) > 1 && mode != "barrier" {
			mode = "normal"
		}
		type finished struct {
			body map[string]any
			err  error
		}
		result := make(chan finished, 1)
		seq := outSeq
		go func() {
			body, err := operations(jobCtx, v, c, j, seq, req, id, jobDir, factory, mode)
			if mode == "late" && err == nil {
				<-jobCtx.Done()
				body = doneBody(j, seq, "budget_exhausted")
				_ = writeExclusive(filepath.Join(jobDir, "late-attempt"), []byte("late\n"))
			}
			result <- finished{body, err}
		}()
		var r finished
		var cancelled bool
		var transportErr error
	selectLoop:
		for {
			select {
			case r = <-result:
				break selectLoop
			case m := <-ch:
				if m.err != nil {
					transportErr = m.err
					jobCancel()
				} else {
					x, e := decodeJob(m.record)
					if e != nil || x.Message != "cancel" || x.Seq != inSeq || !sameJob(x, j) || cancelled {
						transportErr = wire.ErrWorkerBinding
						jobCancel()
					} else {
						inSeq++
						cancelled = true
						jobCancel()
						continue
					}
				}
			case <-ctx.Done():
				transportErr = ctx.Err()
				jobCancel()
			}
			// If the coordinator stream becomes invalid, only collect the
			// bounded direct owner result. Do not dispatch or send again.
			select {
			case <-result:
			case <-time.After(runner.CleanupAllowance):
			}
			jobCancel()
			if errors.Is(transportErr, io.EOF) {
				return errCleanup
			}
			return transportErr
		}
		expired := jobCtx.Err() != nil
		jobCancel()
		if r.err != nil {
			return r.err
		}
		if cancelled {
			r.body = doneBody(j, seq, "cancelled")
		} else if expired && mode != "late" {
			r.body = doneBody(j, seq, "budget_exhausted")
		}
		if mode == "stale" {
			r.body["job_id"] = "stale-job"
		}
		if mode == "flood" || mode == "malformed" || mode == "partial" {
			return injectFault(out, mode, deadline)
		}
		res, err := record(v, "worker", r.body)
		if err != nil {
			return err
		}
		// A late/fault record is deliberately sent for qualification; the
		// independent coordinator owns authoritative original cutoff.
		if err = writer.WriteRecordBefore(res, deadline); err != nil {
			return err
		}
		outSeq++
		if cancelled {
			last = jobMessage{}
		} else {
			last = j
		}
	}
}
