//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// This is a deliberately small, separately owned diagnostic fixture. The
// observer is outside the inherited group; only the direct parent performs
// waitid(WNOWAIT) and Wait for each leaf. The outer test waits only for its
// direct anchor, never a descendant PID borrowed from a marker.
const threeStateEnv = "RTLFILTER_THREE_STATE_OBSERVER_FIXTURE"

const (
	threeStateFixtureLimit = 5 * time.Second
	threeStateMonitorBound = 512 << 20
)

type threeStateNotice struct {
	Anchor int
	Leaves [2]int
}

func threeStateMark(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return nil // cleanup may issue an already-issued test barrier
	}
	if err != nil {
		return err
	}
	return f.Close()
}

func threeStateAwait(t *testing.T, path string, deadline time.Time) {
	t.Helper()
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("actual fixture barrier absent: %s", filepath.Base(path))
}

// Atomically install bounded notice bytes. Readers never accept a partial
// identity marker as evidence of a native launch or a lifecycle transition.
func threeStateNoticeWrite(t *testing.T, path string, n threeStateNotice) {
	t.Helper()
	b, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	tmp := path + ".tmp"
	if err = os.WriteFile(tmp, b, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
}

func threeStateNoticeRead(t *testing.T, dir, name string, deadline time.Time) threeStateNotice {
	t.Helper()
	path := filepath.Join(dir, name)
	threeStateAwait(t, path, deadline)
	b, err := os.ReadFile(path)
	if err != nil || len(b) > 256 {
		t.Fatalf("fixture notice unavailable or oversized: %v", err)
	}
	var n threeStateNotice
	if err = json.Unmarshal(b, &n); err != nil || n.Anchor <= 1 ||
		n.Leaves[0] <= 1 || n.Leaves[1] <= 1 || n.Leaves[0] == n.Leaves[1] ||
		n.Leaves[0] == n.Anchor || n.Leaves[1] == n.Anchor {
		t.Fatalf("invalid fixture notice: %+v %v", n, err)
	}
	return n
}

func threeStateExit(t *testing.T, pid int, deadline time.Time) {
	t.Helper()
	for time.Now().Before(deadline) {
		exited, err := observeExit(pid)
		if err != nil {
			t.Fatalf("direct owner waitid(WNOWAIT) pid %d: %v", pid, err)
		}
		if exited {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("owned direct child %d did not exit in fixture bound", pid)
}

func TestThreeStateFixtureProcess(t *testing.T) {
	mode := os.Getenv(threeStateEnv)
	if mode == "" {
		return
	}
	deadline := time.Now().Add(threeStateFixtureLimit)
	switch mode {
	case "leaf-a", "leaf-b", "leaf-a-synchronized":
		// Touch known bounded pages before readiness, with distinct amounts
		// so observing two leaves as one can be detected. Retain the memory
		// through the release into the independently observed exit.
		size := 4 << 20
		if mode == "leaf-b" {
			size = 12 << 20
		}
		memory := make([]byte, size)
		for n := 0; n < len(memory); n += 4096 {
			memory[n] = byte(n/4096%251 + 1)
		}
		if mode == "leaf-a-synchronized" {
			threeStateAwaitReleaseByte(t, deadline)
			runtime.KeepAlive(memory)
			// This separate fixture reaches actual process exit directly
			// after release, without the test harness's final reporting.
			os.Exit(0)
		}
		if err := threeStateMark(mode + "-ready"); err != nil {
			t.Fatal(err)
		}
		threeStateAwait(t, "exit-release", deadline)
		runtime.KeepAlive(memory)
	case "held", "rapid", "held-split", "held-split-synchronized":
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		n := threeStateNotice{Anchor: os.Getpid()}
		var children [2]*exec.Cmd
		var gateReader *os.File
		if mode == "held-split-synchronized" {
			gateReader = os.NewFile(threeStateReleaseFD, "owned-anchor-release-read")
			if gateReader == nil {
				t.Fatal("anchor inherited release reader unavailable")
			}
			defer func() {
				if gateReader != nil {
					_ = gateReader.Close()
				}
			}()
		}
		defer func() {
			// All children are direct-owned with an independent bounded
			// lifetime. Even on a failed assertion permit their release
			// and reap; no borrowed group member PID is signalled.
			_ = threeStateMark("exit-release")
			for _, c := range children {
				if c != nil && c.ProcessState == nil {
					_ = c.Wait()
				}
			}
		}()
		for i, leaf := range []string{"leaf-a", "leaf-b"} {
			if i == 0 && mode == "held-split-synchronized" {
				leaf = "leaf-a-synchronized"
			}
			cmd := exec.Command(exe, "-test.run=^TestThreeStateFixtureProcess$")
			cmd.Env = []string{threeStateEnv + "=" + leaf, "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}
			if i == 0 && gateReader != nil {
				cmd.ExtraFiles = []*os.File{gateReader}
			}
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			children[i], n.Leaves[i] = cmd, cmd.Process.Pid
			if i == 0 && gateReader != nil {
				err := gateReader.Close()
				gateReader = nil
				if err != nil {
					t.Fatal(err)
				}
			}
		}
		for _, leaf := range []string{"leaf-a", "leaf-b"} {
			threeStateAwait(t, leaf+"-ready", deadline)
		}
		threeStateNoticeWrite(t, "anchor-ready", n)
		if mode == "held-split-synchronized" {
			// B exits separately before A's pipe release, with the same
			// direct parent retaining both zombies until the split reap.
			threeStateExit(t, n.Leaves[1], deadline)
			threeStateNoticeWrite(t, "owned-exited-b", n)
			threeStateExit(t, n.Leaves[0], deadline)
		} else {
			for _, pid := range n.Leaves {
				threeStateExit(t, pid, deadline)
			}
		}
		// Only the actual direct owner publishes this barrier after both
		// WNOWAIT observations. No Wait before the optional hold ends.
		threeStateNoticeWrite(t, "owned-exited", n)
		if mode == "held" || mode == "held-split" || mode == "held-split-synchronized" {
			if mode == "held-split" || mode == "held-split-synchronized" {
				// Release only one independently owned wait while retaining
				// the other exact same-birth zombie. Timing hooks in the
				// observer tests can then provoke one genuine roster loss.
				threeStateAwait(t, "reap-release-a", deadline)
				if err := children[0].Wait(); err != nil {
					t.Fatal(err)
				}
				threeStateNoticeWrite(t, "owned-reaped-a", n)
			}
			threeStateAwait(t, "reap-release", deadline)
		}
		for _, cmd := range children {
			if cmd.ProcessState == nil {
				if err := cmd.Wait(); err != nil {
					t.Fatal(err)
				}
			}
		}
		threeStateNoticeWrite(t, "owned-reaped", n)
		threeStateAwait(t, "anchor-release", deadline)
	default:
		t.Fatalf("unknown three-state fixture mode %q", mode)
	}
}

func threeStateProfile(t *testing.T, mode string) runner.Profile {
	t.Helper()
	p := fixtureProfile(t, "normal")
	p.Directory = mustPrivateCanonicalDir(t, p.Directory)
	p.Executable = mustPrivateCanonicalDir(t, p.Executable)
	p.Args = []string{"-test.run=^TestThreeStateFixtureProcess$"}
	p.Environment = []string{threeStateEnv + "=" + mode, "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}
	p.MonitorInterval = 20 * time.Millisecond
	p.MaxRSSBytes = threeStateMonitorBound
	return p
}

func mustPrivateCanonicalDir(t *testing.T, path string) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

type threeStateOwned struct {
	profile  runner.Profile
	cmd      *exec.Cmd
	n        threeStateNotice
	deadline time.Time
	gate     *threeStateReleaseGate
}

func startThreeStateOwned(t *testing.T, mode string) *threeStateOwned {
	t.Helper()
	p := threeStateProfile(t, mode)
	var gate *threeStateReleaseGate
	if mode == "held-split-synchronized" {
		gate = newThreeStateReleaseGate(t)
	}
	c := exec.Command(p.Executable, p.Args...)
	c.Dir, c.Env = p.Directory, p.Environment
	if gate != nil {
		c.ExtraFiles = []*os.File{gate.reader}
	}
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	f := &threeStateOwned{profile: p, cmd: c, deadline: time.Now().Add(threeStateFixtureLimit), gate: gate}
	t.Cleanup(func() {
		if gate != nil {
			if err := gate.release(); err != nil {
				t.Error(err)
			}
		}
		for _, name := range []string{"exit-release", "reap-release-a", "reap-release", "anchor-release"} {
			if err := threeStateMark(filepath.Join(p.Directory, name)); err != nil {
				t.Error(err)
			}
		}
		if c.ProcessState == nil {
			// The independent five-second fixture lifetime guarantees
			// autonomous exit. Only the still-owned direct handle is waited
			// here, never a PID from process enumeration.
			if err := c.Wait(); err != nil {
				t.Errorf("owned fixture anchor cleanup: %v", err)
			}
		}
	})
	if gate != nil {
		err := gate.reader.Close()
		gate.reader = nil
		if err != nil {
			t.Fatal(err)
		}
	}
	f.n = threeStateNoticeRead(t, p.Directory, "anchor-ready", f.deadline)
	if f.n.Anchor != c.Process.Pid {
		t.Fatal("native anchor notice not bound to the direct owned PID")
	}
	for _, pid := range append([]int{f.n.Anchor}, f.n.Leaves[:]...) {
		if group, err := syscall.Getpgid(pid); err != nil || group != f.n.Anchor {
			t.Fatalf("actual member %d not in inherited group: %d %v", pid, group, err)
		}
	}
	return f
}

func (f *threeStateOwned) mark(t *testing.T, name string) {
	t.Helper()
	if err := threeStateMark(filepath.Join(f.profile.Directory, name)); err != nil {
		t.Fatal(err)
	}
}

func (f *threeStateOwned) notice(t *testing.T, name string) {
	t.Helper()
	if n := threeStateNoticeRead(t, f.profile.Directory, name, f.deadline); n != f.n {
		t.Fatalf("actual parent's notice changed launched identities: %+v != %+v", n, f.n)
	}
}

func (f *threeStateOwned) finish(t *testing.T) {
	t.Helper()
	f.notice(t, "owned-reaped")
	s, err := sampleGroup(f.n.Anchor, false)
	if err != nil || len(s.ids) != 1 || s.ids[0] != f.n.Anchor || s.live != 1 || s.exiting != 0 || s.zombies != 0 || s.rss == 0 {
		t.Fatalf("after independent leaf reaps, anchor-only positive observation required: %+v %v", s, err)
	}
	f.mark(t, "anchor-release")
	threeStateExit(t, f.n.Anchor, f.deadline)
	s, err = sampleGroup(f.n.Anchor, true)
	if err != nil || !s.anchorExited || len(s.ids) != 1 || s.ids[0] != f.n.Anchor || s.live != 0 || s.rss != 0 {
		t.Fatalf("independently observed unreaped anchor not exit-only: %+v %v", s, err)
	}
	if err = f.cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	t.Logf("independent direct reaps confirmed: anchor=%d leaves=%v", f.n.Anchor, f.n.Leaves)
}

type threeStateLiveBinding struct {
	member     sampledMember
	usageStart uint64
}

func threeStateLive(t *testing.T, n threeStateNotice) (map[int]threeStateLiveBinding, uint64, uint64) {
	t.Helper()
	out := make(map[int]threeStateLiveBinding, 3)
	var sum, largest uint64
	for _, pid := range append([]int{n.Anchor}, n.Leaves[:]...) {
		o, err := observeGroupMember(pid, n.Anchor)
		if err != nil || o.zombie || o.exiting || o.rss == 0 {
			t.Fatalf("held live member lacks native identity/RSS: pid=%d %+v %v", pid, o, err)
		}
		// Independent live usage-token observation binds the same held
		// process before release. Normal group sampling need not obtain
		// rusage on its common live path.
		u, err := readGroupUsage(pid)
		if err != nil || u.start == 0 || u.exit != 0 || u.rss == 0 {
			t.Fatalf("held live usage identity unavailable: pid=%d %+v %v", pid, u, err)
		}
		out[pid] = threeStateLiveBinding{member: o, usageStart: u.start}
		sum += o.rss
		largest = max(largest, o.rss)
	}
	if sum <= largest {
		t.Fatal("simultaneous held members not positively measured")
	}
	return out, sum, largest
}

func TestActualThreeStateHeldZombies(t *testing.T) {
	f := startThreeStateOwned(t, "held")
	live, sum, _ := threeStateLive(t, f.n)
	s, err := sampleGroup(f.n.Anchor, false)
	if err != nil || s.live != 3 || s.zombies != 0 || s.exiting != 0 || len(s.ids) != 3 ||
		!slices.Contains(s.ids, f.n.Leaves[0]) || !slices.Contains(s.ids, f.n.Leaves[1]) || s.rss == 0 {
		t.Fatalf("three actual live members not observed: sample=%+v error=%v", s, err)
	}
	t.Logf("held live aggregate=%d separately sampled live sum=%d member IDs=%v", s.rss, sum, s.ids)
	f.mark(t, "exit-release")
	f.notice(t, "owned-exited")
	for range 3 {
		for _, pid := range f.n.Leaves {
			o, err := observeGroupMember(pid, f.n.Anchor)
			if err != nil || !o.zombie || o.exiting || o.rss != 0 || o.birth != live[pid].member.birth || !o.independent {
				t.Fatalf("actual concurrently unreaped same-birth zombie not independently classified: %d %+v %v", pid, o, err)
			}
		}
		s, err := sampleGroup(f.n.Anchor, false)
		if err != nil || s.live != 1 || s.zombies != 2 || s.exiting != 0 || s.exitRSS != 0 ||
			len(s.ids) != 3 || !slices.Contains(s.ids, f.n.Leaves[0]) || !slices.Contains(s.ids, f.n.Leaves[1]) ||
			s.rss == 0 || s.rss != s.largestRSS {
			t.Fatalf("held concurrent zombies treated as absent/live or group RSS unknown: %+v %v", s, err)
		}
		t.Logf("actual parent holds both zombies %v; group=%v live=%d zombies=%d RSS=%d", f.n.Leaves, s.ids, s.live, s.zombies, s.rss)
	}
	f.mark(t, "reap-release")
	f.finish(t)
}

// The native watcher attaches only to real positively measured exact
// descendants. These advisory events never replace the independent zombie,
// full current group, or direct-owner reaping checks in this actual fixture.
func TestActualIndependentExitWatchAdvisory(t *testing.T) {
	f := startThreeStateOwned(t, "held")
	live, _, _ := threeStateLive(t, f.n)
	watch := newGroupExitWatch(f.n.Anchor)
	if watch == nil {
		t.Fatal("actual advisory kqueue watcher unavailable in the qualification fixture")
	}
	defer watch.close()
	group := make(map[int]sampledMember, len(live))
	for pid, v := range live {
		group[pid] = v.member
	}
	watch.arm(group)
	if len(watch.regs) != 2 {
		t.Fatalf("actual live descendant watcher registration incomplete: %+v", watch.regs)
	}
	if _, found := watch.regs[f.n.Anchor]; found {
		t.Fatal("advisory watcher must not replace anchor's owned wait")
	}
	a, b := f.n.Leaves[0], f.n.Leaves[1]
	ra, oka := watch.regs[a]
	rb, okb := watch.regs[b]
	if !oka || !okb || ra.token == 0 || rb.token == 0 || ra.token == rb.token ||
		ra.birth != live[a].member.birth || rb.birth != live[b].member.birth {
		t.Fatalf("actual watcher registrations did not bind independent same-birth descendants: %+v %+v", ra, rb)
	}
	badBirth := ra.birth
	badBirth.sec++
	if watch.await(map[int]memberBirth{a: badBirth}, 0) ||
		watch.await(map[int]memberBirth{a: ra.birth, b: rb.birth}, 0) {
		t.Fatal("mismatched or unexited descendant produced an advisory exit")
	}
	f.mark(t, "exit-release")
	f.notice(t, "owned-exited")
	// Independent parent holds both exited children; the event is only
	// an observed wake-up hint concerning this exact previously live
	// registration. Actual BSD/sysctl state is still observed below.
	if !watch.await(map[int]memberBirth{a: ra.birth, b: rb.birth}, 2*time.Millisecond) {
		t.Fatalf("actual held descendant NOTE_EXIT observation absent: %+v", watch.regs)
	}
	// A batched read can return the two exits in either order. At most
	// one additional bounded wait, for the *other different* identity
	// only, qualifies both actual registrations without re-trying one.
	remaining := make(map[int]memberBirth, 1)
	if !watch.regs[a].notified {
		remaining[a] = ra.birth
	}
	if !watch.regs[b].notified {
		remaining[b] = rb.birth
	}
	if len(remaining) > 1 || len(remaining) == 1 && !watch.await(remaining, 2*time.Millisecond) ||
		!watch.regs[a].notified || !watch.regs[b].notified {
		t.Fatalf("actual second distinct held descendant NOTE_EXIT observation absent: %+v", watch.regs)
	}
	if watch.await(map[int]memberBirth{a: badBirth}, 0) {
		t.Fatal("advisory NOTE_EXIT reused against different candidate birth")
	}
	for _, pid := range f.n.Leaves {
		o, err := observeGroupMember(pid, f.n.Anchor)
		if err != nil || !o.zombie || !o.independent || o.birth != live[pid].member.birth {
			t.Fatalf("actual independent held zombie still required: %d %+v %v", pid, o, err)
		}
		group[pid] = o
	}
	watch.arm(group)
	if watch.regs == nil || len(watch.regs) != 0 {
		t.Fatalf("actual non-live registrations did not detach cleanly: %+v", watch.regs)
	}
	if watch.await(map[int]memberBirth{a: ra.birth, b: rb.birth}, 0) {
		t.Fatal("detached advisory notifications remained usable")
	}
	t.Logf("actual non-parent NOTE_EXIT delivered for exact distinct tokens %d/%d, identities %d/%d; rearm detached both; independent native state and reaping required",
		ra.token, rb.token, a, b)
	f.mark(t, "reap-release")
	f.finish(t)
}

// These are physical-lifecycle proof fixtures, not synthetic native reads.
// The wrapper only controls when a direct owner releases and waits for one
// child. Every roster, birth, state, RSS, and absence result still comes
// from the real kernel APIs. The original second zombie stays unreaped.
func TestActualIndependentMonotonicRemoval(t *testing.T) {
	for _, kind := range []string{"positive-zombie-before-roster-loss", "bsd-positive-sysctl-absent"} {
		t.Run(kind, func(t *testing.T) {
			f := startThreeStateOwned(t, "held-split")
			live, sum, _ := threeStateLive(t, f.n)
			original, err := sampleGroup(f.n.Anchor, false)
			if err != nil || original.live != 3 || original.rss == 0 || len(original.ids) != 3 {
				t.Fatalf("concurrent positive native live group required: %+v %v", original, err)
			}
			f.mark(t, "exit-release")
			f.notice(t, "owned-exited")
			a, b := f.n.Leaves[0], f.n.Leaves[1]
			for _, pid := range f.n.Leaves {
				o, err := observeGroupMember(pid, f.n.Anchor)
				if err != nil || !o.zombie || !o.independent || o.birth != live[pid].member.birth {
					t.Fatalf("initial held same-birth native zombie missing: %d %+v %v", pid, o, err)
				}
				// This is a *positive native refusal*: an unreaped zombie
				// cannot establish the explicit dual absence required to
				// remove it. Both owned leaves are still held here.
				if err := confirmGroupAbsent(pid); err == nil {
					t.Fatalf("actual held zombie incorrectly treated as native absence: %d", pid)
				}
			}
			initialCensus, err := readGroupCensus(f.n.Anchor)
			if err != nil || len(initialCensus) != 3 {
				t.Fatalf("actual independent group census lacks original anchored group: %v %v", initialCensus, err)
			}
			for _, pid := range f.n.Leaves {
				id, ok := initialCensus[pid]
				if !ok || id.birth != live[pid].member.birth || id.state != groupZombieState {
					t.Fatalf("actual independent census lost held zombie identity: %d %+v", pid, id)
				}
			}

			var released, oneSided bool
			var listCalls, censusCalls, absentCalls int
			var priorRSS uint64
			release := func() {
				if released {
					t.Fatal("lifecycle hook unexpectedly repeated")
				}
				released = true
				f.mark(t, "reap-release-a")
				f.notice(t, "owned-reaped-a") // direct parent's actual completed Wait
			}
			// Reordering an actual roster (anchor first) makes a
			// positive subtotal deterministic; it changes no membership.
			list := func() ([]int, error) {
				listCalls++
				ids, err := groupIDs(f.n.Anchor)
				if err != nil {
					return nil, err
				}
				for i, pid := range ids {
					if pid == f.n.Anchor {
						ids[0], ids[i] = ids[i], ids[0]
						break
					}
				}
				return ids, nil
			}
			observe := func(pid int) (sampledMember, error) {
				if pid == a && !released && kind == "bsd-positive-sysctl-absent" {
					return observeGroupMemberWith(pid, f.n.Anchor, nativeGroupReads{
						bsd: func(pid int, includeZombie bool) (nativeGroupIdentity, error) {
							id, err := readGroupBSD(pid, includeZombie)
							if includeZombie {
								if err != nil || id.state != groupZombieState || id.birth != live[a].member.birth {
									t.Fatalf("real first-source held zombie before reap required: %+v %v", id, err)
								}
								release()
							}
							return id, err
						},
						task: readGroupTask,
						sysctl: func(pid int) (nativeGroupIdentity, error) {
							id, err := readGroupSysctl(pid)
							if released {
								if !errors.Is(err, errGroupNativeAbsent) {
									t.Fatalf("real second-source absence after direct parent wait required: %+v %v", id, err)
								}
								oneSided = true
							}
							return id, err
						},
						usage: readGroupUsage,
					})
				}
				o, err := observeGroupMember(pid, f.n.Anchor)
				if pid == f.n.Anchor && !released && err == nil {
					priorRSS = o.rss
				}
				if pid == a && !released && kind == "positive-zombie-before-roster-loss" {
					if err != nil || !o.zombie || !o.independent || o.birth != live[a].member.birth {
						t.Fatalf("real dual-source held zombie before reap required: %+v %v", o, err)
					}
					release()
				}
				return o, err
			}
			census := func() (map[int]nativeGroupIdentity, error) {
				censusCalls++
				return readGroupCensus(f.n.Anchor)
			}
			absent := func(pid int) error {
				if pid != a {
					t.Fatalf("unknown or surviving PID selected for affirmative native absence: %d", pid)
				}
				absentCalls++
				return confirmGroupAbsent(pid)
			}
			s, err := sampleGroupWithIndependent(f.n.Anchor, false, list, observe, census, absent)
			if !released || (kind == "bsd-positive-sysctl-absent" && !oneSided) || absentCalls < 2 || censusCalls < 3 {
				t.Fatalf("actual removal proof not exercised: released=%v oneSided=%v roster=%d census=%d absence=%d sample=%+v err=%v",
					released, oneSided, listCalls, censusCalls, absentCalls, s, err)
			}
			if err != nil || s.monotonicRemoved != 1 || len(s.ids) != 2 || !slices.Contains(s.ids, f.n.Anchor) || !slices.Contains(s.ids, b) ||
				slices.Contains(s.ids, a) || s.live != 1 || s.zombies != 1 || s.exiting != 0 || s.rss == 0 ||
				priorRSS == 0 || s.observedPartialRSS < priorRSS {
				t.Fatalf("fresh current group proof or retained positive charge not established: %+v prior=%d %v", s, priorRSS, err)
			}
			o, err := observeGroupMember(b, f.n.Anchor)
			if err != nil || !o.zombie || !o.independent || o.birth != live[b].member.birth {
				t.Fatalf("surviving exact held zombie changed during actual proof: %+v %v", o, err)
			}
			t.Logf("actual concurrent live aggregate=%d; removed=%d remaining=%v; roster=%d census=%d absence=%d; prior positive subtotal=%d current RSS=%d discarded charge=%d",
				sum, a, s.ids, listCalls, censusCalls, absentCalls, priorRSS, s.rss, s.observedPartialRSS)
			f.mark(t, "reap-release")
			f.finish(t)
		})
	}
}

// Four fixed native trial opportunities, not a retry of failed proofs:
// capture one real historical non-zombie observation before the parent
// permits the exact child to disappear. If the narrow kernel interval is
// missed, report missed coverage for that trial and test actual zombie
// removal instead. Require at least one affirmative historical charge and
// require every invoked fresh proof to preserve its positive evidence.
func TestActualIndependentHistoricalThenRemoval(t *testing.T) {
	// Preserved original experiment and its evidence. The mandatory
	// synchronized variant tests the same positive assertions without
	// the millisecond release-poll confounder. Do not run both by default.
	if os.Getenv("RTLFILTER_LEGACY_UNSYNCHRONIZED_OBSERVER_FIXTURE") != "1" {
		t.Skip("superseded acquisition experiment; synchronized actual test remains required")
	}
	const trials, maxStateReads = 4, 128
	historical, missed := 0, 0
	for run := range trials {
		t.Run(fmt.Sprint(run+1), func(t *testing.T) {
			f := startThreeStateOwned(t, "held-split")
			live, _, _ := threeStateLive(t, f.n)
			watch := newGroupExitWatch(f.n.Anchor)
			if watch == nil {
				t.Fatal("actual historical-removal watcher unavailable")
			}
			defer watch.close()
			initial := make(map[int]sampledMember, len(live))
			for pid, v := range live {
				initial[pid] = v.member
			}
			watch.arm(initial)
			if len(watch.regs) != 2 {
				t.Fatalf("actual prior live watcher identity coverage unavailable: %+v", watch.regs)
			}
			a, b := f.n.Leaves[0], f.n.Leaves[1]
			var captured sampledMember
			var capturedHistory, released bool
			var anchorBefore uint64
			var reads, absentCalls int
			list := func() ([]int, error) {
				ids, err := groupIDs(f.n.Anchor)
				if err != nil {
					return nil, err
				}
				// Only reorder actual IDs, placing the previously
				// positively observed anchor and leaf A first.
				for i, pid := range ids {
					if pid == f.n.Anchor {
						ids[0], ids[i] = ids[i], ids[0]
						break
					}
				}
				for i, pid := range ids {
					if pid == a && len(ids) > 1 {
						ids[1], ids[i] = ids[i], ids[1]
						break
					}
				}
				return ids, nil
			}
			observe := func(pid int) (sampledMember, error) {
				if pid != a || released {
					o, err := observeGroupMember(pid, f.n.Anchor)
					if pid == f.n.Anchor && !released && err == nil {
						anchorBefore = o.rss
					}
					return o, err
				}
				f.mark(t, "exit-release")
				// This bounded acquisition series belongs only to the
				// actual fixture; the production proof still sees one
				// returned observation and has no additional retries.
				for range maxStateReads {
					o, err := observeGroupMember(a, f.n.Anchor)
					reads++
					if err == nil && o.exiting {
						if !o.independent || o.zombie || o.rss == 0 || o.birth != live[a].member.birth ||
							o.opaqueStart != live[a].usageStart || o.exitStamp == 0 {
							t.Fatalf("actual historical positive lacks bound RSS/identity: %+v", o)
						}
						captured, capturedHistory = o, true
						break
					}
					if err == nil && o.zombie {
						// Actual held zombie state proves this trial
						// missed the earlier historical interval.
						break
					}
					runtime.Gosched()
				}
				f.notice(t, "owned-exited")
				if !capturedHistory {
					o, err := observeGroupMember(a, f.n.Anchor)
					if err != nil || !o.zombie || !o.independent || o.birth != live[a].member.birth {
						t.Fatalf("missed historical interval, actual held zombie fallback unavailable: %+v %v", o, err)
					}
					captured = o
				}
				released = true
				f.mark(t, "reap-release-a")
				f.notice(t, "owned-reaped-a")
				return captured, nil
			}
			s, err := sampleGroupWithSources(f.n.Anchor, false, list, observe, time.Now, time.Sleep, func() (map[int]nativeGroupIdentity, error) {
				return readGroupCensus(f.n.Anchor)
			}, func(pid int) error {
				if pid != a {
					t.Fatalf("unexpected removed candidate: %d", pid)
				}
				absentCalls++
				return confirmGroupAbsent(pid)
			}, watch)
			if err != nil || !released || s.monotonicRemoved != 1 || absentCalls < 2 ||
				len(s.ids) != 2 || !slices.Contains(s.ids, f.n.Anchor) || !slices.Contains(s.ids, b) ||
				s.live != 1 || s.zombies != 1 || s.exiting != 0 ||
				s.rss == 0 || anchorBefore == 0 || s.observedPartialRSS < anchorBefore {
				t.Fatalf("actual fresh current group after exact removal not established: %+v reads=%d captured=%+v prior=%d err=%v", s, reads, captured, anchorBefore, err)
			}
			if capturedHistory {
				if !s.eventObserved || s.priorExiting != 1 || s.priorExitRSS != captured.rss ||
					s.priorExitMixedRSS < captured.rss+anchorBefore ||
					s.observedPartialRSS < captured.rss+anchorBefore || s.maxExitAge < captured.exitAge {
					t.Fatalf("actual historical charge from removed same-birth child lost: %+v historical=%+v current anchor prior=%d", s, captured, anchorBefore)
				}
				historical++
				t.Logf("actual historical then removal: measured RSS=%d stamp=%d age=%s; mixed historical subtotal=%d prior partial=%d fresh current=%d reads=%d advisory event=%v",
					captured.rss, captured.exitStamp, captured.exitAge, s.priorExitMixedRSS, s.observedPartialRSS, s.rss, reads, s.eventObserved)
			} else {
				missed++
				t.Logf("actual historical interval MISSED in bounded read series (reads=%d); qualified only actual held zombie then removal: current=%d", reads, s.rss)
			}
			f.mark(t, "reap-release")
			f.finish(t)
		})
	}
	t.Logf("fixed native historical-then-removal trial opportunities=%d, affirmative measured historical before reaping=%d, missed interval=%d", trials, historical, missed)
	if historical == 0 {
		t.Fatal("no affirmative actual historical-then-removal coverage in the fixed trial set")
	}
}

// Bounded observation series deliberately samples actual release/exit/reap
// races; unknown snapshots do not get repaired into successes by this test.
// The held-zombie test is deterministic; an actual transient observation is
// a separate affirmative requirement, not an inference from final reaping.
func TestActualThreeStateTransientExit(t *testing.T) {
	const runs, maxTurns = 12, 128
	var exitingReads, chargedGroups, reconciledChargedGroups, refusedGroups, refusedChargedGroups, monotonicGroups int
	var exitPeak, refusedPartialPeak, refusedHistoricalPeak uint64
	var maxAge time.Duration
	for run := range runs {
		t.Run(fmt.Sprint(run+1), func(t *testing.T) {
			f := startThreeStateOwned(t, "rapid")
			live, _, _ := threeStateLive(t, f.n)
			f.mark(t, "exit-release")
			for range maxTurns {
				for _, pid := range f.n.Leaves {
					o, err := observeGroupMember(pid, f.n.Anchor)
					if err == nil && o.exiting {
						// Non-zombie exiting state is not equivalent to
						// departed; the positive contemporary RSS and
						// both birth identities must be preserved.
						if o.zombie || !o.independent || o.rss == 0 || o.birth != live[pid].member.birth ||
							o.opaqueStart != live[pid].usageStart || o.exitStamp == 0 || o.exitAge < 0 {
							t.Fatalf("unqualified exiting member was accepted: %d %+v", pid, o)
						}
						exitingReads++
						exitPeak = max(exitPeak, o.rss)
						maxAge = max(maxAge, o.exitAge)
					}
				}
				s, err := sampleGroup(f.n.Anchor, false)
				if err != nil {
					refusedGroups++
					if s.monotonicRemoved != 0 || s.live != 0 || s.rss != 0 {
						t.Fatalf("incomplete native group proof published current aggregate or removal: %+v %v", s, err)
					}
					refusedPartialPeak = max(refusedPartialPeak, s.observedPartialRSS)
					if s.priorExiting > 0 {
						if s.priorExitRSS == 0 || s.priorExitMixedRSS < s.priorExitRSS {
							t.Fatalf("failed proof lost previously measured historical charge: %+v %v", s, err)
						}
						refusedChargedGroups++
						refusedHistoricalPeak = max(refusedHistoricalPeak, s.priorExitMixedRSS)
					}
				} else {
					if s.monotonicRemoved > 0 {
						monotonicGroups++
					}
					if s.exiting > 0 {
						if s.exitRSS == 0 || s.rss < s.exitRSS || s.live < s.exiting+1 || s.maxExitAge < 0 {
							t.Fatalf("exiting member was not charged in mixed-time group RSS: %+v", s)
						}
						chargedGroups++
					}
					if s.priorExiting > 0 {
						// A same-birth independently confirmed zombie can
						// replace past mixed-time RSS in the final sample;
						// the earlier positive charge must survive separately.
						if s.priorExitRSS == 0 || s.priorExitMixedRSS < s.priorExitRSS {
							t.Fatalf("prior exiting group charge was dropped: %+v", s)
						}
						reconciledChargedGroups++
					}
				}
				if _, err := os.Stat(filepath.Join(f.profile.Directory, "owned-reaped")); err == nil {
					break
				}
				// Yield so the independently owned leaves and direct
				// reaper can progress even with a constrained Go runtime.
				runtime.Gosched()
			}
			f.finish(t)
		})
	}
	t.Logf("actual transient reads=%d peak exiting RSS=%d max snapshot age=%s charged-exiting group samples=%d reconciled prior-charge samples=%d refused transition group samples=%d refused historical-charge samples=%d refused partial peak=%d refused historical mixed peak=%d successful monotonic removals=%d",
		exitingReads, exitPeak, maxAge, chargedGroups, reconciledChargedGroups, refusedGroups, refusedChargedGroups, refusedPartialPeak, refusedHistoricalPeak, monotonicGroups)
	if exitingReads == 0 || exitPeak == 0 {
		t.Fatal("bounded native trial did not positively observe any true RSS-bearing transient; do not infer it from exit")
	}
	if chargedGroups+reconciledChargedGroups == 0 {
		t.Fatal("valid native transient reads observed, but no complete group sample positively charged exiting RSS; aggregate transition qualification remains unestablished")
	}
}

// A known held-zombie normal trial and a safe stopped trial are different
// receipts, not interchangeable successes. Stop waiting for fixture markers
// when the independently owned monitor has already stopped and reaped it.
func threeStateManagedNotice(t *testing.T, h *rootHandle, dir, name string, n threeStateNotice, deadline time.Time) bool {
	t.Helper()
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			if n2 := threeStateNoticeRead(t, dir, name, deadline); n2 != n {
				t.Fatalf("actual owner %s notice changed identities", name)
			}
			return true
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		select {
		case <-h.done:
			return false
		case <-time.After(time.Millisecond):
		}
	}
	t.Fatalf("managed fixture missing bounded phase %s", name)
	return false
}

func TestActualThreeStateManagedResourceBound(t *testing.T) {
	p := threeStateProfile(t, "held")
	owner, h := startControlledGroup(t, p, nil)
	deadline := time.Now().Add(threeStateFixtureLimit)
	n := threeStateNoticeRead(t, p.Directory, "anchor-ready", deadline)
	if n.Anchor != h.pid {
		t.Fatal("managed fixture anchor not bound to holder")
	}
	_, sum, largest := threeStateLive(t, n)
	time.Sleep(65 * time.Millisecond)
	if err := threeStateMark(filepath.Join(p.Directory, "exit-release")); err != nil {
		t.Fatal(err)
	}
	observedExit := threeStateManagedNotice(t, h, p.Directory, "owned-exited", n, deadline)
	observedReap := false
	if observedExit {
		// More than two nominal monitor periods with both owned zombies
		// held, unless the separately owned monitor refuses unknown state.
		time.Sleep(65 * time.Millisecond)
		if err := threeStateMark(filepath.Join(p.Directory, "reap-release")); err != nil {
			t.Fatal(err)
		}
		observedReap = threeStateManagedNotice(t, h, p.Directory, "owned-reaped", n, deadline)
		if observedReap {
			if err := threeStateMark(filepath.Join(p.Directory, "anchor-release")); err != nil {
				t.Fatal(err)
			}
		}
	}
	rep := await(t, h)
	requireComplete(t, rep)
	m := rep.Monitoring
	if rep.Pressure.Required || m.Samples == 0 || m.PeakRSSLiveMembers != 3 || m.PeakRSSBytes == 0 || m.PeakRSSBytes > p.MaxRSSBytes ||
		!slices.Contains(m.PeakRSSMemberIDs, n.Leaves[0]) || !slices.Contains(m.PeakRSSMemberIDs, n.Leaves[1]) {
		t.Fatalf("actual managed held live aggregate observation incomplete: %+v", rep)
	}
	if m.Known {
		if rep.ExitCode != 0 || rep.Reason != "exited" || m.UnknownSamples != 0 ||
			m.ZombieSamples == 0 || m.MaxInterval > runner.MaxMonitorInterval || !observedExit || !observedReap {
			t.Fatalf("claimed known held-zombie observation or owner reaps incomplete: %+v", rep)
		}
		t.Logf("KNOWN managed held-zombie normal fixture: samples=%d zombie samples=%d exiting samples=%d aggregate peak=%d max interval=%s",
			m.Samples, m.ZombieSamples, m.ExitingSamples, m.PeakRSSBytes, m.MaxInterval)
	} else {
		// Safety-control receipt only: a measured historical snapshot
		// isn't current RSS. No unknown sample permits owner reuse or
		// normal composition acceptance merely because cleanup succeeded.
		if m.UnknownSamples == 0 || rep.Reason == "exited" || rep.Reason == "" {
			t.Fatalf("unknown telemetry silently passed normal lifecycle: %+v", rep)
		}
		refuseReuse(t, owner)
		t.Logf("HOLD managed normal held-zombie resource qualification: unknown=%d reason=%s error=%s exiting samples=%d zombie samples=%d; complete independent cleanup and refusal only",
			m.UnknownSamples, rep.Reason, m.LastError, m.ExitingSamples, m.ZombieSamples)
	}

	// An independently calibrated bounded aggregate-only threshold is set
	// before the next fixture. This is not a physical-host pressure claim.
	cap := largest + (sum-largest)/2
	trial := threeStateProfile(t, "held")
	trial.MaxRSSBytes = cap
	boundedOwner, child := startControlledGroup(t, trial, nil)
	r := await(t, child)
	requireComplete(t, r)
	if r.Reason != "rss_bound" || r.Monitoring.PeakRSSBytes <= cap ||
		r.Monitoring.PeakRSSLargestMemberBytes >= cap || r.Monitoring.PeakRSSLiveMembers < 2 {
		t.Fatalf("measured aggregate-only cap refusal did not establish: cap=%d report=%+v", cap, r)
	}
	t.Logf("managed fresh cap=%d refused actual aggregate=%d largest-member=%d live=%d",
		cap, r.Monitoring.PeakRSSBytes, r.Monitoring.PeakRSSLargestMemberBytes, r.Monitoring.PeakRSSLiveMembers)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if h, err := boundedOwner.Start(ctx, "fixture"); err == nil || h != nil {
		t.Fatal("owner reused after observed aggregate cap breach")
	}
}
