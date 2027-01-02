//go:build darwin && arm64 && cgo

package darwin

import (
	"errors"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

func TestTypedGroupObserver(t *testing.T) {
	const pid, group = 31, 30
	live := nativeGroupIdentity{pid: pid, group: group, birth: memberBirth{21, 9}, state: 2}
	zombie := live
	zombie.state = groupZombieState
	exiting := live
	exiting.inexit = true
	usage := nativeGroupUsage{start: 100, exit: 200, rss: 4096, age: time.Millisecond}
	absent := errGroupNativeAbsent
	denied := syscall.EPERM
	// Default fixture is a corroborated exiting non-zombie with a stable
	// historical measurement, not a current task sample.
	newReads := func() nativeGroupReads {
		return nativeGroupReads{
			bsd: func(_ int, include bool) (nativeGroupIdentity, error) {
				if !include {
					return nativeGroupIdentity{}, absent
				}
				return exiting, nil
			},
			task:   func(int) (nativeGroupTask, error) { t.Fatal("unexpected task read"); return nativeGroupTask{}, denied },
			sysctl: func(int) (nativeGroupIdentity, error) { return exiting, nil },
			usage:  func(int) (nativeGroupUsage, error) { return usage, nil },
		}
	}
	t.Run("current-task", func(t *testing.T) {
		r := newReads()
		r.bsd = func(int, bool) (nativeGroupIdentity, error) { return live, nil }
		r.task = func(int) (nativeGroupTask, error) { return nativeGroupTask{live, 8192}, nil }
		o, e := observeGroupMemberWith(pid, group, r)
		if e != nil || o.rss != 8192 || o.exiting || o.zombie || o.independent {
			t.Fatalf("observation=%+v err=%v", o, e)
		}
	})
	t.Run("positive-zombie", func(t *testing.T) {
		r := newReads()
		r.bsd = func(_ int, include bool) (nativeGroupIdentity, error) {
			if include {
				return zombie, nil
			}
			return nativeGroupIdentity{}, absent
		}
		r.sysctl = func(int) (nativeGroupIdentity, error) { return zombie, nil }
		r.usage = func(int) (nativeGroupUsage, error) {
			t.Fatal("zombie requires no RSS")
			return nativeGroupUsage{}, denied
		}
		o, e := observeGroupMemberWith(pid, group, r)
		if e != nil || !o.zombie || !o.independent || o.exiting || o.rss != 0 || o.birth != zombie.birth {
			t.Fatalf("observation=%+v err=%v", o, e)
		}
	})
	t.Run("historical-exit-rss", func(t *testing.T) {
		o, e := observeGroupMemberWith(pid, group, newReads())
		if e != nil || !o.exiting || o.zombie || !o.independent || o.rss != usage.rss || o.opaqueStart != usage.start || o.exitStamp != usage.exit || o.exitAge != usage.age {
			t.Fatalf("observation=%+v err=%v", o, e)
		}
	})
	t.Run("dual-absence-only", func(t *testing.T) {
		r := newReads()
		r.bsd = func(int, bool) (nativeGroupIdentity, error) { return nativeGroupIdentity{}, absent }
		r.sysctl = func(int) (nativeGroupIdentity, error) { return nativeGroupIdentity{}, absent }
		_, e := observeGroupMemberWith(pid, group, r)
		if !errors.Is(e, syscall.ESRCH) {
			t.Fatalf("error=%v", e)
		}
		r.sysctl = func(int) (nativeGroupIdentity, error) { return nativeGroupIdentity{}, syscall.ESRCH }
		_, e = observeGroupMemberWith(pid, group, r)
		if e == nil || errors.Is(e, syscall.ESRCH) {
			t.Fatalf("uncorroborated absence=%v", e)
		}
	})
	bad := []struct {
		name   string
		change func(*nativeGroupReads)
	}{
		{"single-absence", func(r *nativeGroupReads) {
			r.sysctl = func(int) (nativeGroupIdentity, error) { return nativeGroupIdentity{}, absent }
		}},
		{"denied-primary", func(r *nativeGroupReads) {
			r.bsd = func(int, bool) (nativeGroupIdentity, error) { return nativeGroupIdentity{}, denied }
		}},
		{"short-primary", func(r *nativeGroupReads) {
			r.bsd = func(int, bool) (nativeGroupIdentity, error) { return nativeGroupIdentity{}, syscall.EIO }
		}},
		{"denied-independent", func(r *nativeGroupReads) {
			r.sysctl = func(int) (nativeGroupIdentity, error) { return nativeGroupIdentity{}, denied }
		}},
		{"birth-changed", func(r *nativeGroupReads) {
			r.sysctl = func(int) (nativeGroupIdentity, error) { x := exiting; x.birth.sec++; return x, nil }
		}},
		{"group-changed", func(r *nativeGroupReads) {
			r.sysctl = func(int) (nativeGroupIdentity, error) { x := exiting; x.group++; return x, nil }
		}},
		{"pid-changed", func(r *nativeGroupReads) {
			r.sysctl = func(int) (nativeGroupIdentity, error) { x := exiting; x.pid++; return x, nil }
		}},
		{"invalid-birth", func(r *nativeGroupReads) {
			r.sysctl = func(int) (nativeGroupIdentity, error) { x := exiting; x.birth.usec = 1000000; return x, nil }
		}},
		{"not-exiting", func(r *nativeGroupReads) { r.sysctl = func(int) (nativeGroupIdentity, error) { return live, nil } }},
		{"state-disagreement", func(r *nativeGroupReads) { r.sysctl = func(int) (nativeGroupIdentity, error) { return zombie, nil } }},
		{"zero-rss", func(r *nativeGroupReads) {
			r.usage = func(int) (nativeGroupUsage, error) { x := usage; x.rss = 0; return x, nil }
		}},
		{"no-exit-stamp", func(r *nativeGroupReads) {
			r.usage = func(int) (nativeGroupUsage, error) { x := usage; x.exit = 0; return x, nil }
		}},
		{"inverted-stamps", func(r *nativeGroupReads) {
			r.usage = func(int) (nativeGroupUsage, error) { x := usage; x.exit = x.start - 1; return x, nil }
		}},
		{"negative-age", func(r *nativeGroupReads) {
			r.usage = func(int) (nativeGroupUsage, error) { x := usage; x.age = -1; return x, nil }
		}},
		{"opaque-start-changed", func(r *nativeGroupReads) {
			n := 0
			r.usage = func(int) (nativeGroupUsage, error) { n++; x := usage; x.start += uint64(n); return x, nil }
		}},
		{"exit-stamp-changed", func(r *nativeGroupReads) {
			n := 0
			r.usage = func(int) (nativeGroupUsage, error) { n++; x := usage; x.exit += uint64(n); return x, nil }
		}},
		{"rss-changed", func(r *nativeGroupReads) {
			n := 0
			r.usage = func(int) (nativeGroupUsage, error) { n++; x := usage; x.rss += uint64(n); return x, nil }
		}},
		{"age-decreased", func(r *nativeGroupReads) {
			n := 0
			r.usage = func(int) (nativeGroupUsage, error) { n++; x := usage; x.age -= time.Duration(n); return x, nil }
		}},
		{"post-birth-changed", func(r *nativeGroupReads) {
			n := 0
			r.sysctl = func(int) (nativeGroupIdentity, error) {
				n++
				x := exiting
				if n > 1 {
					x.birth.sec++
				}
				return x, nil
			}
		}},
		{"post-zombie", func(r *nativeGroupReads) {
			n := 0
			r.sysctl = func(int) (nativeGroupIdentity, error) {
				n++
				if n > 1 {
					return zombie, nil
				}
				return exiting, nil
			}
		}},
		{"prior-birth-changed", func(r *nativeGroupReads) {
			r.bsd = func(_ int, include bool) (nativeGroupIdentity, error) {
				if include {
					return exiting, nil
				}
				x := live
				x.birth.sec++
				return x, nil
			}
			r.task = func(int) (nativeGroupTask, error) { return nativeGroupTask{}, absent }
		}},
		{"zombie-resurrection", func(r *nativeGroupReads) {
			r.bsd = func(_ int, include bool) (nativeGroupIdentity, error) {
				if include {
					return exiting, nil
				}
				return zombie, nil
			}
		}},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			r := newReads()
			tc.change(&r)
			o, e := observeGroupMemberWith(pid, group, r)
			if e == nil || errors.Is(e, syscall.ESRCH) || o.zombie || o.exiting || o.rss != 0 {
				t.Fatalf("observation=%+v error=%v", o, e)
			}
		})
	}
}

func TestHistoricalExitResourceDisposition(t *testing.T) {
	m := runner.Monitoring{PeakRSSBytes: 1024}
	mixed := groupSample{rss: 20000, exiting: 1, exitRSS: 5000, maxExitAge: time.Millisecond}
	recordExitEvidence(&m, mixed)
	if currentGroupObservation(mixed, nil) == nil || m.PeakRSSBytes != 1024 || m.ExitingSamples != 1 || m.PeakExitMixedRSSBytes != 20000 || m.PeakExitRSSBytes != 5000 || m.MaxExitSnapshotAge != time.Millisecond {
		t.Fatalf("mixed evidence=%+v", m)
	}
	resolved := groupSample{rss: 8000, zombies: 1, priorExiting: 1, priorExitMixedRSS: 25000, priorExitRSS: 6000, maxExitAge: 2 * time.Millisecond}
	recordExitEvidence(&m, resolved)
	if currentGroupObservation(resolved, nil) != nil || m.PeakRSSBytes != 1024 || m.ExitingSamples != 2 || m.PeakExitMixedRSSBytes != 25000 || m.PeakExitRSSBytes != 6000 || m.MaxExitSnapshotAge != 2*time.Millisecond {
		t.Fatalf("resolved evidence=%+v", m)
	}
	fault := errors.New("independent proof incomplete")
	partial := groupSample{observedPartialRSS: 30000, priorExiting: 1, priorExitMixedRSS: 29000, priorExitRSS: 7000, maxExitAge: 3 * time.Millisecond}
	recordExitEvidence(&m, partial)
	if m.ObservedPartialRSSMax != 30000 || m.PeakExitMixedRSSBytes != 29000 || m.PeakExitRSSBytes != 7000 || m.PeakRSSBytes != 1024 || m.ExitingSamples != 3 {
		t.Fatalf("incomplete evidence=%+v", m)
	}
	if currentGroupObservation(partial, fault) != fault {
		t.Fatal("failure lost")
	}
}
