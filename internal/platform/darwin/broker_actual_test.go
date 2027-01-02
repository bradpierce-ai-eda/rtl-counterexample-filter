//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// Native lower fixtures only. The parent test is the outer broker owner;
// these roles are not product workers, a diagnostic coordinator, or an
// assembled caller. Files only establish independent fixture expectations,
// never identity/authorization to signal or complete cleanup.
const (
	brokerFixtureRole     = "RTLFILTER_BROKER_FIXTURE_ROLE"
	brokerFixtureDeadline = "RTLFILTER_BROKER_FIXTURE_DEADLINE"
	brokerFixtureOwners   = 4
	brokerFixtureLimit    = 4 * time.Second
	brokerFixtureScopeRSS = 256 << 20
)

func TestBrokerNativeFixture(t *testing.T) {
	role := os.Getenv(brokerFixtureRole)
	if role == "" {
		return
	}
	ns, err := strconv.ParseInt(os.Getenv(brokerFixtureDeadline), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, ns))
	defer cancel()
	if err := ctx.Err(); err != nil {
		t.Fatal(err)
	}
	if role == "unregistered-anchor" {
		// Negative ONLY: an actual direct child of the anchor, rather than
		// of the outer broker. It deliberately violates the reviewed direct-
		// only profile. Catch TERM in the anchor so it can reap its actual
		// child during group cleanup; the child has default TERM disposition.
		term := make(chan os.Signal, 1)
		signal.Notify(term, syscall.SIGTERM)
		defer signal.Stop(term)
		fourMark(t, ".", "ready", fmt.Sprintf("%d %d", os.Getpid(), os.Getppid()))
		if fourNotice(t, ctx, ".", "spawn-unregistered") != "yes" {
			t.Fatal("invalid negative-fixture release")
		}
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(exe, "-test.run=^TestBrokerNativeFixture$")
		cmd.Env = []string{brokerFixtureRole + "=unregistered-child", brokerFixtureDeadline + "=" + os.Getenv(brokerFixtureDeadline), "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// A successful Start gives the anchor its own actual child handle.
		// It stays responsible for that child even if the test fails here.
		defer func() {
			if cmd.ProcessState == nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		}()
		fourMark(t, ".", "unregistered-created", fmt.Sprintf("%d %d", cmd.Process.Pid, os.Getpid()))
		select {
		case <-term:
		case <-ctx.Done():
			t.Error("negative fixture did not observe group stop before its original cutoff")
		}
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return
	}
	if role == "unregistered-child" {
		// Independent unregistered descendant, no broker requests or handle.
		<-ctx.Done()
		return
	}
	kind, slotText, slotRole := strings.Cut(role, "-")
	slot, slotErr := strconv.Atoi(slotText)
	if role != "anchor" && (!slotRole || (kind != "owner" && kind != "leaf") || slotErr != nil || slot < 0 || slot >= brokerFixtureOwners) {
		t.Fatalf("unsupported broker fixture role %q", role)
	}
	if role == "anchor" {
		fourMark(t, ".", "ready", fmt.Sprintf("%d %d", os.Getpid(), os.Getppid()))
		if fourNotice(t, ctx, ".", "release") != "yes" {
			t.Fatal("invalid anchor release")
		}
		return
	}
	// Fixed touched pages during the held interval, not a stress test.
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
	fourMark(t, ".", "ready", fmt.Sprintf("%d %d", os.Getpid(), os.Getppid()))
	if fourNotice(t, ctx, ".", "progress") != "yes" {
		t.Fatal("invalid broker progress request")
	}
	fourMark(t, ".", "progress-observed", strconv.Itoa(os.Getpid()))
	if fourNotice(t, ctx, ".", "release") != "yes" {
		t.Fatal("invalid broker scope release")
	}
	runtime.KeepAlive(memory)
}

func brokerFixtureProfile(t *testing.T, base runner.Profile, role string, deadline time.Time) runner.Profile {
	t.Helper()
	p := base.Owned()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	p.Directory = dir
	p.Args = []string{"-test.run=^TestBrokerNativeFixture$"}
	p.Environment = []string{brokerFixtureRole + "=" + role, brokerFixtureDeadline + "=" + strconv.FormatInt(deadline.UnixNano(), 10), "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}
	p.MaxRSSBytes = brokerFixtureScopeRSS
	p.MonitorInterval = 25 * time.Millisecond
	return p
}

func brokerReady(t *testing.T, ctx context.Context, p runner.Profile, pid int) {
	t.Helper()
	ids := fourIDs(t, fourNotice(t, ctx, p.Directory, "ready"), 2)
	if ids[0] != pid || ids[1] != os.Getpid() {
		t.Fatalf("fixture marker not from outer-owned direct child: actual fixture=%v broker PID=%d outer PID=%d", ids, pid, os.Getpid())
	}
}

func brokerScopeReport(t *testing.T, name string, pid int, report ChildReport, cancelled bool) {
	t.Helper()
	t.Logf("scope=%s pid=%d report=%+v stdout=%q stderr=%q", name, pid, report, report.Stdout.Prefix, report.Stderr.Prefix)
	m := report.Monitoring
	if !report.Done || report.PID != pid || report.DirectChild != runner.Complete || !report.OuterCheckRequired || !report.Reaped ||
		!report.Stdout.EOF || !report.Stderr.EOF || report.Stdout.Overflow || report.Stderr.Overflow || report.SignalError != "" ||
		!report.LifecycleRequired || !report.LifecycleLaunch || !report.LifecycleReap || report.LifecycleError != "" ||
		!m.Known || m.Samples == 0 || m.UnknownSamples != 0 || m.MaxInterval > runner.MaxMonitorInterval ||
		m.PeakRSSBytes == 0 || m.PeakRSSBytes > brokerFixtureScopeRSS || m.ObservedPartialRSSMax > brokerFixtureScopeRSS ||
		m.PeakExitMixedRSSBytes > brokerFixtureScopeRSS || m.ReconciledPartialRSSMax > brokerFixtureScopeRSS {
		t.Fatalf("scope %s not positively qualified: %+v", name, report)
	}
	if cancelled {
		if report.Reason != "cancelled" || report.ExitCode != -1 {
			t.Fatalf("scope %s not actually cancelled: %+v", name, report)
		}
	} else if report.Reason != "exited" || report.ExitCode != 0 {
		t.Fatalf("scope %s did not independently succeed: %+v", name, report)
	}
	if err := confirmGroupAbsent(pid); err != nil {
		t.Fatalf("scope %s actual reaped PID %d not independently absent: %v", name, pid, err)
	}
}

// This is a bounded final observation, not a retry or a way to promote
// a failed qualification. Check every actually observed PID even if an
// earlier fixture assertion interrupted normal per-scope/final oracles.
// Unresolved cleanup is never inferred complete, even when expected in
// a negative-only trial.
func brokerFallbackAbsence(t *testing.T, phase string, report runner.Report, observed map[int]bool, allowUnresolved bool) {
	t.Helper()
	if report.RootPID > 0 {
		observed[report.RootPID] = true
	}
	for _, ids := range [][]int{report.Monitoring.PeakMemberIDs, report.Monitoring.PeakRSSMemberIDs} {
		for _, pid := range ids {
			if pid > 0 {
				observed[pid] = true
			}
		}
	}
	pids := make([]int, 0, len(observed))
	for pid := range observed {
		pids = append(pids, pid)
	}
	slices.Sort(pids)
	if report.Cleanup != runner.Complete {
		t.Logf("%s withheld independent completed-cleanup claim: observed PIDs=%v, reason=%q native=%q", phase, pids, report.Reason, report.Monitoring.LastError)
		if !allowUnresolved {
			t.Error("positive broker fixture fallback root cleanup unresolved")
		}
		return
	}
	if !report.Done || !report.Reaped || !report.Stdout.EOF || !report.Stderr.EOF {
		t.Errorf("%s claimed complete without actual anchor reap and pipe EOF", phase)
	}
	for _, pid := range pids {
		if err := confirmGroupAbsent(pid); err != nil {
			t.Errorf("%s claimed complete but independently absent PID %d not established: %v", phase, pid, err)
		} else {
			t.Logf("%s actual observed PID %d independently absent", phase, pid)
		}
	}
}

// One controlled bounded four-shaped broker trial. All nine participants
// are directly spawned by the outer test parent. No product worker IPC,
// queues, receipts or publication are connected. The independent native
// held roster and cleanup checks do not consume any broker signal authority.
func TestFourShapedBrokeredLifecycle(t *testing.T) {
	base := fixtureProfile(t, "unused-broker")
	ctx, cancel := context.WithTimeout(context.Background(), brokerFixtureLimit)
	defer cancel()
	deadline, _ := ctx.Deadline()
	anchor := brokerFixtureProfile(t, base, "anchor", deadline)
	anchor.MaxRSSBytes = InitialTreeRSSLimit
	profiles := make(map[string]runner.Profile, 2*brokerFixtureOwners)
	for i := range brokerFixtureOwners {
		for _, kind := range []string{"owner", "leaf"} {
			name := fmt.Sprintf("%s-%d", kind, i)
			profiles[name] = brokerFixtureProfile(t, base, name, deadline)
		}
	}
	root, err := newRoot(map[string]runner.Profile{"anchor": anchor}, InitialTreeRSSLimit, controlledNormalPressure)
	if err != nil {
		t.Fatal(err)
	}
	observed := make(map[int]bool)
	rememberScope := func(h *ChildHandle) {
		if h != nil && h.pid > 0 {
			observed[h.pid] = true
		}
	}
	rootH, broker, err := root.StartBrokered(ctx, "anchor", profiles)
	if rootH != nil {
		observed[rootH.(*rootHandle).pid] = true
		t.Cleanup(func() {
			// One existing independent bounded fallback observation, even
			// after t.Fatal. Never upgrade the failed oracle to success.
			cleanup, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			report := rootH.Cancel(cleanup)
			fourLogReport(t, "broker fallback/original root observation", report)
			brokerFallbackAbsence(t, "broker positive fallback", report, observed, false)
		})
	}
	if err != nil || rootH == nil || broker == nil {
		t.Fatalf("broker start failed: %v", err)
	}
	group := rootH.(*rootHandle).pid
	brokerReady(t, ctx, anchor, group)
	// Refuse unknown and expired scope before any slot launch. A denied
	// expired request must neither create a process nor consume an unused
	// slot's future valid one-shot authorization.
	h, denied := broker.StartSlot(ctx, "not-registered")
	rememberScope(h)
	if h != nil || denied == nil {
		t.Fatal("unknown scope accepted")
	}
	expired, stopExpired := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stopExpired()
	h, denied = broker.StartSlot(expired, "leaf-3")
	rememberScope(h)
	if h != nil || denied == nil {
		t.Fatal("expired scope accepted")
	}
	fourHeld(t, group, []int{group}, nil)

	// Independently verify the capability's immutable reviewed profile.
	// Mutate caller-owned slice storage after registration. This harmless
	// test selector matches nothing if the initial snapshot was not owned.
	mutated := profiles["leaf-3"]
	mutated.Args[0] = "-test.run=^NoSuchBrokerFixture$"
	mutated.Environment[0] = brokerFixtureRole + "=unexpected"
	profiles["leaf-3"] = mutated

	handles := make(map[string]*ChildHandle, 2*brokerFixtureOwners)
	want := []int{group}
	owners := []int{group}
	for i := range brokerFixtureOwners {
		for _, kind := range []string{"owner", "leaf"} {
			name := fmt.Sprintf("%s-%d", kind, i)
			h, err := broker.StartSlot(ctx, name)
			rememberScope(h)
			if err != nil || h == nil {
				t.Fatalf("actual configured scope %s failed to launch: %v", name, err)
			}
			if slices.Contains(want, h.pid) {
				t.Fatalf("duplicate actual broker PID %d", h.pid)
			}
			handles[name] = h
			want = append(want, h.pid)
			if kind == "owner" {
				owners = append(owners, h.pid)
			}
			brokerReady(t, ctx, profiles[name], h.pid)
		}
	}
	h, denied = broker.StartSlot(ctx, "leaf-0")
	rememberScope(h)
	if h != nil || denied == nil {
		t.Fatal("already launched scope duplicated")
	}
	births := fourHeld(t, group, want, nil)
	// The test parent, which owns broker operations, is an additional
	// measured process rather than part of the nine-member native group.
	ownerPID := os.Getpid()
	ownerGroup, err := syscall.Getpgid(ownerPID)
	if err != nil || ownerGroup == group {
		t.Fatalf("outer broker owner not independently outside anchor group: %d %v", ownerGroup, err)
	}
	ownerRSS, err := readGroupTask(ownerPID)
	ownerIndependent, independentErr := readGroupSysctl(ownerPID)
	if err != nil || independentErr != nil || !validGroupIdentity(ownerRSS.id, ownerPID, ownerGroup) ||
		!validGroupIdentity(ownerIndependent, ownerPID, ownerGroup) || ownerRSS.id.birth != ownerIndependent.birth ||
		ownerRSS.id.state == groupZombieState || ownerIndependent.state == groupZombieState ||
		ownerRSS.id.inexit || ownerIndependent.inexit || ownerRSS.rss == 0 {
		t.Fatalf("outer broker actual current RSS/identity unavailable: task=%+v sysctl=%+v errors=%v %v", ownerRSS, ownerIndependent, err, independentErr)
	}
	t.Logf("independent outer owner held pid=%d own group=%d birth=%+v currentRSS=%d", ownerPID, ownerGroup, ownerRSS.id.birth, ownerRSS.rss)
	// Keep the nine live identities over multiple ordinary sample intervals.
	time.Sleep(150 * time.Millisecond)
	fourHeld(t, group, want, births)

	// Cancel only slot leaf-0. Positive complete reaping and absence, not
	// merely a marker disappearance, distinguish it from the held siblings.
	target := handles["leaf-0"]
	report := target.Cancel(ctx)
	brokerScopeReport(t, "leaf-0", target.pid, report, true)
	h, denied = broker.StartSlot(ctx, "leaf-0")
	rememberScope(h)
	if h != nil || denied == nil {
		t.Fatal("already reaped single-use scope was reused")
	}
	remaining := slices.DeleteFunc(slices.Clone(want), func(pid int) bool { return pid == target.pid })
	fourHeld(t, group, remaining, births)

	// Require actual progress after isolated cancellation, while every
	// worker and all three sibling leaves preserve their exact birth.
	for i := range brokerFixtureOwners {
		for _, kind := range []string{"owner", "leaf"} {
			if i == 0 && kind == "leaf" {
				continue
			}
			name := fmt.Sprintf("%s-%d", kind, i)
			fourMark(t, profiles[name].Directory, "progress", "yes")
			pid := fourIDs(t, fourNotice(t, ctx, profiles[name].Directory, "progress-observed"), 1)[0]
			if pid != handles[name].pid {
				t.Fatalf("actual sibling progress mismatch for %s", name)
			}
		}
	}
	fourHeld(t, group, remaining, births)
	for i := 1; i < brokerFixtureOwners; i++ {
		fourMark(t, profiles[fmt.Sprintf("leaf-%d", i)].Directory, "release", "yes")
	}
	for i := 1; i < brokerFixtureOwners; i++ {
		name := fmt.Sprintf("leaf-%d", i)
		brokerScopeReport(t, name, handles[name].pid, handles[name].Wait(ctx), false)
	}
	fourHeld(t, group, owners, births)
	time.Sleep(100 * time.Millisecond)
	fourHeld(t, group, owners, births)
	for i := range brokerFixtureOwners {
		fourMark(t, profiles[fmt.Sprintf("owner-%d", i)].Directory, "release", "yes")
	}
	for i := range brokerFixtureOwners {
		name := fmt.Sprintf("owner-%d", i)
		brokerScopeReport(t, name, handles[name].pid, handles[name].Wait(ctx), false)
	}
	fourHeld(t, group, []int{group}, births)
	fourMark(t, anchor.Directory, "release", "yes")
	rootReport := rootH.Wait(ctx)
	fourLogReport(t, "broker four-shaped original qualification", rootReport)
	requireComplete(t, rootReport)
	m := rootReport.Monitoring
	peak := slices.Clone(m.PeakRSSMemberIDs)
	slices.Sort(peak)
	if rootReport.Reason != "exited" || rootReport.ExitCode != 0 || rootReport.SignalError != "" || rootReport.Stdout.Overflow || rootReport.Stderr.Overflow ||
		!rootReport.Pressure.Required || !rootReport.Pressure.AllNormal || rootReport.Pressure.Samples == 0 ||
		!m.BrokerOwned || m.BrokerUnsafe || m.BrokerSlots != 2*brokerFixtureOwners || m.BrokerLaunched != 2*brokerFixtureOwners || m.BrokerReaped != 2*brokerFixtureOwners || m.BrokerTerminalSamples == 0 ||
		!m.Known || m.Samples == 0 || m.UnknownSamples != 0 || m.MaxInterval > runner.MaxMonitorInterval || m.PeakRSSLiveMembers != 1+2*brokerFixtureOwners ||
		!slices.Equal(peak, want) || m.PeakRSSLargestMemberBytes == 0 || m.PeakRSSBytes <= m.PeakRSSLargestMemberBytes || m.PeakRSSBytes > InitialTreeRSSLimit ||
		m.BrokerPeakOwnerRSS == 0 || m.BrokerPeakTotalRSS <= m.PeakRSSBytes || m.BrokerPeakTotalRSS <= m.BrokerPeakOwnerRSS || m.BrokerPeakTotalRSS > InitialTreeRSSLimit || m.BrokerPeakPartialRSS > InitialTreeRSSLimit ||
		m.ObservedPartialRSSMax > InitialTreeRSSLimit || m.PeakExitMixedRSSBytes > InitialTreeRSSLimit || m.ReconciledPartialRSSMax > InitialTreeRSSLimit {
		t.Fatalf("actual broker qualification did not preserve root safety: %+v", rootReport)
	}
	for _, pid := range want {
		if err := confirmGroupAbsent(pid); err != nil {
			t.Fatalf("broker final cleanup failed independent absence for actual PID %d: %v", pid, err)
		}
	}
	t.Logf("actual direct-only broker fixture: 9 distinct group identities, 8 scoped launches/reaps, 1 isolated cancel, 3 sibling leaf successes; terminal samples=%d owner RSS=%d total peak=%d; controlled pressure only", m.BrokerTerminalSamples, m.BrokerPeakOwnerRSS, m.BrokerPeakTotalRSS)
}

func TestBrokerRefusesUnregisteredDescendant(t *testing.T) {
	base := fixtureProfile(t, "unused-broker-negative")
	ctx, cancel := context.WithTimeout(context.Background(), brokerFixtureLimit)
	defer cancel()
	deadline, _ := ctx.Deadline()
	anchor := brokerFixtureProfile(t, base, "unregistered-anchor", deadline)
	anchor.MaxRSSBytes = InitialTreeRSSLimit
	unused := brokerFixtureProfile(t, base, "leaf-0", deadline)
	root, err := newRoot(map[string]runner.Profile{"anchor": anchor}, InitialTreeRSSLimit, controlledNormalPressure)
	if err != nil {
		t.Fatal(err)
	}
	observed := make(map[int]bool)
	h, broker, err := root.StartBrokered(ctx, "anchor", map[string]runner.Profile{"reserved": unused})
	if h != nil {
		observed[h.(*rootHandle).pid] = true
		t.Cleanup(func() {
			cleanup, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			report := h.Cancel(cleanup)
			fourLogReport(t, "unregistered descendant fallback/original root observation", report)
			// Recover a fully published fixture marker after stop even
			// if an earlier assertion interrupted the normal reader.
			// This never provides native signal or completion authority.
			marker, err := os.ReadFile(filepath.Join(anchor.Directory, "unregistered-created"))
			if err == nil {
				parts := strings.Fields(string(marker))
				if len(parts) != 2 {
					t.Errorf("negative fallback malformed unregistered marker: %q", marker)
				} else {
					pid, pidErr := strconv.Atoi(parts[0])
					parent, parentErr := strconv.Atoi(parts[1])
					if pidErr != nil || parentErr != nil || pid <= 0 || parent != h.(*rootHandle).pid || pid == parent || pid == os.Getpid() {
						t.Errorf("negative fallback invalid unregistered PID marker: %q", marker)
					} else {
						observed[pid] = true
					}
				}
			} else if !os.IsNotExist(err) {
				t.Errorf("negative fallback unreadable unregistered marker: %v", err)
			}
			brokerFallbackAbsence(t, "negative broker fallback", report, observed, true)
		})
	}
	if err != nil || h == nil || broker == nil {
		t.Fatalf("broker start of negative control failed: %v", err)
	}
	group := h.(*rootHandle).pid
	brokerReady(t, ctx, anchor, group)
	fourHeld(t, group, []int{group}, nil)
	fourMark(t, anchor.Directory, "spawn-unregistered", "yes")
	ids := fourIDs(t, fourNotice(t, ctx, anchor.Directory, "unregistered-created"), 2)
	observed[ids[0]] = true
	if ids[1] != group || ids[0] == group || ids[0] == os.Getpid() {
		t.Fatalf("negative fixture did not create distinct unregistered descendant: %v", ids)
	}
	report := h.Wait(ctx)
	fourLogReport(t, "unregistered descendant original qualification", report)
	m := report.Monitoring
	if !report.Done || !m.BrokerOwned || !m.BrokerUnsafe || m.Known || m.UnknownSamples == 0 || m.BrokerLaunched != 0 || m.BrokerReaped != 0 || report.Reason == "exited" {
		t.Fatalf("direct-only broker accepted unregistered descendant: %+v", report)
	}
	if report.Cleanup == runner.Complete {
		if !report.Reaped || !report.Stdout.EOF || !report.Stderr.EOF {
			t.Fatal("negative fixture claimed complete cleanup without anchor reap and pipe EOF")
		}
		for _, pid := range []int{ids[0], group} {
			if err := confirmGroupAbsent(pid); err != nil {
				t.Fatalf("negative claimed-complete cleanup did not establish independent absence for %d: %v", pid, err)
			}
		}
	} else {
		t.Logf("negative fixture correctly withheld complete cleanup: reason=%q native=%q", report.Reason, m.LastError)
	}
	sh, admissionErr := broker.StartSlot(ctx, "reserved")
	if sh != nil && sh.pid > 0 {
		observed[sh.pid] = true
	}
	if sh != nil || admissionErr == nil {
		t.Fatal("unsafe broker retained admission after unregistered descendant")
	}
	// This check depends on the actual owner latch, not an unconfigured
	// profile or an independently dirty fixture directory.
	root.mu.Lock()
	retained := root.active
	root.mu.Unlock()
	if !retained {
		t.Fatal("unsafe broker released root owner latch")
	}
}
