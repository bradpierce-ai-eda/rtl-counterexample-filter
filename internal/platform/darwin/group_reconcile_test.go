//go:build darwin && arm64 && cgo

package darwin

import (
	"fmt"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestGroupSampleReconcileOneDisappearance(t *testing.T) {
	const anchor, missing, other = 42, 7, 8
	for _, errno := range []syscall.Errno{syscall.ESRCH, syscall.ENOENT} {
		t.Run(errno.Error(), func(t *testing.T) {
			lists := [][]int{{anchor, missing, other}, {anchor, other}, {other, anchor}, {anchor, other}}
			listCalls := 0
			observed := map[int]int{}
			sample, err := sampleGroupWith(anchor, false, func() ([]int, error) {
				if listCalls == len(lists) {
					t.Fatal("unbounded membership retry")
				}
				ids := lists[listCalls]
				listCalls++
				return ids, nil
			}, func(pid int) (sampledMember, error) {
				observed[pid]++
				if pid == missing {
					return sampledMember{}, fmt.Errorf("native observation: %w", errno)
				}
				// Initial partial subtotal (999) is intentionally larger
				// than either replacement complete total (160, 172).
				rss := []uint64{999, 100, 110}
				if pid == other {
					rss = []uint64{60, 62}
				}
				return sampledMember{birth: memberBirth{uint64(pid), 1}, rss: rss[observed[pid]-1]}, nil
			})
			if err != nil || !sample.reconciledDisappearance ||
				sample.reconciledPartialRSS != 999 || sample.observedPartialRSS != 999 || sample.reconciledMembershipWaits != 0 || sample.rss != 172 ||
				sample.largestRSS != 110 || sample.live != 2 ||
				!slices.Equal(sample.ids, []int{other, anchor}) {
				t.Fatalf("replacement sample lost complete/subtotal distinction: %+v, %v", sample, err)
			}
			if listCalls != 4 || observed[anchor] != 3 || observed[missing] != 1 || observed[other] != 2 {
				t.Fatalf("unexpected reconciliation attempts: membership=%d observations=%v", listCalls, observed)
			}
			t.Logf("one original %v, absent in three fresh anchored enumerations, two complete observations; discarded measured subtotal=%d; peak complete=%d", errno, sample.reconciledPartialRSS, sample.rss)
		})
	}
}

func TestGroupSampleRejectAmbiguousDisappearance(t *testing.T) {
	const anchor, missing, other = 42, 7, 8
	for _, tc := range []struct {
		name    string
		lists   [][]int
		errno   syscall.Errno
		failPID int
		change  string
	}{
		{"continued_same_group", [][]int{{anchor, missing}, {anchor, missing}, {anchor, missing}, {anchor, missing}, {anchor, missing}, {anchor, missing}}, syscall.ESRCH, missing, ""},
		{"other_exits_while_target_listed", [][]int{{anchor, missing, other}, {anchor, missing, other}, {anchor, missing}}, syscall.ESRCH, missing, ""},
		{"other_exits_with_target_during_wait", [][]int{{anchor, missing, other}, {anchor, missing, other}, {anchor}}, syscall.ESRCH, missing, ""},
		{"new_member_while_target_listed", [][]int{{anchor, missing}, {anchor, missing}, {anchor, missing, other}}, syscall.ESRCH, missing, ""},
		{"anchor_lost_while_waiting", [][]int{{anchor, missing}, {anchor, missing}, {missing}}, syscall.ESRCH, missing, ""},
		{"anchor_absent_initially", [][]int{{missing, other}}, syscall.ESRCH, missing, ""},
		{"anchor_absent_from_fresh", [][]int{{anchor, missing}, {other}}, syscall.ENOENT, missing, ""},
		{"permission_failure", [][]int{{anchor, missing}}, syscall.EPERM, missing, ""},
		{"ambiguous_native_failure", [][]int{{anchor, missing}}, syscall.EIO, missing, ""},
		{"initial_anchor_failure", [][]int{{anchor, missing}}, syscall.ESRCH, anchor, ""},
		{"second_disappearance", [][]int{{anchor, missing}, {anchor, other}}, syscall.ESRCH, missing, "fresh-missing"},
		{"new_member_after_fresh", [][]int{{anchor, missing}, {anchor, other}, {anchor, other, 9}}, syscall.ENOENT, missing, ""},
		{"old_pid_returns", [][]int{{anchor, missing}, {anchor, other}, {anchor, missing}}, syscall.ESRCH, missing, ""},
		{"same_pid_changed_birth", [][]int{{anchor, missing}, {anchor, other}, {anchor, other}}, syscall.ESRCH, missing, "birth"},
		{"same_pid_changed_state", [][]int{{anchor, missing}, {anchor, other}, {anchor, other}}, syscall.ESRCH, missing, "state"},
		{"unmeasured_live_recheck", [][]int{{anchor, missing}, {anchor, other}, {anchor, other}}, syscall.ESRCH, missing, "zero"},
		{"identity_recheck_error", [][]int{{anchor, missing}, {anchor, other}, {anchor, other}}, syscall.ESRCH, missing, "recheck-missing"},
		{"final_membership_changed", [][]int{{anchor, missing}, {anchor, other}, {anchor, other}, {anchor, other, 9}}, syscall.ENOENT, missing, ""},
		{"duplicate_member", [][]int{{anchor, missing}, {anchor, other, other}}, syscall.ESRCH, missing, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listCalls := 0
			observed := map[int]int{}
			sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
				if listCalls == len(tc.lists) {
					t.Fatal("unbounded membership retry")
				}
				ids := tc.lists[listCalls]
				listCalls++
				return ids, nil
			}, func(pid int) (sampledMember, error) {
				observed[pid]++
				if pid == tc.failPID {
					return sampledMember{}, fmt.Errorf("native observation: %w", tc.errno)
				}
				member := sampledMember{birth: memberBirth{uint64(pid), 1}, rss: 10}
				if pid == other {
					if tc.change == "fresh-missing" || (tc.change == "recheck-missing" && observed[pid] > 1) {
						return sampledMember{}, syscall.ESRCH
					}
					if observed[pid] > 1 {
						switch tc.change {
						case "birth":
							member.birth.usec++
						case "state":
							member.zombie = true
						case "zero":
							member.rss = 0
						}
					}
				}
				return member, nil
			})
			if err == nil || sample.reconciledDisappearance || listCalls != len(tc.lists) {
				t.Fatalf("ambiguous disappearance accepted or unexpected enumeration: sample=%+v error=%v listCalls=%d", sample, err, listCalls)
			}
			t.Logf("fail closed: %v", err)
		})
	}
}

func TestGroupSampleReconciliationPreservesExitOnlyProof(t *testing.T) {
	const anchor, missing, live = 42, 7, 8
	for _, withLiveMember := range []bool{false, true} {
		t.Run(fmt.Sprint(withLiveMember), func(t *testing.T) {
			observed := map[int]int{}
			fresh := []int{anchor}
			lists := [][]int{{anchor, missing}}
			if withLiveMember {
				fresh = append(fresh, live)
			}
			// Initial enumeration, replacement, existing exit-only
			// positive recheck (if no live member), and bracketed replacement
			// membership verification.
			lists = append(lists, fresh)
			if !withLiveMember {
				lists = append(lists, fresh)
			}
			lists = append(lists, fresh, fresh)
			listCalls := 0
			sample, err := sampleGroupWith(anchor, true, func() ([]int, error) {
				if listCalls == len(lists) {
					t.Fatal("unbounded membership retry")
				}
				ids := lists[listCalls]
				listCalls++
				return ids, nil
			}, func(pid int) (sampledMember, error) {
				observed[pid]++
				if pid == anchor {
					t.Fatal("independently exited anchor should not need proc_pidinfo")
				}
				if pid == missing {
					return sampledMember{}, syscall.ENOENT
				}
				return sampledMember{birth: memberBirth{uint64(pid), 1}, rss: 100}, nil
			})
			if err != nil || !sample.reconciledDisappearance || !sample.anchorExited || listCalls != len(lists) {
				t.Fatalf("missing bounded exit-only reconciliation: %+v %v lists=%d", sample, err, listCalls)
			}
			if withLiveMember && (sample.live != 1 || sample.rss != 100 || observed[live] != 2) ||
				!withLiveMember && (sample.live != 0 || sample.rss != 0 || len(sample.ids) != 1) {
				t.Fatalf("reconciliation must not erase live member: %+v %v", sample, observed)
			}
		})
	}
}

func TestGroupSampleOrdinaryDoesNotReconcile(t *testing.T) {
	listCalls := 0
	sample, err := sampleGroupWith(42, false, func() ([]int, error) {
		listCalls++
		return []int{42, 7}, nil
	}, func(pid int) (sampledMember, error) {
		return sampledMember{birth: memberBirth{uint64(pid), 1}, rss: 100}, nil
	})
	if err != nil || sample.reconciledDisappearance || sample.reconciledPartialRSS != 0 ||
		sample.rss != 200 || sample.live != 2 || listCalls != 1 {
		t.Fatalf("ordinary sample unexpectedly reconciled: %+v %v listCalls=%d", sample, err, listCalls)
	}
}

// This clock represents the sampler's wait budget without adding harness
// scheduler delays to deterministic membership scripts.
func sampleGroupWithVirtualClock(anchor int, exited bool, list func() ([]int, error), observe func(int) (sampledMember, error)) (groupSample, error) {
	clock := time.Unix(0, 0)
	return sampleGroupWithClock(anchor, exited, list, observe, func() time.Time { return clock }, func(d time.Duration) { clock = clock.Add(d) })
}

func TestGroupSampleWaitsForAffirmativeAbsence(t *testing.T) {
	const anchor, missing, other = 42, 7, 8
	for _, waits := range []int{1, maxDisappearanceWaits} {
		t.Run(fmt.Sprint(waits), func(t *testing.T) {
			lists := [][]int{{anchor, missing, other}, {other, missing, anchor}}
			for i := 1; i < waits; i++ {
				lists = append(lists, []int{anchor, other, missing})
			}
			lists = append(lists, []int{anchor, other}, []int{other, anchor}, []int{anchor, other})
			listCalls := 0
			observed := map[int]int{}
			sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
				if listCalls == len(lists) {
					t.Fatal("unbounded wait enumeration")
				}
				ids := lists[listCalls]
				listCalls++
				return ids, nil
			}, func(pid int) (sampledMember, error) {
				observed[pid]++
				if pid == missing {
					return sampledMember{}, syscall.ESRCH
				}
				return sampledMember{birth: memberBirth{uint64(pid), 1}, rss: 100}, nil
			})
			if err != nil || sample.reconciledMembershipWaits != uint64(waits) ||
				!sample.reconciledDisappearance || sample.reconciledPartialRSS != 100 ||
				sample.rss != 200 || sample.live != 2 || listCalls != len(lists) ||
				observed[missing] != 1 || observed[anchor] != 3 || observed[other] != 2 {
				t.Fatalf("missing complete bounded-reconciliation evidence: sample=%+v err=%v lists=%d obs=%v", sample, err, listCalls, observed)
			}
			t.Logf("unobservable member remained listed for %d bounded wait(s); absent in every proof enumeration, both remaining members positively measured twice", waits)
		})
	}
}

func TestGroupSampleDisappearanceWaitCutoffs(t *testing.T) {
	const anchor, missing = 42, 7
	for _, variant := range []string{"late_wake", "late_enumeration", "enumeration_error"} {
		t.Run(variant, func(t *testing.T) {
			clock := time.Unix(0, 0)
			listCalls, pauses := 0, 0
			sample, err := sampleGroupWithClock(anchor, false, func() ([]int, error) {
				listCalls++
				if listCalls <= 2 {
					return []int{anchor, missing}, nil
				}
				if listCalls > 3 {
					t.Fatal("unexpected retry after wait failure")
				}
				if variant == "late_enumeration" {
					clock = clock.Add(maxDisappearanceWait + time.Millisecond)
					// Even affirmative absence discovered too late is refused.
					return []int{anchor}, nil
				}
				if variant == "enumeration_error" {
					return nil, syscall.EIO
				}
				t.Fatal("late wake should refuse before another enumeration")
				return nil, nil
			}, func(pid int) (sampledMember, error) {
				if pid == missing {
					return sampledMember{}, syscall.ENOENT
				}
				return sampledMember{birth: memberBirth{uint64(pid), 1}, rss: 100}, nil
			}, func() time.Time { return clock }, func(d time.Duration) {
				pauses++
				if variant == "late_wake" {
					clock = clock.Add(maxDisappearanceWait + time.Millisecond)
				} else {
					clock = clock.Add(d)
				}
			})
			wantLists := 3
			if variant == "late_wake" {
				wantLists = 2
			}
			if err == nil || sample.reconciledDisappearance || pauses != 1 || listCalls != wantLists {
				t.Fatalf("late/failed wait not refused: sample=%+v err=%v list=%d pause=%d", sample, err, listCalls, pauses)
			}
			t.Logf("fail closed without renewed sampling budget: %v", err)
		})
	}
}

func TestGroupSampleUnresolvedAbsencePreservesObservedSubtotal(t *testing.T) {
	const anchor, missing = 42, 7
	listCalls := 0
	sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
		listCalls++
		if listCalls > 6 {
			t.Fatal("unbounded disappearance retry")
		}
		return []int{anchor, missing}, nil
	}, func(pid int) (sampledMember, error) {
		if pid == missing {
			return sampledMember{}, syscall.ESRCH
		}
		return sampledMember{birth: memberBirth{uint64(pid), 1}, rss: 999}, nil
	})
	if err == nil || listCalls != 6 || sample.rss != 0 || sample.live != 0 ||
		sample.observedPartialRSS != 999 || sample.reconciledDisappearance {
		t.Fatalf("unresolved absence lost measured subtotal: %+v %v lists=%d", sample, err, listCalls)
	}
}
