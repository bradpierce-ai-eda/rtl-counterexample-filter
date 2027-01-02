//go:build linux && (amd64 || arm64)

package linux

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// w1Cancellation is a receiving primitive, not Domain integration or a
// watchdog. Trusted caller must establish exclusive delegated ownership,
// register every live child retained pidfd, prevent new births, supply the
// earliest original fault clock and separately verify wait/reap/EOF/provider
// closure. One-shot work fence + kill is NOT a qualified concurrent-birth
// barrier, nor does this primitive survive loss of its containing process.
// It may be exercised only after irreversible aggregate revocation.
// Mutex protects only registration/state; never Domain.mu or system calls.
type w1Cancellation struct {
	mu                          sync.Mutex
	revoked, active, closed     bool
	registering                 int
	mount                       *os.Root
	provider, work, kill, fence *os.File
	rel                         string
	fds                         [MaxTasks]w1CancelPID
	n                           int
	scratch                     [maxControlRead + 1]byte // revoke owner only
}
type w1CancelPID struct{ fd, pid int } // pid is an identity, NEVER a signal target

type w1CancellationReceipt struct {
	FaultAt, FenceAt, TermAt, KillAt, EmptyAt, FinishedAt time.Time
	Registered, TermSent, Terminal                        int
	FenceConfirmed, KillSent, Empty                       bool
}

// Open independent handles, not Domain's mutable os.Root or its scope FD
// lifetimes. Authenticate against original handles then recheck live path.
func newW1Cancellation(providerRoot string, providerIdentity, workIdentity *os.File) (_ *w1Cancellation, err error) {
	if providerIdentity == nil || workIdentity == nil || filepath.Clean(providerRoot) != providerRoot || !strings.HasPrefix(providerRoot, mountPath+"/") {
		return nil, fmt.Errorf("invalid W1 provider identity")
	}
	actual, err := filepath.EvalSymlinks(providerRoot)
	if err != nil || actual != providerRoot {
		return nil, fmt.Errorf("W1 provider not canonical: %v", err)
	}
	rel := strings.TrimPrefix(providerRoot, mountPath+"/")
	own, err := processPath(os.Getpid())
	if err != nil || own != filepath.Join(rel, "supervisor") {
		return nil, fmt.Errorf("W1 caller not in exact delegated supervisor: %v", err)
	}
	w := &w1Cancellation{rel: rel}
	defer func() {
		if err != nil {
			_ = w.close()
		}
	}()
	if w.mount, err = os.OpenRoot(mountPath); err != nil {
		return nil, err
	}
	if w.provider, err = bindCgroupDirectory(w.mount, rel); err != nil {
		return nil, err
	}
	if w.work, err = bindCgroupDirectory(w.mount, filepath.Join(rel, "work")); err != nil {
		return nil, err
	}
	for _, p := range [][2]*os.File{{w.provider, providerIdentity}, {w.work, workIdentity}} {
		a, e := p[0].Stat()
		if e != nil {
			return nil, e
		}
		b, e := p[1].Stat()
		if e != nil || !a.IsDir() || !b.IsDir() || !os.SameFile(a, b) {
			return nil, fmt.Errorf("W1 original cgroup identity mismatch: %v", e)
		}
	}
	kind, err := readBoundControl(w.work, "cgroup.type", w.scratch[:])
	if err != nil || kind != "domain" {
		return nil, fmt.Errorf("W1 target not a domain: %v", err)
	}
	pids, err := readBoundControl(w.work, "pids.max", w.scratch[:])
	if err != nil {
		return nil, err
	}
	cap, err := uintText(pids)
	if err != nil || cap == 0 || cap > MaxTasks {
		return nil, fmt.Errorf("W1 original work pids.max invalid: %v", err)
	}
	if w.kill, err = w1OpenControlWrite(w.work, "cgroup.kill"); err != nil {
		return nil, err
	}
	if w.fence, err = w1OpenControlWrite(w.work, "pids.max"); err != nil {
		return nil, err
	}
	if err = w.same(); err != nil {
		return nil, err
	}
	return w, nil
}
func w1OpenControlWrite(dir *os.File, name string) (*os.File, error) {
	fd, err := syscall.Openat(int(dir.Fd()), name, syscall.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	var st syscall.Stat_t
	if err = syscall.Fstat(fd, &st); err == nil && st.Mode&syscall.S_IFMT != syscall.S_IFREG {
		err = fmt.Errorf("nonregular W1 control")
	}
	if err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	f := os.NewFile(uintptr(fd), name)
	if err = checkFS(f); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}
func (w *w1Cancellation) same() error {
	if w.mount == nil || w.provider == nil || w.work == nil {
		return fmt.Errorf("missing W1 bound work identity")
	}
	if e := same(w.mount, w.rel, w.provider); e != nil {
		return fmt.Errorf("W1 provider identity: %w", e)
	}
	if e := same(w.mount, filepath.Join(w.rel, "work"), w.work); e != nil {
		return fmt.Errorf("W1 work identity: %w", e)
	}
	return nil
}
func w1Terminal(fd int) (bool, error) {
	type pollFD struct {
		FD              int32
		Events, Revents int16
	}
	p := pollFD{FD: int32(fd), Events: 1}
	zero := syscall.Timespec{}
	n, _, e := syscall.Syscall6(syscall.SYS_PPOLL, uintptr(unsafe.Pointer(&p)), 1, uintptr(unsafe.Pointer(&zero)), 0, 0, 0)
	if e != 0 {
		return false, e
	}
	if n == 0 {
		return false, nil
	}
	if n != 1 || p.Revents&^(int16(1|16)) != 0 || p.Revents&1 == 0 {
		return false, fmt.Errorf("unrecognized W1 pidfd event")
	}
	return true, nil
}

// Actual signal syscall result, not exit. No numeric PID fallback.
func w1Signal(fd int, sig syscall.Signal) (bool, error) {
	terminal, e := w1Terminal(fd)
	if e != nil || terminal {
		return false, e
	}
	_, _, errno := syscall.Syscall6(pidfdSendSignal, uintptr(fd), uintptr(sig), 0, 0, 0, 0)
	if errno == syscall.ESRCH {
		terminal, e = w1Terminal(fd)
		if e == nil && terminal {
			return false, nil
		}
	}
	if errno != 0 {
		return false, errno
	}
	return true, nil
}

// Positive live pidfd identity used ONLY to reject wrong-group/duplicate
// registration; signal target always the independently retained pidfd.
func w1PIDInfo(fd int) (int, error) {
	f, e := os.Open(fmt.Sprintf("/proc/self/fdinfo/%d", fd))
	if e != nil {
		return 0, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, maxControlRead+1))
	if e != nil || len(b) > maxControlRead {
		return 0, fmt.Errorf("invalid W1 pidfd info: %v", e)
	}
	pid := 0
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "Pid:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[0] != "Pid:" || pid != 0 {
			return 0, fmt.Errorf("malformed W1 pidfd identity")
		}
		n, e := uintText(fields[1])
		if e != nil || n == 0 || n > 1<<31-1 {
			return 0, fmt.Errorf("invalid W1 live pidfd identity")
		}
		pid = int(n)
	}
	if pid == 0 {
		return 0, fmt.Errorf("W1 PID identity unavailable")
	}
	return pid, nil
}
func (w *w1Cancellation) register(pidfd int) error {
	w.mu.Lock()
	if w.closed || w.revoked || w.n+w.registering >= len(w.fds) || pidfd < 0 {
		w.mu.Unlock()
		return fmt.Errorf("W1 registration refused")
	}
	w.registering++
	w.mu.Unlock()
	// Validation outside state mutex; revoke never waits on stalled syscall.
	fd := -1
	defer func() {
		w.mu.Lock()
		w.registering--
		w.mu.Unlock()
		if fd >= 0 {
			_ = syscall.Close(fd)
		}
	}()
	raw, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(pidfd), uintptr(syscall.F_DUPFD_CLOEXEC), 0)
	if errno != 0 {
		return errno
	}
	fd = int(raw)
	live, e := w1Signal(fd, 0)
	if e != nil || !live {
		return fmt.Errorf("W1 valid live pidfd required: %v", e)
	}
	pid, e := w1PIDInfo(fd)
	if e != nil {
		return e
	}
	if e = w.same(); e != nil {
		return e
	}
	path, e := processPath(pid)
	if e != nil || !strings.HasPrefix(path, filepath.Join(w.rel, "work")+"/") {
		return fmt.Errorf("W1 pidfd not in exact work descendants: %v", e)
	}
	if e = w.same(); e != nil {
		return e
	}
	after, e := w1PIDInfo(fd)
	if e != nil || after != pid {
		return fmt.Errorf("W1 pidfd identity changed: %v", e)
	}
	terminal, e := w1Terminal(fd)
	if e != nil || terminal {
		return fmt.Errorf("W1 pidfd not affirmatively live: %v", e)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.revoked || w.n >= len(w.fds) {
		return fmt.Errorf("W1 late registration refused")
	}
	for _, p := range w.fds[:w.n] {
		if p.pid == pid {
			return fmt.Errorf("duplicate W1 pidfd registration")
		}
	}
	w.fds[w.n] = w1CancelPID{fd: fd, pid: pid}
	w.n++
	fd = -1
	return nil
}
func (w *w1Cancellation) writeExactControl(f *os.File, value string) (time.Time, error) {
	if e := w.same(); e != nil {
		return time.Time{}, e
	}
	if f == nil {
		return time.Time{}, fmt.Errorf("missing prebound W1 control")
	}
	n, e := io.WriteString(f, value)
	if e != nil {
		return time.Time{}, e
	}
	if n != len(value) {
		return time.Time{}, io.ErrShortWrite
	}
	return time.Now(), w.same() // record issuance even if identity recheck fails
}
func (w *w1Cancellation) populated() (bool, error) {
	if e := w.same(); e != nil {
		return false, e
	}
	raw, e := readBoundControl(w.work, "cgroup.events", w.scratch[:])
	if e != nil {
		return false, e
	}
	m, e := pairs(raw, "populated")
	if e != nil || m["populated"] > 1 {
		return false, fmt.Errorf("W1 malformed populated evidence: %v", e)
	}
	if e = w.same(); e != nil {
		return false, e
	}
	return m["populated"] == 1, nil
}

// Missing/future clock, racing registration, action error or late closure
// fails the receipt even if physical cleanup is later observed. No new grace.
func (w *w1Cancellation) revoke(faultAt time.Time) (r w1CancellationReceipt, err error) {
	w.mu.Lock()
	if w.closed || w.revoked {
		w.mu.Unlock()
		return r, fmt.Errorf("W1 cancellation already consumed")
	}
	w.revoked = true
	w.active = true
	overlap := w.registering != 0
	fds, n := w.fds, w.n
	w.mu.Unlock()
	defer func() {
		r.FinishedAt = time.Now()
		if r.FaultAt.IsZero() || !r.FinishedAt.Before(r.FaultAt.Add(CleanupAllowance)) {
			if err == nil {
				err = fmt.Errorf("W1 completion beyond overall cleanup cutoff")
			}
		}
		w.mu.Lock()
		w.active = false
		w.mu.Unlock()
	}()
	record := func(e error) {
		if err == nil && e != nil {
			err = e
		}
	}
	faultAt, grace, verify, overall, clockErr := w1CancellationClocks(time.Now(), faultAt)
	record(clockErr)
	r.FaultAt, r.Registered = faultAt, n
	if overlap {
		record(fmt.Errorf("W1 cancellation raced unresolved registration"))
	}
	// Tighten ONLY after sticky aggregate revocation. Fresh exact readback
	// required; this doesn't qualify an external in-flight-birth barrier.
	_, fenceErr := w.writeExactControl(w.fence, "0")
	if fenceErr == nil {
		var raw string
		raw, fenceErr = readBoundControl(w.work, "pids.max", w.scratch[:])
		if fenceErr == nil && raw != "0" {
			fenceErr = fmt.Errorf("W1 pids.max fence readback mismatch")
		}
		if fenceErr == nil {
			fenceErr = w.same()
		}
	}
	if fenceErr == nil {
		r.FenceConfirmed, r.FenceAt = true, time.Now()
		if !r.FenceAt.Before(grace) {
			record(fmt.Errorf("W1 fence confirmed beyond original grace"))
		}
	} else {
		record(fmt.Errorf("W1 fence: %w", fenceErr))
	}
	for _, p := range fds[:n] {
		sent, e := w1Signal(p.fd, syscall.SIGTERM)
		record(e)
		if sent {
			r.TermSent++
			r.TermAt = time.Now()
		}
	}
	if !r.TermAt.IsZero() && !r.TermAt.Before(grace) {
		record(fmt.Errorf("W1 TERM beyond original grace"))
	}
	killAttempted := false
	for {
		// Actual work population + registered pidfds with fresh path identity;
		// not wait/reap/EOF or independent provider absence evidence.
		pop, e := w.populated()
		record(e)
		all := e == nil
		r.Terminal = 0
		for _, p := range fds[:n] {
			terminal, x := w1Terminal(p.fd)
			record(x)
			if x == nil && terminal {
				r.Terminal++
			} else {
				all = false
			}
		}
		if x := w.same(); x != nil {
			record(x)
			all = false
		}
		now := time.Now()
		if all && !pop {
			r.Empty, r.EmptyAt = true, now
			if !now.Before(verify) {
				record(fmt.Errorf("W1 independent closure beyond original verification cutoff"))
			}
			return r, err
		}
		if !now.Before(verify) {
			record(fmt.Errorf("W1 independent verification cutoff reached"))
		}
		if !killAttempted && !now.Before(grace) {
			killAttempted = true
			// One aggregate kill attempt on exact work; contradictory path is
			// never target. Also kill exact retained pidfds if needed.
			issued, x := w.writeExactControl(w.kill, "1")
			if !issued.IsZero() {
				r.KillSent, r.KillAt = true, issued
			}
			if x != nil {
				record(fmt.Errorf("W1 work kill: %w", x))
			}
			for _, p := range fds[:n] {
				_, x := w1Signal(p.fd, syscall.SIGKILL)
				record(x)
			}
			if !time.Now().Before(overall) {
				record(fmt.Errorf("W1 overall cleanup cutoff reached"))
				return r, err
			}
		}
		if !time.Now().Before(overall) {
			record(fmt.Errorf("W1 incomplete bounded cleanup"))
			return r, err
		}
		next := earliestTime(now.Add(2*time.Millisecond), overall)
		if !killAttempted {
			next = earliestTime(next, grace)
		}
		if time.Now().Before(verify) {
			next = earliestTime(next, verify)
		}
		time.Sleep(time.Until(next))
	}
}
func w1CancellationClocks(now, original time.Time) (fault, grace, verify, overall time.Time, err error) {
	if now.IsZero() || original.IsZero() || original.After(now) {
		// Unknown original clock never authorizes additional grace. The
		// remaining bounds are best-effort cleanup time only, not qualified.
		return now, now, now, now.Add(CleanupAllowance), fmt.Errorf("W1 original fault clock invalid")
	}
	grace, verify, overall = cleanupCutoffs(original)
	return original, grace, verify, overall, nil
}

// Closes independent handles, not original resources/reservation or provider
// state. Caller retains custody even on failure. No close during active work.
func (w *w1Cancellation) close() error {
	w.mu.Lock()
	if w.closed || w.active || w.registering != 0 {
		w.mu.Unlock()
		return fmt.Errorf("W1 close refused")
	}
	w.closed = true
	fds, n := w.fds, w.n
	w.mu.Unlock()
	var first error
	record := func(e error) {
		if first == nil && e != nil {
			first = e
		}
	}
	for _, p := range fds[:n] {
		record(syscall.Close(p.fd))
	}
	for _, f := range []*os.File{w.fence, w.kill, w.work, w.provider} {
		if f != nil {
			record(f.Close())
		}
	}
	if w.mount != nil {
		record(w.mount.Close())
	}
	return first
}
