//go:build linux && (amd64 || arm64)

package linux

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
)

func TestNativeDeniedBeforeSpawn(t *testing.T) {
	d, e := Open(Config{Work: Limits{MemoryMax: 64 << 20, MemoryHigh: 32 << 20, Tasks: 16}})
	if d != nil || e == nil || !strings.Contains(e.Error(), "NOT_RUN") {
		t.Fatalf("unauthorized delegation did not refuse: %v %v", d, e)
	}
}
func TestNativeFixtureChild(t *testing.T) {
	ready := os.Getenv("RTLFILTER_FIXTURE_READY")
	if ready == "" {
		return
	}
	path, e := processPath(os.Getpid())
	if e != nil || path != os.Getenv("RTLFILTER_FIXTURE_EXPECT") {
		t.Fatalf("first payload membership: %s %v", path, e)
	}
	if os.Getenv("RTLFILTER_FIXTURE_RESIST") == "1" {
		signal.Ignore(syscall.SIGTERM)
	}
	// Touch a small explicit allocation; actual hierarchical charges need not
	// equal the requested Go allocation.
	allocation := 2 << 20
	if os.Getenv("RTLFILTER_FIXTURE_MEMORY_HIGH") == "1" {
		allocation = 12 << 20
	}
	b := make([]byte, allocation)
	for i := 0; i < len(b); i += 4096 {
		b[i] = 1
	}
	if e = os.WriteFile(ready+".tmp", []byte(path), 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.Rename(ready+".tmp", ready); e != nil {
		t.Fatal(e)
	}
	fmt.Println("ready", path)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, e := os.Stat(ready + ".finish"); e == nil {
			fmt.Println("finished", b[0])
			runtime.KeepAlive(b)
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("fixture deadline, no completion gate")
}

// TestNativeDelegatedS1 is an explicitly armed OS qualification lane. A
// general package test is not native evidence. Once armed, any missing
// capability is a failing NOT_RUN, not a skipped pass. Invoke an already
// built test binary via exec in exclusive D/supervisor (not "go test").
func TestNativeDelegatedS1(t *testing.T) {
	if os.Getenv("RTLFILTER_LINUX_NATIVE_QUAL") != "1" {
		t.Skip("NOT_RUN: delegated Linux lane not explicitly selected")
	}
	root := os.Getenv("RTLFILTER_LINUX_DELEGATED_ROOT")
	pidsNegative := false
	memoryNegative := false
	switch os.Getenv("RTLFILTER_LINUX_CASE") {
	case "", "positive":
	case "pids":
		pidsNegative = true
	case "memory":
		memoryNegative = true
	default:
		t.Fatal("invalid test case")
	}
	slots := 4
	switch os.Getenv("RTLFILTER_LINUX_SLOTS") {
	case "", "4":
	case "2":
		slots = 2
	default:
		t.Fatal("invalid fixture cardinality")
	}
	negative := pidsNegative || memoryNegative
	if negative && slots != 4 {
		t.Fatal("negative fixture requires four slots")
	}
	work := Limits{MemoryMax: 1024 << 20, MemoryHigh: 960 << 20, Tasks: 192}
	cutoff := time.Now().Add(3 * time.Second)
	d, e := Open(Config{DelegatedRoot: root, Work: work, Profile: FixtureProfile{ID: "reviewed-direct-shape", HeadroomBytes: 64 << 20, Cutoff: cutoff}})
	if e != nil {
		t.Fatalf("NOT_RUN: delegated native preflight: %v", e)
	}
	defer func() {
		if e := d.CancelAll(time.Now()); e != nil {
			t.Errorf("aggregate cleanup HOLD: %v", e)
		}
		if e := d.ReleaseHandles(); e != nil {
			t.Errorf("held domain handles: %v", e)
		}
	}()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	temp := t.TempDir()
	type fixture struct {
		s     *Scope
		ready string
	}
	var fixtures []fixture
	makeFixture := func(parent *Scope, name string, r Role, l Limits) fixture {
		t.Helper()
		s, e := d.NewScope(parent, name, r, l)
		if e != nil {
			t.Fatal(e)
		}
		f := fixture{s: s, ready: filepath.Join(temp, fmt.Sprintf("ready-%d", len(fixtures)))}
		fixtures = append(fixtures, f)
		return f
	}
	makeFixture(nil, "coordinator", Coordinator, Limits{128 << 20, 112 << 20, 24})
	for i := range slots {
		slot, e := d.NewScope(nil, fmt.Sprintf("slot-%d", i), Slot, Limits{192 << 20, 176 << 20, 40})
		if e != nil {
			t.Fatal(e)
		}
		makeFixture(slot, "worker", Worker, Limits{96 << 20, 80 << 20, 20})
		toolTasks := uint64(20)
		if pidsNegative && i == slots-1 {
			toolTasks = 1
		}
		toolLimits := Limits{96 << 20, 80 << 20, toolTasks}
		if memoryNegative && i == slots-1 {
			toolLimits = Limits{64 << 20, 8 << 20, toolTasks}
		}
		makeFixture(slot, "tool", Tool, toolLimits)
	}
	victim := fixtures[len(fixtures)-1]
	expectedEvent := func(sample ScopeEvidence) bool {
		if !negative || sample.Path != victim.s.path {
			return false
		}
		if memoryNegative {
			if sample.Counters.LocalMemory["high"] <= victim.s.baseline.LocalMemory["high"] {
				return false
			}
			// Only high may rise: forbid max, OOM, kills, pids and swap.
			for k, v := range sample.Counters.LocalMemory {
				if k != "high" && v != victim.s.baseline.LocalMemory[k] {
					return false
				}
			}
			for _, pair := range [][2]map[string]uint64{{victim.s.baseline.LocalTasks, sample.Counters.LocalTasks}, {victim.s.baseline.SwapEvents, sample.Counters.SwapEvents}} {
				changed, e := increase(pair[0], pair[1])
				if e != nil || changed {
					return false
				}
			}
			return true
		}
		if sample.Counters.LocalTasks["max"] <= victim.s.baseline.LocalTasks["max"] {
			return false
		}
		for _, pair := range [][2]map[string]uint64{{victim.s.baseline.LocalMemory, sample.Counters.LocalMemory}, {victim.s.baseline.SwapEvents, sample.Counters.SwapEvents}} {
			changed, e := increase(pair[0], pair[1])
			if e != nil || changed {
				return false
			}
		}
		return true
	}
	check := func() Evidence {
		t.Helper()
		obs, e := d.Observe()
		if e != nil {
			t.Fatal(e)
		}
		if !obs.Guard.PressureNormal || obs.Guard.Unsafe || obs.Guard.Coverage != resourceguard.Complete || obs.Guard.ObservedBytes != obs.Inclusive.Current || obs.BudgetBytes < obs.Inclusive.Peak || obs.BudgetBytes > MaxWorkBytes || obs.Outer.SelfBytes == 0 || obs.Outer.LauncherBytes == 0 {
			t.Fatalf("actual lower resource evidence incomplete: %+v", obs.Guard)
		}
		if obs.Inclusive.Current > MaxWorkBytes || obs.Inclusive.Peak > MaxWorkBytes {
			t.Fatal("inclusive D charge above budget")
		}
		for _, s := range obs.Scopes {
			if s.LocalEvent && !expectedEvent(s) {
				t.Fatalf("unexpected scope resource event: %s", s.Path)
			}
		}
		if !time.Now().Before(cutoff) {
			t.Fatal("original work cutoff exceeded")
		}
		return obs
	}
	time.Sleep(10 * time.Millisecond)
	check()
	for i, f := range fixtures {
		env := []string{"GOMAXPROCS=2", "RTLFILTER_FIXTURE_READY=" + f.ready, "RTLFILTER_FIXTURE_EXPECT=" + filepath.Join(d.rel, f.s.path)}
		if i == len(fixtures)-1 && !negative {
			env = append(env, "RTLFILTER_FIXTURE_RESIST=1")
		}
		if i == len(fixtures)-1 && memoryNegative {
			env = append(env, "RTLFILTER_FIXTURE_MEMORY_HIGH=1")
		}
		if _, e = f.s.Start(exe, []string{"-test.run=^TestNativeFixtureChild$"}, env, false, 8192, cutoff); e != nil {
			t.Fatalf("native atomic launch HOLD: %v", e)
		}
		check()
	}
	for {
		obs := check()
		ready := true
		for _, f := range fixtures {
			if negative && f.s == victim.s {
				continue
			}
			raw, e := os.ReadFile(f.ready)
			if e != nil {
				ready = false
				continue
			}
			if string(raw) != filepath.Join(d.rel, f.s.path) {
				t.Fatal("fixture birth membership wrong")
			}
		}
		if negative {
			event := false
			for _, sample := range obs.Scopes {
				event = event || expectedEvent(sample)
			}
			ready = ready && event
		}
		if ready {
			leaves := 0
			for _, sample := range obs.Scopes {
				if len(sample.PIDs) == 1 && sample.Counters.Current > 0 && sample.Role != Slot && (!negative || sample.Path != victim.s.path) {
					leaves++
				}
			}
			want := len(fixtures)
			if negative {
				want--
			}
			if leaves != want {
				t.Fatalf("actual live overlap absent: %d/%d", leaves, want)
			}
			t.Logf("LIVE_OVERLAP=%d inclusive_cgroup_bytes=%d kernel_peak_bytes=%d pressure_available=%d", leaves, obs.Inclusive.Current, obs.Inclusive.Peak, obs.Pressure.AvailableBytes)
			t.Logf("ACTUAL_LOWER_BUDGET=%d measured_self=%d measured_launcher=%d complete_samples=%d max_proof=%s", obs.BudgetBytes, obs.Outer.SelfBytes, obs.Outer.LauncherBytes, obs.Guard.CompleteSamples, obs.Guard.MaxProofElapsed)
			if negative && !obs.Guard.Frozen {
				t.Fatal("local resource event did not freeze admission")
			}
			if negative {
				// A syntactically valid candidate scope must be refused by the
				// fresh native hold, not by a deliberately malformed request.
				before := len(d.scopes)
				if s, e := d.NewScope(nil, "admission-held", Slot, Limits{16 << 20, 12 << 20, 1}); e == nil || s != nil || len(d.scopes) != before || !d.GuardState().Frozen || d.GuardState().Unsafe {
					t.Fatalf("held resource scope admitted or aggregate unknown: %v", e)
				}
			}
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Local TERM-resistant leaf; unrelated live roles must survive exact leaf
	// cancellation. Cleanup starts independently on its original clock.
	if e = victim.s.Cancel(time.Now()); e != nil {
		t.Fatal(e)
	}
	r := victim.s.Receipt()
	if !r.Exited || !r.Reaped || !r.Empty || !r.StdoutEOF || !r.StderrEOF {
		t.Fatalf("victim closure incomplete: %+v", r)
	}
	if pidsNegative {
		if r.Final.LocalTasks["max"] <= victim.s.baseline.LocalTasks["max"] || r.WaitError == nil {
			t.Fatalf("controlled private pids limit did not produce failing victim: %+v", r)
		}
		t.Logf("CONTROLLED_LOCAL_PIDS_NEGATIVE=PASS confirmed_events=%d", r.Final.LocalTasks["max"])
	}
	if memoryNegative {
		if !expectedEvent(ScopeEvidence{Path: victim.s.path, Counters: r.Final}) || r.WaitError == nil {
			t.Fatalf("controlled private high did not produce isolated failing victim: %+v", r)
		}
		t.Logf("CONTROLLED_LOCAL_MEMORY_HIGH_NEGATIVE=PASS confirmed_events=%d", r.Final.LocalMemory["high"])
	}
	obs := check()
	if obs.Guard.Frozen || obs.Guard.SettledCount == 0 || victim.s.reserved {
		t.Fatalf("local lease did not settle with fresh complete evidence: %+v", obs.Guard)
	}
	alive := 0
	for _, sample := range obs.Scopes {
		if len(sample.PIDs) == 1 {
			alive++
		}
	}
	if alive != len(fixtures)-1 {
		t.Fatalf("unaffected live roles=%d, expected %d", alive, len(fixtures)-1)
	}
	for _, f := range fixtures {
		if f.s != victim.s {
			if e = os.WriteFile(f.ready+".finish", nil, 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
	for _, f := range fixtures {
		if f.s == victim.s {
			continue
		}
		if e = f.s.Await(cutoff); e != nil {
			t.Fatal(e)
		}
		r = f.s.Receipt()
		if r.WaitError != nil || !r.StdoutEOF || !strings.Contains(string(r.Stdout.Bytes), "finished 1") {
			t.Fatalf("healthy sibling outcome: %+v", r)
		}
	}
	final := check()
	if final.Guard.Frozen || len(final.Guard.Pending) != 0 || final.Guard.SettledCount != uint64(len(fixtures)) || len(d.commitments()) != 0 {
		t.Fatalf("final leases not settled: %+v", final.Guard)
	}
	t.Logf("ACTUAL_FINAL_PROOF complete_samples=%d max_proof=%s max_gap=%s last_proof=%s native_elapsed=%s outer_elapsed=%s policy_elapsed=%s scopes=%d ancestors=%d", final.Guard.CompleteSamples, final.Guard.MaxProofElapsed, final.Guard.MaxSampleGap, final.Finished.Sub(final.Started), final.NativeElapsed, final.OuterElapsed, final.PolicyElapsed, len(final.Scopes), final.AncestorCount)
	t.Log("SCOPED_NATIVE_RESOURCE_GUARD=PASS; inclusive D, conservative outer/commitment charge, monitored scope holds")
	t.Log("SCOPED_NATIVE_CLOSURE_AND_HEALTHY_ROLE_PROGRESS=PASS; no operational factory or provider-death claim")
}
