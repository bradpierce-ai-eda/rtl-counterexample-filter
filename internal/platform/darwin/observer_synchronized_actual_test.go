//go:build darwin && arm64 && cgo

package darwin

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

const threeStateReleaseFD = 3

// A private inherited anonymous pipe passes only from the controller
// through the direct anchor to A. Darwin Go disables file deadlines
// on named FIFOs, so use a pollable anonymous pipe instead.
// A publishes readiness before blocking; a read deadline bounds cleanup.
type threeStateReleaseGate struct {
	file     *os.File
	reader   *os.File
	released bool
}

func newThreeStateReleaseGate(t *testing.T) *threeStateReleaseGate {
	t.Helper()
	r, f, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	g := &threeStateReleaseGate{file: f, reader: r}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
		if g.reader != nil {
			if err := g.reader.Close(); err != nil {
				t.Error(err)
			}
		}
	})
	if err := f.SetWriteDeadline(time.Now().Add(threeStateFixtureLimit)); err != nil {
		t.Fatalf("deadline-bound private release writer unavailable: %v", err)
	}
	return g
}

func (g *threeStateReleaseGate) release() error {
	if g.released {
		return nil
	}
	n, err := g.file.Write([]byte{1})
	if err != nil {
		return err
	}
	if n != 1 {
		return io.ErrShortWrite
	}
	g.released = true
	return nil
}

func threeStateAwaitReleaseByte(t *testing.T, deadline time.Time) {
	t.Helper()
	// os/exec may make inherited files blocking via File.Fd; restore
	// nonblocking mode before attaching the deadline-aware poller.
	if err := syscall.SetNonblock(threeStateReleaseFD, true); err != nil {
		t.Fatal(err)
	}
	f := os.NewFile(threeStateReleaseFD, "owned-release-read")
	if f == nil {
		t.Fatal("inherited private release reader unavailable")
	}
	defer f.Close()
	if err := f.SetReadDeadline(deadline); err != nil {
		t.Fatalf("deadline-bound private release reader unavailable: %v", err)
	}
	if err := threeStateMark("leaf-a-ready"); err != nil {
		t.Fatal(err)
	}
	var b [1]byte
	if _, err := io.ReadFull(f, b[:]); err != nil || b[0] != 1 {
		t.Fatalf("invalid or missing private release byte: %d %v", b[0], err)
	}
}

// A distinct fixed acquisition experiment, not a replay of the polling
// fixture. The actual identity, RSS, removal, and cleanup assertions
// remain. A missed kernel interval still fails affirmative scope. Gate
// and owner notices never substitute for positive native state.
func TestActualIndependentSynchronizedHistoricalThenRemoval(t *testing.T) {
	const trials, maxStateReads = 4, 128
	historical, missed := 0, 0
	for run := range trials {
		t.Run(fmt.Sprint(run+1), func(t *testing.T) {
			f := startThreeStateOwned(t, "held-split-synchronized")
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
			// B's release and direct owner WNOWAIT precede A's byte.
			f.mark(t, "exit-release")
			f.notice(t, "owned-exited-b")
			bHeld, err := observeGroupMember(b, f.n.Anchor)
			if err != nil || !bHeld.zombie || !bHeld.independent || bHeld.birth != live[b].member.birth {
				t.Fatalf("separately held B lacks exact native zombie proof: %+v %v", bHeld, err)
			}
			var releasedAt, lastRead time.Time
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
				releasedAt = time.Now()
				if err := f.gate.release(); err != nil {
					t.Fatal(err)
				}
				// This bounded acquisition series belongs only to the
				// actual fixture; the production proof still sees one
				// returned observation and has no additional retries.
				for range maxStateReads {
					o, err := observeGroupMember(a, f.n.Anchor)
					reads++
					lastRead = time.Now()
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
				t.Logf("actual historical then removal: measured RSS=%d stamp=%d age=%s; mixed historical subtotal=%d prior partial=%d fresh current=%d reads=%d advisory event=%v synchronized acquisition span=%s",
					captured.rss, captured.exitStamp, captured.exitAge, s.priorExitMixedRSS, s.observedPartialRSS, s.rss, reads, s.eventObserved, lastRead.Sub(releasedAt))
			} else {
				missed++
				t.Logf("actual historical interval MISSED in bounded read series (reads=%d); qualified only actual held zombie then removal: current=%d synchronized acquisition span=%s", reads, s.rss, lastRead.Sub(releasedAt))
			}
			f.mark(t, "reap-release")
			f.finish(t)
		})
	}
	t.Logf("fixed synchronized native historical-then-removal trial opportunities=%d, affirmative measured historical before reaping=%d, missed interval=%d", trials, historical, missed)
	if historical == 0 {
		t.Fatal("no affirmative synchronized actual historical-then-removal coverage in the fixed trial set")
	}
}
