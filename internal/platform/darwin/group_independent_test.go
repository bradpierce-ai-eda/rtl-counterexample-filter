//go:build darwin && arm64 && cgo

package darwin

import (
	"fmt"
	"math"
	"slices"
	"syscall"
	"testing"
	"time"
)

func groupMemberLiveFixture(pid int, rss uint64) sampledMember {
	return sampledMember{birth: memberBirth{uint64(pid), 1}, rss: rss}
}

func groupMemberIndependentZombieFixture(pid int) sampledMember {
	return sampledMember{birth: memberBirth{uint64(pid), 1}, zombie: true, independent: true}
}

func groupMemberExitingFixture(pid int, age time.Duration) sampledMember {
	return sampledMember{
		birth: memberBirth{uint64(pid), 1}, rss: 70, exiting: true, independent: true,
		opaqueStart: 19, exitStamp: 200, exitAge: age,
	}
}

func TestGroupIndependentStateChargesExitingAndBrackets(t *testing.T) {
	const anchor, exiting, zombie, live = 42, 11, 12, 13
	ids := []int{anchor, exiting, zombie, live}
	swapped := []int{live, zombie, exiting, anchor}
	listCalls := 0
	obsCalls := map[int]int{}
	sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
		listCalls++
		if listCalls > 3 {
			t.Fatal("extra membership retry")
		}
		if listCalls == 2 {
			return swapped, nil
		}
		return ids, nil
	}, func(pid int) (sampledMember, error) {
		obsCalls[pid]++
		switch pid {
		case exiting:
			return groupMemberExitingFixture(pid, time.Duration(obsCalls[pid])*time.Millisecond), nil
		case zombie:
			return groupMemberIndependentZombieFixture(pid), nil
		case live:
			// Positive ordinary RSS can change across complete samples.
			return groupMemberLiveFixture(pid, uint64(100+10*obsCalls[pid])), nil
		default:
			return groupMemberLiveFixture(pid, 90), nil
		}
	})
	if err != nil || !sample.independent || sample.reconciledDisappearance ||
		sample.live != 3 || sample.exiting != 1 || sample.zombies != 1 ||
		sample.rss != 280 || sample.exitRSS != 70 || sample.largestRSS != 120 ||
		sample.maxExitAge != 2*time.Millisecond || listCalls != 3 ||
		!slices.Equal(sample.ids, swapped) {
		t.Fatalf("unexpected independent sample: %+v err=%v lists=%d", sample, err, listCalls)
	}
	for _, pid := range ids {
		if obsCalls[pid] != 2 {
			t.Fatalf("member %d was not positively observed twice: %v", pid, obsCalls)
		}
	}
	t.Logf("live=3 including exiting=1, zombies=1, full charged RSS=%d, retained exiting charge=%d, age=%v", sample.rss, sample.exitRSS, sample.maxExitAge)
}

func TestGroupIndependentRejectsInvalidStateOrMeasurement(t *testing.T) {
	const anchor, member = 42, 11
	for _, tc := range []struct {
		name   string
		mutate func(*sampledMember)
	}{
		{"exiting_without_rss", func(m *sampledMember) { m.rss = 0 }},
		{"exiting_also_zombie", func(m *sampledMember) { m.zombie = true }},
		{"exiting_without_provenance", func(m *sampledMember) { m.independent = false }},
		{"exiting_without_opaque_identity", func(m *sampledMember) { m.opaqueStart = 0 }},
		{"exiting_without_stamp", func(m *sampledMember) { m.exitStamp = 0 }},
		{"exiting_inverted_stamps", func(m *sampledMember) { m.exitStamp = m.opaqueStart - 1 }},
		{"exiting_negative_age", func(m *sampledMember) { m.exitAge = -time.Nanosecond }},
		{"missing_birth", func(m *sampledMember) { m.birth.sec = 0 }},
		{"invalid_birth_microseconds", func(m *sampledMember) { m.birth.usec = 1_000_000 }},
		{"zombie_with_rss", func(m *sampledMember) { *m = groupMemberIndependentZombieFixture(member); m.rss = 1 }},
		{"zombie_with_exit_metadata", func(m *sampledMember) { *m = groupMemberIndependentZombieFixture(member); m.exitStamp = 1 }},
		{"independent_unqualified_live", func(m *sampledMember) { *m = groupMemberLiveFixture(member, 25); m.independent = true }},
		{"ordinary_live_with_retained_metadata", func(m *sampledMember) { *m = groupMemberLiveFixture(member, 25); m.opaqueStart = 8 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listCalls := 0
			sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
				listCalls++
				if listCalls > 1 {
					t.Fatal("invalid state cannot trigger retry")
				}
				return []int{anchor, member}, nil
			}, func(pid int) (sampledMember, error) {
				if pid == anchor {
					return groupMemberLiveFixture(pid, 20), nil
				}
				m := groupMemberExitingFixture(pid, time.Millisecond)
				tc.mutate(&m)
				return m, nil
			})
			if err == nil || listCalls != 1 || sample.live != 0 || sample.rss != 0 || sample.observedPartialRSS != 20 || sample.exiting != 0 || sample.zombies != 0 {
				t.Fatalf("invalid evidence accepted/charged as live or zombie: %+v err=%v lists=%d", sample, err, listCalls)
			}
			t.Logf("fail closed: %v", err)
		})
	}
}

func TestGroupIndependentRejectsBracketChangesWithoutRetry(t *testing.T) {
	const anchor, member, other = 42, 11, 12
	for _, tc := range []struct {
		name       string
		change     func(*sampledMember)
		lists      [][]int
		failSecond bool
	}{
		{"changed_birth", func(m *sampledMember) { m.birth.usec++ }, nil, false},
		{"changed_opaque_start", func(m *sampledMember) { m.opaqueStart++ }, nil, false},
		{"changed_stamp", func(m *sampledMember) { m.exitStamp++ }, nil, false},
		{"changed_historical_rss", func(m *sampledMember) { m.rss++ }, nil, false},
		{"decreased_age", func(m *sampledMember) { m.exitAge = 0 }, nil, false},
		{"changed_to_unqualified_zombie", func(m *sampledMember) { *m = groupMemberIndependentZombieFixture(member); m.independent = false }, nil, false},
		{"changed_to_zombie_different_birth", func(m *sampledMember) { *m = groupMemberIndependentZombieFixture(member); m.birth.usec++ }, nil, false},
		{"changed_to_live", func(m *sampledMember) { *m = groupMemberLiveFixture(member, 30) }, nil, false},
		{"unmeasured_second_pass", func(m *sampledMember) { m.rss = 0 }, nil, false},
		{"second_missing_no_retry", nil, nil, true},
		{"member_gone", nil, [][]int{{anchor, member}, {anchor}}, false},
		{"new_member", nil, [][]int{{anchor, member}, {anchor, member, other}}, false},
		{"anchor_gone", nil, [][]int{{anchor, member}, {member}}, false},
		{"final_list_changed", nil, [][]int{{anchor, member}, {anchor, member}, {anchor}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lists := tc.lists
			if lists == nil {
				lists = [][]int{{anchor, member}, {anchor, member}}
			}
			listCalls := 0
			memberCalls := 0
			sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
				if listCalls == len(lists) {
					t.Fatal("failed independent bracket triggered extra enumeration")
				}
				ids := lists[listCalls]
				listCalls++
				return ids, nil
			}, func(pid int) (sampledMember, error) {
				if pid == anchor {
					return groupMemberLiveFixture(pid, 20), nil
				}
				memberCalls++
				m := groupMemberExitingFixture(pid, time.Duration(memberCalls)*time.Millisecond)
				if memberCalls > 1 {
					if tc.failSecond {
						return sampledMember{}, syscall.ESRCH
					}
					if tc.change != nil {
						tc.change(&m)
					}
				}
				return m, nil
			})
			if err == nil || sample.reconciledDisappearance || listCalls != len(lists) {
				t.Fatalf("ambiguous independent bracket accepted: %+v err=%v lists=%d", sample, err, listCalls)
			}
			t.Logf("fail closed: %v", err)
		})
	}
}

func TestGroupIndependentExitingIsNeverExitOnlyCleanup(t *testing.T) {
	const anchor, member = 42, 11
	for _, zombie := range []bool{false, true} {
		t.Run(fmt.Sprint(zombie), func(t *testing.T) {
			listCalls, obsCalls := 0, 0
			sample, err := sampleGroupWithVirtualClock(anchor, true, func() ([]int, error) {
				listCalls++
				if listCalls > 4 {
					t.Fatal("unbounded exit-only independent proof")
				}
				return []int{anchor, member}, nil
			}, func(pid int) (sampledMember, error) {
				if pid == anchor {
					t.Fatal("independently exited anchor should not need member observation")
				}
				obsCalls++
				if zombie {
					return groupMemberIndependentZombieFixture(pid), nil
				}
				return groupMemberExitingFixture(pid, time.Duration(obsCalls)*time.Millisecond), nil
			})
			if err != nil || !sample.anchorExited || !sample.independent {
				t.Fatalf("missing exit-state proof: %+v %v", sample, err)
			}
			if zombie {
				if sample.live != 0 || sample.zombies != 1 || sample.exiting != 0 || sample.rss != 0 || listCalls != 4 || obsCalls != 3 {
					t.Fatalf("independent zombie lacks existing exit-only and complete bracket evidence: %+v lists=%d observations=%d", sample, listCalls, obsCalls)
				}
			} else if sample.live != 1 || sample.exiting != 1 || sample.zombies != 0 ||
				sample.rss != 70 || sample.exitRSS != 70 || listCalls != 3 || obsCalls != 2 {
				t.Fatalf("exiting member was not retained as live charged descendant: %+v lists=%d obs=%d", sample, listCalls, obsCalls)
			}
		})
	}
}

func TestGroupIndependentExitOnlyProvenanceCannotChange(t *testing.T) {
	const anchor, member = 42, 11
	for _, change := range []string{"ordinary_to_independent", "independent_to_ordinary", "independent_to_missing", "independent_zombie_removed"} {
		t.Run(change, func(t *testing.T) {
			listCalls, obsCalls := 0, 0
			sample, err := sampleGroupWithVirtualClock(anchor, true, func() ([]int, error) {
				listCalls++
				if listCalls > 3 {
					t.Fatal("exit-only independent transition triggered retry")
				}
				if change == "independent_zombie_removed" && listCalls > 1 {
					return []int{anchor}, nil
				}
				return []int{anchor, member}, nil
			}, func(pid int) (sampledMember, error) {
				obsCalls++
				m := groupMemberIndependentZombieFixture(pid)
				switch change {
				case "ordinary_to_independent":
					if obsCalls == 1 {
						m.independent = false
					}
				case "independent_to_ordinary":
					if obsCalls > 1 {
						m.independent = false
					}
				case "independent_to_missing":
					if obsCalls > 1 {
						return sampledMember{}, syscall.ESRCH
					}
				}
				return m, nil
			})
			if err == nil || sample.reconciledDisappearance {
				t.Fatalf("exit-only inconsistent/removed zombie accepted: %+v %v", sample, err)
			}
		})
	}
}

func TestGroupIndependentExitingToZombieRequiresFullPostTransitionProof(t *testing.T) {
	const anchor, member, other = 42, 11, 12
	for _, anchorExit := range []bool{false, true} {
		t.Run(fmt.Sprint(anchorExit), func(t *testing.T) {
			ids := []int{anchor, member}
			if !anchorExit {
				ids = append(ids, other)
			}
			listCalls := 0
			observed := map[int]int{}
			sample, err := sampleGroupWithVirtualClock(anchor, anchorExit, func() ([]int, error) {
				listCalls++
				if listCalls > 4 {
					t.Fatal("extra transition retry")
				}
				return ids, nil
			}, func(pid int) (sampledMember, error) {
				observed[pid]++
				if pid == member {
					if observed[pid] == 1 {
						return groupMemberExitingFixture(pid, time.Millisecond), nil
					}
					return groupMemberIndependentZombieFixture(pid), nil
				}
				if anchorExit {
					t.Fatal("independent waitid-exited anchor observed again")
				}
				return groupMemberLiveFixture(pid, uint64(50-observed[pid]*5)), nil
			})
			var wantRSS, wantPrior uint64 = 80, 160
			var wantLive = 2
			if anchorExit {
				wantRSS, wantPrior, wantLive = 0, 70, 0
			}
			if err != nil || sample.exiting != 0 || sample.zombies != 1 ||
				sample.live != wantLive || sample.rss != wantRSS || sample.exitRSS != 0 ||
				sample.priorExiting != 1 || sample.priorExitRSS != 70 ||
				sample.priorExitMixedRSS != wantPrior || sample.maxExitAge != time.Millisecond ||
				sample.anchorExited != anchorExit || observed[member] != 3 || listCalls != 4 {
				t.Fatalf("missing strict post-transition separation: %+v err=%v lists=%d obs=%v", sample, err, listCalls, observed)
			}
			t.Logf("final complete RSS=%d live=%d; prior mixed charge=%d includes retained exit RSS=%d (not current); same-identity zombie positively reread", sample.rss, sample.live, sample.priorExitMixedRSS, sample.priorExitRSS)
		})
	}
}

func TestGroupIndependentRejectsPostTransitionAmbiguity(t *testing.T) {
	const anchor, member, other = 42, 11, 12
	for _, failure := range []string{"missing", "birth", "source", "revived", "membership", "second_transition"} {
		t.Run(failure, func(t *testing.T) {
			ids := []int{anchor, member, other}
			listCalls := 0
			observed := map[int]int{}
			wantLists := 3
			if failure == "membership" {
				wantLists = 4
			}
			sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
				listCalls++
				if listCalls > wantLists {
					t.Fatal("post-transition failure triggered retry")
				}
				if failure == "membership" && listCalls == 4 {
					return []int{anchor, member}, nil
				}
				return ids, nil
			}, func(pid int) (sampledMember, error) {
				observed[pid]++
				n := observed[pid]
				switch pid {
				case member:
					if n == 1 {
						return groupMemberExitingFixture(pid, time.Millisecond), nil
					}
					m := groupMemberIndependentZombieFixture(pid)
					if n == 3 {
						switch failure {
						case "missing":
							return sampledMember{}, syscall.ESRCH
						case "birth":
							m.birth.usec++
						case "source":
							m.independent = false
						case "revived":
							m = groupMemberExitingFixture(pid, 3*time.Millisecond)
						}
					}
					return m, nil
				case other:
					if failure == "second_transition" {
						if n < 3 {
							return groupMemberExitingFixture(pid, time.Duration(n)*time.Millisecond), nil
						}
						return groupMemberIndependentZombieFixture(pid), nil
					}
				}
				return groupMemberLiveFixture(pid, 25), nil
			})
			if err == nil || sample.reconciledDisappearance || listCalls != wantLists {
				t.Fatalf("ambiguous post-transition proof accepted: %+v err=%v lists=%d", sample, err, listCalls)
			}
			t.Logf("fail closed: %v", err)
		})
	}
}

func TestGroupIndependentAbsenceProofDoesNotAllowStateTransition(t *testing.T) {
	const anchor, missing, member = 42, 7, 11
	listCalls, memberCalls := 0, 0
	sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
		listCalls++
		if listCalls > 3 {
			t.Fatal("state transition in absence proof triggered retry")
		}
		if listCalls == 1 {
			return []int{anchor, missing, member}, nil
		}
		return []int{anchor, member}, nil
	}, func(pid int) (sampledMember, error) {
		switch pid {
		case missing:
			return sampledMember{}, syscall.ESRCH
		case member:
			memberCalls++
			if memberCalls == 1 {
				return groupMemberExitingFixture(pid, time.Millisecond), nil
			}
			return groupMemberIndependentZombieFixture(pid), nil
		default:
			return groupMemberLiveFixture(pid, 25), nil
		}
	})
	if err == nil || sample.reconciledDisappearance || listCalls != 3 {
		t.Fatalf("absence proof state constraints broadened: %+v err=%v lists=%d", sample, err, listCalls)
	}
}

func TestGroupIndependentFailedProofPreservesEveryPositiveSubtotal(t *testing.T) {
	const anchor, exiting, other = 42, 11, 13
	for _, variant := range []string{"initial_partial", "first_membership", "second_partial", "second_membership", "third_partial", "third_membership"} {
		t.Run(variant, func(t *testing.T) {
			listCalls := 0
			obsCalls := map[int]int{}
			// First complete pass is mixed-time 90+70+100=260.
			// Second pass may fail after positive subtotal 300+70=370,
			// or complete with 300+70+100=470. When exiting becomes a
			// positive zombie, second current pass is 400; a later
			// failed third pass observes 600 (+100 if complete).
			sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
				listCalls++
				if listCalls > 4 {
					t.Fatal("unexpected retry after incomplete proof")
				}
				if variant == "first_membership" && listCalls == 2 ||
					variant == "second_membership" && listCalls == 3 ||
					variant == "third_membership" && listCalls == 4 {
					return []int{anchor, exiting}, nil
				}
				return []int{anchor, exiting, other}, nil
			}, func(pid int) (sampledMember, error) {
				obsCalls[pid]++
				n := obsCalls[pid]
				switch pid {
				case anchor:
					return groupMemberLiveFixture(pid, []uint64{90, 300, 600}[n-1]), nil
				case exiting:
					if n > 1 && (variant == "third_partial" || variant == "third_membership") {
						return groupMemberIndependentZombieFixture(pid), nil
					}
					return groupMemberExitingFixture(pid, time.Duration(n)*time.Millisecond), nil
				default:
					if variant == "initial_partial" && n == 1 ||
						variant == "second_partial" && n == 2 ||
						variant == "third_partial" && n == 3 {
						return sampledMember{}, syscall.ESRCH
					}
					return groupMemberLiveFixture(pid, 100), nil
				}
			})
			wantPartial, wantMixed, wantAge, wantLists := uint64(260), uint64(260), time.Millisecond, 2
			switch variant {
			case "initial_partial":
				wantPartial, wantMixed, wantLists = 160, 160, 1
			case "second_partial":
				wantPartial, wantMixed, wantAge, wantLists = 370, 370, 2*time.Millisecond, 2
			case "second_membership":
				wantPartial, wantMixed, wantAge, wantLists = 470, 470, 2*time.Millisecond, 3
			case "third_partial":
				wantPartial, wantLists = 600, 3
			case "third_membership":
				wantPartial, wantLists = 700, 4
			}
			if err == nil || sample.rss != 0 || sample.live != 0 || sample.exiting != 0 ||
				sample.observedPartialRSS != wantPartial || sample.priorExitMixedRSS != wantMixed ||
				sample.priorExitRSS != 70 || sample.priorExiting != 1 ||
				sample.maxExitAge != wantAge || listCalls != wantLists {
				t.Fatalf("failed proof lost or mislabelled charge: %+v err=%v list=%d observation=%v", sample, err, listCalls, obsCalls)
			}
			t.Logf("failed proof preserves subtotal=%d, mixed=%d, historical subset=%d, age=%v; no current aggregate", sample.observedPartialRSS, sample.priorExitMixedRSS, sample.priorExitRSS, sample.maxExitAge)
		})
	}
}

func TestGroupIndependentExitOnlyContradictionPreservesNewPositiveCharge(t *testing.T) {
	const anchor, member = 42, 11
	for _, exiting := range []bool{false, true} {
		t.Run(fmt.Sprint(exiting), func(t *testing.T) {
			listCalls, obsCalls := 0, 0
			sample, err := sampleGroupWithVirtualClock(anchor, true, func() ([]int, error) {
				listCalls++
				if listCalls > 2 {
					t.Fatal("contradiction triggered retry")
				}
				return []int{anchor, member}, nil
			}, func(pid int) (sampledMember, error) {
				obsCalls++
				if obsCalls == 1 {
					return groupMemberIndependentZombieFixture(pid), nil
				}
				if exiting {
					return groupMemberExitingFixture(pid, time.Millisecond), nil
				}
				return groupMemberLiveFixture(pid, 70), nil
			})
			if err == nil || sample.rss != 0 || sample.live != 0 || sample.observedPartialRSS != 70 {
				t.Fatalf("exit-only contradiction erased measured subtotal: %+v %v", sample, err)
			}
			if exiting && (sample.priorExitMixedRSS != 70 || sample.priorExitRSS != 70 || sample.priorExiting != 1 || sample.maxExitAge != time.Millisecond) {
				t.Fatalf("exit-only contradiction erased historical charge: %+v", sample)
			}
		})
	}
}

func TestGroupIndependentOverflowRetainsSaturatedObservedCharge(t *testing.T) {
	const anchor, member = 42, 11
	listCalls := 0
	sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
		listCalls++
		return []int{anchor, member}, nil
	}, func(pid int) (sampledMember, error) {
		if pid == anchor {
			m := groupMemberExitingFixture(pid, time.Millisecond)
			m.rss = math.MaxUint64
			return m, nil
		}
		return groupMemberLiveFixture(pid, 1), nil
	})
	if err == nil || listCalls != 1 || sample.rss != 0 || sample.live != 0 ||
		sample.observedPartialRSS != math.MaxUint64 || sample.priorExitMixedRSS != math.MaxUint64 ||
		sample.priorExitRSS != math.MaxUint64 || sample.priorExiting != 1 {
		t.Fatalf("overflow lost conservative positive charge: %+v %v list=%d", sample, err, listCalls)
	}
}

func TestGroupIndependentPriorChargeAndExitSubsetAreSeparateMaxima(t *testing.T) {
	const anchor, transitioned, remainsExiting = 42, 11, 12
	listCalls := 0
	obsCalls := map[int]int{}
	sample, err := sampleGroupWithVirtualClock(anchor, false, func() ([]int, error) {
		listCalls++
		if listCalls > 4 {
			t.Fatal("unexpected retry")
		}
		return []int{anchor, transitioned, remainsExiting}, nil
	}, func(pid int) (sampledMember, error) {
		obsCalls[pid]++
		n := obsCalls[pid]
		switch pid {
		case anchor:
			return groupMemberLiveFixture(pid, []uint64{10, 300, 200}[n-1]), nil
		case transitioned:
			if n > 1 {
				return groupMemberIndependentZombieFixture(pid), nil
			}
		}
		return groupMemberExitingFixture(pid, time.Duration(n)*time.Millisecond), nil
	})
	if err != nil || listCalls != 4 || sample.exiting != 1 || sample.zombies != 1 ||
		sample.live != 2 || sample.rss != 270 || sample.exitRSS != 70 ||
		sample.priorExitMixedRSS != 370 || sample.priorExitRSS != 140 ||
		sample.priorExiting != 2 || sample.maxExitAge != 3*time.Millisecond {
		t.Fatalf("separate prior mixed/exit maxima lost or final exiting state erased: %+v err=%v list=%d", sample, err, listCalls)
	}
	t.Logf("final mixed charge=%d still exiting=%d; prior mixed maximum=%d, distinct prior exit subset maximum=%d, prior exiting maximum=%d",
		sample.rss, sample.exiting, sample.priorExitMixedRSS, sample.priorExitRSS, sample.priorExiting)
}
