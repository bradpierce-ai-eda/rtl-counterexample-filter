//go:build darwin && arm64 && cgo

package darwin

import (
	"errors"
	"math"
	"reflect"
	"syscall"
	"testing"
	"time"
)

const (
	brokerTestAnchor = 100
	brokerTestA      = 110
	brokerTestB      = 120
)

func brokerFixtureIdentities() map[int]childIdentity {
	return map[int]childIdentity{
		brokerTestAnchor: {pid: brokerTestAnchor, group: brokerTestAnchor, sec: 123, usec: 1},
		brokerTestA:      {pid: brokerTestA, group: brokerTestAnchor, sec: 123, usec: 2},
		brokerTestB:      {pid: brokerTestB, group: brokerTestAnchor, sec: 123, usec: 3},
	}
}

func brokerFixtureCensus(owned map[int]childIdentity) map[int]nativeGroupIdentity {
	c := make(map[int]nativeGroupIdentity, len(owned))
	for pid, id := range owned {
		c[pid] = nativeGroupIdentity{
			pid: pid, group: id.group, state: 2,
			birth: memberBirth{sec: id.sec, usec: id.usec},
		}
	}
	return c
}

func brokerFixtureZombie(c map[int]nativeGroupIdentity, pid int) {
	n := c[pid]
	n.state, n.inexit = groupZombieState, true
	c[pid] = n
}

func TestBrokerObserverFixedProof(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		resultRSS, resultPartial  uint64
		resultLive, resultZombies int
		anchorExited              bool
		terminals                 []int
	}{
		{name: "two-fresh-live-passes", resultRSS: 360, resultPartial: 410, resultLive: 3},
		{name: "already-terminal", resultRSS: 180, resultPartial: 200, resultLive: 2, resultZombies: 1, terminals: []int{brokerTestA}},
		{name: "positive-measured-then-terminal", resultRSS: 180, resultPartial: 410, resultLive: 2, resultZombies: 1, terminals: []int{brokerTestA}},
		{name: "last-pass-measured-then-terminal", resultRSS: 360, resultPartial: 410, resultLive: 3},
		{name: "census-forward-transition-after-owner", resultRSS: 360, resultPartial: 410, resultLive: 3},
		{name: "anchor-and-descendants-terminal", resultZombies: 3, anchorExited: true, terminals: []int{brokerTestAnchor, brokerTestA, brokerTestB}},
		{name: "inexit-with-current-task-measurement", resultRSS: 360, resultPartial: 410, resultLive: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			owned := brokerFixtureIdentities()
			roster := []int{brokerTestB, brokerTestAnchor, brokerTestA}
			clock := time.Unix(100, 0)
			lists, censuses, owners := 0, 0, 0
			var trace []string
			s, err := sampleBrokerGroupWith(brokerTestAnchor, owned, brokerGroupReads{
				list: func(group int) ([]int, error) {
					lists++
					trace = append(trace, "list")
					if group != brokerTestAnchor || lists > 3 {
						t.Fatal("unexpected roster read")
					}
					return roster, nil
				},
				census: func(group int) (map[int]nativeGroupIdentity, error) {
					censuses++
					trace = append(trace, "census")
					if group != brokerTestAnchor || censuses > 3 {
						t.Fatal("unexpected independent census")
					}
					c := brokerFixtureCensus(owned)
					switch tc.name {
					case "already-terminal":
						brokerFixtureZombie(c, brokerTestA)
					case "positive-measured-then-terminal":
						if censuses > 1 {
							brokerFixtureZombie(c, brokerTestA)
						}
					case "last-pass-measured-then-terminal", "census-forward-transition-after-owner":
						if censuses == 3 {
							brokerFixtureZombie(c, brokerTestA)
						}
					case "anchor-and-descendants-terminal":
						for pid := range c {
							brokerFixtureZombie(c, pid)
						}
					case "inexit-with-current-task-measurement":
						n := c[brokerTestA]
						n.inexit = true
						c[brokerTestA] = n
					}
					return c, nil
				},
				owner: func(id childIdentity) (childObservation, error) {
					owners++
					if owners > 6 || id != owned[id.pid] {
						t.Fatal("unexpected owner read")
					}
					pid := id.pid
					switch pid {
					case brokerTestAnchor:
						trace = append(trace, "anchor")
					case brokerTestA:
						trace = append(trace, "a")
					case brokerTestB:
						trace = append(trace, "b")
					}
					pass := (owners - 1) / 3
					if tc.name == "anchor-and-descendants-terminal" ||
						pid == brokerTestA && (tc.name == "already-terminal" ||
							tc.name == "positive-measured-then-terminal" && pass == 1) {
						return childObservation{exited: true}, nil
					}
					rss := map[int]uint64{brokerTestAnchor: 120, brokerTestA: 210, brokerTestB: 80}[pid]
					if pass == 1 {
						rss = map[int]uint64{brokerTestAnchor: 100, brokerTestA: 180, brokerTestB: 80}[pid]
					}
					// Terminal after positive task RSS remains live for
					// that pass. Owner-only terminal occurs on a later
					// zero-RSS observation, never by erasing that charge.
					exited := pid == brokerTestA && (tc.name == "positive-measured-then-terminal" && pass == 0 ||
						tc.name == "last-pass-measured-then-terminal" && pass == 1)
					return childObservation{rss: rss, exited: exited}, nil
				},
				now: func() time.Time { return clock },
			})
			if err != nil {
				t.Fatal(err)
			}
			expected := []string{"list", "census", "anchor", "a", "b", "list", "census", "anchor", "a", "b", "list", "census"}
			if !reflect.DeepEqual(trace, expected) {
				t.Fatalf("unexpected proof order: %v", trace)
			}
			wantHeld := tc.terminals
			if tc.name == "last-pass-measured-then-terminal" {
				wantHeld = []int{brokerTestA}
			}
			if !reflect.DeepEqual(s.brokerHeld, wantHeld) {
				t.Fatalf("held terminal facts not preserved: got=%v want=%v", s.brokerHeld, wantHeld)
			}
			if s.rss != tc.resultRSS || s.observedPartialRSS != tc.resultPartial || s.live != tc.resultLive ||
				s.zombies != tc.resultZombies || s.anchorExited != tc.anchorExited || len(s.ids) != 3 ||
				s.exiting != 0 || s.exitRSS != 0 || s.priorExitMixedRSS != 0 ||
				!reflect.DeepEqual(s.brokerTerminals, tc.terminals) {
				t.Fatalf("wrong complete broker proof: %+v", s)
			}
		})
	}
}

func TestBrokerObserverFailsClosed(t *testing.T) {
	for _, name := range []string{
		"extra-libproc-member", "libproc-omission", "duplicate-roster", "reaped-member-missing",
		"extra-census-member", "census-omission", "census-invalid-pid", "census-wrong-birth",
		"census-wrong-group", "census-invalid-state", "census-permission",
		"owner-echild", "owner-unmeasured-live", "owner-inexit-unmeasured",
		"owner-terminal-census-live", "owner-terminal-census-inexit",
		"owner-negative-census-zombie", "owner-terminal-reversal", "owner-positive-rss-after-terminal",
		"census-terminal-reversal", "census-inexit-reversal", "bad-owner-reconciliation",
		"late-owner", "late-census", "late-list", "returned-positive-rss-on-error", "rss-overflow",
	} {
		t.Run(name, func(t *testing.T) {
			owned := brokerFixtureIdentities()
			clock := time.Unix(100, 0)
			lists, censuses, owners := 0, 0, 0
			s, err := sampleBrokerGroupWith(brokerTestAnchor, owned, brokerGroupReads{
				list: func(int) ([]int, error) {
					lists++
					if lists > 3 {
						t.Fatal("retried roster")
					}
					switch name {
					case "extra-libproc-member":
						return []int{brokerTestAnchor, brokerTestA, brokerTestB, 999}, nil
					case "libproc-omission":
						return []int{brokerTestAnchor, brokerTestB}, nil
					case "duplicate-roster":
						return []int{brokerTestAnchor, brokerTestA, brokerTestA}, nil
					case "reaped-member-missing":
						if lists == 2 {
							return []int{brokerTestAnchor, brokerTestA}, nil
						}
					case "late-list":
						if lists == 2 {
							clock = clock.Add(maxDisappearanceWait)
						}
					}
					return []int{brokerTestAnchor, brokerTestA, brokerTestB}, nil
				},
				census: func(int) (map[int]nativeGroupIdentity, error) {
					censuses++
					if censuses > 3 {
						t.Fatal("retried census")
					}
					c := brokerFixtureCensus(owned)
					switch name {
					case "extra-census-member":
						c[999] = nativeGroupIdentity{pid: 999, group: brokerTestAnchor, state: 2, birth: memberBirth{123, 4}}
					case "census-omission":
						delete(c, brokerTestA)
					case "census-invalid-pid":
						n := c[brokerTestA]
						n.pid++
						c[brokerTestA] = n
					case "census-wrong-birth":
						if censuses == 2 {
							n := c[brokerTestA]
							n.birth.usec++
							c[brokerTestA] = n
						}
					case "census-wrong-group":
						n := c[brokerTestA]
						n.group++
						c[brokerTestA] = n
					case "census-invalid-state":
						n := c[brokerTestA]
						n.state = groupZombieState + 1
						c[brokerTestA] = n
					case "census-permission":
						return nil, syscall.EPERM
					case "owner-negative-census-zombie", "owner-terminal-reversal", "owner-positive-rss-after-terminal":
						brokerFixtureZombie(c, brokerTestA)
					case "census-terminal-reversal":
						if censuses < 3 {
							brokerFixtureZombie(c, brokerTestA)
						}
					case "owner-terminal-census-inexit", "owner-inexit-unmeasured", "census-inexit-reversal":
						n := c[brokerTestA]
						n.inexit = name != "census-inexit-reversal" || censuses < 3
						c[brokerTestA] = n
					case "late-census":
						if censuses == 3 {
							clock = clock.Add(maxDisappearanceWait)
						}
					}
					return c, nil
				},
				owner: func(id childIdentity) (childObservation, error) {
					owners++
					if owners > 6 || id != owned[id.pid] {
						t.Fatal("retried or stale owned observation")
					}
					if name == "rss-overflow" && id.pid == brokerTestAnchor {
						return childObservation{rss: math.MaxUint64}, nil
					}
					if id.pid != brokerTestA {
						return childObservation{rss: 100}, nil
					}
					switch name {
					case "owner-echild":
						return childObservation{}, syscall.ECHILD
					case "owner-unmeasured-live", "owner-inexit-unmeasured", "owner-negative-census-zombie":
						return childObservation{}, nil
					case "owner-terminal-census-live", "owner-terminal-census-inexit", "census-terminal-reversal":
						return childObservation{exited: true}, nil
					case "owner-terminal-reversal":
						if owners < 4 {
							return childObservation{exited: true}, nil
						}
						return childObservation{rss: 100}, nil
					case "owner-positive-rss-after-terminal":
						if owners < 4 {
							return childObservation{exited: true}, nil
						}
						return childObservation{rss: 100, exited: true}, nil
					case "bad-owner-reconciliation":
						return childObservation{rss: 200, reconciled: true}, nil
					case "late-owner":
						clock = clock.Add(maxDisappearanceWait)
						return childObservation{rss: 200}, nil
					case "returned-positive-rss-on-error":
						return childObservation{rss: 200}, syscall.EIO
					}
					return childObservation{rss: 100}, nil
				},
				now: func() time.Time { return clock },
			})
			if err == nil {
				t.Fatalf("accepted unqualified proof: %+v", s)
			}
			if s.rss != 0 || s.live != 0 || s.zombies != 0 || s.anchorExited || len(s.ids) != 0 ||
				s.exiting != 0 || s.exitRSS != 0 || len(s.brokerTerminals) != 0 || len(s.brokerHeld) != 0 {
				t.Fatalf("failed proof leaked complete evidence: %+v", s)
			}
			switch name {
			case "rss-overflow":
				if s.observedPartialRSS != math.MaxUint64 {
					t.Fatalf("overflow dropped saturated partial charge: %+v", s)
				}
			case "late-owner", "returned-positive-rss-on-error", "census-wrong-birth", "late-census", "late-list", "reaped-member-missing":
				if s.observedPartialRSS != 300 {
					t.Fatalf("failed proof dropped accumulated positive charge: %+v", s)
				}
			case "owner-echild", "owner-inexit-unmeasured", "owner-unmeasured-live":
				if s.observedPartialRSS != 100 {
					t.Fatalf("failed proof dropped anchor positive charge: %+v", s)
				}
			}
		})
	}
}

func TestBrokerObserverRequiresRegistryAndSources(t *testing.T) {
	owned := brokerFixtureIdentities()
	badReads := brokerGroupReads{}
	if s, err := sampleBrokerGroupWith(brokerTestAnchor, owned, badReads); err == nil || len(s.ids) != 0 {
		t.Fatalf("accepted missing sources: %+v, %v", s, err)
	}
	reads := brokerGroupReads{
		list: func(int) ([]int, error) {
			t.Fatal("invalid registry triggered native list")
			return nil, errors.New("unreachable")
		},
		census: func(int) (map[int]nativeGroupIdentity, error) {
			t.Fatal("invalid registry triggered census")
			return nil, errors.New("unreachable")
		},
		owner: func(childIdentity) (childObservation, error) {
			t.Fatal("invalid registry triggered owner read")
			return childObservation{}, errors.New("unreachable")
		},
		now: time.Now,
	}
	delete(owned, brokerTestAnchor)
	if s, err := sampleBrokerGroupWith(brokerTestAnchor, owned, reads); err == nil || len(s.ids) != 0 {
		t.Fatalf("accepted missing anchor: %+v, %v", s, err)
	}
	owned = brokerFixtureIdentities()
	id := owned[brokerTestA]
	id.group++
	owned[brokerTestA] = id
	if s, err := sampleBrokerGroupWith(brokerTestAnchor, owned, reads); err == nil || len(s.ids) != 0 {
		t.Fatalf("accepted foreign registered child: %+v, %v", s, err)
	}
	owned = brokerFixtureIdentities()
	id = owned[brokerTestA]
	id.sec = 0
	owned[brokerTestA] = id
	if s, err := sampleBrokerGroupWith(brokerTestAnchor, owned, reads); err == nil || len(s.ids) != 0 {
		t.Fatalf("accepted unbound registered child: %+v, %v", s, err)
	}
}
