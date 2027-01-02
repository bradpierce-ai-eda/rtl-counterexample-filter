//go:build darwin && arm64 && cgo

package darwin

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

const (
	p3FixtureEnv    = "RTLFILTER_P3_PRIVATE_GATE_FIXTURE"
	p3DeadlineEnv   = "RTLFILTER_P3_PRIVATE_GATE_DEADLINE"
	p3GateReadyFD   = 3
	p3GateReleaseFD = 4
	p3GateRefused   = 23
)

// Only the exact re-executed test binary participates in this lower gate
// experiment. It writes one readiness byte over an inherited private pipe,
// then reads one release byte before any fixture work. EOF, unknown bytes
// and deadlines refuse work. This is NOT an arbitrary-executable launch
// gate or proof of outer-owner-death containment.
func TestP3PrivateGateFixture(t *testing.T) {
	if os.Getenv(p3FixtureEnv) != "1" {
		t.Skip("re-exec fixture only")
	}
	ns, err := strconv.ParseInt(os.Getenv(p3DeadlineEnv), 10, 64)
	if err != nil || ns <= 0 {
		os.Exit(p3GateRefused)
	}
	deadline := time.Unix(0, ns)
	if !deadline.After(time.Now()) || deadline.After(time.Now().Add(brokerFixtureLimit)) {
		os.Exit(p3GateRefused)
	}
	if syscall.SetNonblock(p3GateReadyFD, true) != nil || syscall.SetNonblock(p3GateReleaseFD, true) != nil {
		os.Exit(p3GateRefused)
	}
	ready, release := os.NewFile(p3GateReadyFD, "private-ready"), os.NewFile(p3GateReleaseFD, "private-release")
	if ready == nil || release == nil {
		os.Exit(p3GateRefused)
	}
	if ready.SetWriteDeadline(deadline) != nil || release.SetReadDeadline(deadline) != nil {
		os.Exit(p3GateRefused)
	}
	if n, e := ready.Write([]byte{1}); n != 1 || e != nil {
		os.Exit(p3GateRefused)
	}
	_ = ready.Close()
	var token [1]byte
	if _, e := io.ReadFull(release, token[:]); e != nil || token[0] != 1 {
		os.Exit(p3GateRefused)
	}
	_ = release.Close()
	if !deadline.After(time.Now()) {
		os.Exit(p3GateRefused)
	}
	// Intentionally tiny trusted work; no executable tool or worker is
	// started by the fixture. Stdout bytes distinguish refusal from work
	// and are independently captured to bounded EOF by the owner.
	if n, e := os.Stdout.Write([]byte("WORK\n")); n != 5 || e != nil {
		os.Exit(p3GateRefused)
	}
	os.Exit(0)
}

type p3OwnedGate struct {
	cmd                              *exec.Cmd
	ready, release                   *os.File
	id                               childIdentity
	guard                            *resourceguard.Guard
	budget                           uint64
	out, stderr                      chan runner.Stream
	released, closed, finished, safe bool
}

// Read actual caller RSS and independent native birth. The outer test binary,
// not a marker, is the exact direct launch owner.
func p3CallerRSS(expected *nativeGroupIdentity) (nativeGroupIdentity, uint64, error) {
	caller := os.Getpid()
	group, err := syscall.Getpgid(caller)
	if err != nil {
		return nativeGroupIdentity{}, 0, err
	}
	task, err := readGroupTask(caller)
	if err != nil {
		return nativeGroupIdentity{}, 0, err
	}
	n, err := readGroupSysctl(caller)
	if err != nil {
		return nativeGroupIdentity{}, 0, err
	}
	if !validGroupIdentity(n, caller, group) || !validGroupIdentity(task.id, caller, group) ||
		!sameGroupBirth(n, task.id) || n.inexit || task.id.inexit || n.state == groupZombieState || task.id.state == groupZombieState ||
		task.rss == 0 || (expected != nil && !sameGroupBirth(n, *expected)) {
		return nativeGroupIdentity{}, 0, errors.New("native private gate caller exact identity/RSS unavailable")
	}
	return n, task.rss, nil
}

// All cleanup paths retain the actual unreaped direct child; the fixture
// never forks, moves group, changes session or invokes an external tool.
func newP3OwnedGate(t *testing.T) *p3OwnedGate {
	t.Helper()
	deadline := time.Now().Add(brokerFixtureLimit)
	pipe := func() (*os.File, *os.File) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
		return r, w
	}
	ready, readyChild := pipe()
	releaseChild, release := pipe()
	outRead, outWrite := pipe()
	errRead, errWrite := pipe()
	if err := ready.SetReadDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	if err := release.SetWriteDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestP3PrivateGateFixture$")
	cmd.Dir = dir
	cmd.Env = []string{p3FixtureEnv + "=1", p3DeadlineEnv + "=" + strconv.FormatInt(deadline.UnixNano(), 10), "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.ExtraFiles = []*os.File{readyChild, releaseChild}
	cmd.Stdout, cmd.Stderr = outWrite, errWrite
	f := &p3OwnedGate{cmd: cmd, ready: ready, release: release,
		out: make(chan runner.Stream, 1), stderr: make(chan runner.Stream, 1)}
	// Isolated lower prelaunch admission: committed existing trusted
	// fixture envelope plus qualification headroom; never infer a
	// production subdivision or grant admission from a guessed RSS.
	guard, err := resourceguard.New(resourceguard.Config{
		LimitBytes: InitialTreeRSSLimit, Metric: resourceguard.MetricRSSBytes, Cutoff: deadline,
	})
	if err != nil {
		t.Fatal(err)
	}
	proofStart := time.Now()
	owner, ownerRSS, err := p3CallerRSS(nil)
	if err != nil || ownerRSS > InitialTreeRSSLimit-brokerFixtureScopeRSS-p1FixtureHeadroom {
		t.Fatalf("private gate prelaunch caller/envelope unavailable: RSS=%d %v", ownerRSS, err)
	}
	preBudget := ownerRSS + brokerFixtureScopeRSS + p1FixtureHeadroom
	if err := guard.Observe(resourceguard.Observation{
		At: time.Now(), ProofElapsed: time.Since(proofStart), Coverage: resourceguard.Complete,
		ObservedBytes: ownerRSS, BudgetBytes: preBudget, OwnershipExact: true,
		PressureNormal: true, PressureStatus: resourceguard.PressureNormalStatus,
	}); err != nil {
		t.Fatalf("private gate prelaunch complete guard observation: %v", err)
	}
	t.Logf("P3_GATE_PRELAUNCH caller=%d ownerRSS=%d fixtureEnvelope=%d headroom=%d budget=%d pressure=controlled-normal", owner.pid, ownerRSS, brokerFixtureScopeRSS, p1FixtureHeadroom, preBudget)
	// No new proof or delay intervention between this final freshness/
	// cutoff check and the actual direct creation.
	if err := guard.CanAdmit(time.Now(), preBudget); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// No child-side pipe end remains open in the owner.
	_ = readyChild.Close()
	_ = releaseChild.Close()
	_ = outWrite.Close()
	_ = errWrite.Close()
	overflow := make(chan struct{}, 1)
	go drain(outRead, 256, overflow, f.out)
	go drain(errRead, 256, overflow, f.stderr)
	t.Cleanup(func() {
		if !f.finished {
			f.finish(t, false)
		}
	})
	var token [1]byte
	if _, err := io.ReadFull(ready, token[:]); err != nil || token[0] != 1 {
		t.Fatalf("actual reached-and-held ready byte absent: %d %v", token[0], err)
	}
	_ = ready.Close()
	pid := cmd.Process.Pid
	id, obs, err := bindChild(pid, pid)
	if err != nil || obs.exited || obs.rss == 0 || obs.rss > brokerFixtureScopeRSS {
		t.Fatalf("protected slot lacks positive exact native live binding: %+v %v", obs, err)
	}
	f.id = id
	proofStart = time.Now()
	baseline, err := observeP1Group(pid, map[int]childIdentity{pid: id}, nil, nil, nativeP1BrokerReads())
	if err != nil || baseline.sample.rss == 0 || baseline.sample.rss > brokerFixtureScopeRSS || baseline.members[pid].exited || baseline.members[pid].transition || !slices.Equal(baseline.sample.ids, []int{pid}) {
		t.Fatalf("protected slot lacks independent exact current scope proof: %+v %v", baseline, err)
	}
	// Include the exact same supervising caller in the full current
	// scope-plus-owner observation. Retain the trusted child envelope
	// (rather than substituting its measured current RSS as budget).
	_, ownerRSS, err = p3CallerRSS(&owner)
	if err != nil || ownerRSS > InitialTreeRSSLimit-brokerFixtureScopeRSS-p1FixtureHeadroom {
		t.Fatalf("native fixture post-start caller aggregate proof unavailable: %d %v", ownerRSS, err)
	}
	// This isolated lower fixture exercises complete guard arithmetic
	// and cutoff with a controlled normal pressure input. It cannot
	// establish either native pressure readiness or production sizing.
	observed := baseline.sample.rss + ownerRSS
	f.budget = ownerRSS + brokerFixtureScopeRSS + p1FixtureHeadroom
	if err := guard.Observe(resourceguard.Observation{
		At: time.Now(), ProofElapsed: time.Since(proofStart), Coverage: resourceguard.Complete,
		ObservedBytes: observed, BudgetBytes: f.budget, OwnershipExact: true,
		PressureNormal: true, PressureStatus: resourceguard.PressureNormalStatus,
	}); err != nil {
		t.Fatalf("private gate complete guard observation: %v", err)
	}
	f.guard = guard
	f.safe = true
	t.Logf("P3_GATE_HELD pid=%d birth=%d.%06d groupRSS=%d ownerRSS=%d proof=%s budget=%d pressure=controlled-normal", pid, id.sec, id.usec, baseline.sample.rss, ownerRSS, time.Since(proofStart), f.budget)
	return f
}

func (f *p3OwnedGate) releaseWork() error {
	if !f.safe || f.guard == nil || f.closed || f.released {
		return errors.New("private gate not positively held and authorized")
	}
	if err := f.guard.CanAdmit(time.Now(), f.budget); err != nil {
		return err
	}
	if n, err := f.release.Write([]byte{1}); err != nil || n != 1 {
		return errors.Join(err, io.ErrShortWrite)
	}
	f.released = true
	return nil
}

func (f *p3OwnedGate) closeRelease() {
	if !f.closed {
		_ = f.release.Close()
		f.closed = true
	}
}

// Native polling here is solely after the sole phase acquisition, to
// independently verify terminal/cleanup. It never changes the sampled
// phase or converts an uncertain proof to positive evidence.
func (f *p3OwnedGate) finish(t *testing.T, requireTerminal bool) (int, string) {
	t.Helper()
	f.closeRelease()
	pid := f.cmd.Process.Pid
	start := time.Now()
	waitUntil := func(deadline time.Time) bool {
		for time.Now().Before(deadline) {
			terminal, err := observeExit(pid)
			if err == nil && terminal {
				return true
			}
			if err != nil {
				t.Logf("cleanup owner waitid: %v", err)
			}
			time.Sleep(time.Millisecond)
		}
		return false
	}
	term := waitUntil(start.Add(50 * time.Millisecond))
	escalated := false
	if !term {
		escalated = true
		// Exact created direct child remains owned and unreaped: no
		// numeric group kill or discovered PID signal authority.
		_ = f.cmd.Process.Signal(syscall.SIGTERM)
		term = waitUntil(start.Add(200 * time.Millisecond))
	}
	if !term {
		_ = f.cmd.Process.Kill()
		term = waitUntil(start.Add(400 * time.Millisecond))
	}
	if !term {
		// Terminal evidence is unavailable. Preserve that failure even
		// if the only actual direct-child waiter can reap after KILL.
		// Never start another fixture or signal after starting Wait.
		wait := make(chan error, 1)
		go func() { wait <- f.cmd.Wait() }()
		f.finished = true
		timer := time.NewTimer(max(time.Until(start.Add(500*time.Millisecond)), 0))
		defer timer.Stop()
		select {
		case err := <-wait:
			t.Fatalf("HOLD_UNRESOLVED_PRIVATE_GATE_CHILD: pid=%d no bounded independent terminal; fallback wait=%v absence=%v", pid, err, confirmGroupAbsent(pid))
		case <-timer.C:
			t.Fatalf("HOLD_UNRESOLVED_PRIVATE_GATE_CHILD: pid=%d no bounded terminal or reap", pid)
		}
	}
	identity, nativeErr := readGroupSysctl(pid)
	zombie := nativeErr == nil && validGroupIdentity(identity, pid, pid) && identity.state == groupZombieState &&
		(!f.id.valid() || identity.birth == (memberBirth{sec: f.id.sec, usec: f.id.usec}))
	// No concurrent waiter: Wait is only called after actual WNOWAIT.
	waitErr := f.cmd.Wait()
	f.finished = true
	absentErr := confirmGroupAbsent(pid)
	readStream := func(ch chan runner.Stream) runner.Stream {
		timer := time.NewTimer(max(time.Until(start.Add(500*time.Millisecond)), 0))
		defer timer.Stop()
		select {
		case result := <-ch:
			return result
		case <-timer.C:
			return runner.Stream{}
		}
	}
	stdout, stderr := readStream(f.out), readStream(f.stderr)
	code := f.cmd.ProcessState.ExitCode()
	t.Logf("P3_GATE_CLOSURE pid=%d terminal=%v zombie=%v exit=%d wait=%v absence=%v stdout=%+v stderr=%+v elapsed=%s escalated=%v", pid, term, zombie, code, waitErr, absentErr, stdout, stderr, time.Since(start), escalated)
	if !zombie || absentErr != nil || !stdout.EOF || !stderr.EOF || stdout.Overflow || stderr.Overflow ||
		stderr.Bytes != 0 || time.Since(start) > 500*time.Millisecond || (requireTerminal && escalated) {
		t.Fatalf("private gate cleanup not independently qualified: zombie=%v native=%v absent=%v", zombie, nativeErr, absentErr)
	}
	return code, string(stdout.Prefix)
}

func TestP3PrivateStartupGate(t *testing.T) {
	for _, release := range []bool{false, true} {
		name := "owner-release-capability-closed"
		if release {
			name = "exact-bound-slot-release"
		}
		t.Run(name, func(t *testing.T) {
			f := newP3OwnedGate(t)
			// Pipe readiness and independent native live proof both
			// precede the only release authority. Closing the endpoint
			// tests non-release/EOF, NOT actual outer-owner death.
			if release {
				if err := f.releaseWork(); err != nil {
					t.Fatal(err)
				}
			}
			code, work := f.finish(t, true)
			if release && (code != 0 || work != "WORK\n") || !release && (code != p3GateRefused || work != "") {
				t.Fatalf("protected gate work authorization incorrect: release=%v exit=%d work=%q", release, code, work)
			}
			t.Logf("PASS_PRIVATE_STARTUP_GATE_PRIMITIVE release=%v; no arbitrary-tool or owner-death claim", release)
		})
		if t.Failed() {
			return
		}
	}
}

// Each predeclared placement acquires exactly one unmodified production
// proof. Only placement of the private release (not any native read result)
// varies. There are no repeated state acquisitions, synthetic positives,
// timing sleeps in the proof, or increased deadlines.
func TestP3ActualPhaseAcquisition(t *testing.T) {
	positive := false
	for _, position := range []string{"before-first-roster", "after-first-census", "after-first-wait"} {
		t.Run(position, func(t *testing.T) {
			f := newP3OwnedGate(t)
			pid := f.id.pid
			reads := nativeP1BrokerReads()
			waitCalls, taskCalls, censusCalls, listCalls := 0, 0, 0, 0
			waitResults := []bool{}
			censuses := []nativeGroupIdentity{}
			var taskErr error
			var taskRSS uint64
			reads.list = func(group int) ([]int, error) {
				listCalls++
				if listCalls == 1 && position == "before-first-roster" {
					if err := f.releaseWork(); err != nil {
						return nil, err
					}
				}
				return groupIDs(group)
			}
			reads.census = func(group int) (map[int]nativeGroupIdentity, error) {
				censusCalls++
				c, err := readGroupCensus(group)
				if err == nil {
					censuses = append(censuses, c[pid])
				}
				if err == nil && censusCalls == 1 && position == "after-first-census" {
					err = f.releaseWork()
				}
				return c, err
			}
			reads.wait = func(child int) (bool, error) {
				waitCalls++
				terminal, err := observeExit(child)
				if err == nil {
					waitResults = append(waitResults, terminal)
				}
				if err == nil && waitCalls == 1 && !terminal && position == "after-first-wait" {
					err = f.releaseWork()
				}
				return terminal, err
			}
			reads.task = func(child int) (nativeGroupTask, error) {
				taskCalls++
				task, err := readGroupTask(child)
				taskErr, taskRSS = err, task.rss
				return task, err
			}
			proof, err := observeP1Group(pid, map[int]childIdentity{pid: f.id}, nil, nil, reads)
			// Do not rerun the proof if the gate did not reach its intended
			// release point; close it instead and verify refusal.
			released := f.released
			code, work := f.finish(t, true)
			if released && (code != 0 || work != "WORK\n") || !released && (code != p3GateRefused || work != "") {
				t.Fatalf("phase fixture disposition inconsistent: released=%v code=%d work=%q", released, code, work)
			}
			t.Logf("P3_ACTUAL_PHASE_ACQUISITION position=%s released=%v lists=%d censuses=%+v waits=%v tasks=%d taskRSS=%d taskErr=%v proofElapsed=%s transitions=%v terminals=%v proofErr=%v",
				position, released, listCalls, censuses, waitResults, taskCalls, taskRSS, taskErr, proof.elapsed, proof.sample.brokerTransitions, proof.sample.brokerTerminals, err)
			if err != nil {
				t.Log("P3_PHASE_FAIL_CLOSED: native proof not accepted")
				return
			}
			if len(proof.sample.brokerTransitions) == 0 {
				return
			}
			if !released || listCalls != 2 || censusCalls != 2 || len(censuses) != 2 || taskCalls != 1 || !errors.Is(taskErr, errGroupNativeAbsent) ||
				len(waitResults) != 2 || waitResults[0] || waitResults[1] || !censuses[1].inexit ||
				censuses[1].birth != (memberBirth{sec: f.id.sec, usec: f.id.usec}) || censuses[1].state == groupZombieState ||
				!slices.Equal(proof.sample.brokerTransitions, []int{pid}) || proof.members[pid].exited || !proof.members[pid].transition || proof.members[pid].rss != 0 ||
				proof.elapsed > maxDisappearanceWait {
				t.Fatal("claimed affirmative phase lacked actual independent evidence")
			}
			positive = true
			t.Log("PASS_AFFIRMATIVE_NATIVE_P_WEXIT_WITH_TASK_ABSENCE")
		})
		if t.Failed() {
			return
		}
	}
	if !positive {
		t.Log("HOLD_NO_AFFIRMATIVE_NATIVE_PHASE: fixed targeted placements did not establish the kernel interval; no retry or timing expansion authorized")
	}
}
