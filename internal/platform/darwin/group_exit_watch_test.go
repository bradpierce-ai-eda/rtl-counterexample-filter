//go:build darwin && arm64 && cgo

package darwin

import (
	"math"
	"slices"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

func watchLiveMember(pid int) sampledMember {
	return sampledMember{birth: memberBirth{uint64(pid), 1}, rss: 4096}
}

func TestGroupExitWatchExactLiveBracket(t *testing.T) {
	const pid, group = 19, 42
	good := nativeGroupIdentity{pid: pid, group: group, state: 2, birth: memberBirth{17, 31}}
	for _, tc := range []struct {
		name       string
		b, k       nativeGroupIdentity
		bErr, kErr error
		want       bool
	}{
		{"exact-live", good, good, nil, nil, true},
		{"scheduler-state-change", good, func() nativeGroupIdentity { x := good; x.state = 3; return x }(), nil, nil, true},
		{"zombie", good, func() nativeGroupIdentity { x := good; x.state = groupZombieState; return x }(), nil, nil, false},
		{"exiting", func() nativeGroupIdentity { x := good; x.inexit = true; return x }(), good, nil, nil, false},
		{"birth-changed", good, func() nativeGroupIdentity { x := good; x.birth.usec++; return x }(), nil, nil, false},
		{"group-changed", good, func() nativeGroupIdentity { x := good; x.group++; return x }(), nil, nil, false},
		{"pid-changed", good, func() nativeGroupIdentity { x := good; x.pid++; return x }(), nil, nil, false},
		{"malformed-state", good, func() nativeGroupIdentity { x := good; x.state = 0; return x }(), nil, nil, false},
		{"libproc-absent", good, good, errGroupNativeAbsent, nil, false},
		{"sysctl-absent", good, good, nil, errGroupNativeAbsent, false},
		{"sysctl-denied", good, good, nil, syscall.EPERM, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bCalls, kCalls := 0, 0
			got := watchExactLiveWith(pid, group, good.birth,
				func(p int, includeZombie bool) (nativeGroupIdentity, error) {
					bCalls++
					if p != pid || includeZombie {
						t.Fatal("attachment must independently check actual live PID")
					}
					return tc.b, tc.bErr
				},
				func(p int) (nativeGroupIdentity, error) {
					kCalls++
					if p != pid {
						t.Fatal("independent identity different PID")
					}
					return tc.k, tc.kErr
				})
			if got != tc.want || bCalls != 1 || kCalls != 1 {
				t.Fatalf("live=%v expected=%v native calls=%d/%d", got, tc.want, bCalls, kCalls)
			}
		})
	}
}

type watchTestBackend struct {
	added, removed []int
	liveCalls      []int
	tokens         map[int]uint64
	events         []groupExitEvent
	waits          []time.Duration
	addOK, readOK  bool
	removeOK       bool
	liveCheck      func(int, int, memberBirth) bool
	closed         int
}

func newWatchTestBackend() *watchTestBackend {
	return &watchTestBackend{tokens: make(map[int]uint64), addOK: true, readOK: true, removeOK: true}
}
func (b *watchTestBackend) watch(group int) *groupExitWatch {
	return newGroupExitWatchUsing(group, groupExitWatchOps{
		live: func(pid, group int, birth memberBirth) bool {
			b.liveCalls = append(b.liveCalls, pid)
			return b.liveCheck == nil || b.liveCheck(pid, group, birth)
		},
		add: func(pid int, token uint64) bool {
			b.added = append(b.added, pid)
			b.tokens[pid] = token
			return b.addOK
		},
		remove: func(pid int) bool {
			b.removed = append(b.removed, pid)
			return b.removeOK
		},
		read: func(wait time.Duration) ([]groupExitEvent, bool) {
			b.waits = append(b.waits, wait)
			ev := b.events
			b.events = nil
			return ev, b.readOK
		},
		close: func() { b.closed++ },
	})
}

func TestGroupExitWatchTokenAndBirthBound(t *testing.T) {
	const group, pid, other = 42, 19, 20
	b := newWatchTestBackend()
	w := b.watch(group)
	defer w.close()
	a := watchLiveMember(pid)
	o := watchLiveMember(other)
	known := map[int]sampledMember{
		group: watchLiveMember(group),
		pid:   a,
		other: o,
		21:    {birth: memberBirth{21, 1}, zombie: true, independent: true},
		22:    {birth: memberBirth{22, 1}, rss: 4096, exiting: true, independent: true, opaqueStart: 100, exitStamp: 200},
		23:    {birth: memberBirth{23, 1}}, // missing RSS
	}
	b.liveCheck = func(pid, gotGroup int, birth memberBirth) bool {
		return gotGroup == group && known[pid].birth == birth
	}
	w.arm(known)
	if !slices.Equal(b.added, []int{pid, other}) ||
		!slices.Equal(b.liveCalls, []int{pid, pid, other, other}) || len(w.regs) != 2 || b.tokens[pid] == b.tokens[other] {
		t.Fatalf("unexpected attach provenance calls %v/%v registrations=%+v", b.added, b.liveCalls, w.regs)
	}
	oldToken := b.tokens[pid]
	w.arm(known)
	if len(b.added) != 2 || len(b.liveCalls) != 4 {
		t.Fatalf("stable identity reattached: %+v", b)
	}
	if w.await(map[int]memberBirth{pid: {99, 1}}, time.Millisecond) ||
		w.await(map[int]memberBirth{pid: a.birth}, maxDisappearanceWait+time.Nanosecond) ||
		w.await(map[int]memberBirth{group: known[group].birth}, time.Millisecond) ||
		w.await(map[int]memberBirth{pid: a.birth}, -time.Nanosecond) ||
		len(b.waits) != 0 {
		t.Fatalf("ineligible attachment waited: %v", b.waits)
	}
	// Wrong token, unrelated correct token, and non-exit event cannot
	// constitute a matching notification for this candidate.
	b.events = []groupExitEvent{
		{uint64(pid), oldToken + 17, true},
		{uint64(other), b.tokens[other], true},
		{uint64(pid), oldToken, false},
	}
	if w.await(map[int]memberBirth{pid: a.birth}, 2*time.Millisecond) ||
		!slices.Equal(b.waits, []time.Duration{2 * time.Millisecond}) {
		t.Fatal("unrelated/stale/non-exit event accepted or extra wait issued")
	}
	if !w.await(map[int]memberBirth{other: o.birth}, 0) || len(b.waits) != 1 {
		t.Fatal("already read matching token notification not retained")
	}
	// Old PID reuse invalidates its registration/token. One new bracketed
	// attach installs a new token; an old delayed event must never be
	// interpreted as the changed-birth process's event.
	a.birth.usec++
	known[pid] = a
	delete(known, other)
	w.arm(known)
	if b.tokens[pid] <= oldToken || len(w.regs) != 1 || len(b.removed) != 2 ||
		!slices.Contains(b.removed, pid) || !slices.Contains(b.removed, other) ||
		len(b.liveCalls) != 6 {
		t.Fatalf("changed birth not independently reattached: %+v", b)
	}
	b.events = []groupExitEvent{{uint64(pid), oldToken, true}}
	if w.await(map[int]memberBirth{pid: a.birth}, time.Millisecond) || len(b.waits) != 2 {
		t.Fatal("delayed notification from former token accepted")
	}
	b.events = []groupExitEvent{{uint64(pid), b.tokens[pid], true}}
	if !w.await(map[int]memberBirth{pid: a.birth}, time.Millisecond) || len(b.waits) != 3 {
		t.Fatal("matching new token not accepted from single read")
	}
	w.close()
	w.close()
	w.arm(known)
	if b.closed != 1 || w.await(map[int]memberBirth{pid: a.birth}, time.Millisecond) {
		t.Fatal("closed advisory watcher retained active attachment")
	}
}

func TestGroupExitWatchFailedRegistrationAndUnavailable(t *testing.T) {
	const group, pid = 42, 19
	m := watchLiveMember(pid)
	known := map[int]sampledMember{pid: m}
	t.Run("pre-identity-failed", func(t *testing.T) {
		b := newWatchTestBackend()
		b.liveCheck = func(int, int, memberBirth) bool { return false }
		w := b.watch(group)
		defer w.close()
		w.arm(known)
		if len(b.added) != 0 || len(b.liveCalls) != 1 || len(w.regs) != 0 {
			t.Fatalf("unvalidated attach %+v", b)
		}
	})
	t.Run("post-identity-failed", func(t *testing.T) {
		b := newWatchTestBackend()
		b.liveCheck = func(int, int, memberBirth) bool { return len(b.liveCalls) == 1 }
		w := b.watch(group)
		defer w.close()
		w.arm(known)
		if len(b.liveCalls) != 2 || len(b.added) != 1 || len(b.removed) != 1 || len(w.regs) != 0 {
			t.Fatalf("unconfirmed attach retained %+v", b)
		}
		if w.await(map[int]memberBirth{pid: m.birth}, time.Millisecond) || len(b.waits) != 0 {
			t.Fatal("failed bracket became event authority")
		}
	})
	t.Run("add-error", func(t *testing.T) {
		b := newWatchTestBackend()
		b.addOK = false
		w := b.watch(group)
		defer w.close()
		w.arm(known)
		if len(b.added) != 1 || len(b.removed) != 1 || len(w.regs) != 0 {
			t.Fatalf("failed add left usable token %+v", b)
		}
	})
	t.Run("delete-unknown", func(t *testing.T) {
		b := newWatchTestBackend()
		b.removeOK = false
		w := b.watch(group)
		defer w.close()
		w.arm(known)
		w.arm(nil)
		w.arm(known)
		if b.closed != 1 || len(b.added) != 1 || len(b.removed) != 1 || w.regs != nil {
			t.Fatalf("ambiguous delete did not disable watcher %+v", b)
		}
	})
	t.Run("timeout-one-read", func(t *testing.T) {
		b := newWatchTestBackend()
		w := b.watch(group)
		defer w.close()
		w.arm(known)
		if w.await(map[int]memberBirth{pid: m.birth}, maxDisappearanceWait) ||
			!slices.Equal(b.waits, []time.Duration{maxDisappearanceWait}) || b.closed != 0 {
			t.Fatal("native timeout retried, disabled healthy watcher or treated as an exit")
		}
	})
	t.Run("read-error-no-retry", func(t *testing.T) {
		b := newWatchTestBackend()
		b.readOK = false
		w := b.watch(group)
		defer w.close()
		w.arm(known)
		if w.await(map[int]memberBirth{pid: m.birth}, time.Millisecond) ||
			w.await(map[int]memberBirth{pid: m.birth}, time.Millisecond) ||
			len(b.waits) != 1 || b.closed != 1 {
			t.Fatal("native wait error retried or treated as notification")
		}
	})
	t.Run("registration-cap", func(t *testing.T) {
		b := newWatchTestBackend()
		w := b.watch(group)
		defer w.close()
		tooMany := map[int]sampledMember{}
		for i := 0; i < runner.MaxGroupMembers+1; i++ {
			tooMany[100+i] = watchLiveMember(100 + i)
		}
		w.arm(tooMany)
		if b.closed != 1 || len(b.added) != 0 {
			t.Fatal("overlarge registry not refused")
		}
	})
	t.Run("event-bound", func(t *testing.T) {
		b := newWatchTestBackend()
		w := b.watch(group)
		defer w.close()
		w.arm(known)
		b.events = make([]groupExitEvent, runner.MaxGroupMembers+1)
		b.events[0] = groupExitEvent{uint64(pid), b.tokens[pid], true}
		if w.await(map[int]memberBirth{pid: m.birth}, time.Millisecond) ||
			len(b.waits) != 1 || b.closed != 1 {
			t.Fatal("overlarge advisory batch accepted")
		}
	})
	t.Run("token-overflow", func(t *testing.T) {
		b := newWatchTestBackend()
		w := b.watch(group)
		defer w.close()
		w.lastToken = math.MaxUint64
		w.arm(known)
		if b.closed != 1 || len(b.added) != 0 {
			t.Fatal("token reused or overflowed")
		}
	})
	t.Run("nil-safe", func(t *testing.T) {
		var w *groupExitWatch
		w.close()
		w.arm(known)
		if w.await(map[int]memberBirth{pid: m.birth}, time.Millisecond) {
			t.Fatal("unavailable watcher supplied evidence")
		}
	})
}
