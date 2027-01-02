//go:build darwin && arm64 && cgo

package darwin

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// P1 uses one native task measurement per member, bracketed by the actual
// unreaped owner's waitid and independent complete before/after rosters.
// The actor excludes launch/reap throughout. No retry or exit event fills a
// missing reading. Only explicit task absence and affirmative native exit
// phase of the exact registered member can produce incomplete coverage.
type p1BrokerReads struct {
	list   func(int) ([]int, error)
	census func(int) (map[int]nativeGroupIdentity, error)
	wait   func(int) (bool, error)
	task   func(int) (nativeGroupTask, error)
	now    func() time.Time
}

func nativeP1BrokerReads() p1BrokerReads {
	return p1BrokerReads{list: groupIDs, census: readGroupCensus, wait: observeExit, task: readGroupTask, now: time.Now}
}

type p1GroupProof struct {
	sample  groupSample
	members map[int]childObservation
	phase   map[int]bool // monotone exact-birth exit-in-progress facts
	elapsed time.Duration
}

func observeP1Group(anchor int, owned map[int]childIdentity, phase map[int]bool, held map[int]bool, reads p1BrokerReads) (r p1GroupProof, err error) {
	if reads.list == nil || reads.census == nil || reads.wait == nil || reads.task == nil || reads.now == nil {
		return r, errors.New("P1 native sources unavailable")
	}
	start := reads.now()
	defer func() {
		r.elapsed = reads.now().Sub(start)
		if r.elapsed < 0 || r.elapsed > maxDisappearanceWait {
			err = errors.Join(err, errors.New("P1 bounded native proof elapsed"))
		}
		if err != nil {
			r.sample.observedPartialRSS = max(r.sample.observedPartialRSS, r.sample.rss)
			r.sample.brokerTransitions = nil
			r.sample.brokerTerminals = nil
			r.sample.brokerHeld = nil
		}
	}()
	check := func() error {
		if d := reads.now().Sub(start); d < 0 || d >= maxDisappearanceWait {
			return errors.New("P1 identity bracket deadline")
		}
		return nil
	}
	ids := make([]int, 0, len(owned))
	for pid, id := range owned {
		if !id.valid() || id.pid != pid || id.group != anchor {
			return r, errors.New("P1 invalid registered identity")
		}
		ids = append(ids, pid)
	}
	sort.Ints(ids)
	if !stableGroupSet(anchor, 0, ids, ids) {
		return r, errors.New("P1 unanchored registry")
	}
	r.sample.ids = ids
	r.members = make(map[int]childObservation, len(ids))
	r.phase = make(map[int]bool, len(ids))
	snapshot := func() (map[int]nativeGroupIdentity, error) {
		if e := check(); e != nil {
			return nil, e
		}
		list, e := reads.list(anchor)
		if e != nil {
			return nil, e
		}
		if !stableGroupSet(anchor, 0, ids, list) {
			return nil, errors.New("P1 independent libproc roster mismatch")
		}
		if e = check(); e != nil {
			return nil, e
		}
		c, e := reads.census(anchor)
		if e != nil {
			return nil, e
		}
		if len(c) != len(ids) {
			return nil, errors.New("P1 independent native census cardinality")
		}
		for _, pid := range ids {
			id := owned[pid]
			n, ok := c[pid]
			if !ok || !validGroupIdentity(n, pid, anchor) || n.birth != (memberBirth{sec: id.sec, usec: id.usec}) {
				return nil, fmt.Errorf("P1 census exact identity mismatch pid=%d", pid)
			}
			if (phase[pid] || r.phase[pid]) && !n.inexit && n.state != groupZombieState || held[pid] && n.state != groupZombieState {
				return nil, fmt.Errorf("P1 census phase reversal/held contradiction pid=%d", pid)
			}
			r.phase[pid] = r.phase[pid] || phase[pid] || n.inexit || n.state == groupZombieState
		}
		return c, check()
	}
	before, e := snapshot()
	if e != nil {
		return r, e
	}
	absent := make(map[int]bool, len(ids))
	for _, pid := range ids {
		if e = check(); e != nil {
			return r, e
		}
		ex, e := reads.wait(pid)
		if e != nil {
			return r, e
		}
		if (before[pid].state == groupZombieState || held[pid]) && !ex {
			return r, fmt.Errorf("P1 owner contradicts affirmative terminal pid=%d", pid)
		}
		o := childObservation{exited: ex}
		if !ex {
			if e = check(); e != nil {
				return r, e
			}
			task, te := reads.task(pid)
			if errors.Is(te, errGroupNativeAbsent) {
				absent[pid] = true
			} else if te != nil {
				return r, te
			} else {
				id := owned[pid]
				if _, e = exactChildIdentity(task.id, pid, anchor, &id); e != nil {
					return r, e
				}
				if r.phase[pid] && !task.id.inexit && task.id.state != groupZombieState {
					return r, fmt.Errorf("P1 task phase contradiction pid=%d", pid)
				}
				r.phase[pid] = r.phase[pid] || task.id.inexit || task.id.state == groupZombieState
				if task.id.state == groupZombieState || task.rss == 0 {
					return r, fmt.Errorf("P1 invalid task RSS pid=%d", pid)
				}
				o.rss = task.rss
				if e = addSampledMember(&r.sample, anchor, pid, sampledMember{birth: memberBirth{sec: id.sec, usec: id.usec}, rss: o.rss}); e != nil {
					return r, e
				}
			}
			if e = check(); e != nil {
				return r, e
			}
			o.exited, e = reads.wait(pid)
			if e != nil {
				return r, e
			}
		}
		r.members[pid] = o
	}
	after, e := snapshot()
	if e != nil {
		return r, e
	}
	for _, pid := range ids {
		o := r.members[pid]
		id := owned[pid]
		n := after[pid]
		if o.exited {
			if n.state != groupZombieState {
				return r, fmt.Errorf("P1 owner terminal not independently corroborated pid=%d", pid)
			}
			r.sample.brokerHeld = append(r.sample.brokerHeld, pid)
			if o.rss == 0 {
				if e = addSampledMember(&r.sample, anchor, pid, sampledMember{birth: memberBirth{sec: id.sec, usec: id.usec}, zombie: true, independent: true}); e != nil {
					return r, e
				}
				r.sample.brokerTerminals = append(r.sample.brokerTerminals, pid)
			}
		} else if absent[pid] {
			if !n.inexit {
				return r, fmt.Errorf("P1 task absence without affirmative independent P_WEXIT pid=%d", pid)
			}
			// Still not owner-terminal. The omitted RSS is neither zero nor
			// part of a complete aggregate. Preserve explicit missing member.
			o.transition = true
			r.members[pid] = o
			r.sample.live++
			r.sample.brokerTransitions = append(r.sample.brokerTransitions, pid)
			r.sample.observedPartialRSS = max(r.sample.observedPartialRSS, r.sample.rss)
		} else if o.rss == 0 {
			return r, fmt.Errorf("P1 nonterminal without measurement or qualified phase pid=%d", pid)
		}
	}
	return r, check()
}
