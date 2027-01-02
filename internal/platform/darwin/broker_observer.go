//go:build darwin && arm64 && cgo

package darwin

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// brokerGroupReads separates a fixed native proof from the deterministic
// negative test seam. No retry, event hint, historical RSS or receipt is
// permitted in this direct-owner proof.
type brokerGroupReads struct {
	list   func(int) ([]int, error)
	census func(int) (map[int]nativeGroupIdentity, error)
	owner  func(childIdentity) (childObservation, error)
	now    func() time.Time
}

// sampleBrokerGroup requires immutable identities of all unreaped members
// actually created by the caller. The caller excludes launch/reap for the
// entire observation. Its registered direct children are NOT the census:
// every roster must independently match the registry, so an unexpected
// descendant, missing child or reused numeric identity fails closed.
func sampleBrokerGroup(anchor int, owned map[int]childIdentity) (groupSample, error) {
	return sampleBrokerGroupWith(anchor, owned, brokerGroupReads{
		list: groupIDs, census: readGroupCensus, owner: sampleOwnedChild, now: time.Now,
	})
}

func sampleBrokerGroupWith(anchor int, owned map[int]childIdentity, reads brokerGroupReads) (groupSample, error) {
	if reads.list == nil || reads.census == nil || reads.owner == nil || reads.now == nil {
		return groupSample{}, errors.New("broker observation sources unavailable")
	}
	deadline := reads.now().Add(maxDisappearanceWait)
	ids := make([]int, 0, len(owned))
	for pid, id := range owned {
		if !id.valid() || id.pid != pid || id.group != anchor {
			return groupSample{}, errors.New("invalid broker registry identity")
		}
		ids = append(ids, pid)
	}
	sort.Ints(ids)
	if !stableGroupSet(anchor, 0, ids, ids) {
		return groupSample{}, errors.New("invalid or unanchored broker registry")
	}
	var passes []groupSample
	fail := func(err error) (groupSample, error) {
		return incompleteGroupSample(passes...), fmt.Errorf("broker group proof: %w", err)
	}
	timeOK := func() bool { return reads.now().Before(deadline) }
	// These facts only progress within this bracket. In particular,
	// an independent census's exit-in-progress flag is not terminal.
	censusZombie := make(map[int]bool, len(ids))
	censusInExit := make(map[int]bool, len(ids))
	ownerExited := make(map[int]bool, len(ids))

	snapshot := func() error {
		if !timeOK() {
			return errors.New("lifecycle budget expired")
		}
		got, err := reads.list(anchor)
		if err != nil {
			return err
		}
		if !timeOK() || !stableGroupSet(anchor, 0, ids, got) {
			return errors.New("libproc roster does not match unreaped owned group or budget expired")
		}
		census, err := reads.census(anchor)
		if err != nil {
			return err
		}
		if !timeOK() || len(census) != len(ids) {
			return errors.New("independent census cardinality mismatch or budget expired")
		}
		for _, pid := range ids {
			native, ok := census[pid]
			expected := owned[pid]
			if !ok || !validGroupIdentity(native, pid, anchor) ||
				native.birth != (memberBirth{sec: expected.sec, usec: expected.usec}) {
				return fmt.Errorf("independent census identity mismatch pid=%d", pid)
			}
			zombie := native.state == groupZombieState
			if (censusZombie[pid] || ownerExited[pid]) && !zombie ||
				censusInExit[pid] && !native.inexit && !zombie {
				return fmt.Errorf("independent census contradicts prior exit lifecycle pid=%d", pid)
			}
			censusZombie[pid] = censusZombie[pid] || zombie
			censusInExit[pid] = censusInExit[pid] || native.inexit || zombie
		}
		return nil
	}

	// Exactly three paired rosters and two fresh survivor passes within the
	// existing 5ms disappearance envelope. Every positive owner terminal
	// fact is constrained by the following exact-birth independent census.
	if err := snapshot(); err != nil {
		return fail(err)
	}
	for pass := 0; pass < 2; pass++ {
		p := groupSample{ids: append([]int(nil), ids...)}
		// Retain a positive task read even if its trailing native owner
		// check or an independent census subsequently fails.
		for _, pid := range ids {
			if !timeOK() {
				passes = append(passes, p)
				return fail(errors.New("lifecycle budget expired"))
			}
			id := owned[pid]
			obs, err := reads.owner(id)
			if obs.rss != 0 {
				e := addSampledMember(&p, anchor, pid, sampledMember{
					birth: memberBirth{sec: id.sec, usec: id.usec},
					rss:   obs.rss,
				})
				if e != nil {
					passes = append(passes, p)
					return fail(e)
				}
			}
			if err != nil {
				passes = append(passes, p)
				return fail(&memberSampleError{pid: pid, err: err})
			}
			if !timeOK() {
				passes = append(passes, p)
				return fail(errors.New("lifecycle budget expired"))
			}
			if (censusZombie[pid] || ownerExited[pid]) && (!obs.exited || obs.rss != 0) ||
				obs.reconciled && (!obs.exited || obs.rss != 0) {
				passes = append(passes, p)
				return fail(fmt.Errorf("owner contradicts prior terminal fact or invalid reconciliation pid=%d", pid))
			}
			if !obs.exited && obs.rss == 0 {
				passes = append(passes, p)
				return fail(fmt.Errorf("unmeasured nonterminal owned member pid=%d", pid))
			}
			if obs.exited {
				ownerExited[pid] = true
				// A task read that preceded positive WNOWAIT is a
				// measured live subtotal, never a zero-RSS terminal
				// observation. Only an independently corroborated
				// owner pass with no live read can count terminal.
				if obs.rss == 0 {
					if err := addSampledMember(&p, anchor, pid, sampledMember{
						birth:  memberBirth{sec: id.sec, usec: id.usec},
						zombie: true, independent: true,
					}); err != nil {
						passes = append(passes, p)
						return fail(err)
					}
					p.brokerTerminals = append(p.brokerTerminals, pid)
				}
			}
		}
		passes = append(passes, p)
		if err := snapshot(); err != nil {
			return fail(err)
		}
	}
	result := passes[1]
	for _, pid := range ids {
		if ownerExited[pid] {
			result.brokerHeld = append(result.brokerHeld, pid)
		}
	}
	// The earlier measured positive RSS remains charged through its own
	// maximum even when the final pass resolves a measured child terminal.
	recordIncompletePass(&result, passes[0])
	return result, nil
}
