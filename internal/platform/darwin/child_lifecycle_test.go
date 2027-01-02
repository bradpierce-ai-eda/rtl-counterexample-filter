//go:build darwin && arm64 && cgo

package darwin

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/lifecycle"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

type childOwnerWaitResult struct {
	exited bool
	err    error
}

type childLifecycleFixture struct {
	waits                          []childOwnerWaitResult
	bsd                            nativeGroupIdentity
	task                           nativeGroupTask
	bsdErr, taskErr                error
	waitCalls, bsdCalls, taskCalls int
}

var childFixtureID = childIdentity{pid: 31, group: 30, sec: 101, usec: 123}

func childLifecycleFixtureFor(waits ...childOwnerWaitResult) *childLifecycleFixture {
	b := nativeGroupIdentity{pid: childFixtureID.pid, group: childFixtureID.group, birth: memberBirth{childFixtureID.sec, childFixtureID.usec}, state: 2}
	return &childLifecycleFixture{waits: waits, bsd: b, task: nativeGroupTask{id: b, rss: 8192}}
}

func (f *childLifecycleFixture) reads(t *testing.T) childLifecycleReads {
	t.Helper()
	return childLifecycleReads{
		wait: func(pid int) (bool, error) {
			if pid != childFixtureID.pid || f.waitCalls >= len(f.waits) {
				t.Fatalf("unexpected owner waitid call %d, pid %d", f.waitCalls+1, pid)
			}
			res := f.waits[f.waitCalls]
			f.waitCalls++
			return res.exited, res.err
		},
		bsd: func(pid int, includeZombie bool) (nativeGroupIdentity, error) {
			if pid != childFixtureID.pid || includeZombie {
				t.Fatal("wrong scoped BSD identity source")
			}
			f.bsdCalls++
			return f.bsd, f.bsdErr
		},
		task: func(pid int) (nativeGroupTask, error) {
			if pid != childFixtureID.pid {
				t.Fatal("wrong scoped task source")
			}
			f.taskCalls++
			return f.task, f.taskErr
		},
	}
}

func (f *childLifecycleFixture) requireCalls(t *testing.T, w, b, task int) {
	t.Helper()
	if f.waitCalls != w || f.bsdCalls != b || f.taskCalls != task {
		t.Fatalf("unexpected proof reads: wait=%d BSD=%d task=%d expected %d/%d/%d", f.waitCalls, f.bsdCalls, f.taskCalls, w, b, task)
	}
}

func TestDirectOwnerLifecycleProof(t *testing.T) {
	live, terminal := childOwnerWaitResult{}, childOwnerWaitResult{exited: true}
	denied := childOwnerWaitResult{err: syscall.EPERM}
	cases := []struct {
		name       string
		waits      []childOwnerWaitResult
		birth      bool
		change     func(*childLifecycleFixture)
		want       childObservation
		wantErr    bool
		w, b, task int
	}{
		{name: "live", waits: []childOwnerWaitResult{live, live}, want: childObservation{rss: 8192}, w: 2, b: 1, task: 1},
		{name: "positive task then owner exit", waits: []childOwnerWaitResult{live, terminal}, want: childObservation{exited: true, rss: 8192}, w: 2, b: 1, task: 1},
		{name: "owner already terminal", waits: []childOwnerWaitResult{terminal}, want: childObservation{exited: true}, w: 1},
		{name: "typed BSD absence", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.bsdErr = errGroupNativeAbsent }, want: childObservation{exited: true, reconciled: true}, w: 2, b: 1},
		{name: "typed task absence", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.taskErr = errGroupNativeAbsent }, want: childObservation{exited: true, reconciled: true}, w: 2, b: 1, task: 1},
		{name: "exact BSD zombie", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.bsd.state = groupZombieState }, want: childObservation{exited: true, reconciled: true}, w: 2, b: 1},
		{name: "exact task zombie", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.task.id.state = groupZombieState; f.task.rss = 0 }, want: childObservation{exited: true, reconciled: true}, w: 2, b: 1, task: 1},
		{name: "typed absence but no owner exit", waits: []childOwnerWaitResult{live, live}, change: func(f *childLifecycleFixture) { f.taskErr = errGroupNativeAbsent }, wantErr: true, w: 2, b: 1, task: 1},
		{name: "typed absence but denied owner proof", waits: []childOwnerWaitResult{live, denied}, change: func(f *childLifecycleFixture) { f.bsdErr = errGroupNativeAbsent }, wantErr: true, w: 2, b: 1},
		{name: "initial owner read denied", waits: []childOwnerWaitResult{denied, terminal}, wantErr: true, w: 1},
		{name: "raw BSD ESRCH cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.bsdErr = syscall.ESRCH }, wantErr: true, w: 1, b: 1},
		{name: "malformed BSD cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.bsdErr = syscall.EIO }, wantErr: true, w: 1, b: 1},
		{name: "denied BSD cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.bsdErr = syscall.EPERM }, wantErr: true, w: 1, b: 1},
		{name: "wrong birth BSD zombie cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.bsd.state = groupZombieState; f.bsd.birth.usec++ }, wantErr: true, w: 1, b: 1},
		{name: "wrong group BSD cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.bsd.group++ }, wantErr: true, w: 1, b: 1},
		{name: "malformed BSD identity cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.bsd.birth.sec = 0 }, wantErr: true, w: 1, b: 1},
		{name: "raw task ESRCH cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.taskErr = syscall.ESRCH }, wantErr: true, w: 1, b: 1, task: 1},
		{name: "denied task cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.taskErr = syscall.EPERM }, wantErr: true, w: 1, b: 1, task: 1},
		{name: "wrong task birth zombie cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.task.id.state = groupZombieState; f.task.id.birth.usec++ }, wantErr: true, w: 1, b: 1, task: 1},
		{name: "wrong task group cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.task.id.group++ }, wantErr: true, w: 1, b: 1, task: 1},
		{name: "zero live task RSS cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.task.rss = 0 }, wantErr: true, w: 1, b: 1, task: 1},
		{name: "exit reversal cannot be cured", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.bsd.inexit = true }, wantErr: true, w: 1, b: 1, task: 1},
		{name: "final owner denied preserves only partial measurement", waits: []childOwnerWaitResult{live, denied}, want: childObservation{rss: 8192}, wantErr: true, w: 2, b: 1, task: 1},
		{name: "birth with measured live RSS then exit", waits: []childOwnerWaitResult{live, terminal}, birth: true, want: childObservation{exited: true, rss: 8192}, w: 2, b: 1, task: 1},
		{name: "birth already terminal cannot mint identity", waits: []childOwnerWaitResult{terminal}, birth: true, want: childObservation{exited: true}, wantErr: true, w: 1},
		{name: "birth typed absence and terminal cannot mint identity", waits: []childOwnerWaitResult{live, terminal}, birth: true, change: func(f *childLifecycleFixture) { f.taskErr = errGroupNativeAbsent }, want: childObservation{exited: true}, wantErr: true, w: 2, b: 1, task: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := childLifecycleFixtureFor(tc.waits...)
			if tc.change != nil {
				tc.change(f)
			}
			expected := &childFixtureID
			if tc.birth {
				expected = nil
			}
			id, obs, err := observeOwnedChildWith(childFixtureID.pid, childFixtureID.group, expected, f.reads(t))
			if obs != tc.want || (err != nil) != tc.wantErr {
				t.Fatalf("observation=%+v id=%+v err=%v", obs, id, err)
			}
			if tc.wantErr && id.valid() || !tc.wantErr && id != childFixtureID {
				t.Fatalf("unexpected minted signal authority: %+v, error %v", id, err)
			}
			f.requireCalls(t, tc.w, tc.b, tc.task)
		})
	}
}

func TestDirectOwnerLifecycleSignalProof(t *testing.T) {
	live, terminal := childOwnerWaitResult{}, childOwnerWaitResult{exited: true}
	denied := childOwnerWaitResult{err: syscall.EPERM}
	cases := []struct {
		name                 string
		waits                []childOwnerWaitResult
		change               func(*childLifecycleFixture)
		killErr              error
		want                 childObservation
		sampleErr, signalErr bool
		w, b, task, kills    int
	}{
		{name: "one authorized signal", waits: []childOwnerWaitResult{live, live}, want: childObservation{rss: 8192}, w: 2, b: 1, task: 1, kills: 1},
		{name: "owner already exited", waits: []childOwnerWaitResult{terminal}, want: childObservation{exited: true}, w: 1},
		{name: "typed absence and positive owner exit", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.taskErr = errGroupNativeAbsent }, want: childObservation{exited: true, reconciled: true}, w: 2, b: 1, task: 1},
		{name: "wrong birth refuses signal", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.bsd.birth.usec++ }, sampleErr: true, w: 1, b: 1},
		{name: "denied task refuses signal", waits: []childOwnerWaitResult{live, terminal}, change: func(f *childLifecycleFixture) { f.taskErr = syscall.EPERM }, sampleErr: true, w: 1, b: 1, task: 1},
		{name: "final owner denial refuses signal", waits: []childOwnerWaitResult{live, denied}, want: childObservation{rss: 8192}, sampleErr: true, w: 2, b: 1, task: 1},
		{name: "single ESRCH independently proved terminal", waits: []childOwnerWaitResult{live, live, terminal}, killErr: syscall.ESRCH, want: childObservation{rss: 8192, exited: true, reconciled: true}, w: 3, b: 1, task: 1, kills: 1},
		{name: "single ESRCH still live", waits: []childOwnerWaitResult{live, live, live}, killErr: syscall.ESRCH, want: childObservation{rss: 8192}, signalErr: true, w: 3, b: 1, task: 1, kills: 1},
		{name: "single ESRCH with denied owner source", waits: []childOwnerWaitResult{live, live, denied}, killErr: syscall.ESRCH, want: childObservation{rss: 8192}, signalErr: true, w: 3, b: 1, task: 1, kills: 1},
		{name: "denied signal cannot be cured", waits: []childOwnerWaitResult{live, live, terminal}, killErr: syscall.EPERM, want: childObservation{rss: 8192}, signalErr: true, w: 2, b: 1, task: 1, kills: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := childLifecycleFixtureFor(tc.waits...)
			if tc.change != nil {
				tc.change(f)
			}
			kills := 0
			res := signalChildWith(childFixtureID, syscall.SIGTERM, f.reads(t), func(pid int, sig syscall.Signal) error {
				kills++
				if pid != childFixtureID.pid || sig != syscall.SIGTERM {
					t.Fatal("unexpected signal target")
				}
				return tc.killErr
			})
			if res.sample != tc.want || (res.sampleErr != nil) != tc.sampleErr || (res.signalErr != nil) != tc.signalErr || kills != tc.kills {
				t.Fatalf("signal observation=%+v kills=%d", res, kills)
			}
			f.requireCalls(t, tc.w, tc.b, tc.task)
		})
	}
}

const directOwnerFixtureEnv = "RTLFILTER_DIRECT_OWNER_FIXTURE"
const directOwnerFixtureLimit = 3 * time.Second

// A private inherited pipe controls an actual process. The gate is a
// test-only interleaving oracle, not a replacement native state or RSS source.
func TestDirectOwnerLifecycleFixtureProcess(t *testing.T) {
	if os.Getenv(directOwnerFixtureEnv) != "1" {
		return
	}
	if err := syscall.SetNonblock(3, true); err != nil {
		t.Fatal(err)
	}
	f := os.NewFile(3, "direct-owner-release")
	if f == nil {
		t.Fatal("missing inherited release reader")
	}
	defer f.Close()
	if err := f.SetReadDeadline(time.Now().Add(directOwnerFixtureLimit)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("ready", []byte("held"), 0600); err != nil {
		t.Fatal(err)
	}
	var b [1]byte
	if _, err := io.ReadFull(f, b[:]); err != nil || b[0] != 1 {
		t.Fatalf("release %v %d", err, b[0])
	}
	fmt.Fprint(os.Stdout, "owned-held-exit")
	fmt.Fprint(os.Stderr, "owned-held-stderr")
}

// Force exit after the genuine direct-owner live proof but before one of
// the genuine native reads. The actual independent held-exit fact must
// resolve typed absence or exact native zombie, not a fabricated ESRCH.
func TestActualDirectOwnerInterleavedTerminalProof(t *testing.T) {
	for _, at := range []string{"before-BSD", "before-task"} {
		t.Run(at, func(t *testing.T) {
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			gate, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer gate.Close()
			defer writer.Close()
			if err := writer.SetWriteDeadline(time.Now().Add(directOwnerFixtureLimit)); err != nil {
				t.Fatal(err)
			}
			group, err := syscall.Getpgid(os.Getpid())
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(exe, "-test.run=^TestDirectOwnerLifecycleFixtureProcess$")
			cmd.Dir = t.TempDir()
			cmd.Env = []string{directOwnerFixtureEnv + "=1", "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}
			cmd.ExtraFiles = []*os.File{gate}
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			gate.Close()
			released, reaped := false, false
			t.Cleanup(func() {
				if !released {
					writer.Close()
				}
				if !reaped {
					if err := cmd.Wait(); err != nil {
						t.Errorf("direct fixture cleanup: %v", err)
					}
				}
			})
			if _, err := readUntil(filepath.Join(cmd.Dir, "ready"), time.Second); err != nil {
				t.Fatal(err)
			}
			id, birth, err := bindChild(cmd.Process.Pid, group)
			if err != nil || !id.valid() || birth.exited || birth.rss == 0 {
				t.Fatalf("actual positive live birth unavailable: %+v %+v %v", id, birth, err)
			}
			base := nativeChildLifecycleReads()
			waitCalls, bsdCalls, taskCalls := 0, 0, 0
			var terminalRead string
			release := func() {
				t.Helper()
				if n, err := writer.Write([]byte{1}); n != 1 || err != nil {
					t.Fatalf("release: %d %v", n, err)
				}
				released = true
				// Test fixture waits for actual WNOWAIT positive state;
				// the production observer still calls waitid exactly twice.
				threeStateExit(t, id.pid, time.Now().Add(time.Second))
			}
			classify := func(native nativeGroupIdentity, err error) {
				t.Helper()
				switch {
				case errors.Is(err, errGroupNativeAbsent):
					terminalRead = "typed native absence"
				case err == nil && native.state == groupZombieState && native.birth == (memberBirth{id.sec, id.usec}) && native.pid == id.pid && native.group == id.group:
					terminalRead = "exact native zombie"
				default:
					t.Fatalf("controlled interleaving did not encounter positive native terminal evidence: %+v %v", native, err)
				}
			}
			reads := childLifecycleReads{
				wait: func(pid int) (bool, error) {
					waitCalls++
					exited, e := base.wait(pid)
					if e != nil || exited != (waitCalls == 2) || waitCalls > 2 {
						t.Fatalf("genuine owner waitid %d %t %v", waitCalls, exited, e)
					}
					return exited, e
				},
				bsd: func(pid int, z bool) (nativeGroupIdentity, error) {
					bsdCalls++
					if at == "before-BSD" {
						release()
					}
					b, e := base.bsd(pid, z)
					if at == "before-BSD" {
						classify(b, e)
					} else if e != nil || b.state == groupZombieState {
						t.Fatalf("genuine live BSD: %+v %v", b, e)
					}
					return b, e
				},
				task: func(pid int) (nativeGroupTask, error) {
					taskCalls++
					if at != "before-task" {
						t.Fatal("unexpected task read")
					}
					release()
					a, e := base.task(pid)
					classify(a.id, e)
					return a, e
				},
			}
			got, obs, err := observeOwnedChildWith(id.pid, id.group, &id, reads)
			if err != nil || got != id || obs != (childObservation{exited: true, reconciled: true}) || waitCalls != 2 || bsdCalls != 1 || taskCalls != map[string]int{"before-BSD": 0, "before-task": 1}[at] || terminalRead == "" {
				t.Fatalf("actual exact direct-owned terminal proof unavailable: %+v %+v %v calls=%d/%d/%d", got, obs, err, waitCalls, bsdCalls, taskCalls)
			}
			err = cmd.Wait()
			reaped = true
			if err != nil {
				t.Fatal(err)
			}
			if cmd.ProcessState.ExitCode() != 0 || !bytes.Contains(stdout.Bytes(), []byte("owned-held-exit")) || !bytes.Contains(stderr.Bytes(), []byte("owned-held-stderr")) {
				t.Fatal("owned process output/reap not confirmed")
			}
			t.Logf("actual direct child pid=%d birth=%d.%06d group=%d positive live RSS=%d; %s -> independent WNOWAIT terminal; terminal current RSS=0, actual reaped exit=0; wait/BSD/task=%d/%d/%d", id.pid, id.sec, id.usec, id.group, birth.rss, terminalRead, waitCalls, bsdCalls, taskCalls)
		})
	}
}

// Four simultaneously running lower-component fixtures are not assembled
// diagnostic workers: each is an independently owned inherited-group child.
// The term-resistant target must be cancelled without disrupting three useful
// siblings; each child still needs direct current RSS, output EOF and reaping,
// and no direct proof permits group cleanup or reuse.
func TestActualFourDirectOwnersScopedQualification(t *testing.T) {
	const n = 4
	var owners [n]*ChildRunner
	var handles [n]*ChildHandle
	var profiles [n]runner.Profile
	var before [n][]byte
	seen := map[int]bool{}
	observer := newDirectOwnerGate(t)
	for i := range n {
		ownerGate := openDirectOwnerGate(t, observer.Binding())
		owners[i], handles[i], profiles[i] = startScopedFixtureWithLifecycle(t, "term-heartbeat", ownerGate)
		if seen[handles[i].pid] || handles[i].pid == owners[i].group {
			t.Fatal("not distinct scoped direct children")
		}
		seen[handles[i].pid] = true
		if g, err := syscall.Getpgid(handles[i].pid); err != nil || g != owners[i].group {
			t.Fatalf("inherited group mismatch %d %v", g, err)
		}
		var err error
		before[i], err = readUntil(filepath.Join(profiles[i].Directory, "heartbeat"), time.Second)
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	cancelled := handles[0].Cancel(ctx)
	requireDirectOwnerFenced(t, cancelled)
	if cancelled.ExitCode == 0 || cancelled.Reason != "cancelled" {
		t.Fatalf("expected target cancel: %+v", cancelled)
	}
	for i := 1; i < n; i++ {
		after, err := readUntil(filepath.Join(profiles[i].Directory, "heartbeat"), time.Second)
		if err != nil || bytes.Equal(before[i], after) {
			t.Fatalf("sibling %d failed useful progress: %v", i, err)
		}
		exited, rss, err := sampleChild(handles[i].id)
		if exited || err != nil || rss == 0 {
			t.Fatalf("sibling %d direct live proof: %t %d %v", i, exited, rss, err)
		}
	}
	// Independent cutoff remains refusal and single-use remains in force.
	if _, err := owners[0].Start(ctx, "fixture"); err == nil {
		t.Fatal("direct-only cleanup allowed reuse")
	}
	// Request the three remaining separately owned cleanups together;
	// contention is real and bounded, not simulated or retried to green.
	reports := make(chan ChildReport, n-1)
	for i := 1; i < n; i++ {
		go func(h *ChildHandle) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			reports <- h.Cancel(ctx)
		}(handles[i])
	}
	for range n - 1 {
		report := <-reports
		requireDirectOwnerFenced(t, report)
		if report.ExitCode == 0 || report.Reason != "cancelled" {
			t.Fatalf("sibling cleanup: %+v", report)
		}
	}
}

func requireDirectOwnerKnown(t *testing.T, report ChildReport) {
	t.Helper()
	requireChildComplete(t, report)
	if !report.Monitoring.Known || report.Monitoring.UnknownSamples != 0 || report.Monitoring.PeakRSSBytes == 0 ||
		report.Monitoring.Samples == 0 || report.Monitoring.MaxInterval > runner.MaxMonitorInterval || report.SignalError != "" {
		t.Fatalf("scoped actual qualification lacks affirmative coverage: %+v", report)
	}
}

func TestActualDirectOwnerKnownNormalCompletion(t *testing.T) {
	owner, h, _ := startScopedFixture(t, "normal")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	report := h.Wait(ctx)
	requireDirectOwnerKnown(t, report)
	if report.ExitCode != 0 || report.Reason != "exited" {
		t.Fatalf("normal direct completion: %+v", report)
	}
	if _, err := owner.Start(ctx, "fixture"); err == nil {
		t.Fatal("direct completion allowed reuse")
	}
}

func newDirectOwnerGate(t *testing.T) *lifecycle.Gate {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	g, err := lifecycle.Create(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := g.Close(); err != nil {
			t.Error(err)
		}
	})
	return g
}
func openDirectOwnerGate(t *testing.T, b lifecycle.Binding) *lifecycle.Gate {
	t.Helper()
	g, err := lifecycle.Open(b)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := g.Close(); err != nil {
			t.Error(err)
		}
	})
	return g
}
func requireDirectOwnerFenced(t *testing.T, report ChildReport) {
	t.Helper()
	requireDirectOwnerKnown(t, report)
	if !report.LifecycleRequired || !report.LifecycleLaunch || !report.LifecycleReap || report.LifecycleError != "" {
		t.Fatalf("actual child launch/reap fence not positively qualified: %+v", report)
	}
	t.Logf("child lifecycle launch=%t reap=%t terminal_reconciled=%d", report.LifecycleLaunch, report.LifecycleReap, report.OwnerExitReconciledSamples)
}

func TestActualDirectOwnerLifecycleFenceDenial(t *testing.T) {
	t.Run("start-denied-no-child", func(t *testing.T) {
		observer := newDirectOwnerGate(t)
		ownerGate := openDirectOwnerGate(t, observer.Binding())
		p := fixtureProfile(t, "term-heartbeat")
		if r, err := NewChildWithLifecycle(map[string]runner.Profile{"fixture": p}, nil); err == nil || r != nil {
			t.Fatal("operational nil lifecycle gate admitted")
		}
		r, err := NewChildWithLifecycle(map[string]runner.Profile{"fixture": p}, ownerGate)
		if err != nil {
			t.Fatal(err)
		}
		release, busy, err := observer.TryObserve()
		if err != nil || busy || release == nil {
			t.Fatalf("actual conflicting observer unavailable: %t %v", busy, err)
		}
		defer func() {
			if err := release(); err != nil {
				t.Error(err)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		h, err := r.Start(ctx, "fixture")
		if h != nil || !errors.Is(err, lifecycle.ErrCoordination) {
			t.Fatalf("fenced refused launch created a child or lacked explicit error: %+v %v", h, err)
		}
		if _, err := os.Stat(filepath.Join(p.Directory, "heartbeat")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("child marker despite denied Start: %v", err)
		}
		t.Logf("actual exclusive observer lock prevented distinct owner's process creation: %v", err)
	})
	t.Run("reap-denied-still-reaped-unsafe", func(t *testing.T) {
		observer := newDirectOwnerGate(t)
		ownerGate := openDirectOwnerGate(t, observer.Binding())
		_, h, p := startScopedFixtureWithLifecycle(t, "term-heartbeat", ownerGate)
		if _, err := readUntil(filepath.Join(p.Directory, "heartbeat"), time.Second); err != nil {
			t.Fatal(err)
		}
		release, busy, err := observer.TryObserve()
		if err != nil || busy || release == nil {
			t.Fatalf("actual conflicting observer unavailable: %t %v", busy, err)
		}
		defer func() {
			if err := release(); err != nil {
				t.Error(err)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		report := h.Cancel(ctx)
		requireChildComplete(t, report)
		if !report.LifecycleRequired || !report.LifecycleLaunch || report.LifecycleReap || report.LifecycleError == "" ||
			report.Monitoring.Known || report.Monitoring.UnknownSamples == 0 || report.ExitCode == 0 {
			t.Fatalf("denied fence was lost or treated as safe: %+v", report)
		}
		t.Logf("actual held independent observer refused fence; direct owner still reaped, unsafe lifecycle recorded %q", report.LifecycleError)
	})
	t.Run("normal-fenced-completion", func(t *testing.T) {
		observer := newDirectOwnerGate(t)
		ownerGate := openDirectOwnerGate(t, observer.Binding())
		_, h, _ := startScopedFixtureWithLifecycle(t, "normal", ownerGate)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		report := h.Wait(ctx)
		requireDirectOwnerFenced(t, report)
		if report.ExitCode != 0 || report.Reason != "exited" {
			t.Fatalf("normal direct completion: %+v", report)
		}
	})
}
