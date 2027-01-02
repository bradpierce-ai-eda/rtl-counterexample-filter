//go:build darwin && arm64 && cgo

package darwin

import (
	"errors"
	"fmt"
	"syscall"
)

// A childIdentity is minted for an actual created, unreaped direct child,
// never from group enumeration, a worker receipt, a marker or an exit
// notification. The direct owner must not reap concurrently with this proof.
type childIdentity struct {
	pid, group int
	sec, usec  uint64
}

func (id childIdentity) valid() bool {
	return id.pid > 0 && id.group > 0 && id.sec > 0 && id.usec < 1_000_000
}

// A positive rss is an exact current task observation at its read time, never
// exit rusage. It may precede a positive owned exit or a failed final owner
// read. Charge it even in the latter case, but only as a partial measurement.
type childObservation struct {
	exited, reconciled bool
	transition         bool // P1 actor-proved incomplete phase; not terminal or measured
	rss                uint64
	p1ScopeLimit       bool // actor independently observed a sticky scoped limit failure
}

// No independent historical RSS source is available on this path. The
// direct-owner waitid(WNOWAIT) is independent of the typed libproc reads.
type childLifecycleReads struct {
	wait func(int) (bool, error)
	bsd  func(int, bool) (nativeGroupIdentity, error)
	task func(int) (nativeGroupTask, error)
}

func nativeChildLifecycleReads() childLifecycleReads {
	return childLifecycleReads{wait: observeExit, bsd: readGroupBSD, task: readGroupTask}
}

func exactChildIdentity(id nativeGroupIdentity, pid, group int, expected *childIdentity) (childIdentity, error) {
	if !validGroupIdentity(id, pid, group) {
		return childIdentity{}, fmt.Errorf("owned child native identity/state mismatch")
	}
	bound := childIdentity{pid: pid, group: group, sec: id.birth.sec, usec: id.birth.usec}
	if expected != nil && bound != *expected {
		return childIdentity{}, fmt.Errorf("owned child birth identity changed")
	}
	return bound, nil
}

// This is a fixed observation proof, not another attempt to measure the
// process. After typed absence or a same-birth zombie the nonreaping direct
// owner alone can positively establish that its child has exited. Negative,
// denied or unavailable waitid never licenses zero RSS for an unmeasured
// live process. At initial binding even positive exit cannot substitute for
// the missing positive current task measurement.
func proveChildTransition(pid int, expected *childIdentity, reads childLifecycleReads) (childIdentity, childObservation, error) {
	exited, err := reads.wait(pid)
	if err != nil {
		return childIdentity{}, childObservation{}, fmt.Errorf("owned child terminal observation: %w", err)
	}
	if !exited {
		return childIdentity{}, childObservation{}, fmt.Errorf("owned child exit transition remains unresolved")
	}
	if expected == nil {
		return childIdentity{}, childObservation{exited: true}, fmt.Errorf("owned child exited before positive live birth/RSS observation")
	}
	return *expected, childObservation{exited: true, reconciled: true}, nil
}

// Observe through one direct-owner bracket: a nonreaping waitid before the
// typed identity and current task RSS read, and one nonreaping waitid after.
// Only affirmative native absence or the exact same-birth positive zombie
// enables the terminal branch. No sleeping, retries, historical RSS, state
// disagreement waiver, or inference from ordinary ESRCH is involved.
// Positive live measurement is allowed even during exit, but only while
// task RSS itself remains available. The final owner check is independent.
func observeOwnedChildWith(pid, group int, expected *childIdentity, reads childLifecycleReads) (childIdentity, childObservation, error) {
	if pid <= 0 || group <= 0 || (expected != nil && (!expected.valid() || expected.pid != pid || expected.group != group)) ||
		reads.wait == nil || reads.bsd == nil || reads.task == nil {
		return childIdentity{}, childObservation{}, fmt.Errorf("missing owned child identity or lifecycle source")
	}
	exited, err := reads.wait(pid)
	if err != nil {
		return childIdentity{}, childObservation{}, err
	}
	if exited {
		if expected == nil {
			return childIdentity{}, childObservation{exited: true}, fmt.Errorf("owned child exited before live birth/RSS observation")
		}
		return *expected, childObservation{exited: true}, nil
	}
	b, err := reads.bsd(pid, false)
	if errors.Is(err, errGroupNativeAbsent) {
		return proveChildTransition(pid, expected, reads)
	}
	if err != nil {
		return childIdentity{}, childObservation{}, err
	}
	bound, err := exactChildIdentity(b, pid, group, expected)
	if err != nil {
		return childIdentity{}, childObservation{}, err
	}
	if b.state == groupZombieState {
		return proveChildTransition(pid, expected, reads)
	}
	task, err := reads.task(pid)
	if errors.Is(err, errGroupNativeAbsent) {
		return proveChildTransition(pid, expected, reads)
	}
	if err != nil {
		return childIdentity{}, childObservation{}, err
	}
	if _, err = exactChildIdentity(task.id, pid, group, &bound); err != nil {
		return childIdentity{}, childObservation{}, err
	}
	if task.id.state == groupZombieState {
		return proveChildTransition(pid, expected, reads)
	}
	if b.inexit && !task.id.inexit {
		return childIdentity{}, childObservation{}, fmt.Errorf("owned child exit state contradiction")
	}
	if task.rss == 0 {
		return childIdentity{}, childObservation{}, fmt.Errorf("owned live child RSS not measured")
	}
	obs := childObservation{rss: task.rss}
	obs.exited, err = reads.wait(pid)
	if err != nil {
		// The measured current RSS is a prior positive charge even though
		// ownership verification failed. Never return new signal authority.
		return childIdentity{}, obs, fmt.Errorf("owned child final observation: %w", err)
	}
	return bound, obs, nil
}

func bindChild(pid, group int) (childIdentity, childObservation, error) {
	return observeOwnedChildWith(pid, group, nil, nativeChildLifecycleReads())
}

func sampleOwnedChild(id childIdentity) (childObservation, error) {
	_, obs, err := observeOwnedChildWith(id.pid, id.group, &id, nativeChildLifecycleReads())
	return obs, err
}

// Compatibility with the existing isolated scoped ownership fixture. It does
// not turn a failed or historical measurement into current live RSS.
func sampleChild(id childIdentity) (bool, uint64, error) {
	obs, err := sampleOwnedChild(id)
	return obs.exited, obs.rss, err
}

// Preserve the independently observed measurement even when signalling
// itself is refused. A direct-owner positive exit never authorizes a signal.
// A successful live bracket pins the native unreaped PID through Kill; if
// the kernel reports ESRCH for this one operation, one independent waitid
// may establish that the still-owned child has exited. This is a completion
// check, not a repeated signal or wait.
type childSignalObservation struct {
	sample    childObservation
	sampleErr error
	signalErr error
}

func signalChildWith(id childIdentity, signal syscall.Signal, reads childLifecycleReads, kill func(int, syscall.Signal) error) childSignalObservation {
	_, obs, err := observeOwnedChildWith(id.pid, id.group, &id, reads)
	res := childSignalObservation{sample: obs, sampleErr: err}
	if err != nil || obs.exited {
		return res
	}
	if kill == nil {
		res.signalErr = fmt.Errorf("owned child signal source missing")
		return res
	}
	res.signalErr = kill(id.pid, signal)
	if errors.Is(res.signalErr, syscall.ESRCH) {
		exited, exitErr := reads.wait(id.pid)
		if exitErr != nil {
			res.signalErr = errors.Join(res.signalErr, exitErr)
		} else if exited {
			res.sample.exited = true
			res.sample.reconciled = true
			res.signalErr = nil
		}
	}
	return res
}

func signalOwnedChild(id childIdentity, signal syscall.Signal) childSignalObservation {
	return signalChildWith(id, signal, nativeChildLifecycleReads(), syscall.Kill)
}

func signalChild(id childIdentity, signal syscall.Signal) error {
	res := signalOwnedChild(id, signal)
	return errors.Join(res.sampleErr, res.signalErr)
}
