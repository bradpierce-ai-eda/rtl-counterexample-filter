//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
)

// P1Receipt separates revised coverage from the historical Monitoring.Known.
// Neither a native capability nor a caller lease-release receipt.
type P1Receipt struct {
	NativePartialPeak    uint64 // positive subtotal, separate from complete aggregate
	Guard                resourceguard.State
	ObservedPhaseSamples uint64
	ActualSettled        uint64
}

type p1Broker struct {
	closedSlot    map[int]string
	anchorReserve uint64
	guard         *resourceguard.Guard
	phase         map[int]bool
	current       map[int]childObservation
	peaks         map[int]uint64
	reserves      map[int]uint64
	closed        map[int]string
	ownerPeak     uint64
	headroom      uint64
	receipt       P1Receipt
	localFault    map[int]bool
}

func newP1Broker(cap, headroom, anchorReserve uint64, cutoff time.Time) (*p1Broker, error) {
	if headroom == 0 || anchorReserve == 0 || anchorReserve >= cap || addRSS(headroom, anchorReserve) >= cap {
		return nil, errors.New("P1 requires trusted nonzero headroom below cap")
	}
	g, e := resourceguard.New(resourceguard.Config{LimitBytes: cap, Metric: resourceguard.MetricRSSBytes, Cutoff: cutoff})
	if e != nil {
		return nil, e
	}
	return &p1Broker{guard: g, headroom: headroom, anchorReserve: anchorReserve, localFault: map[int]bool{}, phase: map[int]bool{}, peaks: map[int]uint64{}, reserves: map[int]uint64{}, closed: map[int]string{}, closedSlot: map[int]string{}}, nil
}

func p1Token(id childIdentity) string {
	return fmt.Sprintf("%d/%d/%d.%06d", id.group, id.pid, id.sec, id.usec)
}

func (b *NativeBroker) publishP1() {
	if b.p1 == nil {
		return
	}
	b.p1.receipt.Guard = b.p1.guard.State()
	b.mu.Lock()
	b.p1Receipt = b.p1.receipt
	b.mu.Unlock()
}

func (b *NativeBroker) P1Receipt() (P1Receipt, bool) {
	if b == nil || b.p1 == nil {
		return P1Receipt{}, false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	o := b.p1Receipt
	o.Guard.Pending = append([]string(nil), o.Guard.Pending...)
	return o, true
}

func (b *NativeBroker) p1Budget() uint64 {
	p := b.p1
	// Actual active/pending profile envelopes plus shared and caller
	// measured historical positive charges; no equal worker split.
	budget := addRSS(p.headroom, addRSS(p.ownerPeak, max(p.anchorReserve, p.peaks[b.group])))
	for pid, charge := range p.reserves {
		budget = addRSS(budget, max(charge, p.peaks[pid]))
	}
	return budget
}

func (b *NativeBroker) p1Admit(slot string) error {
	e := b.p1.guard.CanAdmit(time.Now(), addRSS(b.p1Budget(), b.profiles[slot].MaxRSSBytes))
	b.publishP1()
	return e
}

func (b *NativeBroker) p1Observe(proof p1GroupProof, ownerRSS uint64, pressure resourceguard.PressureStatus, proofErr error) (bool, error) {
	p := b.p1
	defer b.publishP1()
	p.ownerPeak = max(p.ownerPeak, ownerRSS)
	total := addRSS(ownerRSS, max(proof.sample.rss, proof.sample.observedPartialRSS))
	if proofErr != nil || len(proof.sample.brokerTransitions) != 0 {
		p.receipt.NativePartialPeak = max(p.receipt.NativePartialPeak, total)
	}
	for pid, o := range proof.members {
		p.peaks[pid] = max(p.peaks[pid], o.rss)
	}
	if proofErr != nil {
		return false, p.guard.Fail(proofErr.Error())
	}
	p.phase = proof.phase
	p.current = proof.members
	coverage := resourceguard.Complete
	var transitions, settled []string
	if len(proof.sample.brokerTransitions) != 0 {
		coverage = resourceguard.TransitionIncomplete
		p.receipt.ObservedPhaseSamples++
		for _, pid := range proof.sample.brokerTransitions {
			transitions = append(transitions, p1Token(b.owned[pid]))
		}
	} else {
		for pid, token := range p.closed {
			if !b.p1ClosureReady(pid) {
				continue
			}
			for _, want := range p.guard.State().Pending {
				if token == want {
					settled = append(settled, token)
				}
			}
		}
	}
	e := p.guard.Observe(resourceguard.Observation{
		At: time.Now(), ProofElapsed: proof.elapsed, Coverage: coverage, ObservedBytes: total,
		BudgetBytes: max(b.p1Budget(), total), PressureNormal: pressure == resourceguard.PressureNormalStatus, PressureStatus: pressure,
		OwnershipExact: true, Transitions: transitions, Settled: settled,
	})
	if e != nil {
		return false, e
	}
	for pid, o := range proof.members {
		if o.exited {
			// Affirmative native terminal is not actual closure. Freeze
			// admission now, including while waiting for pipe EOF. Keep
			// exact birth token pending through actual Wait, verified
			// absence, validated supervisor report and fresh proof.
			if e = p.guard.HoldScope(p1Token(b.owned[pid])); e != nil {
				return false, e
			}
		}
		if cap, ok := p.reserves[pid]; ok && o.rss > cap {
			// A known local violation freezes new starts while the scoped
			// supervisor cancels this exact child. Existing work continues
			// only while the independent aggregate guard remains healthy.
			p.localFault[pid] = true
			if e = p.guard.HoldScope(p1Token(b.owned[pid])); e != nil {
				return false, e
			}
		}
	}
	if coverage == resourceguard.Complete && !p.guard.State().Frozen {
		// Charge all reserves through this fresh independently complete
		// observation; a subsequent complete sample may lower the charge.
		for pid := range p.closed {
			if !b.p1ClosureReady(pid) {
				continue
			}
			delete(p.closed, pid)
			delete(p.closedSlot, pid)
			delete(p.reserves, pid)
			delete(p.peaks, pid)
			delete(p.phase, pid)
			delete(p.localFault, pid)
			p.receipt.ActualSettled++
		}
	}
	return coverage == resourceguard.Complete, nil
}

func (b *NativeBroker) p1Fail(e error) {
	if b.p1 == nil || e == nil {
		return
	}
	_ = b.p1.guard.Fail(e.Error())
	b.publishP1()
}

// A final observation after actual owned anchor reap, independent absence,
// EOF and no residual owned member. Only the caller is still live.
func (b *NativeBroker) p1Final(pressureNormal bool) error {
	id := b.owned[b.group]
	if !id.valid() || len(b.owned) != 1 {
		return errors.New("P1 final anchor ownership unresolved")
	}
	start := time.Now()
	owner, e := b.ownerRSS()
	if e != nil {
		return e
	}
	if e = confirmGroupAbsent(b.group); e != nil {
		return e
	}
	b.p1.closed[b.group] = p1Token(id)
	proof := p1GroupProof{phase: map[int]bool{}, members: map[int]childObservation{}, elapsed: time.Since(start)}
	pressure := resourceguard.PressureUnknownStatus
	if pressureNormal {
		pressure = resourceguard.PressureNormalStatus
	}
	complete, e := b.p1Observe(proof, owner, pressure, nil)
	if e != nil {
		return e
	}
	if !complete || b.p1.guard.State().Frozen {
		return errors.New("P1 final receipt still incomplete")
	}
	return nil
}

func signalP1Child(id childIdentity, held bool, sig syscall.Signal, ctx context.Context) childSignalObservation {
	var r childSignalObservation
	start := time.Now()
	if !id.valid() {
		r.sampleErr = errors.New("P1 signal invalid identity")
		return r
	}
	ex, e := observeExit(id.pid)
	if e != nil || held && !ex {
		r.sampleErr = errors.Join(e, errors.New("P1 signal custody/held contradiction"))
		return r
	}
	n, e := readGroupSysctl(id.pid)
	if e != nil {
		r.sampleErr = e
		return r
	}
	if _, e = exactChildIdentity(n, id.pid, id.group, &id); e != nil {
		r.sampleErr = e
		return r
	}
	if ex {
		if n.state != groupZombieState {
			r.sampleErr = errors.New("P1 signal terminal not independently corroborated")
			return r
		}
		r.sample.exited = true
		return r
	}
	if n.state == groupZombieState {
		r.sampleErr = errors.New("P1 signal terminal not positively owned")
		return r
	}
	if time.Since(start) >= maxDisappearanceWait || ctx.Err() != nil {
		r.sampleErr = errors.New("P1 signal original proof cutoff")
		return r
	}
	r.signalErr = syscall.Kill(id.pid, sig)
	if errors.Is(r.signalErr, syscall.ESRCH) {
		if ex, e = observeExit(id.pid); e == nil && ex {
			r.signalErr = nil
			r.sample.exited = true
		} else if e != nil {
			r.signalErr = errors.Join(r.signalErr, e)
		}
	}
	return r
}

// Before any native anchor creation: actual caller identity, positive
// current RSS and prospective trusted reserve + headroom.
func (b *NativeBroker) p1Prelaunch() error {
	p := b.p1
	defer b.publishP1()
	start := time.Now()
	pid := os.Getpid()
	group, e := syscall.Getpgid(pid)
	if e != nil {
		return p.guard.Fail(e.Error())
	}
	task, e := readGroupTask(pid)
	if e != nil {
		return p.guard.Fail(e.Error())
	}
	n, e := readGroupSysctl(pid)
	if e != nil {
		return p.guard.Fail(e.Error())
	}
	if !validGroupIdentity(n, pid, group) || !validGroupIdentity(task.id, pid, group) ||
		!sameGroupBirth(n, task.id) || n.state == groupZombieState || task.id.state == groupZombieState ||
		n.inexit || task.id.inexit || task.rss == 0 {
		return p.guard.Fail("P1 prelaunch caller identity/RSS unavailable")
	}
	b.owner = n
	p.ownerPeak = task.rss
	return p.guard.Observe(resourceguard.Observation{
		At: time.Now(), ProofElapsed: time.Since(start), Coverage: resourceguard.Complete,
		ObservedBytes: task.rss, BudgetBytes: b.p1Budget(), PressureNormal: true,
		PressureStatus: resourceguard.PressureNormalStatus, OwnershipExact: true,
	})
}

// Immediately retain positive birth RSS, even if the subsequent census
// cannot measure the child. This charge is not a complete current sample.
func (b *NativeBroker) p1BindCharge(pid int, rss uint64) error {
	p := b.p1
	defer b.publishP1()
	p.peaks[pid] = max(p.peaks[pid], rss)
	p.receipt.NativePartialPeak = max(p.receipt.NativePartialPeak, rss)
	if cap, ok := p.reserves[pid]; ok && rss > cap {
		p.localFault[pid] = true
		id := b.owned[pid]
		if !id.valid() {
			return p.guard.Fail("P1 birth limit exceeded with unresolved identity")
		}
		if e := p.guard.HoldScope(p1Token(id)); e != nil {
			return e
		}
	}
	if b.p1Budget() > p.guard.State().LimitBytes {
		return p.guard.Fail("P1 measured birth exceeds conservative aggregate commitments")
	}
	return nil
}

// Actual Wait/absence is insufficient until the scoped supervisor has
// closed both pipe reader FDs and validated its final report under mu.
func (b *NativeBroker) p1ClosureReady(pid int) bool {
	if pid == b.group {
		return true
	} // only inserted after actual final root Wait and EOF
	slot, ok := b.p1.closedSlot[pid]
	b.mu.Lock()
	defer b.mu.Unlock()
	return ok && b.finished[slot] && !b.unsafe
}
