//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/lifecycle"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// Harmless lower-process fixtures, not a diagnostic coordinator, worker
// protocol or application connection. Markers give fixture expectations
// only, separately checked through actual native sources.
const (
	fourFixtureRole     = "RTLFILTER_FOUR_FIXTURE_ROLE"
	fourFixtureDeadline = "RTLFILTER_FOUR_FIXTURE_DEADLINE"
	fourFixtureOwners   = 4
	fourFixtureLimit    = 4 * time.Second
)

func fourMark(t *testing.T, dir, name, data string) {
	t.Helper()
	// One designated writer per marker; rename prevents partial PID reads.
	tmp := filepath.Join(dir, name+".tmp")
	if err := os.WriteFile(tmp, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
}

func fourNotice(t *testing.T, ctx context.Context, dir, name string) string {
	t.Helper()
	for {
		if err := ctx.Err(); err != nil {
			t.Fatalf("four-shaped fixture missing %s at original deadline: %v", name, err)
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err == nil {
			if len(data) == 0 || len(data) > 64 {
				t.Fatalf("malformed fixture notice %s", name)
			}
			return string(data)
		}
		if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		timer := time.NewTimer(4 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}
	}
}

func fourIDs(t *testing.T, text string, count int) []int {
	t.Helper()
	parts := strings.Fields(text)
	if len(parts) != count {
		t.Fatalf("wrong fixture roster shape %q", text)
	}
	out := make([]int, 0, count)
	for _, p := range parts {
		pid, err := strconv.Atoi(p)
		if err != nil || pid <= 0 {
			t.Fatalf("invalid fixture PID %q", p)
		}
		out = append(out, pid)
	}
	return out
}

func fourStart(t *testing.T, ctx context.Context, gate *lifecycle.Gate, role string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestFourShapedCoordinatedFixture$")
	cmd.Env = []string{fourFixtureRole + "=" + role, fourFixtureDeadline + "=" + os.Getenv(fourFixtureDeadline),
		"GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0", lifecycle.Env(gate.Binding())}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	started, err := lifecycle.Start(ctx, cmd, gate)
	if started {
		t.Cleanup(func() {
			if cmd.ProcessState == nil {
				// Failure cleanup retains the actual direct-child handle;
				// never count this as coordinated reaping. The outer
				// supervisor independently checks group cleanup.
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		})
	}
	if err != nil || !started {
		t.Fatalf("fixture launch not coordinated for %s: started=%t err=%v", role, started, err)
	}
	return cmd
}

func TestFourShapedCoordinatedFixture(t *testing.T) {
	role := os.Getenv(fourFixtureRole)
	if role == "" {
		return
	}
	ns, err := strconv.ParseInt(os.Getenv(fourFixtureDeadline), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	// Same controller cutoff, not renewed per marker, child or acquisition.
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, ns))
	defer cancel()
	if err := ctx.Err(); err != nil {
		t.Fatal(err)
	}
	gate, err := lifecycle.OpenInherited()
	if err != nil || gate == nil {
		t.Fatalf("required independent gate description unavailable: %v", err)
	}
	t.Cleanup(func() {
		if err := gate.Close(); err != nil {
			t.Error(err)
		}
	})
	if role == "anchor" {
		owners := make([]*exec.Cmd, 0, fourFixtureOwners)
		for i := range fourFixtureOwners {
			cmd := fourStart(t, ctx, gate, fmt.Sprintf("owner-%d", i))
			owners = append(owners, cmd)
			ids := fourIDs(t, fourNotice(t, ctx, ".", fmt.Sprintf("owner-%d-ready", i)), 3)
			if ids[0] != cmd.Process.Pid || ids[1] != os.Getpid() {
				t.Fatal("anchor's direct owner does not match fixture roster")
			}
		}
		fourMark(t, ".", "all-held", "yes")
		// Owners independently wait and reap leaves; keep anchor unreaped.
		for _, cmd := range owners {
			if err := lifecycle.Wait(ctx, cmd, gate); err != nil {
				t.Fatalf("anchor owner wait/reap failed: %v", err)
			}
			if cmd.ProcessState == nil || !cmd.ProcessState.Success() {
				t.Fatal("synthetic owner failed")
			}
		}
		return
	}
	kind, slotText, ok := strings.Cut(role, "-")
	slot, slotErr := strconv.Atoi(slotText)
	if !ok || slotErr != nil || slot < 0 || slot >= fourFixtureOwners {
		t.Fatalf("unsupported fixture role %q", role)
	}
	switch kind {
	case "owner":
		leafName := fmt.Sprintf("leaf-%d", slot)
		cmd := fourStart(t, ctx, gate, leafName)
		ids := fourIDs(t, fourNotice(t, ctx, ".", leafName+"-ready"), 2)
		if ids[0] != cmd.Process.Pid || ids[1] != os.Getpid() {
			t.Fatal("actual child identity did not match fixture readiness")
		}
		fourMark(t, ".", role+"-ready", fmt.Sprintf("%d %d %d", os.Getpid(), os.Getppid(), cmd.Process.Pid))
		// One shared release, concurrent real direct-owner waits/reaps.
		if err := lifecycle.Wait(ctx, cmd, gate); err != nil {
			t.Fatalf("leaf direct-owner wait/reap failed: %v", err)
		}
		if cmd.ProcessState == nil || !cmd.ProcessState.Success() {
			t.Fatal("synthetic leaf failed")
		}
		fourMark(t, ".", role+"-reaped", strconv.Itoa(cmd.Process.Pid))
		// Independent caller can verify the intermediate five-member set.
		if fourNotice(t, ctx, ".", "release-owners") != "yes" {
			t.Fatal("invalid owner release")
		}
	case "leaf":
		// Small fixed touched pages give useful held actual residency.
		memory, err := syscall.Mmap(-1, 0, 4<<20, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := syscall.Munmap(memory); err != nil {
				t.Error(err)
			}
		}()
		for i := 0; i < len(memory); i += 4096 {
			memory[i] = byte(i/4096%251 + 1)
		}
		fourMark(t, ".", role+"-ready", fmt.Sprintf("%d %d", os.Getpid(), os.Getppid()))
		if fourNotice(t, ctx, ".", "release-leaves") != "yes" {
			t.Fatal("bad leaf release")
		}
		runtime.KeepAlive(memory)
	default:
		t.Fatalf("unsupported fixture role %q", role)
	}
}

// At a held barrier compare the complete independent census, libproc list,
// native group and positive current task RSS, binding exact birth identity.
func fourHeld(t *testing.T, group int, wanted []int, expected map[int]memberBirth) map[int]memberBirth {
	t.Helper()
	ids, err := groupIDs(group)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(ids)
	slices.Sort(wanted)
	if !slices.Equal(ids, wanted) {
		t.Fatalf("actual libproc group %v != fixture roster %v", ids, wanted)
	}
	census, err := readGroupCensus(group)
	if err != nil || len(census) != len(wanted) {
		t.Fatalf("independent full census mismatch: %v %v", census, err)
	}
	got := make(map[int]memberBirth, len(wanted))
	var sum uint64
	for _, pid := range wanted {
		pgid, err := syscall.Getpgid(pid)
		if err != nil || pgid != group {
			t.Fatalf("actual group mismatch for %d: %d %v", pid, pgid, err)
		}
		native, err := readGroupTask(pid)
		independent := census[pid]
		if err != nil || !validGroupIdentity(native.id, pid, group) ||
			!validGroupIdentity(independent, pid, group) || native.id.birth != independent.birth ||
			native.id.state == groupZombieState || independent.state == groupZombieState ||
			native.id.inexit || independent.inexit || native.rss == 0 {
			t.Fatalf("actual held birth/group/current RSS unavailable: pid=%d task=%+v census=%+v err=%v", pid, native, independent, err)
		}
		if expected != nil && expected[pid] != native.id.birth {
			t.Fatalf("held actual member identity changed: %d", pid)
		}
		got[pid] = native.id.birth
		sum += native.rss
		t.Logf("held pid=%d group=%d birth=%+v currentRSS=%d", pid, group, native.id.birth, native.rss)
	}
	if sum == 0 || sum > InitialTreeRSSLimit {
		t.Fatalf("held aggregate invalid: %d", sum)
	}
	t.Logf("actual held full census count=%d aggregate current RSS=%d", len(wanted), sum)
	return got
}

// The runner's report is the evidence, even when a fixture notice never
// arrives. Preserve bounded captured stderr as readable text, not only the
// []byte representation of the report. A cleanup observation after a failed
// oracle cannot turn that failed trial into success.
func fourLogReport(t *testing.T, phase string, report runner.Report) {
	t.Helper()
	t.Logf("%s root report: done=%t root=%d reaped=%t cleanup=%s reason=%q exit=%d elapsed=%s signal_error=%q",
		phase, report.Done, report.RootPID, report.Reaped, report.Cleanup, report.Reason,
		report.ExitCode, report.Elapsed, report.SignalError)
	t.Logf("%s monitoring: %+v", phase, report.Monitoring)
	t.Logf("%s pressure: %+v", phase, report.Pressure)
	t.Logf("%s stdout bytes=%d eof=%t overflow=%t bounded_prefix=%q", phase, report.Stdout.Bytes,
		report.Stdout.EOF, report.Stdout.Overflow, report.Stdout.Prefix)
	t.Logf("%s stderr bytes=%d eof=%t overflow=%t bounded_prefix=%q", phase, report.Stderr.Bytes,
		report.Stderr.EOF, report.Stderr.Overflow, report.Stderr.Prefix)
}

// Inspect an isolated caller-side temporary metadata root. A fixture
// directory/readiness marker alone does not establish that the root actually
// created or removed its separate coordination capability.
func fourMetadataHeld(t *testing.T, directory string) {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "rtl-lifecycle-") {
		t.Fatalf("expected exactly one private lifecycle metadata directory: count=%d err=%v", len(entries), err)
	}
	gateDirectory := filepath.Join(directory, entries[0].Name())
	info, err := os.Lstat(gateDirectory)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 {
		t.Fatalf("private lifecycle metadata directory unavailable or malformed: %v", err)
	}
	children, err := os.ReadDir(gateDirectory)
	if err != nil || len(children) != 1 || children[0].Name() != lifecycle.GateName {
		t.Fatalf("expected exactly one lifecycle metadata inode: count=%d err=%v", len(children), err)
	}
	file, err := os.Lstat(filepath.Join(gateDirectory, lifecycle.GateName))
	if err != nil || !file.Mode().IsRegular() || file.Mode().Perm() != 0600 || file.Size() != 0 {
		t.Fatalf("lifecycle metadata inode not private, empty and regular: %v", err)
	}
	dirStat, dirOK := info.Sys().(*syscall.Stat_t)
	fileStat, fileOK := file.Sys().(*syscall.Stat_t)
	if !dirOK || !fileOK || dirStat.Uid != uint32(os.Geteuid()) || fileStat.Uid != uint32(os.Geteuid()) ||
		fileStat.Nlink != 1 || fileStat.Ino == 0 {
		t.Fatal("lifecycle metadata not uniquely owned")
	}
	t.Logf("held metadata: private directories=1 regular single-link empty files=1 inode=%d", fileStat.Ino)
}

func fourMetadataAfterObservation(t *testing.T, directory string, report runner.Report) {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Errorf("cannot independently inspect lifecycle metadata after root observation: %v", err)
		return
	}
	t.Logf("lifecycle metadata after root observation: remaining entries=%d report_removed=%t report_done=%t cleanup=%s",
		len(entries), report.Monitoring.LifecycleFenceRemoved, report.Done, report.Cleanup)
	if report.Monitoring.LifecycleFenceRemoved && len(entries) != 0 {
		t.Error("root reported lifecycle metadata removed but isolated temporary metadata directory is not empty")
	}
	if report.Done && report.Cleanup == runner.Complete && report.Monitoring.LifecycleFenceErrorSamples == 0 &&
		(!report.Monitoring.LifecycleFenceRemoved || len(entries) != 0) {
		t.Error("complete unfailed lifecycle cleanup lacks exact metadata removal")
	}
	// If cleanup is unresolved, the root retains the inode. If the wait
	// itself was unresolved, the supervisor could still be finishing; log
	// the actual state, rather than mistaking this read for its final state.
	if report.Done && report.Cleanup != runner.Complete &&
		(report.Monitoring.LifecycleFenceRemoved || len(entries) != 1) {
		t.Error("terminal unresolved root cleanup did not preserve its private lifecycle metadata")
	}
}

// One predetermined four-shaped lower trial, with actual group lifecycle
// and independent positive RSS/birth checks. Retained two-worker-shaped
// tests run separately. Controlled pressure is not physical qualification.
func TestFourShapedCoordinatedRootLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), fourFixtureLimit)
	defer cancel()
	deadline, _ := ctx.Deadline()
	p := fixtureProfile(t, "unused-four-shaped")
	p.Args = []string{"-test.run=^TestFourShapedCoordinatedFixture$"}
	p.Environment = []string{fourFixtureRole + "=anchor", fourFixtureDeadline + "=" + strconv.FormatInt(deadline.UnixNano(), 10),
		"GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}
	p.MaxRSSBytes = InitialTreeRSSLimit
	// Scope only the caller's gate metadata, not the per-process fixture
	// directory. This nonparallel test independently observes exactly the
	// expected fixed-size overhead and its removal.
	// Do NOT use t.TempDir for the gate root: its automatic RemoveAll
	// would erase retained lifecycle metadata after unresolved native
	// cleanup. Only remove this outer directory if it is empty and no
	// unresolved started group remains.
	rawRoot, err := os.MkdirTemp("", "rtl-four-fixture-metadata-")
	if err != nil {
		t.Fatal(err)
	}
	tmpRoot, err := filepath.EvalSymlinks(rawRoot)
	if err != nil {
		_ = os.Remove(rawRoot)
		t.Fatal(err)
	}
	started, cleanupComplete := false, false
	t.Cleanup(func() {
		entries, err := os.ReadDir(tmpRoot)
		if err != nil {
			t.Errorf("cannot inspect private temporary metadata root: %v", err)
			return
		}
		if len(entries) != 0 || (started && !cleanupComplete) {
			t.Logf("private temporary metadata root retained: entries=%d started=%t complete=%t", len(entries), started, cleanupComplete)
			return
		}
		if err := os.Remove(tmpRoot); err != nil {
			t.Errorf("could not remove empty private temporary metadata root: %v", err)
		}
	})
	t.Setenv("TMPDIR", tmpRoot)
	root, err := newRoot(map[string]runner.Profile{"fixture": p}, InitialTreeRSSLimit, controlledNormalPressure)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := root.StartCoordinated(ctx, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	started = true
	t.Cleanup(func() {
		// Retain the existing single bounded fallback cleanup observation.
		// This callback also runs after t.Fatal in fourNotice, so failed
		// markers cannot suppress the final actual root report or stderr.
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		report := handle.Cancel(cleanup)
		cleanupComplete = report.Cleanup == runner.Complete
		fourLogReport(t, "four-shaped cleanup observation", report)
		fourMetadataAfterObservation(t, tmpRoot, report)
		if report.Cleanup != runner.Complete {
			t.Error("four-shaped fallback cleanup unresolved")
		}
	})
	group := handle.(*rootHandle).pid
	if fourNotice(t, ctx, p.Directory, "all-held") != "yes" {
		t.Fatal("missing held four-shaped roster")
	}
	want := []int{group}
	owners := []int{group}
	leaves := make([]int, fourFixtureOwners)
	for i := range fourFixtureOwners {
		identity := fourIDs(t, fourNotice(t, ctx, p.Directory, fmt.Sprintf("owner-%d-ready", i)), 3)
		leaf := fourIDs(t, fourNotice(t, ctx, p.Directory, fmt.Sprintf("leaf-%d-ready", i)), 2)
		if identity[1] != group || leaf[0] != identity[2] || leaf[1] != identity[0] ||
			slices.Contains(want, identity[0]) || slices.Contains(want, identity[2]) || identity[0] == identity[2] {
			t.Fatalf("fixture direct-owner/leaf roster not independent: %v %v", identity, leaf)
		}
		want = append(want, identity[0], identity[2])
		owners = append(owners, identity[0])
		leaves[i] = identity[2]
	}
	births := fourHeld(t, group, want, nil)
	fourMetadataHeld(t, tmpRoot)
	// Keep all nine processes held over multiple ordinary monitor intervals
	// before the single shared leaf-release event.
	time.Sleep(150 * time.Millisecond)
	fourHeld(t, group, want, births)
	fourMark(t, p.Directory, "release-leaves", "yes")
	for i, pid := range leaves {
		reaped := fourIDs(t, fourNotice(t, ctx, p.Directory, fmt.Sprintf("owner-%d-reaped", i)), 1)
		if reaped[0] != pid {
			t.Fatal("direct-owner reaped different fixture identity")
		}
		if err := confirmGroupAbsent(pid); err != nil {
			t.Fatalf("actual reaped leaf %d not independently absent: %v", pid, err)
		}
	}
	fourHeld(t, group, owners, births)
	time.Sleep(100 * time.Millisecond)
	fourHeld(t, group, owners, births)
	fourMark(t, p.Directory, "release-owners", "yes")
	report := handle.Wait(ctx)
	fourLogReport(t, "four-shaped original qualification observation", report)
	requireComplete(t, report)
	fourMetadataAfterObservation(t, tmpRoot, report)
	m := report.Monitoring
	peak := append([]int(nil), m.PeakRSSMemberIDs...)
	slices.Sort(peak)
	if report.Reason != "exited" || report.ExitCode != 0 || report.SignalError != "" ||
		report.Stdout.Overflow || report.Stderr.Overflow || !report.Pressure.Required ||
		!report.Pressure.AllNormal || report.Pressure.Samples == 0 ||
		!m.Known || m.Samples == 0 || m.UnknownSamples != 0 ||
		!m.LifecycleFenceRequired || !m.LifecycleFenceRemoved ||
		m.LifecycleFenceHeldSamples == 0 || m.LifecycleFenceErrorSamples != 0 || m.PeakRSSLiveMembers != 1+2*fourFixtureOwners ||
		!slices.Equal(peak, want) || m.PeakRSSLargestMemberBytes == 0 ||
		m.PeakRSSBytes <= m.PeakRSSLargestMemberBytes || m.PeakRSSBytes > InitialTreeRSSLimit ||
		m.MaxInterval > runner.MaxMonitorInterval || m.ObservedPartialRSSMax > InitialTreeRSSLimit ||
		m.PeakExitMixedRSSBytes > InitialTreeRSSLimit || m.ReconciledPartialRSSMax > InitialTreeRSSLimit {
		t.Fatalf("four-shaped actual qualification failed: %+v", report)
	}
	for _, pid := range want {
		if err := confirmGroupAbsent(pid); err != nil {
			t.Fatalf("cleanup failed independent absence for actual PID %d: %v", pid, err)
		}
	}
	t.Logf("four distinct synthetic owners and four actual children, anchor=%d, 9-live peak=%d, all leaves reaped and later owners/root gone; controlled pressure only", group, m.PeakRSSBytes)
}
