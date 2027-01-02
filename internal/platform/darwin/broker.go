//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/lifecycle"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// NativeBroker is an outer-parent receiving component. Public authority is
// a one-use configured slot and returned scoped handle. Native operations
// execute exclusively in RootRunner's supervisor actor.
type NativeBroker struct {
	profiles       map[string]runner.Profile
	deadline       time.Time
	requests       chan brokerRequest
	done           chan struct{}
	group          int
	owner          nativeGroupIdentity
	mu             sync.Mutex // logical bookkeeping only
	closed, unsafe bool
	fault          string
	used, finished map[string]bool
	// Actor-owned state.
	children         map[string]brokerEntry
	owned            map[int]childIdentity
	held             map[int]bool
	launched, reaped uint64
	priorScopeRSS    uint64
	p1               *p1Broker // nil is historical S1n policy
	p1Receipt        P1Receipt // protected by mu
}
type brokerEntry struct {
	cmd *exec.Cmd
	id  childIdentity
}
type brokerLaunchResult struct {
	started     bool
	id          childIdentity
	observation childObservation
	birthErr    error
	birthWall   time.Duration
	launchErr   error
}
type brokerOperation uint8

const (
	brokerLaunchOp brokerOperation = iota + 1
	brokerSampleOp
	brokerSignalOp
	brokerReapOp
	brokerHoldOp
)

type brokerRequest struct {
	ctx   context.Context
	slot  string
	cmd   *exec.Cmd
	id    childIdentity
	sig   syscall.Signal
	op    brokerOperation
	reply chan brokerResult
}
type brokerResult struct {
	launch brokerLaunchResult
	sample childObservation
	signal childSignalObservation
	err    error
}

func newNativeBroker(ctx context.Context, slots map[string]runner.Profile, cap uint64) (*NativeBroker, error) {
	return newNativeBrokerPolicy(ctx, slots, cap, false, 0, 0)
}
func newNativeBrokerPolicy(ctx context.Context, slots map[string]runner.Profile, cap uint64, revised bool, headroom, anchorReserve uint64) (*NativeBroker, error) {
	if ctx == nil {
		return nil, errors.New("missing broker context")
	}
	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() != nil || len(slots) == 0 || len(slots) > 8 || cap == 0 || cap > InitialTreeRSSLimit {
		return nil, errors.New("invalid bounded broker configuration")
	}
	owned := make(map[string]runner.Profile, len(slots))
	var sum uint64
	for name, p := range slots {
		if name == "" || len(name) > 64 || p.MaxRSSBytes >= cap || (!revised && sum >= cap-p.MaxRSSBytes) {
			return nil, errors.New("broker slot envelopes leave no aggregate headroom")
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		for _, e := range p.Environment {
			if e == lifecycle.EnvName || strings.HasPrefix(e, lifecycle.EnvName+"=") {
				return nil, errors.New("reserved broker profile environment")
			}
		}
		if !revised {
			sum += p.MaxRSSBytes
		}
		owned[name] = p.Owned()
	}
	b := &NativeBroker{profiles: owned, deadline: deadline, requests: make(chan brokerRequest), done: make(chan struct{}),
		used: map[string]bool{}, finished: map[string]bool{}, children: map[string]brokerEntry{}, owned: map[int]childIdentity{}, held: map[int]bool{}}
	if revised {
		var e error
		b.p1, e = newP1Broker(cap, headroom, anchorReserve, deadline)
		if e != nil {
			return nil, e
		}
		b.publishP1()
	}
	return b, nil
}
func (b *NativeBroker) closeAdmission() { b.mu.Lock(); b.closed = true; b.mu.Unlock() }
func (b *NativeBroker) markUnsafe(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed, b.unsafe = true, true
	if b.fault == "" && err != nil {
		b.fault = err.Error()
	}
}
func (b *NativeBroker) state() (unsafe bool, fault string, settled bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.unsafe, b.fault, len(b.used) == len(b.finished)
}
func (b *NativeBroker) canLaunch(slot string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return !b.closed && b.used[slot] && !b.finished[slot] && (b.p1 == nil || !b.p1Receipt.Guard.Frozen)
}
func (b *NativeBroker) scopeDone(slot string, report ChildReport) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.used[slot] || b.finished[slot] {
		b.closed, b.unsafe = true, true
		if b.fault == "" {
			b.fault = "broker duplicate/unowned scope completion"
		}
		return
	}
	b.finished[slot] = true
	p := b.profiles[slot]
	scopedRSSFault := b.p1 != nil && report.Reason == "rss_bound" && report.P1ScopedRSSFault
	if !report.Done || !report.Reaped || report.DirectChild != runner.Complete || !report.OuterCheckRequired ||
		!report.LifecycleRequired || !report.LifecycleLaunch || !report.LifecycleReap || report.LifecycleError != "" || report.SignalError != "" ||
		(!report.Monitoring.Known && !(b.p1 != nil && report.P1PhaseIncompleteSamples > 0)) || report.Monitoring.UnknownSamples != 0 || report.Monitoring.Samples == 0 || report.Monitoring.PeakRSSBytes == 0 ||
		(!scopedRSSFault && report.Monitoring.PeakRSSBytes > p.MaxRSSBytes) || report.Monitoring.ObservedPartialRSSMax > p.MaxRSSBytes ||
		report.Monitoring.PeakExitMixedRSSBytes > p.MaxRSSBytes || report.Monitoring.ReconciledPartialRSSMax > p.MaxRSSBytes ||
		report.Monitoring.MaxInterval > runner.MaxMonitorInterval || !report.Stdout.EOF || !report.Stderr.EOF ||
		report.Stdout.Overflow || report.Stderr.Overflow {
		b.closed, b.unsafe = true, true
		if b.fault == "" {
			b.fault = fmt.Sprintf("broker scope %s unresolved: %s; %s", slot, report.Reason, report.Monitoring.LastError)
		}
	}
}
func (b *NativeBroker) StartSlot(ctx context.Context, slot string) (*ChildHandle, error) {
	if b == nil || ctx == nil {
		return nil, errors.New("missing broker or scope context")
	}
	d, ok := ctx.Deadline()
	if !ok || d.After(b.deadline) || ctx.Err() != nil || !time.Now().Before(d) {
		return nil, errors.New("broker scope cutoff unavailable")
	}
	b.mu.Lock()
	p, ok := b.profiles[slot]
	if !ok || b.closed || b.used[slot] || (b.p1 != nil && b.p1Receipt.Guard.Frozen) {
		b.mu.Unlock()
		return nil, errors.New("broker scope unavailable or already used")
	}
	b.used[slot] = true
	b.mu.Unlock()
	r := newBrokerChild(p, b.group, b, slot)
	h, err := r.Start(ctx, slot)
	if err != nil {
		b.mu.Lock()
		b.finished[slot] = true
		b.mu.Unlock()
	}
	return h, err
}
func (b *NativeBroker) call(req brokerRequest) (brokerResult, error) {
	if req.ctx == nil {
		return brokerResult{}, errors.New("missing broker request context")
	}
	d, ok := req.ctx.Deadline()
	limit := b.deadline.Add(runner.CleanupAllowance)
	if req.op == brokerLaunchOp {
		limit = b.deadline
	}
	if !ok || d.After(limit) {
		return brokerResult{}, errors.New("broker request exceeds original cutoff")
	}
	req.reply = make(chan brokerResult, 1)
	select {
	case <-b.done:
		return brokerResult{}, errors.New("broker actor closed")
	case <-req.ctx.Done():
		return brokerResult{}, req.ctx.Err()
	case b.requests <- req:
	}
	// Accepted request returns actual disposition, even after cutoff.
	return <-req.reply, nil
}
func (b *NativeBroker) launch(ctx context.Context, slot string, cmd *exec.Cmd) brokerLaunchResult {
	res, e := b.call(brokerRequest{ctx: ctx, slot: slot, cmd: cmd, op: brokerLaunchOp})
	if e != nil {
		return brokerLaunchResult{launchErr: e}
	}
	return res.launch
}
func (b *NativeBroker) sample(ctx context.Context, slot string, cmd *exec.Cmd, id childIdentity) (childObservation, error) {
	res, e := b.call(brokerRequest{ctx: ctx, slot: slot, cmd: cmd, id: id, op: brokerSampleOp})
	return res.sample, errors.Join(e, res.err)
}
func (b *NativeBroker) signal(ctx context.Context, slot string, cmd *exec.Cmd, id childIdentity, sig syscall.Signal) childSignalObservation {
	res, e := b.call(brokerRequest{ctx: ctx, slot: slot, cmd: cmd, id: id, sig: sig, op: brokerSignalOp})
	if e != nil {
		return childSignalObservation{sampleErr: e}
	}
	return res.signal
}
func (b *NativeBroker) hold(ctx context.Context, slot string, cmd *exec.Cmd, id childIdentity) error {
	res, e := b.call(brokerRequest{ctx: ctx, slot: slot, cmd: cmd, id: id, op: brokerHoldOp})
	return errors.Join(e, res.err)
}
func (b *NativeBroker) reap(ctx context.Context, slot string, cmd *exec.Cmd) error {
	res, e := b.call(brokerRequest{ctx: ctx, slot: slot, cmd: cmd, op: brokerReapOp})
	return errors.Join(e, res.err)
}
func (b *NativeBroker) unsafeErr(e error) error {
	err := errors.Join(lifecycle.ErrCoordination, e)
	b.markUnsafe(err)
	return err
}
func (b *NativeBroker) acceptOwner(id childIdentity, obs childObservation, err error) (childObservation, error) {
	b.priorScopeRSS = max(b.priorScopeRSS, obs.rss)
	if err != nil {
		return obs, b.unsafeErr(err)
	}
	if b.held[id.pid] && (!obs.exited || obs.rss != 0) {
		return obs, b.unsafeErr(errors.New("broker owner contradicts previously held terminal"))
	}
	if obs.exited {
		b.held[id.pid] = true
	}
	return obs, nil
}
func (b *NativeBroker) init(anchor int, id childIdentity, obs childObservation, err error) {
	b.group = anchor
	b.owned[anchor] = id
	b.priorScopeRSS = obs.rss
	if b.p1 != nil {
		if e := b.p1BindCharge(anchor, obs.rss); e != nil {
			b.markUnsafe(e)
		}
	}
	if obs.exited {
		b.held[anchor] = true
	}
	pid := os.Getpid()
	group, gErr := syscall.Getpgid(pid)
	owner, oErr := readGroupBSD(pid, false)
	independent, iErr := readGroupSysctl(pid)
	if err != nil || gErr != nil || oErr != nil || iErr != nil || !validGroupIdentity(independent, pid, group) || !sameGroupBirth(owner, independent) || independent.state == groupZombieState || independent.inexit || !validGroupIdentity(owner, pid, group) || owner.state == groupZombieState || owner.inexit {
		b.markUnsafe(errors.Join(errors.New("broker initial anchor or owning caller identity unresolved"), err, gErr, oErr, iErr))
	} else {
		if b.p1 != nil && (!validGroupIdentity(b.owner, pid, group) || !sameGroupBirth(b.owner, owner)) {
			b.markUnsafe(errors.New("P1 prelaunch owning caller binding changed"))
		}
		b.owner = owner
	}
}
func (b *NativeBroker) ownerRSS() (uint64, error) {
	if !validGroupIdentity(b.owner, os.Getpid(), b.owner.group) {
		return 0, errors.New("broker caller binding unavailable")
	}
	t, err := readGroupTask(os.Getpid())
	if err != nil {
		return 0, err
	}
	independent, iErr := readGroupSysctl(os.Getpid())
	if iErr != nil {
		return t.rss, iErr
	}
	if !validGroupIdentity(independent, os.Getpid(), b.owner.group) || !sameGroupBirth(independent, b.owner) || independent.state == groupZombieState || independent.inexit || !validGroupIdentity(t.id, os.Getpid(), b.owner.group) || !sameGroupBirth(t.id, b.owner) || t.id.state == groupZombieState || t.id.inexit || t.rss == 0 {
		return t.rss, errors.New("broker caller current RSS/birth unresolved")
	}
	return t.rss, nil
}
func addRSS(a, b uint64) uint64 {
	if a > math.MaxUint64-b {
		return math.MaxUint64
	}
	return a + b
}

// Actor-only. sampleRoot performs independent aggregate proof before/after
// creation and before held reap. Failures sticky; actual terminal children
// must still be reaped if the independent group qualification fails.
func (b *NativeBroker) handle(req brokerRequest, sampleRoot func() bool, pressure func() error, stop func(string)) {
	var result brokerResult
	defer func() {
		// Keep actual disposition, including positive task charges or a
		// completed Wait, but do not turn a late syscall into a timely proof.
		if late := req.ctx.Err(); late != nil && req.op != brokerLaunchOp {
			fault := b.unsafeErr(late)
			if req.op == brokerSignalOp {
				result.signal.sampleErr = errors.Join(result.signal.sampleErr, fault)
			} else {
				result.err = errors.Join(result.err, fault)
			}
		}
		req.reply <- result
	}()
	if req.op == brokerLaunchOp {
		r := brokerLaunchResult{}
		defer func() { result.launch = r }()
		if req.ctx.Err() != nil || !b.canLaunch(req.slot) || !time.Now().Before(b.deadline) {
			r.launchErr = errors.New("broker launch refused by original cutoff or scope")
			return
		}
		p := b.profiles[req.slot]
		if req.cmd == nil || req.cmd.Process != nil || !reflect.DeepEqual(req.cmd.SysProcAttr, &syscall.SysProcAttr{Setpgid: true, Pgid: b.group}) || req.cmd.Cancel != nil || req.cmd.WaitDelay != 0 || req.cmd.Path != p.Executable || !slices.Equal(req.cmd.Args, append([]string{p.Executable}, p.Args...)) || !slices.Equal(req.cmd.Env, p.Environment) || req.cmd.Dir != p.Directory || len(req.cmd.ExtraFiles) != 0 || req.cmd.Stdin != nil {
			r.launchErr = b.unsafeErr(errors.New("unqualified broker launch configuration"))
			return
		}
		if _, ok := req.cmd.Stdout.(*os.File); !ok {
			r.launchErr = b.unsafeErr(errors.New("broker stdout not directly owned"))
			return
		}
		if _, ok := req.cmd.Stderr.(*os.File); !ok {
			r.launchErr = b.unsafeErr(errors.New("broker stderr not directly owned"))
			return
		}
		if _, exists := b.children[req.slot]; exists {
			r.launchErr = b.unsafeErr(errors.New("duplicate owned launch"))
			return
		}
		if !sampleRoot() || !b.canLaunch(req.slot) || b.held[b.group] || req.ctx.Err() != nil {
			r.launchErr = errors.New("broker launch refused: outer proof/admission unavailable")
			return
		}
		if b.p1 != nil {
			if e := b.p1Admit(req.slot); e != nil {
				if b.p1.guard.State().Unsafe {
					b.markUnsafe(e)
				}
				r.launchErr = e
				return
			}
		}
		if e := pressure(); e != nil {
			stop("host_pressure_unavailable_at_broker_launch")
			r.launchErr = b.unsafeErr(e)
			return
		}
		if req.ctx.Err() != nil {
			r.launchErr = req.ctx.Err()
			return
		}
		if e := req.cmd.Start(); e != nil {
			r.launchErr = e
			return
		}
		r.started = true
		pid := req.cmd.Process.Pid
		b.children[req.slot] = brokerEntry{cmd: req.cmd}
		b.owned[pid] = childIdentity{} // retain actual provisional spawn
		if b.p1 != nil {
			b.p1.reserves[pid] = p.MaxRSSBytes
		}
		b.launched++
		birthStart := time.Now()
		r.id, r.observation, r.birthErr = bindChild(pid, b.group)
		r.birthWall = time.Since(birthStart)
		b.priorScopeRSS = max(b.priorScopeRSS, r.observation.rss)
		b.children[req.slot] = brokerEntry{cmd: req.cmd, id: r.id}
		b.owned[pid] = r.id
		if b.p1 != nil {
			if e := b.p1BindCharge(pid, r.observation.rss); e != nil {
				r.launchErr = b.unsafeErr(e)
			}
		}
		if r.observation.exited {
			b.held[pid] = true
		}
		if r.birthErr != nil {
			r.launchErr = b.unsafeErr(r.birthErr)
		}
		if !sampleRoot() {
			if b.p1 == nil || b.p1.guard.State().Unsafe || !b.p1.guard.State().Frozen {
				r.launchErr = errors.Join(r.launchErr, b.unsafeErr(errors.New("broker post-launch group proof failed")))
			}
		}
		if req.ctx.Err() != nil {
			r.launchErr = errors.Join(r.launchErr, b.unsafeErr(req.ctx.Err()))
		}
		return
	}
	entry, ok := b.children[req.slot]
	if !ok || entry.cmd != req.cmd || req.cmd == nil || req.cmd.Process == nil || req.cmd.ProcessState != nil {
		result.err = b.unsafeErr(errors.New("broker request not bound to actual unreaped owned child"))
		result.signal.sampleErr = result.err
		return
	}
	pid := entry.cmd.Process.Pid
	if req.ctx.Err() != nil && req.op != brokerReapOp {
		result.err = b.unsafeErr(req.ctx.Err())
		result.signal.sampleErr = result.err
		return
	}
	switch req.op {
	case brokerHoldOp:
		if b.p1 == nil || req.id != entry.id || !entry.id.valid() {
			result.err = b.unsafeErr(errors.New("P1 hold identity unavailable"))
			return
		}
		result.err = b.p1.guard.HoldScope(p1Token(entry.id))
		b.publishP1()
		if result.err != nil {
			b.markUnsafe(result.err)
		}
	case brokerSampleOp:
		if req.id != entry.id {
			result.err = b.unsafeErr(errors.New("broker scoped identity mismatch"))
			return
		}
		if !entry.id.valid() {
			ex, e := observeExit(pid)
			result.sample.exited = ex
			if ex && e == nil {
				b.held[pid] = true
				return
			}
			result.err = b.unsafeErr(errors.Join(errors.New("broker provisional child live identity unresolved"), e))
			return
		}
		if b.p1 != nil && !b.p1.guard.State().Unsafe {
			if obs, ok := b.p1.current[pid]; ok && time.Since(b.p1.guard.State().LastAt) <= runner.MaxMonitorInterval {
				obs.p1ScopeLimit = b.p1.localFault[pid]
				result.sample = obs
				return
			}
			result.err = b.unsafeErr(errors.New("P1 actor scoped proof unavailable"))
			return
		}
		obs, e := sampleOwnedChild(entry.id)
		result.sample, result.err = b.acceptOwner(entry.id, obs, e)
	case brokerSignalOp:
		if req.id != entry.id || !entry.id.valid() || (req.sig != syscall.SIGTERM && req.sig != syscall.SIGKILL) {
			result.signal.sampleErr = b.unsafeErr(errors.New("broker signal authority unavailable"))
			return
		}
		if b.p1 != nil {
			if !b.p1.guard.State().Unsafe {
				if e := b.p1.guard.HoldScope(p1Token(entry.id)); e != nil {
					b.markUnsafe(e)
				}
				b.publishP1()
			}
			result.signal = signalP1Child(entry.id, b.held[pid], req.sig, req.ctx)
			if result.signal.sample.exited {
				b.held[pid] = true
			}
			if result.signal.sampleErr != nil || result.signal.signalErr != nil {
				b.markUnsafe(errors.Join(result.signal.sampleErr, result.signal.signalErr))
			}
			return
		}
		if b.held[pid] {
			obs, e := sampleOwnedChild(entry.id)
			result.signal.sample, result.signal.sampleErr = b.acceptOwner(entry.id, obs, e)
			return
		}
		result.signal = signalChildWith(entry.id, req.sig, nativeChildLifecycleReads(), func(pid int, sig syscall.Signal) error {
			if err := req.ctx.Err(); err != nil {
				return err
			}
			return syscall.Kill(pid, sig)
		})
		result.signal.sample, result.signal.sampleErr = b.acceptOwner(entry.id, result.signal.sample, result.signal.sampleErr)
		if result.signal.signalErr != nil {
			b.markUnsafe(result.signal.signalErr)
		}
	case brokerReapOp:
		ex, e := observeExit(pid)
		if e != nil || !ex {
			result.err = b.unsafeErr(errors.Join(errors.New("broker reap lacks positive held terminal"), e))
			return
		}
		b.held[pid] = true
		if b.p1 != nil && !b.p1.guard.State().Unsafe {
			if e := b.p1.guard.HoldScope(p1Token(entry.id)); e != nil {
				b.markUnsafe(e)
			}
			b.publishP1()
		}
		var coordErr error
		if !sampleRoot() {
			if b.p1 == nil || b.p1.guard.State().Unsafe || !b.p1.guard.State().Frozen {
				coordErr = b.unsafeErr(errors.New("broker pre-reap group proof failed"))
			}
		}
		if req.ctx.Err() != nil {
			coordErr = errors.Join(coordErr, b.unsafeErr(req.ctx.Err()))
		}
		e = lifecycle.Reap(req.ctx, entry.cmd, nil)
		if entry.cmd.ProcessState == nil {
			result.err = b.unsafeErr(errors.Join(errors.New("broker actual reap unresolved"), e))
			return
		}
		b.reaped++
		delete(b.children, req.slot)
		delete(b.owned, pid)
		delete(b.held, pid)
		// Never confuse numeric reuse with correct disappearance.
		if absentErr := confirmGroupAbsent(pid); absentErr != nil {
			coordErr = errors.Join(coordErr, b.unsafeErr(absentErr))
		} else if b.p1 != nil {
			b.p1.closed[pid] = p1Token(entry.id)
			b.p1.closedSlot[pid] = req.slot
		}
		result.err = errors.Join(e, coordErr)
	default:
		result.err = b.unsafeErr(errors.New("invalid internal broker operation"))
	}
}
