//go:build linux && (amd64 || arm64)

package linux

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
)

const maxCapture = 1 << 20
const pidfdSendSignal = 424 // Linux amd64 and arm64 ABI.
type Capture struct {
	Bytes         []byte
	EOF, Overflow bool
	Err           error
}
type Child struct {
	captureOverflow atomic.Bool
	cmd             *exec.Cmd
	pidfd           int
	descendants     bool
	waitDone        chan struct{}
	waitErr         error
	out, errout     chan Capture
	stdout, stderr  *os.File
	closed          bool
	termRequested   bool // under domain lock; scoped TERM starts at detection
	receipt         Receipt
}
type Receipt struct {
	Exited, Reaped, Empty, StdoutEOF, StderrEOF bool
	Stdout, Stderr                              Capture
	WaitError                                   error
	Final                                       Counters
	// Raw receipt fields record facts during embargo; this flag is separate.
	PositiveEligible bool
}

func drain(f *os.File, out chan Capture, limit int, overflow *atomic.Bool) {
	var c Capture
	buf := make([]byte, 4096)
	defer func() { f.Close(); out <- c }()
	for {
		n, e := f.Read(buf)
		if n > 0 {
			remaining := limit - len(c.Bytes)
			if n > remaining {
				c.Overflow = true
				overflow.Store(true)
				n = remaining
			}
			c.Bytes = append(c.Bytes, buf[:n]...)
		}
		if e != nil {
			c.EOF = e == io.EOF
			if !c.EOF {
				c.Err = e
			}
			return
		}
	}
}
func (c *Child) terminal() (bool, error) {
	if c.closed {
		return true, nil
	}
	type pollFD struct {
		FD              int32
		Events, Revents int16
	}
	p := pollFD{FD: int32(c.pidfd), Events: 1}
	zero := syscall.Timespec{}
	n, _, errno := syscall.Syscall6(syscall.SYS_PPOLL, uintptr(unsafe.Pointer(&p)), 1, uintptr(unsafe.Pointer(&zero)), 0, 0, 0)
	if errno != 0 {
		return false, errno
	}
	if n == 0 {
		return false, nil
	}
	if p.Revents&^(int16(1|16)) != 0 || p.Revents&1 == 0 {
		return false, fmt.Errorf("unrecognized pidfd event")
	}
	return true, nil
}
func (c *Child) signal(sig syscall.Signal) error {
	terminal, e := c.terminal()
	if e != nil || terminal {
		return e
	}
	_, _, errno := syscall.Syscall6(pidfdSendSignal, uintptr(c.pidfd), uintptr(sig), 0, 0, 0, 0)
	if errno == syscall.ESRCH {
		terminal, e = c.terminal()
		if e == nil && terminal {
			return nil
		}
	}
	if errno != 0 {
		return errno
	}
	return nil
}

// requestTERM starts cancellation using the existing retained pidfd. Cancel
// still owns bounded escalation and independent closure.
func (c *Child) requestTERM() error {
	if c.termRequested {
		return nil
	}
	if e := c.signal(syscall.SIGTERM); e != nil {
		return e
	}
	c.termRequested = true
	return nil
}

func (c *Child) checkMembership(pids []int) error {
	found := false
	for _, pid := range pids {
		if pid == c.cmd.Process.Pid {
			found = true
		} else if !c.descendants {
			return fmt.Errorf("unexpected member in direct-only leaf")
		}
	}
	if !found {
		terminal, e := c.terminal()
		if e != nil {
			return e
		}
		if !terminal {
			return fmt.Errorf("live direct child missing from bound leaf")
		}
	}
	if c.closed && len(pids) > 0 {
		return fmt.Errorf("closed scope repopulated")
	}
	return nil
}

// Start is the trusted lower-component birth-placement seam. The outer
// admission authority must first authorize this immutable configuration. No
// normal exec/migration fallback. A Start that succeeds is retained even if
// the independent binding check fails.
func (s *Scope) Start(exe string, args, env []string, allowDescendants bool, limit int, cutoff time.Time) (*Child, error) {
	d := s.d
	d.mu.Lock()
	defer d.mu.Unlock()
	if allowDescendants {
		return nil, fmt.Errorf("descendant mode HOLD pending native adoption/wait qualification")
	}
	if e := d.embargoRefusalLocked(); e != nil {
		return nil, e
	}
	if d.unsafe != nil || d.cleaning || !s.reserved || s.interior || s.cancelled || s.child != nil || !filepath.IsAbs(exe) || limit <= 0 || limit > maxCapture || !d.within(cutoff) {
		return nil, fmt.Errorf("launch refused")
	}
	if !s.cutoff.IsZero() && cutoff.After(s.cutoff) {
		return nil, fmt.Errorf("launch lease renewal refused")
	}
	s.cutoff = earliestTime(s.cutoff, cutoff)
	if _, e := d.observeLocked(vContextPreStart); e != nil {
		return nil, e
	}
	if e := d.admit(d.commitments(), d.launchCommitments()); e != nil {
		return nil, e
	}
	if !s.positiveEligible() {
		return nil, fmt.Errorf("ancestor failed or closed")
	}
	if e := same(d.root, s.path, s.fd); e != nil {
		return nil, d.fail(e)
	}
	cc, e := d.countersBound(s.fd)
	if e == nil {
		e = same(d.root, s.path, s.fd)
	}
	if e != nil {
		return nil, d.fail(e)
	}
	if cc.Populated || !exactLimits(cc, s.limits, s.role == Tool) {
		return nil, d.fail(fmt.Errorf("leaf not ready"))
	}
	r, w, e := os.Pipe()
	if e != nil {
		return nil, e
	}
	er, ew, e := os.Pipe()
	if e != nil {
		r.Close()
		w.Close()
		return nil, e
	}
	c := &Child{cmd: exec.Command(exe, args...), pidfd: -1, descendants: allowDescendants, waitDone: make(chan struct{}), out: make(chan Capture, 1), errout: make(chan Capture, 1), stdout: r, stderr: er}
	c.cmd.Env = append([]string{}, env...)
	c.cmd.Stdout = w
	c.cmd.Stderr = ew
	c.cmd.SysProcAttr = &syscall.SysProcAttr{UseCgroupFD: true, CgroupFD: int(s.fd.Fd()), PidFD: &c.pidfd}
	// Native setup may have consumed the original launch interval. Recheck
	// both lease cutoff and recent policy immediately before payload birth.
	if !d.within(cutoff) {
		r.Close()
		w.Close()
		er.Close()
		ew.Close()
		return nil, d.failAt(fmt.Errorf("launch cutoff reached before birth"), s.cutoff)
	}
	if e = d.admit(d.commitments(), d.launchCommitments()); e != nil {
		r.Close()
		w.Close()
		er.Close()
		ew.Close()
		return nil, e
	}
	if !d.within(s.cutoff) {
		r.Close()
		w.Close()
		er.Close()
		ew.Close()
		return nil, d.failAt(fmt.Errorf("launch lease expired before birth"), s.cutoff)
	}
	e = c.cmd.Start()
	w.Close()
	ew.Close()
	if e != nil {
		r.Close()
		er.Close()
		return nil, d.fail(fmt.Errorf("atomic birth placement unavailable/exec failed: %w", e))
	}
	s.child = c
	go drain(r, c.out, limit, &c.captureOverflow)
	go drain(er, c.errout, limit, &c.captureOverflow)
	go func() { c.waitErr = c.cmd.Wait(); close(c.waitDone) }()
	if c.pidfd < 0 {
		return c, d.fail(fmt.Errorf("required retained pidfd absent"))
	}
	if _, e = c.terminal(); e != nil {
		return c, d.fail(e)
	}
	pids, e := d.pidListBound(s.fd)
	if e == nil {
		e = same(d.root, s.path, s.fd)
	}
	if e != nil {
		return c, d.fail(e)
	}
	if e = c.checkMembership(pids); e != nil {
		return c, d.fail(e)
	}
	terminal, e := c.terminal()
	if e != nil {
		return c, d.fail(e)
	}
	if !terminal {
		p, e := processPath(c.cmd.Process.Pid)
		if e != nil || p != filepath.Join(d.rel, s.path) {
			terminal, x := c.terminal()
			if x != nil || !terminal {
				return c, d.fail(fmt.Errorf("independent membership mismatch: %v", e))
			}
		}
	}
	if !d.within(cutoff) {
		return c, d.failAt(fmt.Errorf("launch crossed original cutoff"), s.cutoff)
	}
	if _, e = d.observeLocked(vContextPostStart); e != nil {
		return c, e
	}
	return c, nil
}
func (c *Child) collect() {
	if c.closed {
		return
	}
	if !c.receipt.Exited {
		terminal, e := c.terminal()
		if e == nil && terminal {
			c.receipt.Exited = true
		}
	}
	if !c.receipt.Reaped {
		select {
		case <-c.waitDone:
			c.receipt.WaitError = c.waitErr
			c.receipt.Reaped = c.cmd.ProcessState != nil
		default:
		}
	}
	if !c.receipt.StdoutEOF {
		select {
		case r := <-c.out:
			c.receipt.Stdout = r
			c.receipt.StdoutEOF = r.EOF
		default:
		}
	}
	if !c.receipt.StderrEOF {
		select {
		case r := <-c.errout:
			c.receipt.Stderr = r
			c.receipt.StderrEOF = r.EOF
		default:
		}
	}
}
func (s *Scope) closure() (bool, error) {
	if e := same(s.d.root, s.path, s.fd); e != nil {
		return false, e
	}
	final, e := s.d.countersBound(s.fd)
	if e == nil {
		e = same(s.d.root, s.path, s.fd)
	}
	if e != nil {
		return false, e
	}
	if s.child == nil {
		return !final.Populated, nil
	}
	c := s.child
	c.collect()
	c.receipt.Final = final
	c.receipt.Empty = !final.Populated
	if c.receipt.Reaped && c.receipt.Exited && c.receipt.Empty && c.receipt.StdoutEOF && c.receipt.StderrEOF {
		if !c.closed {
			if s.d.unsafe == nil && !s.held {
				if e = s.d.hold(s); e != nil {
					return false, e
				}
			}
			if e = syscall.Close(c.pidfd); e != nil {
				return false, e
			}
			c.closed = true
		}
		return true, nil
	}
	return false, nil
}
func (s *Scope) Receipt() Receipt {
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	return s.receiptLocked()
}
func (s *Scope) receiptLocked() Receipt {
	if s.child == nil {
		return Receipt{}
	}
	s.child.collect()
	r := s.child.receipt
	r.PositiveEligible = s.positiveResultLocked()
	return r
}
func (s *Scope) under(path string) bool { return path == s.path || strings.HasPrefix(path, s.path+"/") }

// positiveEligible is under the outer lock; a failed/closed ancestor cannot
// authorize descendant success. Closure and cleanup have separate authority.
func (s *Scope) positiveEligible() bool {
	for p := s.path; p != "."; p = filepath.Dir(p) {
		if a := s.d.scopes[p]; a != nil && (a.fault || a.cancelled) {
			return false
		}
	}
	return true
}

// pressureEmbargo is read under the existing domain lock. It does not
// prevent physical cleanup.
func (d *Domain) pressureEmbargo() bool {
	return d.uLast.Embargo
}

// Refused admission does not count as an observation or renew any clock.
func (d *Domain) embargoRefusalLocked() error {
	if !d.pressureEmbargo() {
		return nil
	}
	now := time.Now()
	u := d.uLast
	if !now.Before(u.Current.RelevantCutoff) ||
		now.Sub(u.Current.ProofFinished) > resourceguard.MaxSampleInterval ||
		(u.State == UShortEmbargo && !now.Before(u.IncidentDeadline)) {
		return d.failAt(fmt.Errorf("pressure embargo observation/deadline expired"), u.IncidentStart)
	}
	return fmt.Errorf("pressure embargo freezes admission")
}

// closureAuthorityLocked requires actual physical closure followed by fresh
// normal settlement of this scope. An unrelated private hold still freezes
// new admission but does not hide actual wait/reap/EOF.
func (s *Scope) closureAuthorityLocked() bool {
	d := s.d
	if d.unsafe != nil || d.guard == nil || d.pressureEmbargo() || !s.positiveEligible() ||
		s.child == nil || !s.child.closed || s.reserved || s.held || !d.within(s.cutoff) {
		return false
	}
	g := d.guard.State()
	now := time.Now()
	return !g.Unsafe && g.Coverage == resourceguard.Complete && g.PressureNormal &&
		(g.PressureDisposition == resourceguard.PressurePriming || g.PressureDisposition == resourceguard.PressureUNormal) &&
		!g.LastAt.IsZero() && !now.Before(g.LastAt) && now.Sub(g.LastAt) <= resourceguard.MaxSampleInterval &&
		now.Before(s.cutoff)
}

// The product core remains the final result authority. Raw successful exit
// alone cannot establish an eligible positive result.
func (s *Scope) positiveResultLocked() bool {
	if !s.closureAuthorityLocked() {
		return false
	}
	// An unrelated pending scope also freezes aggregate result authority.
	if s.d.guard.State().Frozen {
		return false
	}
	r := s.child.receipt
	return r.WaitError == nil && r.Exited && r.Reaped && r.Empty && r.StdoutEOF && r.StderrEOF &&
		!r.Stdout.Overflow && !r.Stderr.Overflow && r.Stdout.Err == nil && r.Stderr.Err == nil
}

// Await is a raw closure/own settlement operation, not result authority. It
// requires actual wait/reap, actual EOF on both streams and recursive empty.
// PositiveEligible additionally requires fresh nonfrozen aggregate state.
func (s *Scope) Await(deadline time.Time) error {
	d := s.d
	d.mu.Lock()
	defer d.mu.Unlock()
	if s.child == nil || s.cutoff.IsZero() || deadline.IsZero() || deadline.After(s.cutoff) || deadline.After(d.profile.Cutoff) || d.unsafe != nil {
		return d.failAt(fmt.Errorf("await refused, original lease retained"), s.cutoff)
	}
	s.cutoff = earliestTime(s.cutoff, deadline)
	if !d.within(s.cutoff) {
		return d.failAt(fmt.Errorf("await cutoff reached"), s.cutoff)
	}
	if !s.positiveEligible() {
		return fmt.Errorf("scope-local resource failure; cancellation required")
	}
	if e := s.await(deadline, func() error { _, e := d.observeLocked(vContextSettle); return e }); e != nil {
		return e
	}
	// Actual closure is already recorded. Retain reservation during U
	// embargo and wait for independently fresh normal settlement within
	// the identical original deadline.
	for {
		if _, e := d.observeLocked(vContextSettle); e != nil {
			return e
		}
		if !d.within(s.cutoff) {
			return d.failAt(fmt.Errorf("fresh closure evidence crossed original cutoff"), s.cutoff)
		}
		if !s.positiveEligible() {
			return fmt.Errorf("scope-local resource failure; no positive completion")
		}
		if s.closureAuthorityLocked() {
			return nil
		}
		d.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		d.mu.Lock()
	}
}
func (s *Scope) await(deadline time.Time, observe func() error) error {
	last := time.Now()
	for time.Now().Before(earliestTime(deadline, s.cutoff)) {
		if !s.positiveEligible() {
			return fmt.Errorf("scope-local resource failure; cancellation required")
		}
		if observe != nil && time.Since(last) >= 20*time.Millisecond {
			last = time.Now()
			if e := observe(); e != nil {
				return s.d.fail(e)
			}
		}
		closed, e := s.closure()
		if e != nil {
			return s.d.fail(e)
		}
		if closed {
			if !time.Now().Before(earliestTime(deadline, s.cutoff)) {
				return s.d.failAt(fmt.Errorf("closure after original deadline"), earliestTime(deadline, s.cutoff))
			}
			r := s.receiptLocked()
			if r.Stdout.Overflow || r.Stderr.Overflow {
				return s.d.fail(fmt.Errorf("capture exceeded"))
			}
			return nil
		}
		s.d.mu.Unlock()
		time.Sleep(2 * time.Millisecond)
		s.d.mu.Lock()
	}
	return s.d.failAt(fmt.Errorf("closure deadline exceeded"), earliestTime(deadline, s.cutoff))
}

// Cancel owns only the selected subtree and its retained direct pidfds.
// No signal uses a numeric PID. Bounded waits release the outer native lock.
// Final per-scope counters and empty state remain in the retained domain.
func (s *Scope) Cancel(start time.Time) error {
	d := s.d
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cleaning {
		return d.fail(fmt.Errorf("concurrent cleanup requires aggregate promotion"))
	}
	d.cleaning = true
	defer func() { d.cleaning = false }()
	var observe func() error
	if d.unsafe == nil && time.Now().Before(d.profile.Cutoff) {
		observe = func() error { _, e := d.observeLocked(vContextCancel); return e }
	}
	return s.cancel(start, observe)
}

// Retired, independently settled scopes are no longer cleanup obligations;
// every still-held, reserved or unclosed scope in the target contributes its
// original deadline and fault clock. Promotion can tighten but never renew.
func (s *Scope) cleanupClock(start, now time.Time) time.Time {
	d := s.d
	start = cleanupStart(now, start, d.profile.Cutoff, d.faultAt)
	for path, scope := range d.scopes {
		if s.under(path) && (scope.reserved || scope.held || scope.child != nil && !scope.child.closed) {
			start = cleanupStart(now, start, scope.cutoff, scope.localFaultAt)
		}
	}
	return start
}
func (s *Scope) cancel(start time.Time, observe func() error) error {
	d := s.d
	start = s.cleanupClock(start, time.Now())
	grace, verify, deadline := cleanupCutoffs(start)
	var first error
	record := func(e error) {
		if e != nil && first == nil {
			first = e
		}
	}
	for path, scope := range d.scopes {
		if s.under(path) {
			scope.cancelled = true
			if d.unsafe == nil && scope != d.work && !scope.held && (scope.reserved || scope.interior) {
				record(d.hold(scope))
			}
			if scope.child != nil {
				record(scope.child.requestTERM())
			}
		}
	}
	killed := false
	promote := func() {
		if s == d.work {
			return
		}
		// The revised target inherits the original clock, not another grace.
		observe = nil
		s = d.work
		start = s.cleanupClock(start, time.Now())
		grace, verify, deadline = cleanupCutoffs(start)
		killed = false
		for _, scope := range d.scopes {
			scope.cancelled = true
			if scope.child != nil {
				record(scope.child.requestTERM())
			}
		}
	}
	last := start
	for {
		// Faults/lease expiries detected by another serialized operation may
		// tighten the existing cleanup clock, never grant a fresh interval.
		start = s.cleanupClock(start, time.Now())
		grace, verify, deadline = cleanupCutoffs(start)
		if d.unsafe != nil && s != d.work {
			record(d.unsafe)
			promote()
		}
		if !time.Now().Before(verify) {
			record(d.fail(fmt.Errorf("KILL verification cutoff reached")))
			promote()
		}
		if observe != nil && time.Now().Before(verify) && time.Since(last) >= 20*time.Millisecond {
			last = time.Now()
			if e := observe(); e != nil {
				record(d.fail(e))
				promote()
			}
		}
		all := true
		for path, scope := range d.scopes {
			if s.under(path) {
				closed, e := scope.closure()
				record(e)
				all = all && closed && e == nil
			}
		}
		if all {
			if observe != nil && time.Now().Before(verify) && d.unsafe == nil {
				if e := observe(); e != nil {
					record(d.fail(e))
					if s != d.work {
						promote()
						continue
					}
				}
			}
			if !time.Now().Before(verify) {
				record(d.fail(fmt.Errorf("closure beyond KILL verification cutoff")))
				if s != d.work {
					promote()
					continue
				}
			}
			if !time.Now().Before(deadline) {
				record(d.fail(fmt.Errorf("closure beyond overall cleanup cutoff")))
			}
			if first != nil {
				return d.fail(first)
			}
			return nil
		}
		if !time.Now().Before(verify) {
			record(d.fail(fmt.Errorf("KILL verification cutoff reached")))
			promote()
		}
		if !killed && !time.Now().Before(grace) {
			killed = true
			if e := same(d.root, s.path, s.fd); e != nil {
				record(e)
			} else {
				if s.killUsed {
					record(fmt.Errorf("scope kill already requested"))
				} else {
					s.killUsed = true
					n, e := io.WriteString(s.killFD, "1")
					if e == nil && n != 1 {
						e = io.ErrShortWrite
					}
					record(e)
				}
			}
			for path, scope := range d.scopes {
				if s.under(path) && scope.child != nil {
					record(scope.child.signal(syscall.SIGKILL))
				}
			}
		}
		if !time.Now().Before(deadline) {
			break
		}
		d.mu.Unlock()
		time.Sleep(2 * time.Millisecond)
		d.mu.Lock()
	}
	for path, scope := range d.scopes {
		if s.under(path) && scope.child != nil && !scope.child.closed {
			scope.child.stdout.Close()
			scope.child.stderr.Close()
		}
	}
	return d.fail(fmt.Errorf("incomplete bounded cleanup: %v", first))
}
func (d *Domain) CancelAll(start time.Time) error { return d.work.Cancel(start) }

// ReleaseHandles is not reservation release, domain removal, or provider
// closure. Keep all charged cgroups intact for exact provider accounting.
func (d *Domain) ReleaseHandles() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cleaning {
		return fmt.Errorf("cleanup still active")
	}
	for _, scope := range d.scopes {
		empty, e := scope.closure()
		if e != nil {
			return e
		}
		if !empty {
			return fmt.Errorf("unresolved scope")
		}
	}
	for _, scope := range d.scopes {
		scope.fd.Close()
		scope.killFD.Close()
	}
	d.closeObservationSources()
	d.rootFD.Close()
	d.root.Close()
	d.mount.Close()
	d.fail(fmt.Errorf("domain handles released"))
	return nil
}
