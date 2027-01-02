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
	memoryNegative := os.Getenv("RTLFILTER_FIXTURE_MEMORY_HIGH") == "1"
	var b []byte
	if !memoryNegative {
		b = make([]byte, 2<<20)
		for i := 0; i < len(b); i += 4096 {
			b[i] = 1
		}
	}
	if e = os.WriteFile(ready+".tmp", []byte(path), 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.Rename(ready+".tmp", ready); e != nil {
		t.Fatal(e)
	}
	fmt.Println("ready", path)
	deadline := time.Now().Add(5 * time.Second)
	if memoryNegative {
		b = stagedPressure(t, ready, deadline)
		defer syscall.Munmap(b)
	}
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

func stagedPressure(t *testing.T, ready string, deadline time.Time) []byte {
	t.Helper()
	// Membership readiness precedes additional pressure. If the private high
	// event occurs during startup, the parent never arms this stimulus.
	for {
		if !time.Now().Before(deadline) {
			t.Fatal("fixture deadline, no pressure gate")
		}
		if _, e := os.Stat(ready + ".arm"); e == nil {
			break
		} else if !os.IsNotExist(e) {
			t.Fatal(e)
		}
		time.Sleep(time.Millisecond)
	}
	// Demand-page at most the original allocation using the same ordinary
	// or instrumented Go test executable. No additional baseline allocation.
	b, e := syscall.Mmap(-1, 0, 12<<20, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS)
	if e != nil {
		t.Fatal(e)
	}
	keep := false
	defer func() {
		if !keep {
			syscall.Munmap(b)
		}
	}()
	// Bound touch increments even when transparent huge pages are enabled.
	// This is advice for this mapping, not a host configuration change.
	if e = syscall.Madvise(b, syscall.MADV_NOHUGEPAGE); e != nil {
		t.Fatal(e)
	}
	const chunk = 64 << 10
	page := os.Getpagesize()
	for offset := 0; offset < len(b); offset += chunk {
		if !time.Now().Before(deadline) {
			t.Fatal("fixture deadline during bounded pressure stimulus")
		}
		for i := offset; i < min(offset+chunk, len(b)); i += page {
			b[i] = 1
		}
		time.Sleep(time.Millisecond)
	}
	keep = true
	return b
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
	// V is receiving-only on the unchanged ordinary positive fixture.
	var vDiag *vRecorder
	var vOrigin time.Time
	vArmed, v2Armed, armErr := nativeVDiagnosticArm(os.Getenv("RTLFILTER_LINUX_V_DIAGNOSTIC"),
		os.Getenv("RTLFILTER_LINUX_V2_DIAGNOSTIC"), slots, negative, vNativeRace)
	if armErr != nil {
		t.Fatalf("NOT_RUN: %v", armErr)
	}
	if vArmed {
		if e := vCheckReceiptBounds(); e != nil {
			t.Fatalf("HOLD: V diagnostic allocation/output bound: %v", e)
		}
		if v2Armed {
			if e := v2CheckReceiptBounds(); e != nil {
				t.Fatalf("HOLD: V2 diagnostic allocation/output bound: %v", e)
			}
		}
		vOrigin = time.Now()
		vDiag = newVRecorder(vOrigin)
		vDiag.v2Enabled = v2Armed
	}
	work := Limits{MemoryMax: 1024 << 20, MemoryHigh: 960 << 20, Tasks: 192}
	cutoff := time.Now().Add(3 * time.Second)
	d, e := Open(Config{DelegatedRoot: root, Work: work, Profile: FixtureProfile{ID: "reviewed-direct-shape", HeadroomBytes: 64 << 20, Cutoff: cutoff}})
	if e != nil {
		t.Fatalf("NOT_RUN: delegated native preflight: %v", e)
	}
	// No hidden warm-up: retain the raw S baseline, then record every
	// internal complete observation including scope/launch/cleanup.
	// Fixed storage is charged within the existing supervisor envelope.
	initialPressure := d.pressure
	d.uTrace = make([]UPressureVerdict, 0, 4096)
	// V storage was allocated before the unchanged work cutoff and pressure
	// baseline; charges are measured by the existing inclusive guard.
	d.vTrace = vDiag
	prelaunchIndex, settledIndex, finalIndex := -1, -1, -1
	embargoIndex := -1
	// Replay/logging is post-closure analysis: it must not consume time
	// between actual complete native observations or postpone cleanup.
	defer func() {
		logNativeUTrace(t, d.uTrace, initialPressure, cutoff)
		if vDiag != nil {
			// Deferred aggregate cleanup has already run. Preserve even a
			// partial/rejected record; its export cannot change refusal.
			logNativeVTrace(t, vDiag, vOrigin, initialPressure, cutoff)
			if v2Armed {
				logNativeV2Trace(t, vDiag)
			}
			if e := verifyNativeVTrace(vDiag, vOrigin, d.uTrace, d.GuardState().CompleteSamples, !t.Failed()); e != nil {
				t.Errorf("HOLD: independent V trace validation: %v", e)
				return
			}
			if v2Armed {
				if e := verifyNativeV2Trace(vDiag, !t.Failed()); e != nil {
					t.Errorf("HOLD: independent V2 trace validation: %v", e)
					return
				}
			}
			if t.Failed() {
				if len(d.uTrace) > 0 {
					if _, e := replayNativeUPrefix(d.uTrace, initialPressure, cutoff, false); e != nil {
						t.Errorf("HOLD: independent U diagnostic accepted prefix: %v", e)
						return
					}
				}
				if !vDiag.hasRejected {
					t.Log("V_DIAGNOSTIC_TRACE_COMPLETE=HOLD; accepted prefix verified, failed trial had no captured proof refusal")
					if v2Armed {
						t.Log("V2_DIAGNOSTIC_TRACE_COMPLETE=HOLD; accepted V2 prefix only; no captured proof refusal")
					}
					return
				}
				t.Log("V_DIAGNOSTIC_TRACE_COMPLETE=PASS; accepted prefix and first proof refusal only; no qualification")
				if v2Armed {
					t.Log("V2_DIAGNOSTIC_TRACE_COMPLETE=HOLD; accepted V2 prefix and first proof refusal only; no qualification")
				}
			}
		}
		if t.Failed() {
			return
		}
		if len(d.uTrace) != int(d.GuardState().CompleteSamples) || finalIndex < 0 {
			t.Fatal("HOLD: actual receiving trace omitted complete proofs")
		}
		replayed, e := replayNativeU(d.uTrace, initialPressure, cutoff)
		if e != nil || replayed.readyAt > prelaunchIndex {
			t.Fatalf("HOLD: independent U raw replay: %+v %v", replayed, e)
		}
		t.Logf("U_INDEPENDENT_RAW_REPLAY=PASS samples=%d ready_index=%d prelaunch_index=%d final_index=%d shorts=%d recoveries=%d quiet_ends=%d", len(d.uTrace), replayed.readyAt, prelaunchIndex, finalIndex, replayed.shorts, replayed.recoveries, replayed.ends)
		if vDiag != nil {
			t.Log("V_DIAGNOSTIC_TRACE_COMPLETE=PASS; exact V and U receipt join")
			t.Log("V_DIAGNOSTIC_ONLY=PASS; diagnostic fixture progression and actual cleanup only; no U qualification")
			if v2Armed {
				t.Log("V2_DIAGNOSTIC_TRACE_COMPLETE=PASS; exact joined scope-sweep CPU brackets and unchanged V/U receipt")
				t.Log("V2_DIAGNOSTIC_ONLY=PASS; ordinary four-positive attribution diagnostic and actual cleanup only; no U qualification")
			}
		}
		if memoryNegative {
			// No stress tuning or attempts to fish for a short burst:
			// naturally observed short-only embargo/recovery is distinct U
			// receiving evidence, not implied by local-controller action.
			actualShort := false
			for _, v := range d.uTrace[prelaunchIndex+1 : settledIndex+1] {
				actualShort = actualShort || v.State == UShortEmbargo
			}
			if !actualShort || embargoIndex <= prelaunchIndex || embargoIndex > settledIndex || replayed.ends == 0 {
				t.Fatal("HOLD: scoped local-high pass is not actual U short-only embargo/recovery qualification")
			}
			t.Log("U_ACTUAL_SHORT_RECOVERY=PASS; actual embargo and quiet recovery, fresh settlement, healthy progress")
		}
	}()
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
		if e = nativeUView(d, obs); e != nil {
			t.Fatal(e)
		}
		if obs.U.Embargo && embargoIndex < 0 {
			embargoIndex = len(d.uTrace) - 1
			t.Logf("U_ACTUAL_EMBARGO observed_trace_index=%d state=%v frozen_admission=true positive_authority=false", embargoIndex, obs.U.State)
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
	readyGroup := func(group []fixture) bool {
		t.Helper()
		all := true
		for _, f := range group {
			raw, e := os.ReadFile(f.ready)
			if e != nil {
				all = false
				continue
			}
			if string(raw) != filepath.Join(d.rel, f.s.path) {
				t.Fatal("fixture birth membership wrong")
			}
		}
		return all
	}
	liveHealthy := func(obs Evidence) int {
		leaves := 0
		for _, sample := range obs.Scopes {
			if len(sample.PIDs) == 1 && sample.Counters.Current > 0 && sample.Role != Slot && (!negative || sample.Path != victim.s.path) {
				leaves++
			}
		}
		return leaves
	}
	localExpected := func(obs Evidence) bool {
		for _, sample := range obs.Scopes {
			if expectedEvent(sample) {
				return true
			}
		}
		return false
	}
	time.Sleep(10 * time.Millisecond)
	check()
	for i, f := range fixtures {
		if i == len(fixtures)-1 {
			// Actual S-strict priming counts against the original cutoff.
			// Every cell must reach U-ready and show healthy roles in a
			// fresh normal complete proof before final payload birth.
			// Never wait out a prelaunch embargo to try a favored launch.
			for {
				obs := check()
				if obs.U.Embargo || obs.Guard.Frozen {
					t.Fatal("HOLD: U priming/final payload prelaunch frozen")
				}
				if obs.U.Ready && readyGroup(fixtures[:i]) {
					obs = check()
					if !obs.NativeComplete || obs.U.State != UNormal || !obs.U.Ready || obs.Guard.Frozen || liveHealthy(obs) != i {
						t.Fatal("HOLD: U-ready healthy overlap absent before final payload birth")
					}
					victimAbsent := false
					for _, sample := range obs.Scopes {
						if sample.Path == victim.s.path && len(sample.PIDs) == 0 && !sample.Counters.Populated &&
							!sample.LocalEvent && sample.LocalHigh.Known && sample.LocalHigh.Current == sample.LocalHigh.Prior {
							victimAbsent = true
						}
					}
					if !victimAbsent {
						t.Fatal("HOLD: final payload absent and event-free baseline not established before birth")
					}
					prelaunchIndex = len(d.uTrace) - 1
					t.Logf("U_READY_BEFORE_FINAL trace_index=%d live_healthy=%d/%d final_event_free=true", prelaunchIndex, i, i)
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
		}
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
	if prelaunchIndex < 0 {
		t.Fatal("HOLD: final launch not independently U-ready")
	}
	stimulusArmed := false
	localHighIndex := -1
	for {
		obs := check()
		if !obs.U.Ready {
			t.Fatal("HOLD: U readiness lost after final payload launch")
		}
		healthy := fixtures
		if negative {
			healthy = fixtures[:len(fixtures)-1]
		}
		ready := readyGroup(healthy)
		event := localExpected(obs)
		if memoryNegative && ready && !event && !stimulusArmed && readyGroup([]fixture{victim}) {
			// The marker is not a proof. Obtain a fresh complete host-normal
			// proof after it, and do not arm if it observed a high event.
			obs = check()
			event = localExpected(obs)
			if !event {
				victimLive := false
				for _, sample := range obs.Scopes {
					if sample.Path == victim.s.path && len(sample.PIDs) == 1 && sample.Counters.Current > 0 && sample.LocalHigh.Known && sample.LocalHigh.Current == sample.LocalHigh.Prior {
						victimLive = true
					}
				}
				if !obs.NativeComplete || obs.U.State != UNormal || !obs.U.Ready || !victimLive || obs.Guard.Frozen || liveHealthy(obs) != len(healthy) || !time.Now().Before(cutoff) {
					t.Fatal("memory fixture pressure gate lacks fresh healthy overlap and victim proof")
				}
				if e = os.WriteFile(victim.ready+".arm", nil, 0600); e != nil {
					t.Fatal(e)
				}
				if !time.Now().Before(cutoff) {
					t.Fatal("pressure gate crossed original cutoff")
				}
				stimulusArmed = true
				t.Logf("U_MEMORY_STIMULUS_ARM fixture_stimulus_armed=true trace_index=%d", len(d.uTrace)-1)
			}
		}
		if negative {
			ready = ready && event
		}
		if ready {
			leaves := liveHealthy(obs)
			want := len(fixtures)
			if negative {
				want--
			}
			if leaves != want {
				t.Fatalf("actual live overlap absent: %d/%d", leaves, want)
			}
			if memoryNegative {
				found := false
				for _, sample := range obs.Scopes {
					if expectedEvent(sample) && sample.LocalHigh.Known && sample.LocalHigh.Current > sample.LocalHigh.Prior && obs.NativeComplete {
						found = true
						localHighIndex = len(d.uTrace) - 1
						// Never label an embargo observation host normal. The
						// startup-only and actual controlled-arm branches
						// remain distinct, not retrospective causal claims.
						t.Logf("U_SAFE_CONTINUATION_LOCAL_HIGH trace_index=%d state=%v raw_pressure_normal=%t pressure_embargo=%t native_snapshot_complete=true source=memory.events.local baseline=scope_creation path=%q role=%s prior=%d current=%d fixture_stimulus_armed=%t startup_before_arm=%t",
							localHighIndex, obs.U.State, obs.Guard.PressureNormal, obs.U.Embargo, sample.Path,
							localHighRole(sample.Role), sample.LocalHigh.Prior, sample.LocalHigh.Current, stimulusArmed, !stimulusArmed)
					}
				}
				if !found {
					t.Fatal("local high lacks complete same-snapshot counter evidence")
				}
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
	if !r.Exited || !r.Reaped || !r.Empty || !r.StdoutEOF || !r.StderrEOF || r.PositiveEligible {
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
	}
	// Actual physical closure precedes pressure settlement. A quiet
	// embargo cannot permit reservation reuse or positive publication.
	if d.uLast.Embargo {
		if !victim.s.reserved || !victim.s.held || !d.GuardState().Frozen {
			t.Fatal("HOLD: physically closed victim reservation released during pressure embargo")
		}
		t.Logf("U_PHYSICAL_CLOSURE_HELD trace_index=%d reserved=true positive_authority=false", len(d.uTrace)-1)
	}
	obs := check()
	for obs.U.Embargo || victim.s.reserved {
		if obs.U.Embargo && (!victim.s.reserved || !victim.s.held || !obs.Guard.Frozen) {
			t.Fatal("HOLD: closed victim settled during pressure embargo")
		}
		if !r.Exited || !r.Reaped || !r.Empty || !r.StdoutEOF || !r.StderrEOF || liveHealthy(obs) != len(fixtures)-1 {
			t.Fatal("HOLD: closure/healthy live overlap lost while waiting for independent settlement")
		}
		time.Sleep(10 * time.Millisecond)
		obs = check()
		if !obs.U.Ready {
			t.Fatal("HOLD: U readiness lost during settlement")
		}
	}
	if obs.U.State != UNormal || !obs.U.Ready || obs.Guard.Frozen || obs.Guard.SettledCount == 0 || victim.s.reserved {
		t.Fatalf("local lease did not settle with fresh complete evidence: %+v", obs.Guard)
	}
	settledIndex = len(d.uTrace) - 1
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
		if r.WaitError != nil || !r.Exited || !r.Reaped || !r.Empty || !r.StdoutEOF || !r.StderrEOF || !strings.Contains(string(r.Stdout.Bytes), "finished 1") {
			t.Fatalf("healthy sibling outcome: %+v", r)
		}
	}
	final := check()
	if final.U.State != UNormal || !final.U.Ready || final.Guard.Frozen || len(final.Guard.Pending) != 0 || final.Guard.SettledCount != uint64(len(fixtures)) || len(d.commitments()) != 0 {
		t.Fatalf("final leases not settled: %+v", final.Guard)
	}
	if len(d.uTrace) != int(final.Guard.CompleteSamples) {
		t.Fatalf("HOLD: incomplete actual U trace: %d vs %d", len(d.uTrace), final.Guard.CompleteSamples)
	}
	// Sequential Await proved raw closure. Only now, after every hold has
	// settled and in a new normal complete proof, may a healthy receipt
	// assert positive eligibility. The cancelled victim never may.
	for _, f := range fixtures {
		if got := f.s.Receipt().PositiveEligible; got != (f.s != victim.s) {
			t.Fatalf("final positive receipt authority disagrees with actual healthy closure: %s eligible=%t", f.s.path, got)
		}
	}
	finalIndex = len(d.uTrace) - 1
	t.Logf("ACTUAL_FINAL_PROOF complete_samples=%d max_proof=%s max_gap=%s last_proof=%s native_elapsed=%s outer_elapsed=%s policy_elapsed=%s scopes=%d ancestors=%d", final.Guard.CompleteSamples, final.Guard.MaxProofElapsed, final.Guard.MaxSampleGap, final.Finished.Sub(final.Started), final.NativeElapsed, final.OuterElapsed, final.PolicyElapsed, len(final.Scopes), final.AncestorCount)
	if vDiag == nil {
		t.Log("SCOPED_NATIVE_RESOURCE_GUARD=PASS; inclusive D, conservative outer/commitment charge, monitored scope holds")
		t.Log("SCOPED_NATIVE_CLOSURE_AND_HEALTHY_ROLE_PROGRESS=PASS; no operational factory or provider-death claim")
	} else {
		t.Log("V_DIAGNOSTIC_FIXTURE_BODY=PASS; inclusive resource guard and healthy sibling closure checks; diagnostic only")
	}
	if memoryNegative {
		if localHighIndex <= prelaunchIndex {
			t.Fatal("HOLD: no affirmative U-ready actual private high receipt")
		}
		t.Logf("CONTROLLED_LOCAL_MEMORY_HIGH_NEGATIVE=PASS scoped_only=true confirmed_events=%d", victim.s.Receipt().Final.LocalMemory["high"])
	}
}
