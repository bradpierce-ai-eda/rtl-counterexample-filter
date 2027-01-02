//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// Scope native fixtures touch 4 MiB each (maximum eight scopes). Reserve
// an extra 64 MiB (two copies of that total) for qualification-only
// cleanup/bookkeeping headroom, not calibrated production capacity.
const p1FixtureHeadroom = 64 << 20

func TestP1BrokerObserver(t *testing.T) {
	for _, name := range []string{"complete", "positive-phase", "terminal", "no-phase", "denied", "wrong-birth", "unknown-member", "reversal", "late"} {
		t.Run(name, func(t *testing.T) {
			owned := brokerFixtureIdentities()
			ids := []int{brokerTestAnchor, brokerTestA, brokerTestB}
			clock := time.Unix(100, 0)
			taskCalls, listCalls, censusCalls := 0, 0, 0
			reads := p1BrokerReads{
				now: func() time.Time { return clock },
				list: func(int) ([]int, error) {
					listCalls++
					if name == "unknown-member" {
						return append(slices.Clone(ids), 987), nil
					}
					return slices.Clone(ids), nil
				},
				census: func(int) (map[int]nativeGroupIdentity, error) {
					censusCalls++
					c := brokerFixtureCensus(owned)
					n := c[brokerTestA]
					if name == "positive-phase" || name == "reversal" && censusCalls == 1 {
						n.inexit = true
					}
					if name == "wrong-birth" {
						n.birth.usec++
					}
					c[brokerTestA] = n
					if name == "terminal" {
						brokerFixtureZombie(c, brokerTestA)
					}
					return c, nil
				},
				wait: func(pid int) (bool, error) { return name == "terminal" && pid == brokerTestA, nil },
				task: func(pid int) (nativeGroupTask, error) {
					taskCalls++
					if name == "late" {
						clock = clock.Add(maxDisappearanceWait)
					}
					if (name == "positive-phase" || name == "no-phase" || name == "reversal") && pid == brokerTestA {
						return nativeGroupTask{}, errGroupNativeAbsent
					}
					if name == "denied" && pid == brokerTestA {
						return nativeGroupTask{}, syscall.EPERM
					}
					return nativeGroupTask{id: brokerFixtureCensus(owned)[pid], rss: 100}, nil
				},
			}
			proof, err := observeP1Group(brokerTestAnchor, owned, nil, nil, reads)
			switch name {
			case "complete", "positive-phase", "terminal":
				if err != nil || listCalls != 2 || censusCalls != 2 {
					t.Fatalf("expected two paired rosters, one task pass: %+v %v", proof, err)
				}
				if name == "complete" && (taskCalls != 3 || proof.sample.rss != 300 || len(proof.sample.brokerTransitions) != 0) {
					t.Fatalf("wrong complete proof: %+v", proof)
				}
				if name == "positive-phase" && (taskCalls != 3 || proof.sample.rss != 200 || !slices.Equal(proof.sample.brokerTransitions, []int{brokerTestA}) || proof.members[brokerTestA].exited || !proof.members[brokerTestA].transition) {
					t.Fatalf("wrong phase receipt: %+v", proof)
				}
				if name == "terminal" && (taskCalls != 2 || proof.sample.rss != 200 || !slices.Equal(proof.sample.brokerTerminals, []int{brokerTestA})) {
					t.Fatalf("wrong terminal receipt: %+v", proof)
				}
			default:
				if err == nil {
					t.Fatalf("essential unknown accepted: %+v", proof)
				}
			}
		})
	}
}

func TestP1BrokerRegistrationNoFixedSplit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	b, err := newNativeBrokerPolicy(ctx, brokerAdmissionSlots(8), 2<<30, true, p1FixtureHeadroom, brokerFixtureScopeRSS)
	if err != nil {
		t.Fatal(err)
	}
	r, ok := b.P1Receipt()
	if !ok || !r.Guard.Frozen || r.Guard.Coverage != resourceguard.EssentialUnknown {
		t.Fatalf("unobserved guard authorized admission: %+v", r)
	}
	if h, e := b.StartSlot(ctx, "slot-0"); h != nil || e == nil {
		t.Fatal("unqualified guard launched")
	}
}

func p1ScopeReport(t *testing.T, name string, h *ChildHandle, r ChildReport, cancelled bool) {
	t.Helper()
	t.Logf("p1 scoped %s pid=%d phase=%d report=%+v", name, h.pid, r.P1PhaseIncompleteSamples, r)
	m := r.Monitoring
	if !r.Done || !r.Reaped || r.DirectChild != runner.Complete || !r.OuterCheckRequired || !r.LifecycleRequired || !r.LifecycleLaunch || !r.LifecycleReap || r.LifecycleError != "" || r.SignalError != "" || !r.Stdout.EOF || !r.Stderr.EOF || r.Stdout.Overflow || r.Stderr.Overflow || m.UnknownSamples != 0 || m.PeakRSSBytes == 0 || m.PeakRSSBytes > brokerFixtureScopeRSS || m.MaxInterval > runner.MaxMonitorInterval || (r.P1PhaseIncompleteSamples == 0) != m.Known {
		t.Fatalf("P1 scoped cleanup or coverage unqualified: %+v", r)
	}
	if cancelled && (r.Reason != "cancelled" || r.ExitCode != -1) || !cancelled && (r.Reason != "exited" || r.ExitCode != 0) {
		t.Fatalf("wrong scoped disposition %+v", r)
	}
	if e := confirmGroupAbsent(h.pid); e != nil {
		t.Fatal(e)
	}
}

func TestP1BrokerNativeShapes(t *testing.T) {
	p1BrokerNativeShapes(t, false)
}

// Exercise the same independently qualified two-/four-owner shapes with the
// actual admitted-root pressure source, without constructing artificial host
// pressure. A capability refusal is explicitly HOLD, never shape acceptance.
func TestP3ActualPressurePreflight(t *testing.T) {
	p := ObserveHostPressure()
	t.Logf("P3_ACTUAL_PRESSURE_OBSERVATION %+v", p)
	if err := RequireHostPressure(); err != nil {
		t.Logf("HOLD_ACTUAL_HOST_PRESSURE_PREFLIGHT %v", err)
		return
	}
	t.Log("PASS_ACTUAL_HOST_PRESSURE_PREFLIGHT: native capability only, not scope qualification")
}

func TestP3BrokerActualHostPressure(t *testing.T) {
	if os.Getenv("RTL_S1Q_ACTUAL_HOST_SHAPES") != "1" {
		t.Skip("HOLD_ACTUAL_HOST_PRESSURE_SHAPES: explicit normal-host lane required")
	}
	p := ObserveHostPressure()
	t.Logf("P3_ACTUAL_PRESSURE_OBSERVATION %+v", p)
	p1BrokerNativeShapes(t, true)
}

func p1BrokerNativeShapes(t *testing.T, actualPressure bool) {
	t.Helper()
	for _, count := range []int{2, 4} {
		t.Run(fmt.Sprintf("%d-owners", count), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), brokerFixtureLimit)
			defer cancel()
			deadline, _ := ctx.Deadline()
			base := fixtureProfile(t, "unused-p1")
			anchor := brokerFixtureProfile(t, base, "anchor", deadline)
			anchor.MaxRSSBytes = InitialTreeRSSLimit
			anchor.MonitorInterval = 20 * time.Millisecond
			profiles := map[string]runner.Profile{}
			for i := range count {
				for _, kind := range []string{"owner", "leaf"} {
					name := fmt.Sprintf("%s-%d", kind, i)
					p := brokerFixtureProfile(t, base, name, deadline)
					p.MonitorInterval = 20 * time.Millisecond
					profiles[name] = p
				}
			}
			var root *RootRunner
			var e error
			if actualPressure {
				root, e = NewAdmittedRoot(map[string]runner.Profile{"anchor": anchor}, InitialTreeRSSLimit)
			} else {
				root, e = newRoot(map[string]runner.Profile{"anchor": anchor}, InitialTreeRSSLimit, controlledNormalPressure)
			}
			if e != nil {
				t.Fatal(e)
			}
			rh, b, e := root.StartQualifiedBrokered(ctx, "anchor", profiles, p1FixtureHeadroom, brokerFixtureScopeRSS)
			if actualPressure && rh == nil && b == nil && e != nil && strings.Contains(e.Error(), "host pressure not qualified:") {
				// This error comes from the pre-start actual-pressure checks
				// (none after cmd.Start); verify both lack of activity and fixture
				// evidence. A denied host must never take the controlled path.
				if root.active {
					t.Fatal("pressure refusal retained active root")
				}
				if _, err := os.Stat(filepath.Join(anchor.Directory, "ready")); !os.IsNotExist(err) {
					t.Fatalf("unexpected readiness on pressure refusal: %v", err)
				}
				t.Skipf("HOLD_ACTUAL_HOST_PRESSURE: shape=%d prelaunch refusal: %v", count, e)
			}
			observed := map[int]bool{}
			if rh != nil {
				observed[rh.(*rootHandle).pid] = true
				t.Cleanup(func() {
					c, stop := context.WithTimeout(context.Background(), time.Second)
					defer stop()
					r := rh.Cancel(c)
					fourLogReport(t, "P1 fallback/original", r)
					if b != nil {
						q, _ := b.P1Receipt()
						t.Logf("P1 fallback receipt %+v", q)
					}
					brokerFallbackAbsence(t, "P1 positive fallback", r, observed, false)
				})
			}
			if e != nil || rh == nil || b == nil {
				t.Fatalf("P1 root start: %v", e)
			}
			group := rh.(*rootHandle).pid
			brokerReady(t, ctx, anchor, group)
			time.Sleep(60 * time.Millisecond)
			q, _ := b.P1Receipt()
			if q.Guard.Frozen || q.Guard.Unsafe || q.Guard.CompleteSamples == 0 {
				t.Fatalf("P1 actual baseline not qualified: %+v", q)
			}
			want := []int{group}
			handles := map[string]*ChildHandle{}
			for i := range count {
				for _, kind := range []string{"owner", "leaf"} {
					name := fmt.Sprintf("%s-%d", kind, i)
					h, e := b.StartSlot(ctx, name)
					if h != nil {
						observed[h.pid] = true
					}
					if e != nil || h == nil {
						t.Fatalf("P1 slot %s: %v", name, e)
					}
					handles[name] = h
					want = append(want, h.pid)
					brokerReady(t, ctx, profiles[name], h.pid)
				}
			}
			births := fourHeld(t, group, want, nil)
			time.Sleep(150 * time.Millisecond)
			fourHeld(t, group, want, births)
			target := handles["leaf-0"]
			p1ScopeReport(t, "leaf-0", target, target.Cancel(ctx), true)
			remaining := slices.DeleteFunc(slices.Clone(want), func(pid int) bool { return pid == target.pid })
			fourHeld(t, group, remaining, births)
			for name, h := range handles {
				if name != "leaf-0" {
					fourMark(t, profiles[name].Directory, "progress", "yes")
					if fourIDs(t, fourNotice(t, ctx, profiles[name].Directory, "progress-observed"), 1)[0] != h.pid {
						t.Fatal("P1 wrong sibling progress")
					}
				}
			}
			fourHeld(t, group, remaining, births)
			for _, kind := range []string{"leaf", "owner"} {
				for i := range count {
					name := fmt.Sprintf("%s-%d", kind, i)
					if name != "leaf-0" {
						fourMark(t, profiles[name].Directory, "release", "yes")
					}
				}
				for i := range count {
					name := fmt.Sprintf("%s-%d", kind, i)
					if name != "leaf-0" {
						p1ScopeReport(t, name, handles[name], handles[name].Wait(ctx), false)
					}
				}
			}
			fourHeld(t, group, []int{group}, births)
			fourMark(t, anchor.Directory, "release", "yes")
			r := rh.Wait(ctx)
			q, _ = b.P1Receipt()
			t.Logf("P1 shape=%d observed_group=%d receipt=%+v root=%+v", count, len(want), q, r)
			requireComplete(t, r)
			m := r.Monitoring
			if r.Reason != "exited" || r.ExitCode != 0 || r.SignalError != "" || !r.Pressure.AllNormal || m.BrokerUnsafe || m.UnknownSamples != 0 || m.BrokerLaunched != uint64(2*count) || m.BrokerReaped != uint64(2*count) || m.PeakRSSLiveMembers != len(want) || m.BrokerPeakTotalRSS > InitialTreeRSSLimit || m.BrokerPeakPartialRSS > InitialTreeRSSLimit || m.MaxInterval > runner.MaxMonitorInterval ||
				q.Guard.Unsafe || q.Guard.Frozen || q.Guard.Coverage != resourceguard.Complete || q.Guard.UnknownSamples != 0 || q.Guard.CompleteSamples == 0 || q.Guard.PeakBudgetBytes > InitialTreeRSSLimit || q.ActualSettled != uint64(len(want)) {
				t.Fatalf("P1 native qualification failed: %+v", q)
			}
			for _, pid := range want {
				if e := confirmGroupAbsent(pid); e != nil {
					t.Fatal(e)
				}
			}
			if actualPressure {
				if r.Pressure.Samples == 0 || r.Pressure.UnknownSamples != 0 || r.Pressure.NonNormalSamples != 0 {
					t.Fatalf("missing affirmative actual pressure receipt: %+v", r.Pressure)
				}
				t.Logf("PASS_ACTUAL_HOST_PRESSURE_SHAPE shape=%d pressure=%+v", count, r.Pressure)
			}
			if q.ObservedPhaseSamples == 0 {
				t.Log("NO_AFFIRMATIVE_NATIVE_PHASE: shape/closure evidence only; phase gate remains HOLD")
			}
		})
	}
}

func TestP1BrokerNativePressureVeto(t *testing.T) {
	for _, level := range []int{0, 2} {
		t.Run(fmt.Sprintf("level-%d", level), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), brokerFixtureLimit)
			defer cancel()
			deadline, _ := ctx.Deadline()
			base := fixtureProfile(t, "unused-p1-veto")
			anchor := brokerFixtureProfile(t, base, "anchor", deadline)
			anchor.MaxRSSBytes = InitialTreeRSSLimit
			slot := brokerFixtureProfile(t, base, "leaf-0", deadline)
			unused := brokerFixtureProfile(t, base, "leaf-1", deadline)
			var pressured atomic.Bool
			root, e := newRoot(map[string]runner.Profile{"anchor": anchor}, InitialTreeRSSLimit, func() HostPressure {
				if pressured.Load() {
					return classifyPressure(level)
				}
				return controlledNormalPressure()
			})
			if e != nil {
				t.Fatal(e)
			}
			rh, b, e := root.StartQualifiedBrokered(ctx, "anchor", map[string]runner.Profile{"live": slot, "unused": unused}, p1FixtureHeadroom, brokerFixtureScopeRSS)
			observed := map[int]bool{}
			if rh != nil {
				observed[rh.(*rootHandle).pid] = true
				t.Cleanup(func() {
					c, stop := context.WithTimeout(context.Background(), time.Second)
					defer stop()
					r := rh.Cancel(c)
					fourLogReport(t, "P1 pressure fallback", r)
					brokerFallbackAbsence(t, "P1 pressure fallback", r, observed, true)
				})
			}
			if e != nil || rh == nil || b == nil {
				t.Fatalf("P1 pressure fixture root start: %v", e)
			}
			group := rh.(*rootHandle).pid
			brokerReady(t, ctx, anchor, group)
			time.Sleep(60 * time.Millisecond)
			h, e := b.StartSlot(ctx, "live")
			if h != nil {
				observed[h.pid] = true
			}
			if e != nil || h == nil {
				t.Fatalf("P1 pressure fixture scope start: %v", e)
			}
			brokerReady(t, ctx, slot, h.pid)
			births := fourHeld(t, group, []int{group, h.pid}, nil)
			time.Sleep(75 * time.Millisecond)
			fourHeld(t, group, []int{group, h.pid}, births)
			pressured.Store(true)
			r := rh.Wait(ctx)
			q, _ := b.P1Receipt()
			t.Logf("P1 pressure level=%d receipt=%+v root=%+v", level, q, r)
			pressured.Store(false)
			want := resourceguard.PressureUnknownStatus
			if level == 2 {
				want = resourceguard.PressureAbnormalStatus
			}
			if !q.Guard.Unsafe || !q.Guard.Frozen || q.Guard.PressureStatus != want ||
				!r.Done || !r.Monitoring.BrokerUnsafe || r.Pressure.AllNormal || r.Reason == "exited" {
				t.Fatalf("P1 missing sticky controlled pressure veto %+v", q)
			}
			if h, e := b.StartSlot(ctx, "unused"); h != nil || e == nil {
				t.Fatal("P1 restored source reopened admission")
			}
			if r.Cleanup == runner.Complete {
				for pid := range observed {
					if e := confirmGroupAbsent(pid); e != nil {
						t.Fatal(e)
					}
				}
			} else {
				t.Log("P1 pressure negative stop, cleanup unresolved: not a positive closure")
			}
		})
	}
}

// Deterministic actor-policy control. Native terminal alone must not open
// admission during EOF/Wait/independent absence/report settlement.
func TestP1BrokerTerminalHold(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	b, e := newNativeBrokerPolicy(ctx, brokerAdmissionSlots(2), InitialTreeRSSLimit, true, p1FixtureHeadroom, brokerFixtureScopeRSS)
	if e != nil {
		t.Fatal(e)
	}
	b.group = brokerTestAnchor
	b.owned = brokerFixtureIdentities()
	id := b.owned[brokerTestA]
	b.p1.reserves[id.pid] = brokerFixtureScopeRSS
	proof := p1GroupProof{members: map[int]childObservation{id.pid: {exited: true}}, phase: map[int]bool{id.pid: true}}
	if _, e = b.p1Observe(proof, 100, resourceguard.PressureNormalStatus, nil); e != nil {
		t.Fatal(e)
	}
	q, _ := b.P1Receipt()
	if !q.Guard.Frozen || !slices.Contains(q.Guard.Pending, p1Token(id)) || b.p1Admit("slot-1") == nil {
		t.Fatalf("affirmative terminal admitted work before closure: %+v", q)
	}
	delete(b.owned, id.pid)
	b.p1.closed[id.pid] = p1Token(id)
	b.p1.closedSlot[id.pid] = "slot-0"
	proof = p1GroupProof{members: map[int]childObservation{}, phase: map[int]bool{}}
	if _, e = b.p1Observe(proof, 100, resourceguard.PressureNormalStatus, nil); e != nil {
		t.Fatal(e)
	}
	q, _ = b.P1Receipt()
	if !q.Guard.Frozen || q.ActualSettled != 0 {
		t.Fatalf("unvalidated scope report settled: %+v", q)
	}
	b.finished["slot-0"] = true
	if _, e = b.p1Observe(proof, 100, resourceguard.PressureNormalStatus, nil); e != nil {
		t.Fatal(e)
	}
	q, _ = b.P1Receipt()
	if q.Guard.Frozen || q.ActualSettled != 1 || len(q.Guard.Pending) != 0 {
		t.Fatalf("validated closure not settled: %+v", q)
	}
}
