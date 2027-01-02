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
	receipt         Receipt
}
type Receipt struct {
	Exited, Reaped, Empty, StdoutEOF, StderrEOF bool
	Stdout, Stderr                              Capture
	WaitError                                   error
	Final                                       Counters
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
	if allowDescendants {
		return nil, fmt.Errorf("descendant mode HOLD pending native adoption/wait qualification")
	}
	if d.unsafe != nil || s.interior || s.cancelled || s.child != nil || !filepath.IsAbs(exe) || limit <= 0 || limit > maxCapture || !time.Now().Before(cutoff) {
		return nil, fmt.Errorf("launch refused")
	}
	for p := s.path; p != "."; p = filepath.Dir(p) {
		if ancestor := d.scopes[p]; ancestor != nil && ancestor.cancelled {
			return nil, fmt.Errorf("ancestor closed")
		}
	}
	if e := same(d.root, s.path, s.fd); e != nil {
		return nil, d.fail(e)
	}
	cc, e := counters(d.root, s.path)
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
	pids, e := pidList(d.root, s.path)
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
	if !time.Now().Before(cutoff) {
		return c, d.fail(fmt.Errorf("launch crossed original cutoff"))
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
	final, e := counters(s.d.root, s.path)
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
	if s.child == nil {
		return Receipt{}
	}
	s.child.collect()
	return s.child.receipt
}
func (s *Scope) under(path string) bool { return path == s.path || strings.HasPrefix(path, s.path+"/") }

// Await requires actual wait/reap, actual EOF on both independently drained
// streams and recursive populated=0. It never converts forced closure to EOF.
func (s *Scope) Await(deadline time.Time) error { return s.await(deadline, nil) }
func (s *Scope) await(deadline time.Time, observe func() error) error {
	last := time.Now()
	for time.Now().Before(deadline) {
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
			if !time.Now().Before(deadline) {
				return s.d.fail(fmt.Errorf("closure after original deadline"))
			}
			r := s.Receipt()
			if r.Stdout.Overflow || r.Stderr.Overflow {
				return s.d.fail(fmt.Errorf("capture exceeded"))
			}
			return nil
		}
		time.Sleep(2 * time.Millisecond)
	}
	return s.d.fail(fmt.Errorf("closure deadline exceeded"))
}

// Cancel owns only the selected subtree and its retained direct pidfds.
// No wait is done under a running-child lock, no signal uses a numeric PID.
// Final per-scope counters and empty state remain in the retained domain.
func (s *Scope) Cancel(start time.Time) error { return s.cancel(start, nil) }
func (s *Scope) cancel(start time.Time, observe func() error) error {
	d := s.d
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
			if scope.child != nil {
				record(scope.child.signal(syscall.SIGTERM))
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
		killed = false
		for _, scope := range d.scopes {
			scope.cancelled = true
			if scope.child != nil {
				record(scope.child.signal(syscall.SIGTERM))
			}
		}
	}
	last := start
	for {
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
		time.Sleep(2 * time.Millisecond)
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
	d.rootFD.Close()
	d.root.Close()
	d.mount.Close()
	d.fail(fmt.Errorf("domain handles released"))
	return nil
}
