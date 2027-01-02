//go:build darwin && arm64 && cgo

package darwin

import (
	"errors"
	"fmt"
	"syscall"
	"time"
)

// One fixed ordered proof, not retries. Three paired censuses and two
// complete fresh survivor passes. The anchor remains unreaped. All losses
// require individually established birth/exit facts and twice-confirmed
// positive dual absence before/after the final complete survivor pass.
func proveMonotonicGroup(anchor int, anchorExit bool, first groupSample, previous map[int]sampledMember, hint *groupRemovalHint,
	list func() ([]int, error), observe func(int) (sampledMember, error), census func() (map[int]nativeGroupIdentity, error),
	absent func(int) error, now func() time.Time, watch *groupExitWatch) (groupSample, error) {
	deadline := now().Add(maxDisappearanceWait)
	passes := []groupSample{first}
	eventObserved := false
	fail := func(err error) (groupSample, error) {
		s := incompleteGroupSample(passes...)
		s.eventObserved = eventObserved
		return s, fmt.Errorf("independent monotonic group proof: %w", err)
	}
	timeOK := func() bool { return now().Before(deadline) }
	if census == nil || absent == nil || !stableGroupSet(anchor, 0, first.ids, first.ids) || !timeOK() {
		return fail(errors.New("invalid initial group or expired lifecycle budget"))
	}
	births := make(map[int]memberBirth)
	candidates := make(map[int]memberBirth)
	terminal := make(map[int]bool)
	zombieSeen := make(map[int]bool)
	mustRemove := make(map[int]bool)
	dualAbsent := make(map[int]bool)
	censusExitSeen := make(map[int]bool)
	exiting := make(map[int]memberBirth)
	for _, pid := range first.ids {
		if o, ok := previous[pid]; ok {
			if err := validateSampledMember(o); err != nil {
				return fail(err)
			}
			births[pid] = o.birth
			terminal[pid] = o.zombie || o.exiting
			zombieSeen[pid] = o.zombie
			if pid != anchor && o.independent && terminal[pid] {
				candidates[pid] = o.birth
				if o.exiting {
					exiting[pid] = o.birth
				}
			}
		}
	}
	roster := first.ids
	contains := func(ids []int, pid int) bool {
		for _, n := range ids {
			if n == pid {
				return true
			}
		}
		return false
	}
	bind := func(pid int, birth memberBirth) error {
		if b, ok := births[pid]; ok && b != birth {
			return errors.New("census survivor birth changed")
		}
		births[pid] = birth
		return nil
	}
	acceptHint := func(h *groupRemovalHint) error {
		id := h.id
		if id.pid == anchor || !contains(roster, id.pid) || !validGroupIdentity(id, id.pid, anchor) ||
			(id.state != groupZombieState && !id.inexit) || zombieSeen[id.pid] && (id.state != groupZombieState || h.stillListed) {
			return errors.New("invalid typed lifecycle hint")
		}
		if err := bind(id.pid, id.birth); err != nil {
			return err
		}
		candidates[id.pid] = id.birth
		terminal[id.pid] = true
		zombieSeen[id.pid] = id.state == groupZombieState
		mustRemove[id.pid] = !h.stillListed
		return nil
	}
	if hint != nil {
		if err := acceptHint(hint); err != nil {
			return fail(err)
		}
	}
	// Advisory only. Never authority for identity, absence, RSS or cleanup.
	if watch != nil && len(exiting) != 0 {
		wait := min(2*time.Millisecond, deadline.Sub(now()))
		if wait > 0 {
			eventObserved = watch.await(exiting, wait)
		}
	}
	removed := make([]int, 0, len(candidates))
	// Both numeric rosters are sequential observations of a contracting set.
	// No additions, resurrections, or unsupported omissions. An individual
	// positive exit fact PLUS both per-PID sources must substantiate a loss.
	// The last census must not introduce a new loss after the final pass.
	snapshot := func(allowLoss bool) (map[int]nativeGroupIdentity, error) {
		if !timeOK() {
			return nil, errors.New("lifecycle budget expired")
		}
		ids, err := list()
		if err != nil {
			return nil, err
		}
		if !timeOK() || !stableGroupSet(anchor, 0, ids, ids) {
			return nil, errors.New("invalid fresh libproc roster")
		}
		for _, pid := range ids {
			if !contains(roster, pid) || dualAbsent[pid] {
				return nil, errors.New("new or reappearing group member")
			}
		}
		c, err := census()
		if err != nil {
			return nil, err
		}
		if !timeOK() {
			return nil, errors.New("lifecycle budget expired")
		}
		for pid, id := range c {
			if !contains(ids, pid) || !validGroupIdentity(id, pid, anchor) {
				return nil, errors.New("census identity mismatch or reappearing member")
			}
			if err := bind(pid, id.birth); err != nil {
				return nil, err
			}
			// Census zombie alone is not independently established removal
			// eligibility and cannot authorize zero RSS.
			if zombieSeen[pid] && id.state != groupZombieState ||
				(terminal[pid] || censusExitSeen[pid]) && id.state != groupZombieState && !id.inexit {
				return nil, errors.New("census contradicts established exit transition")
			}
			if id.inexit {
				censusExitSeen[pid] = true
			}
			if id.state == groupZombieState {
				terminal[pid], zombieSeen[pid] = true, true
			}
			if mustRemove[pid] {
				return nil, errors.New("one-source absence hint remains listed")
			}
		}
		if _, ok := c[anchor]; !ok || anchorExit && c[anchor].state != groupZombieState {
			return nil, errors.New("independent census contradicts owned anchor")
		}
		next := make([]int, 0, len(c))
		for _, pid := range roster {
			if _, ok := c[pid]; ok {
				next = append(next, pid)
				continue
			}
			b, eligible := candidates[pid]
			if !allowLoss || !eligible || pid == anchor || births[pid] != b {
				return nil, errors.New("membership loss not an individually established transition")
			}
			if !timeOK() {
				return nil, errors.New("lifecycle budget expired")
			}
			if err := absent(pid); err != nil {
				return nil, err
			}
			removed = append(removed, pid)
		}
		roster = next
		return c, nil
	}
	baseline, err := snapshot(true)
	if err != nil {
		return fail(err)
	}
	// A first pass may encounter a further individually established exit.
	// It must then disappear in the middle census, not survive unmeasured.
	// The last pass must be complete with current evidence.
	fresh := map[int]sampledMember{}
	var currentStates map[int]sampledMember
	for pass := 0; pass < 2; pass++ {
		p := groupSample{ids: append([]int(nil), roster...)}
		measured := make(map[int]sampledMember)
		for _, pid := range roster {
			if !timeOK() {
				passes = append(passes, p)
				return fail(errors.New("lifecycle budget expired"))
			}
			if pid == anchor && anchorExit {
				p.anchorExited = true
				continue
			}
			o, e := observe(pid)
			if e != nil {
				var h *groupRemovalHint
				if pass == 0 && pid != anchor {
					if errors.As(e, &h) && h.id.pid == pid {
						if err := acceptHint(h); err == nil {
							continue
						}
					}
					if _, eligible := candidates[pid]; eligible && errors.Is(e, syscall.ESRCH) {
						// Dual absence cannot later be observed present.
						mustRemove[pid] = true
						dualAbsent[pid] = true
						continue
					}
				}
				passes = append(passes, p)
				return fail(e)
			}
			if e = addSampledMember(&p, anchor, pid, o); e != nil {
				passes = append(passes, p)
				return fail(e)
			}
			if old, ok := previous[pid]; ok && old.exiting && o.exiting && !sameMemberEvidence(old, o) {
				passes = append(passes, p)
				return fail(fmt.Errorf("immutable historical evidence changed pid=%d", pid))
			}
			if o.birth != baseline[pid].birth || (terminal[pid] && !o.zombie && !o.exiting) ||
				(o.zombie && !o.independent) || (pass == 1 && o.exiting) ||
				(zombieSeen[pid] && !o.zombie) {
				passes = append(passes, p)
				return fail(errors.New("survivor current RSS/state unavailable or census mismatch"))
			}
			if old, ok := fresh[pid]; pass == 1 && (!ok || old.birth != o.birth || old.zombie && !o.zombie || old.exiting && !o.zombie) {
				passes = append(passes, p)
				return fail(errors.New("fresh survivor evidence changed"))
			}
			if o.zombie || o.exiting {
				terminal[pid] = true
				if o.zombie {
					zombieSeen[pid] = true
				}
				if pid != anchor && o.independent {
					candidates[pid] = o.birth
				}
			}
			measured[pid] = o
		}
		passes = append(passes, p)
		baseline, err = snapshot(pass == 0)
		if err != nil {
			return fail(err)
		}
		for _, pid := range roster {
			if pid == anchor && anchorExit {
				continue
			}
			o, ok := measured[pid]
			if pass == 0 && (!ok || o.exiting) {
				// A distinct terminal-certification step, only triggered
				// by a NEW positive middle-census zombie of an individually
				// established exiting birth. It completes the first fresh
				// pass; the existing second fresh pass independently
				// confirms that terminal identity again. Not a retry of
				// an unavailable measurement or a historical RSS waiver.
				id := baseline[pid]
				b, eligible := candidates[pid]
				if !eligible || b != id.birth || id.state != groupZombieState || mustRemove[pid] || !timeOK() {
					return fail(fmt.Errorf("first pass terminal not established pid=%d measured=%t historical=%t census_state=%d", pid, ok, o.exiting, id.state))
				}
				z, e := observe(pid)
				if e != nil {
					return fail(fmt.Errorf("middle terminal certificate pid=%d: %w", pid, e))
				}
				positive := groupSample{}
				if e = addSampledMember(&positive, anchor, pid, z); e != nil {
					recordIncompletePass(&passes[1], positive)
					return fail(e)
				}
				recordIncompletePass(&passes[1], positive)
				if z.birth != id.birth || !z.zombie || !z.independent || !timeOK() {
					return fail(fmt.Errorf("middle terminal certificate contradicted pid=%d", pid))
				}
				measured[pid] = z
				continue
			}
			if !ok || o.exiting {
				return fail(fmt.Errorf("fresh survivor lacks current measurement pass=%d pid=%d measured=%t historical=%t", pass+1, pid, ok, o.exiting))
			}
			// If the final census first sees a same-birth zombie
			// AFTER both positive live task measurements, preserve the
			// full live RSS and live count. No terminal/cleanup credit;
			// only a future independent observation can classify it.
			if pass == 1 && o.zombie && baseline[pid].state != groupZombieState {
				return fail(fmt.Errorf("final census contradicts zombie pid=%d", pid))
			}
		}
		if pass == 0 {
			fresh = measured
		} else {
			currentStates = measured
		}
	}
	for _, pid := range removed {
		if !timeOK() {
			return fail(errors.New("lifecycle budget expired"))
		}
		if err := absent(pid); err != nil {
			return fail(err)
		}
	}
	if !timeOK() {
		return fail(errors.New("lifecycle budget expired"))
	}
	// Second pass is complete and latest. Earlier full/partial samples
	// remain separate observed charges, not a mixed-time current RSS.
	chosenIndex := 2
	chosen := passes[chosenIndex]
	if len(passes[1].ids) == len(chosen.ids) && passes[1].live == chosen.live &&
		passes[1].zombies == chosen.zombies && passes[1].exiting == 0 && passes[1].rss > chosen.rss {
		chosenIndex = 1
		chosen = passes[chosenIndex]
	}
	for i, p := range passes {
		if i != chosenIndex {
			recordIncompletePass(&chosen, p)
		}
	}
	chosen.monotonicProof = true
	chosen.monotonicRemoved = len(removed)
	chosen.eventObserved = eventObserved
	if watch != nil {
		watch.arm(currentStates)
	}
	return chosen, nil
}
