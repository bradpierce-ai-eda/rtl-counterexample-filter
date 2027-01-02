//go:build darwin && arm64 && cgo

package darwin

import (
	"errors"
	"syscall"
	"testing"
	"time"
)

func monoIdentity(pid, group int, m sampledMember) nativeGroupIdentity {
	id := nativeGroupIdentity{pid: pid, group: group, birth: m.birth, state: 2, inexit: m.exiting}
	if m.zombie {
		id.state = groupZombieState
		id.inexit = true
	}
	return id
}

func TestMonotonicGroupProof(t *testing.T) {
	const anchor, a, b = 42, 11, 12
	for _, tc := range []string{"zombie-removal", "historical-removal", "typed-hint", "historical-to-zombie", "historical-still-live", "unconfirmed-removal", "added-member", "census-omission", "wrong-group", "birth-change", "denied-absence", "reappearance", "state-change", "resurrection", "observer-error", "hint-still-listed", "expired"} {
		t.Run(tc, func(t *testing.T) {
			root := groupMemberLiveFixture(anchor, 100)
			survivor := groupMemberLiveFixture(b, 60)
			z := groupMemberIndependentZombieFixture(a)
			old := z
			if tc == "historical-removal" || tc == "historical-to-zombie" || tc == "historical-still-live" || tc == "resurrection" {
				old = groupMemberExitingFixture(a, time.Millisecond)
			}
			if tc == "unconfirmed-removal" {
				old = groupMemberLiveFixture(a, 25)
			}
			first := groupSample{ids: []int{anchor, a, b}}
			prev := map[int]sampledMember{anchor: root, a: old, b: survivor}
			var hint *groupRemovalHint
			if tc == "typed-hint" || tc == "hint-still-listed" {
				hint = &groupRemovalHint{id: monoIdentity(a, anchor, z)}
				delete(prev, a)
			}
			for pid, m := range prev {
				if err := addSampledMember(&first, anchor, pid, m); err != nil {
					t.Fatal(err)
				}
			}
			ids := []int{anchor, b}
			fresh := map[int]sampledMember{anchor: root, b: survivor}
			if tc == "historical-to-zombie" || tc == "historical-still-live" || tc == "resurrection" || tc == "hint-still-listed" {
				ids = append(ids, a)
				fresh[a] = z
			}
			if tc == "historical-still-live" {
				fresh[a] = old
			}
			if tc == "resurrection" {
				fresh[a] = groupMemberLiveFixture(a, 25)
			}
			if tc == "added-member" {
				ids = append(ids, 99)
				fresh[99] = groupMemberLiveFixture(99, 20)
			}
			lc, cc, ac := 0, 0, 0
			clock := time.Unix(100, 0)
			s, e := proveMonotonicGroup(anchor, false, first, prev, hint,
				func() ([]int, error) {
					lc++
					if lc > 3 {
						t.Fatal("extra list")
					}
					return ids, nil
				},
				func(pid int) (sampledMember, error) {
					if tc == "observer-error" && pid == b {
						return sampledMember{}, syscall.EPERM
					}
					return fresh[pid], nil
				},
				func() (map[int]nativeGroupIdentity, error) {
					cc++
					if cc > 3 {
						t.Fatal("extra census")
					}
					c := map[int]nativeGroupIdentity{}
					for pid, m := range fresh {
						c[pid] = monoIdentity(pid, anchor, m)
					}
					switch tc {
					case "census-omission":
						delete(c, b)
					case "wrong-group":
						v := c[b]
						v.group++
						c[b] = v
					case "birth-change":
						v := c[b]
						v.birth.sec++
						c[b] = v
					case "state-change":
						if cc > 1 {
							v := c[b]
							v.state = groupZombieState
							c[b] = v
						}
					case "expired":
						clock = clock.Add(maxDisappearanceWait)
					}
					return c, nil
				},
				func(pid int) error {
					ac++
					if ac > 2 || pid != a {
						t.Fatal("unbound/extra absence")
					}
					if tc == "denied-absence" {
						return syscall.EPERM
					}
					if tc == "reappearance" && ac == 2 {
						return errors.New("PID present")
					}
					return nil
				},
				func() time.Time { return clock }, nil)
			ok := tc == "zombie-removal" || tc == "historical-removal" || tc == "typed-hint" || tc == "historical-to-zombie"
			if ok {
				if e != nil || !s.monotonicProof || s.exiting != 0 || s.rss != 160 || s.live != 2 || s.observedPartialRSS < 160 || lc != 3 || cc != 3 {
					t.Fatalf("fresh proof incomplete: %+v %v list=%d census=%d absence=%d", s, e, lc, cc, ac)
				}
				if tc == "historical-to-zombie" {
					if s.monotonicRemoved != 0 || s.zombies != 1 || ac != 0 {
						t.Fatalf("present zombie %+v", s)
					}
				} else if s.monotonicRemoved != 1 || s.zombies != 0 || ac != 2 {
					t.Fatalf("removal %+v", s)
				}
			} else if e == nil || s.monotonicProof || s.rss != 0 || s.live != 0 || s.monotonicRemoved != 0 || s.observedPartialRSS < 160 {
				t.Fatalf("failed proof falsely known or lost charge: %+v %v", s, e)
			}
			if old.exiting && (s.priorExitRSS != old.rss || s.priorExitMixedRSS < 160+old.rss || s.priorExiting != 1) {
				t.Fatalf("historical charge lost %+v", s)
			}
		})
	}
}

// An exact advisory NOTE_EXIT must not justify dropping still-listed members
// or treating their historical RSS as current. The proof must refuse.
func TestMonotonicEventAdvisoryOnly(t *testing.T) {
	const anchor, a = 42, 11
	root, old := groupMemberLiveFixture(anchor, 100), groupMemberExitingFixture(a, time.Millisecond)
	first := groupSample{ids: []int{anchor, a}}
	prev := map[int]sampledMember{anchor: root, a: old}
	for pid, m := range prev {
		if err := addSampledMember(&first, anchor, pid, m); err != nil {
			t.Fatal(err)
		}
	}
	reads := 0
	w := newGroupExitWatchUsing(anchor, groupExitWatchOps{
		live: func(int, int, memberBirth) bool { return true }, add: func(int, uint64) bool { return true }, remove: func(int) bool { return true }, close: func() {},
		read: func(wait time.Duration) ([]groupExitEvent, bool) {
			reads++
			if reads != 1 || wait > 2*time.Millisecond {
				t.Fatalf("unbounded event wait %v", wait)
			}
			return []groupExitEvent{{uint64(a), 1, true}}, true
		},
	})
	defer w.close()
	w.arm(map[int]sampledMember{a: groupMemberLiveFixture(a, 70)})
	s, e := proveMonotonicGroup(anchor, false, first, prev, nil, func() ([]int, error) { return first.ids, nil }, func(pid int) (sampledMember, error) { return prev[pid], nil }, func() (map[int]nativeGroupIdentity, error) {
		return map[int]nativeGroupIdentity{anchor: monoIdentity(anchor, anchor, root), a: monoIdentity(a, anchor, old)}, nil
	}, func(int) error { t.Fatal("unjustified absence"); return nil }, time.Now, w)
	if e == nil || !s.eventObserved || s.monotonicProof || s.rss != 0 || s.monotonicRemoved != 0 || s.priorExitRSS != 70 || s.priorExitMixedRSS != 170 || reads != 1 {
		t.Fatalf("advisory event overrode proof: %+v %v", s, e)
	}
}

func TestMonotonicHintDoesNotRestartExitOnlyRecheck(t *testing.T) {
	const anchor, a = 42, 11
	z := groupMemberIndependentZombieFixture(a)
	lc, oc := 0, 0
	s, e := sampleGroupWithIndependent(anchor, true, func() ([]int, error) { lc++; return []int{anchor, a}, nil }, func(pid int) (sampledMember, error) {
		oc++
		if oc == 1 {
			return z, nil
		}
		return sampledMember{}, &groupRemovalHint{id: monoIdentity(a, anchor, z)}
	}, func() (map[int]nativeGroupIdentity, error) {
		t.Fatal("independent proof restarted after exit-only recheck")
		return nil, nil
	}, func(int) error { t.Fatal("unexpected absence proof"); return nil })
	if e == nil || s.monotonicProof || s.live != 0 || s.rss != 0 || lc != 2 || oc != 2 {
		t.Fatalf("recheck failure lost: %+v %v lists=%d observes=%d", s, e, lc, oc)
	}
}

func TestMonotonicTypedHintEligibility(t *testing.T) {
	const anchor, a = 42, 11
	base := nativeGroupIdentity{pid: a, group: anchor, birth: memberBirth{11, 1}, state: groupZombieState, inexit: true}
	for _, tc := range []string{"positive-zombie", "positive-exiting", "ordinary-live", "reverse", "denied", "wrong-group", "changed-birth", "resurrected"} {
		t.Run(tc, func(t *testing.T) {
			b, k := base, base
			var be, ke error
			ke = errGroupNativeAbsent
			var prior *nativeGroupIdentity
			switch tc {
			case "positive-exiting":
				b.state = 2
			case "ordinary-live":
				b.state = 2
				b.inexit = false
			case "reverse":
				be = errGroupNativeAbsent
				ke = nil
			case "denied":
				ke = syscall.EPERM
			case "wrong-group":
				b.group++
			case "changed-birth":
				p := base
				p.birth.sec++
				prior = &p
			case "resurrected":
				p := base
				prior = &p
				b.state = 2
			}
			_, e := independentGroupMember(a, anchor, prior, nativeGroupReads{bsd: func(int, bool) (nativeGroupIdentity, error) { return b, be }, sysctl: func(int) (nativeGroupIdentity, error) { return k, ke }})
			var h *groupRemovalHint
			want := tc == "positive-zombie" || tc == "positive-exiting"
			if e == nil || errors.Is(e, syscall.ESRCH) || errors.As(e, &h) != want {
				t.Fatalf("hint eligibility %s: %v", tc, e)
			}
		})
	}
}

// Multiple ordered contractions are not a retry or a blanket permission
// for absence. Each lost birth needs its own exit fact and dual absence,
// and both fresh passes must positively measure all final survivors.
func TestMonotonicMultipleOrderedRemovals(t *testing.T) {
	const root, a, b, c, d, live = 42, 11, 12, 13, 14, 15
	for _, tc := range []string{"multiple", "unknown-removal", "late-loss", "reappears", "wrong-birth", "denied", "reverse-zombie"} {
		t.Run(tc, func(t *testing.T) {
			prev := map[int]sampledMember{
				root: groupMemberLiveFixture(root, 100), live: groupMemberLiveFixture(live, 60),
				a: groupMemberIndependentZombieFixture(a), b: groupMemberIndependentZombieFixture(b),
				c: groupMemberLiveFixture(c, 30), d: groupMemberLiveFixture(d, 40),
			}
			if tc == "unknown-removal" {
				prev[b] = groupMemberLiveFixture(b, 50)
			}
			first := groupSample{ids: []int{root, a, b, c, d, live}}
			for pid, m := range prev {
				if err := addSampledMember(&first, root, pid, m); err != nil {
					t.Fatal(err)
				}
			}
			phase := 0
			absences := map[int]int{}
			s, err := proveMonotonicGroup(root, false, first, prev, nil,
				func() ([]int, error) {
					phase++
					switch phase {
					case 1:
						return []int{root, a, b, c, d, live}, nil
					case 2:
						return []int{root, c, d, live}, nil
					case 3:
						if tc == "reappears" {
							return []int{root, a, d, live}, nil
						}
						if tc == "late-loss" {
							return []int{root, live}, nil
						}
						return []int{root, d, live}, nil
					default:
						t.Fatal("extra roster")
						return nil, nil
					}
				},
				func(pid int) (sampledMember, error) {
					if tc == "denied" && phase == 2 && pid == live {
						return sampledMember{}, syscall.EPERM
					}
					if pid == c || pid == d && phase == 2 {
						if tc == "reverse-zombie" && pid == d {
							return prev[d], nil
						}
						return groupMemberIndependentZombieFixture(pid), nil
					}
					return prev[pid], nil
				},
				func() (map[int]nativeGroupIdentity, error) {
					res := map[int]nativeGroupIdentity{root: monoIdentity(root, root, prev[root]), live: monoIdentity(live, root, prev[live])}
					res[d] = monoIdentity(d, root, prev[d])
					if phase == 1 {
						res[b] = monoIdentity(b, root, prev[b])
						res[c] = monoIdentity(c, root, prev[c])
					} else if !(phase == 3 && tc == "late-loss") {
						res[d] = monoIdentity(d, root, groupMemberIndependentZombieFixture(d))
						if tc == "wrong-birth" {
							x := res[d]
							x.birth.sec++
							res[d] = x
						}
					} else {
						delete(res, d)
					}
					return res, nil
				},
				func(pid int) error {
					absences[pid]++
					if pid != a && pid != b && pid != c {
						t.Fatal("unestablished absence", pid)
					}
					return nil
				},
				func() time.Time { return time.Unix(123, 0) }, nil)
			if tc == "multiple" {
				if err != nil || !s.monotonicProof || s.monotonicRemoved != 3 || s.live != 2 || s.zombies != 1 ||
					s.rss != 160 || s.observedPartialRSS < 230 || phase != 3 ||
					absences[a] != 2 || absences[b] != 2 || absences[c] != 2 {
					t.Fatalf("ordered proof: %+v %v %v", s, err, absences)
				}
			} else if err == nil || s.monotonicProof || s.rss != 0 || s.observedPartialRSS < 230 {
				t.Fatalf("unexpected accepted or lost RSS: %+v %v", s, err)
			}
		})
	}
}

// A specifically observed forward terminal transition has its own fixed
// certificate stage. Historical measurements remain separately charged.
func TestMonotonicMiddleTerminalCertificate(t *testing.T) {
	const root, a = 42, 11
	for _, tc := range []string{"history", "typed-forward", "still-exiting", "wrong-birth", "denied", "live", "expired", "dual-absence-reappears", "dual-absence-list-only", "history-stamp", "history-rss", "history-age", "history-opaque", "census-exit-reversal", "reverse-typed", "late-live-task"} {
		t.Run(tc, func(t *testing.T) {
			r := groupMemberLiveFixture(root, 100)
			h := groupMemberExitingFixture(a, time.Millisecond)
			z := groupMemberIndependentZombieFixture(a)
			l := groupMemberLiveFixture(a, 70)
			old := h
			if tc == "typed-forward" || tc == "late-live-task" || tc == "census-exit-reversal" {
				old = l
			}
			if tc == "dual-absence-reappears" || tc == "dual-absence-list-only" || tc == "reverse-typed" {
				old = z
			}
			first := groupSample{ids: []int{root, a}}
			for pid, m := range map[int]sampledMember{root: r, a: old} {
				if e := addSampledMember(&first, root, pid, m); e != nil {
					t.Fatal(e)
				}
			}
			phase, readA := 0, 0
			clock := time.Unix(5, 0)
			s, e := proveMonotonicGroup(root, false, first, map[int]sampledMember{root: r, a: old}, nil,
				func() ([]int, error) {
					phase++
					if phase > 3 {
						t.Fatal("extra roster")
					}
					return []int{root, a}, nil
				},
				func(pid int) (sampledMember, error) {
					if pid == root {
						return r, nil
					}
					readA++
					if tc == "late-live-task" || tc == "census-exit-reversal" {
						return l, nil
					}
					if phase == 1 {
						switch tc {
						case "typed-forward", "reverse-typed":
							return sampledMember{}, &groupRemovalHint{id: monoIdentity(a, root, z), stillListed: true}
						case "dual-absence-reappears", "dual-absence-list-only":
							return sampledMember{}, syscall.ESRCH
						case "history-stamp":
							x := h
							x.exitStamp++
							return x, nil
						case "history-rss":
							x := h
							x.rss++
							return x, nil
						case "history-age":
							x := h
							x.exitAge--
							return x, nil
						case "history-opaque":
							x := h
							x.opaqueStart++
							return x, nil
						default:
							return h, nil
						}
					}
					if readA == 2 {
						switch tc {
						case "denied":
							return sampledMember{}, syscall.EPERM
						case "wrong-birth":
							x := z
							x.birth.sec++
							return x, nil
						case "live":
							return l, nil
						case "expired":
							clock = clock.Add(maxDisappearanceWait)
						}
					}
					return z, nil
				},
				func() (map[int]nativeGroupIdentity, error) {
					m := z
					if phase == 1 {
						m = old
					}
					if tc == "still-exiting" {
						m = h
					}
					if tc == "late-live-task" && phase < 3 {
						m = l
					}
					if tc == "dual-absence-list-only" && phase == 2 {
						return map[int]nativeGroupIdentity{root: monoIdentity(root, root, r)}, nil
					}
					if tc == "census-exit-reversal" {
						x := monoIdentity(a, root, l)
						x.inexit = phase == 1
						return map[int]nativeGroupIdentity{root: monoIdentity(root, root, r), a: x}, nil
					}
					return map[int]nativeGroupIdentity{root: monoIdentity(root, root, r), a: monoIdentity(a, root, m)}, nil
				},
				func(int) error { t.Fatal("still-listed member cannot be absent"); return nil }, func() time.Time { return clock }, nil)
			switch tc {
			case "history", "typed-forward":
				if e != nil || !s.monotonicProof || s.live != 1 || s.zombies != 1 || s.rss != 100 || readA != 3 || phase != 3 || s.observedPartialRSS < 170 {
					t.Fatalf("middle terminal proof %+v %v reads=%d phase=%d", s, e, readA, phase)
				}
				if tc == "history" && (s.priorExitRSS != h.rss || s.priorExitMixedRSS < 170) {
					t.Fatalf("lost historical RSS %+v", s)
				}
			case "late-live-task":
				if e != nil || !s.monotonicProof || s.live != 2 || s.zombies != 0 || s.rss != 170 || readA != 2 || phase != 3 {
					t.Fatalf("positive live must remain charged %+v %v", s, e)
				}
			default:
				if e == nil || s.monotonicProof || s.rss != 0 || s.live != 0 || s.observedPartialRSS < first.rss {
					t.Fatalf("unsafe proof accepted %+v %v", s, e)
				}
			}
		})
	}
}
