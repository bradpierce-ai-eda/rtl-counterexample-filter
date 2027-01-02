//go:build darwin && arm64 && cgo

package darwin

/*
#include <errno.h>
#include <fcntl.h>
#include <stdint.h>
#include <sys/event.h>
#include <time.h>
#include <unistd.h>

// The caller holds Go's ForkLock while this descriptor receives CLOEXEC.
// The watcher never creates a process, acquires signal authority or reads RSS.
static int group_exit_watch_open(void) {
	int fd = kqueue();
	if (fd < 0) return -1;
	if (fcntl(fd, F_SETFD, FD_CLOEXEC) < 0) {
		close(fd);
		return -1;
	}
	return fd;
}

static int group_exit_watch_add(int fd, int pid, uint64_t token) {
	struct kevent ch;
	EV_SET(&ch, (uintptr_t)pid, EVFILT_PROC, EV_ADD | EV_ONESHOT,
		NOTE_EXIT, 0, (void *)(uintptr_t)token);
	// One change only. Neither success nor refusal establishes exit.
	return kevent(fd, &ch, 1, NULL, 0, NULL) == 0;
}

static int group_exit_watch_delete(int fd, int pid) {
	struct kevent ch;
	EV_SET(&ch, (uintptr_t)pid, EVFILT_PROC, EV_DELETE, 0, 0, NULL);
	errno = 0;
	if (kevent(fd, &ch, 1, NULL, 0, NULL) == 0) return 1;
	// A delivered oneshot may already have removed the knote.
	return errno == ENOENT || errno == ESRCH;
}

struct group_exit_event {
	uint64_t pid;
	uint64_t token;
	int is_exit;
};

static int group_exit_watch_wait(int fd, int64_t wait_ns,
		struct group_exit_event *out, int cap) {
	struct timespec timeout = {
		.tv_sec = (time_t)(wait_ns / 1000000000),
		.tv_nsec = (long)(wait_ns % 1000000000),
	};
	if (cap <= 0 || wait_ns < 0) return -1;
	struct kevent ev[cap];
	// Exactly one call, including on EINTR. No event or advisory failure
	// does not imply absence, and an event never implies current RSS.
	int n = kevent(fd, NULL, 0, ev, cap, &timeout);
	if (n < 0 || n > cap) return -1;
	for (int i = 0; i < n; i++) {
		out[i] = (struct group_exit_event) {
			.pid = (uint64_t)ev[i].ident,
			.token = (uint64_t)(uintptr_t)ev[i].udata,
			.is_exit = ev[i].filter == EVFILT_PROC &&
				(ev[i].fflags & NOTE_EXIT) != 0 &&
				(ev[i].flags & EV_ERROR) == 0,
		};
	}
	return n;
}

static void group_exit_watch_close(int fd) { close(fd); }
*/
import "C"

import (
	"math"
	"sort"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

type groupExitEvent struct {
	pid, token uint64
	isExit     bool
}

type groupExitWatchOps struct {
	live   func(pid, group int, birth memberBirth) bool
	add    func(pid int, token uint64) bool
	remove func(pid int) bool
	read   func(maxWait time.Duration) ([]groupExitEvent, bool)
	close  func()
}

type groupExitRegistration struct {
	birth    memberBirth
	token    uint64
	notified bool
}

// groupExitWatch is an optional, single-owner lifecycle hint for the
// root sampler. It is not an observation source and no decision may treat a
// watcher event as authorization to drop a member, reap, signal, or use a
// historical RSS sample when a fresh current measurement is required. The
// independent native group proof is still required after any notification.
// The root monitor goroutine owns all operations and the one descriptor.
type groupExitWatch struct {
	group     int
	lastToken uint64
	regs      map[int]groupExitRegistration
	ops       groupExitWatchOps
}

func newGroupExitWatchUsing(group int, ops groupExitWatchOps) *groupExitWatch {
	if group <= 1 || group > math.MaxInt32 || ops.live == nil || ops.add == nil ||
		ops.remove == nil || ops.read == nil || ops.close == nil {
		return nil
	}
	return &groupExitWatch{group: group, regs: make(map[int]groupExitRegistration), ops: ops}
}

// Affirmative same-birth and same-group live identity on two distinct native
// interfaces. Ordinary scheduler-state changes between reads are allowed;
// an exit flag or zombie is never accepted for attachment. Both this check
// and its recheck bracket the actual kqueue registration.
func watchExactLive(pid, group int, birth memberBirth) bool {
	return watchExactLiveWith(pid, group, birth, readGroupBSD, readGroupSysctl)
}

func watchExactLiveWith(pid, group int, birth memberBirth,
	bsd func(int, bool) (nativeGroupIdentity, error),
	sysctl func(int) (nativeGroupIdentity, error)) bool {
	b, bErr := bsd(pid, false)
	k, kErr := sysctl(pid)
	return bErr == nil && kErr == nil &&
		validGroupIdentity(b, pid, group) && validGroupIdentity(k, pid, group) &&
		sameGroupBirth(b, k) && b.birth == birth &&
		b.state != groupZombieState && k.state != groupZombieState &&
		!b.inexit && !k.inexit
}

func newGroupExitWatch(group int) *groupExitWatch {
	if group <= 1 || group > math.MaxInt32 {
		return nil
	}
	syscall.ForkLock.RLock()
	fd := C.group_exit_watch_open()
	syscall.ForkLock.RUnlock()
	if fd < 0 {
		return nil // an unavailable advisory watcher is not a proof failure
	}
	return newGroupExitWatchUsing(group, groupExitWatchOps{
		live: watchExactLive,
		add: func(pid int, token uint64) bool {
			return C.group_exit_watch_add(fd, C.int(pid), C.uint64_t(token)) != 0
		},
		remove: func(pid int) bool {
			return C.group_exit_watch_delete(fd, C.int(pid)) != 0
		},
		read: func(maxWait time.Duration) ([]groupExitEvent, bool) {
			var native [runner.MaxGroupMembers]C.struct_group_exit_event
			n := int(C.group_exit_watch_wait(fd, C.int64_t(maxWait), &native[0], C.int(len(native))))
			if n < 0 || n > len(native) {
				return nil, false
			}
			ev := make([]groupExitEvent, n)
			for i, v := range native[:n] {
				ev[i] = groupExitEvent{uint64(v.pid), uint64(v.token), v.is_exit != 0}
			}
			return ev, true
		},
		close: func() { C.group_exit_watch_close(fd) },
	})
}

// close is nil-safe and idempotent, including after advisory I/O failure.
func (w *groupExitWatch) close() {
	if w == nil || w.regs == nil {
		return
	}
	w.ops.close()
	w.regs = nil
}

func (w *groupExitWatch) drop(pid int) bool {
	if !w.ops.remove(pid) {
		// A failed delete must not allow replacement of a possibly still
		// attached old PID knote. Disable the whole advisory watcher.
		w.close()
		return false
	}
	delete(w.regs, pid)
	return true
}

func (w *groupExitWatch) eligible(pid int, m sampledMember) bool {
	return pid > 1 && pid <= math.MaxInt32 && pid != w.group &&
		!m.zombie && !m.exiting && !m.independent && validateSampledMember(m) == nil
}

// arm receives already positively observed current identities. It retains
// exact live registrations instead of reattaching on every group sample.
// Unobserved, removed, changed-birth, exiting, and zombie identities are
// always detached; the owned anchor's direct wait remains independent.
func (w *groupExitWatch) arm(known map[int]sampledMember) {
	if w == nil || w.regs == nil {
		return
	}
	if len(known) > runner.MaxGroupMembers {
		w.close() // never retain an unbounded registration set
		return
	}
	for pid, reg := range w.regs {
		m, ok := known[pid]
		if !ok || !w.eligible(pid, m) || m.birth != reg.birth || reg.notified {
			if !w.drop(pid) {
				return
			}
		}
	}
	pids := make([]int, 0, len(known))
	for pid, m := range known {
		if _, present := w.regs[pid]; !present && w.eligible(pid, m) {
			pids = append(pids, pid)
		}
	}
	sort.Ints(pids)
	for _, pid := range pids {
		birth := known[pid].birth
		if !w.ops.live(pid, w.group, birth) {
			continue
		}
		if w.lastToken == math.MaxUint64 {
			w.close() // never reuse a token, even after a failed attachment
			return
		}
		w.lastToken++
		token := w.lastToken
		if !w.ops.add(pid, token) || !w.ops.live(pid, w.group, birth) {
			// A failed or unconfirmed attachment never owns a usable
			// notification. Delete even on add failure so an ambiguous
			// kernel result cannot leave a later token bound to old state.
			if !w.drop(pid) {
				return
			}
			continue
		}
		w.regs[pid] = groupExitRegistration{birth: birth, token: token}
	}
}

// await returns true only for a token-bound NOTE_EXIT concerning at least
// one exact candidate. It may consume a previously delivered event from
// this watcher, otherwise it issues at most one bounded native wait. A true
// result is only a wake-up for the independent group proof. No retry or
// polling and no use of an unrelated member's event as a candidate signal.
func (w *groupExitWatch) await(candidates map[int]memberBirth, maxWait time.Duration) bool {
	if w == nil || w.regs == nil || len(candidates) == 0 ||
		len(candidates) > runner.MaxGroupMembers || maxWait < 0 ||
		maxWait > maxDisappearanceWait {
		return false
	}
	pending := false
	for pid, birth := range candidates {
		r, ok := w.regs[pid]
		if !ok || r.birth != birth {
			continue
		}
		if r.notified {
			return true
		}
		pending = true
	}
	if !pending {
		return false
	}
	events, ok := w.ops.read(maxWait)
	if !ok || len(events) > runner.MaxGroupMembers {
		w.close()
		return false
	}
	matched := false
	for _, ev := range events {
		if !ev.isExit || ev.pid == 0 || ev.pid > math.MaxInt32 ||
			ev.token == 0 {
			continue
		}
		pid := int(ev.pid)
		r, ok := w.regs[pid]
		if !ok || r.token != ev.token {
			continue
		}
		// Keep at most one advisory flag per attached exact identity,
		// including events delivered together for another candidate.
		r.notified = true
		w.regs[pid] = r
		if birth, ok := candidates[pid]; ok && birth == r.birth {
			matched = true
		}
	}
	return matched
}
