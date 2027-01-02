//go:build darwin && arm64 && cgo

package darwin

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

func startControlledGroup(t *testing.T, p runner.Profile, pressure func() HostPressure) (*RootRunner, *rootHandle) {
	t.Helper()
	r, err := newRoot(map[string]runner.Profile{"fixture": p}, p.MaxRSSBytes, pressure)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	t.Cleanup(cancel)
	h, err := r.Start(ctx, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		rep := h.Cancel(ctx)
		if rep.Cleanup != runner.Complete {
			t.Errorf("fixture group cleanup unresolved: %s", rep.Reason)
		}
	})
	return r, h.(*rootHandle)
}

func controlledNormalPressure() HostPressure { return classifyPressure(1) }

func fixtureChildIDs(t *testing.T, p runner.Profile) []int {
	t.Helper()
	ids := []int{}
	for _, mode := range []string{"rss-child-a", "rss-child-b"} {
		data, err := readUntil(filepath.Join(p.Directory, mode+"-ready"), 1500*time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		pid, err := strconv.Atoi(string(data))
		if err != nil || pid <= 0 {
			t.Fatalf("invalid actual child marker: %q", data)
		}
		ids = append(ids, pid)
	}
	if ids[0] == ids[1] {
		t.Fatal("fixture descendants are not independent")
	}
	return ids
}

func requireGroupPeak(t *testing.T, report runner.Report, children []int) {
	t.Helper()
	m := report.Monitoring
	t.Logf("aggregate=%d largest member=%d peak RSS live=%d exact member IDs=%v", m.PeakRSSBytes, m.PeakRSSLargestMemberBytes, m.PeakRSSLiveMembers, m.PeakRSSMemberIDs)
	if !slices.Contains(m.PeakRSSMemberIDs, report.RootPID) ||
		!slices.Contains(m.PeakRSSMemberIDs, children[0]) ||
		!slices.Contains(m.PeakRSSMemberIDs, children[1]) ||
		m.PeakRSSLiveMembers != 3 || m.PeakRSSBytes <= m.PeakRSSLargestMemberBytes || m.PeakRSSLargestMemberBytes == 0 {
		t.Fatalf("simultaneous anchored group RSS observation missing: %+v", m)
	}
}

func refuseReuse(t *testing.T, r *RootRunner) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if h, err := r.Start(ctx, "fixture"); err == nil || h != nil {
		t.Fatal("owner reused after observed resource/admission breach")
	}
}

// Calibrate a low fixture threshold using direct per-PID native observations
// in a separate held, bounded group. No cap chosen after the target trial.
// This is not a calibration of the physical Mac's reviewed 3 GiB profile.
func TestAggregateNativeRSSBoundAndIndependentSibling(t *testing.T) {
	cal := fixtureProfile(t, "rss-parent")
	calOwner, c := startControlledGroup(t, cal, controlledNormalPressure)
	ids := fixtureChildIDs(t, cal)
	members := append([]int{c.pid}, ids...)
	var maxOne, minSum uint64
	for sample := range 3 {
		var sum uint64
		for _, pid := range members {
			group, err := syscall.Getpgid(pid)
			if err != nil || group != c.pid {
				t.Fatalf("calibration group relationship not observed: %d %d %v", pid, group, err)
			}
			obs, err := observeMember(pid, c.pid)
			if err != nil || obs.zombie != 0 || obs.rss == 0 {
				t.Fatalf("calibration member RSS unavailable: %d %v", pid, err)
			}
			rss := uint64(obs.rss)
			maxOne = max(maxOne, rss)
			sum += rss
		}
		if sample == 0 || sum < minSum {
			minSum = sum
		}
		time.Sleep(35 * time.Millisecond)
	}
	if minSum <= maxOne {
		t.Fatalf("no measured separation for aggregate-only cap: largest=%d min sum=%d", maxOne, minSum)
	}
	cap := maxOne + (minSum-maxOne)/2
	t.Logf("independently calibrated individual max=%d group minimum=%d fixed next trial cap=%d", maxOne, minSum, cap)
	if err := os.WriteFile(filepath.Join(cal.Directory, "rss-release"), []byte("yes"), 0600); err != nil {
		t.Fatal(err)
	}
	baseline := await(t, c)
	requireComplete(t, baseline)
	requireGroupPeak(t, baseline, ids)
	if !baseline.Pressure.AllNormal || baseline.Monitoring.PeakRSSBytes > cal.MaxRSSBytes {
		t.Fatalf("calibration lost controlled pressure or exceeded its profile: %+v", baseline)
	}
	// The cap came from independently completed live samples before normal
	// release. A member disappearing during the later exit observation is
	// *not* permission to erase missing telemetry or reuse this owner.
	// It doesn't invalidate the earlier actual RSS observations.
	if baseline.Monitoring.Known {
		if baseline.Reason != "exited" || baseline.ExitCode != 0 {
			t.Fatalf("calibration unexpectedly interrupted: %+v", baseline)
		}
		t.Log("controlled complete calibration; sampled group held then exited")
	} else {
		if baseline.Reason != "native_observation_unavailable" || baseline.Monitoring.UnknownSamples == 0 {
			t.Fatalf("unexpected calibration coverage loss: %+v", baseline)
		}
		refuseReuse(t, calOwner)
		t.Logf("HOLD calibration's full exit-time telemetry: %s; earlier independent held-group sums remain actual", baseline.Monitoring.LastError)
	}

	// A separately owned group remains useful after cancellation of the
	// bounded group. It is not a nested worker group or second product
	// coordinator; the target cap is local to its one inherited group.
	sibling := fixtureProfile(t, "term-heartbeat")
	_, s := startControlledGroup(t, sibling, controlledNormalPressure)
	heartbeat := filepath.Join(sibling.Directory, "heartbeat")
	before, err := readUntil(heartbeat, time.Second)
	if err != nil {
		t.Fatal(err)
	}

	trial := fixtureProfile(t, "rss-parent")
	trial.MaxRSSBytes = cap
	owner, h := startControlledGroup(t, trial, controlledNormalPressure)
	ids = fixtureChildIDs(t, trial)

	r := await(t, h)
	requireComplete(t, r)
	requireGroupPeak(t, r, ids)
	if r.Reason != "rss_bound" || r.Monitoring.PeakRSSBytes <= cap ||
		r.Monitoring.PeakRSSLargestMemberBytes > cap || !r.Pressure.AllNormal ||
		r.ExitCode == 0 || r.SignalError != "" {
		t.Fatalf("aggregate-only native breach not observed: cap=%d report=%+v", cap, r)
	}
	if slices.Contains(r.Monitoring.PeakRSSMemberIDs, s.pid) || s.pid == r.RootPID {
		t.Fatal("independent sibling included in target group")
	}
	// An independently observed changing heartbeat after group cleanup
	// (not merely signal(0) or older PID) shows survival and actual progress.
	time.Sleep(80 * time.Millisecond)
	after, err := readUntil(heartbeat, time.Second)
	if err != nil || bytes.Equal(before, after) {
		t.Fatalf("independent sibling not useful: %q -> %q err=%v", before, after, err)
	}
	exited, err := observeExit(s.pid)
	if exited || err != nil {
		t.Fatalf("sibling not live after independent cleanup: %t %v", exited, err)
	}
	t.Logf("live separate group %d heartbeat %s -> %s", s.pid, before, after)
	refuseReuse(t, owner)
	cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	siblingReport := s.Cancel(cleanup)
	requireComplete(t, siblingReport)
	if !siblingReport.Pressure.AllNormal {
		t.Fatalf("sibling pressure unexpected: %+v", siblingReport.Pressure)
	}
}

func TestAggregateNativePressureLossWithLiveDescendants(t *testing.T) {
	p := fixtureProfile(t, "rss-parent")
	owner, h := startControlledGroup(t, p, func() HostPressure {
		// The parent marker is written only after both children have created
		// actual allocation/readiness markers and are live holding pages.
		if _, err := os.Stat(filepath.Join(p.Directory, "aggregate-ready")); err == nil {
			return classifyPressure(0)
		}
		return controlledNormalPressure()
	})
	ids := fixtureChildIDs(t, p)
	r := await(t, h)
	requireComplete(t, r)
	requireGroupPeak(t, r, ids)
	if r.Reason != "host_pressure_unknown" || !r.Pressure.Required ||
		r.Pressure.AllNormal || r.Pressure.UnknownSamples == 0 || r.ExitCode == 0 {
		t.Fatalf("pressure loss while group live did not stop: %+v", r)
	}
	// A later normal controlled observation is insufficient to reuse a
	// group after an unsafe coverage interval.
	if err := os.Remove(filepath.Join(p.Directory, "aggregate-ready")); err != nil {
		t.Fatal(err)
	}
	refuseReuse(t, owner)
}

func TestExitOnlyGroupListRecheck(t *testing.T) {
	for _, tc := range []struct {
		name    string
		current []int
		birth   memberBirth
		zombie  bool
		err     error
		want    bool
	}{
		{"anchor_only", []int{42}, memberBirth{}, false, nil, true},
		{"observed_zombie_remains", []int{7, 42}, memberBirth{1, 2}, true, nil, true},
		{"new_descendant", []int{8, 42}, memberBirth{}, false, nil, false},
		{"same_numeric_reused", []int{7, 42}, memberBirth{1, 3}, true, nil, false},
		{"live_nonanchor", []int{7, 42}, memberBirth{1, 2}, false, nil, false},
		{"unknown_nonanchor", []int{7, 42}, memberBirth{}, false, syscall.ESRCH, false},
		{"anchor_absent", []int{7}, memberBirth{1, 2}, true, nil, false},
		{"empty", nil, memberBirth{}, false, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := confirmExitOnlyGroup(42, map[int]memberBirth{7: {1, 2}}, tc.current, func(pid int) (memberBirth, bool, error) {
				if pid != 7 {
					t.Fatal("unbound PID passed to observation")
				}
				return tc.birth, tc.zombie, tc.err
			})
			if (err == nil) != tc.want {
				t.Fatalf("exit-only membership recheck=%v expected=%t", err, tc.want)
			}
		})
	}
}
