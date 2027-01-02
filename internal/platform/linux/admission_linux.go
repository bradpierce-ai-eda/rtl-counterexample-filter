//go:build linux && (amd64 || arm64)

package linux

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
)

// FixtureProfile is intentionally scoped to inspected bounded lower helpers.
// Headroom is supplied by an explicit reviewed profile, not a production split.
// Production attribution of every previous/outside allocation remains HOLD.
// The original cutoff begins before native setup and is never renewed.
type FixtureProfile struct {
	ID            string
	HeadroomBytes uint64
	Cutoff        time.Time
}

type OuterEvidence struct {
	SelfPID, LauncherPID     int
	SelfBirth, LauncherBirth uint64
	LauncherDomain           string
	// These positive process observations conservatively supplement the full
	// hierarchical D charge; they do not identify exactly which pages are
	// actually charged outside D. Do not call their sum an exact host measure.
	SelfBytes, LauncherBytes uint64
}

func procBirth(pid int) (uint64, error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, err
	}
	i := strings.LastIndex(string(b), ") ")
	if i < 0 {
		return 0, fmt.Errorf("malformed process stat")
	}
	f := strings.Fields(string(b)[i+2:])
	if len(f) < 20 {
		return 0, fmt.Errorf("missing process birth")
	}
	n, err := uintText(f[19])
	if err != nil || n == 0 {
		return 0, fmt.Errorf("unknown process birth")
	}
	return n, nil
}

func statusCharge(raw string, uid int) (uint64, error) {
	required := map[string]bool{"VmRSS:": false, "VmPTE:": false, "VmSwap:": false}
	owned := false
	var total uint64
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if f[0] == "Uid:" {
			if owned || len(f) != 5 || f[1] != strconv.Itoa(uid) || f[2] != strconv.Itoa(uid) || f[3] != strconv.Itoa(uid) || f[4] != strconv.Itoa(uid) {
				return 0, fmt.Errorf("outside launcher uid not exact")
			}
			owned = true
			continue
		}
		seen, needed := required[f[0]]
		if !needed {
			continue
		}
		if seen || len(f) != 3 || f[2] != "kB" {
			return 0, fmt.Errorf("malformed observed outer charge")
		}
		n, err := uintText(f[1])
		if err != nil || n > math.MaxUint64/1024 || (f[0] == "VmRSS:" && n == 0) || math.MaxUint64-total < n*1024 {
			return 0, fmt.Errorf("invalid observed outer charge")
		}
		required[f[0]] = true
		total += n * 1024
	}
	for _, found := range required {
		if !found {
			return 0, fmt.Errorf("outer charge field absent")
		}
	}
	if !owned {
		return 0, fmt.Errorf("outer uid unknown")
	}
	return total, nil
}

func procCharge(pid int, wantBirth uint64) (uint64, error) {
	b, err := procBirth(pid)
	if err != nil || b != wantBirth {
		return 0, fmt.Errorf("outer birth changed")
	}
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0, err
	}
	n, err := statusCharge(string(raw), os.Getuid())
	if err != nil {
		return 0, err
	}
	after, err := procBirth(pid)
	if err != nil || after != b {
		return 0, fmt.Errorf("outer identity changed during measurement")
	}
	return n, nil
}

func (d *Domain) measureOuter() (OuterEvidence, error) {
	self, parent := os.Getpid(), os.Getppid()
	if parent <= 1 || self == parent {
		return OuterEvidence{}, fmt.Errorf("outside launcher unavailable")
	}
	birth, e := procBirth(self)
	if e != nil {
		return OuterEvidence{}, e
	}
	pb, e := procBirth(parent)
	if e != nil {
		return OuterEvidence{}, e
	}
	path, e := processPath(parent)
	if e != nil || path == d.rel || strings.HasPrefix(path, d.rel+"/") {
		return OuterEvidence{}, fmt.Errorf("outside launcher domain unknown or inside D")
	}
	prior := d.outer
	if prior.SelfPID != 0 && (prior.SelfPID != self || prior.LauncherPID != parent || prior.SelfBirth != birth || prior.LauncherBirth != pb || prior.LauncherDomain != path) {
		return OuterEvidence{}, fmt.Errorf("outer identity changed")
	}
	a, e := procCharge(self, birth)
	if e != nil {
		return OuterEvidence{}, e
	}
	b, e := procCharge(parent, pb)
	if e != nil {
		return OuterEvidence{}, e
	}
	pafter, e := processPath(parent)
	if e != nil || pafter != path || os.Getppid() != parent || math.MaxUint64-a < b {
		return OuterEvidence{}, fmt.Errorf("outside authority/charge changed")
	}
	return OuterEvidence{SelfPID: self, LauncherPID: parent, SelfBirth: birth, LauncherBirth: pb, LauncherDomain: path, SelfBytes: a, LauncherBytes: b}, nil
}

func (d *Domain) commitments() map[string]uint64 {
	m := map[string]uint64{}
	for path, scope := range d.scopes {
		if scope.reserved {
			m[path] = scope.limits.MemoryMax
		}
	}
	return m
}

func (d *Domain) budget(commits map[string]uint64) (uint64, error) {
	return fixtureBudget(d.profile.ID, d.domainPeak, d.outerPeak, d.profile.HeadroomBytes, commits)
}

// hostPressureDiagnostic is receipt-only context: the native local high
// counter reports throttling/reclaim since scope creation, not host PSI, and
// does not override a host refusal. Formatting is deferred until failAt has
// latched its original clock. It reads only the already-captured snapshot.
type hostPressureDiagnostic struct {
	cause                 error
	unavailable, complete bool
	expected, sampleCount int
	samples               []localHighSample
	once                  sync.Once
	message               string
}

type localHighSample struct {
	path string
	role Role
	high LocalHighEvidence
}

// Render U's raw failed candidate only after failAt has latched its original
// clock. The candidate contains scalar fields and a private copy of S error.
type uPressureFailure struct {
	cause      error
	attempt    UPressureVerdict
	priorReady bool
}

func (e *uPressureFailure) Unwrap() error { return e.cause }
func (e *uPressureFailure) Error() string {
	v := e.attempt
	return fmt.Sprintf("%v (U_attempt=%s prior_ready=%t sample_prior=%+v sample_current=%+v previous=%+v anchor=%+v rolling_valid=%t some_us=%d full_us=%d raw_S_short=%v incident_start=%v incident_deadline=%v recovery_at=%v)",
		e.cause, v.State, e.priorReady, v.PriorPressure, v.Current, v.Previous, v.Anchor, v.RollingValid, v.RollingSomeUS, v.RollingFullUS, v.ShortError, v.IncidentStart, v.IncidentDeadline, v.RecoveryAt)
}

func newHostPressureDiagnostic(cause error, out Evidence, expected int, unavailable bool) *hostPressureDiagnostic {
	e := &hostPressureDiagnostic{cause: cause, complete: out.NativeComplete, unavailable: unavailable, expected: expected, sampleCount: len(out.Scopes)}
	if out.NativeComplete && expected > 0 && expected <= MaxScopes && len(out.Scopes) == expected {
		// Failure-only independent scalar copy: the retained fault must not
		// alias the exported observation slice or its nested mutable maps.
		e.samples = make([]localHighSample, 0, expected)
		for _, sample := range out.Scopes {
			e.samples = append(e.samples, localHighSample{path: sample.Path, role: sample.Role, high: sample.LocalHigh})
		}
	}
	return e
}

func localHighRole(role Role) string {
	switch role {
	case 0:
		return "work"
	case Coordinator:
		return "coordinator"
	case Slot:
		return "slot"
	case Worker:
		return "worker"
	case Tool:
		return "tool"
	default:
		return "unknown"
	}
}

func (e *hostPressureDiagnostic) Unwrap() error { return e.cause }

func (e *hostPressureDiagnostic) Error() string {
	// The first formatting occurs after the original fault clock is
	// latched. Preserve that receipt even if a caller subsequently alters
	// the exported typed cause obtained through errors.As.
	e.once.Do(func() { e.message = e.format() })
	return e.message
}

func (e *hostPressureDiagnostic) format() string {
	var b strings.Builder
	if e.unavailable {
		b.WriteString("host memory pressure unavailable: ")
	}
	fmt.Fprintf(&b, "%v (native_snapshot_complete=%t scope_samples=%d/%d local_high_source=memory.events.local local_high_baseline=scope_creation", e.cause, e.complete, e.sampleCount, e.expected)
	// Missing/reset or only partially authenticated evidence cannot justify
	// a negative local claim, even if one of the partial counters increased.
	if !e.complete || e.expected <= 0 || e.expected > MaxScopes || len(e.samples) != e.expected {
		b.WriteString(" local_memory_high=UNKNOWN)")
		return b.String()
	}
	seen := 0
	for _, sample := range e.samples {
		if !sample.high.Known || sample.high.Current < sample.high.Prior {
			b.WriteString(" local_memory_high=UNKNOWN)")
			return b.String()
		}
		if sample.high.Current > sample.high.Prior {
			seen++
		}
	}
	if seen == 0 {
		b.WriteString(" local_memory_high=NONE local_high_count=0)")
		return b.String()
	}
	fmt.Fprintf(&b, " local_memory_high=OBSERVED local_high_count=%d", seen)
	for _, sample := range e.samples {
		if sample.high.Current > sample.high.Prior {
			fmt.Fprintf(&b, " {path=%q role=%s prior=%d current=%d}", sample.path, localHighRole(sample.role), sample.high.Prior, sample.high.Current)
		}
	}
	b.WriteString("; since baseline only, not contemporaneous stall or causal attribution)")
	return b.String()
}

// Admission validates reserved future obligations, host pressure, actual
// ancestor headroom, and the common guard from the same recent evidence.
// It is called with d.mu held, carried through the creation / placement.
func (d *Domain) admit(commits map[string]uint64, tasks uint64) error {
	budget, e := d.budget(commits)
	if e != nil {
		return d.fail(e)
	}
	remaining, e := committedBytes(commits, d.profile.HeadroomBytes)
	if e != nil {
		return d.fail(e)
	}
	if remaining > math.MaxUint64-(1<<30) || d.pressure.AvailableBytes < remaining+(1<<30) {
		return fmt.Errorf("prospective host pressure headroom insufficient")
	}
	for path, c := range d.ancestorCurrent {
		for _, v := range []struct {
			limit            Ceiling
			current, reserve uint64
		}{{c.High, c.Current, remaining}, {c.Max, c.Current, remaining}, {c.TasksMax, c.Tasks, tasks}} {
			if !v.limit.Unlimited && (v.current > v.limit.Bytes || v.reserve > v.limit.Bytes-v.current) {
				return fmt.Errorf("ancestor headroom insufficient: %s", path)
			}
		}
	}
	if c, ok := d.ancestorCurrent[d.rel]; !ok || c.Tasks > MaxTasks || tasks > MaxTasks-c.Tasks {
		return fmt.Errorf("inclusive delegated task headroom insufficient")
	}
	prior := d.guard.State().LastAt
	e = d.guard.CanAdmit(time.Now(), budget)
	if e != nil && d.guard.State().Unsafe {
		known := d.profile.Cutoff
		if !prior.IsZero() {
			known = earliestTime(known, prior.Add(resourceguard.MaxSampleInterval))
		}
		return d.failAt(e, known)
	}
	return e
}

func (d *Domain) hold(s *Scope) error {
	if s == d.work {
		return nil
	}
	if e := d.guard.HoldScope(s.path); e != nil {
		return d.fail(e)
	}
	s.held = true
	return nil
}

// GuardState is a frozen internal receipt. It is not operational capability or
// result authority. Read and update it under the same outer native lock.
func (d *Domain) GuardState() resourceguard.State {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.guard.State()
}

// ObserveLocked reconciles affirmative native facts with policy. Actual
// cgroup D current/peak stay distinct from the conservative reserve/outer
// envelope. Native proof elapsed is measured, not imputed from a timer.
func (d *Domain) observeLocked(ctx vContext) (out Evidence, err error) {
	// A slow/failed sample does not buy more time for cleanup. The earliest
	// elapsed observation bound is conservative if native execution stalls.
	prior := d.guard.State().LastAt
	var policyStarted time.Time
	// A still-held lease expiry must remain the original timestamp even if
	// sampling notices it late. Closed but not settled remains an obligation.
	relevantCutoff := d.profile.Cutoff
	for _, s := range d.scopes {
		if s.reserved || s.held || s.child != nil && !s.child.closed {
			relevantCutoff = earliestTime(relevantCutoff, s.cutoff)
			if s.fault && !s.cancelled && !s.localFaultAt.IsZero() &&
				!time.Now().Before(s.localFaultAt.Add(TermGrace)) {
				return out, d.failAt(fmt.Errorf("private cancellation not owned within original TERM grace"), s.localFaultAt)
			}
		}
	}
	defer func() {
		if err == nil || d.unsafe == nil || out.Started.IsZero() {
			return
		}
		if out.U.State == "" {
			out.U.State, out.U.Err = UEssentialUnknown, err
		}
		bounds := []time.Time{out.Started.Add(resourceguard.MaxProofElapsed), relevantCutoff}
		if !prior.IsZero() {
			bounds = append(bounds, prior.Add(resourceguard.MaxSampleInterval))
		}
		for _, bound := range bounds {
			if !bound.Before(d.faultAt) {
				continue
			}
			d.faultAt = bound
		}
		// The guard's exact measured candidate is preserved on bound
		// rejection; earlier failures report actual elapsed to detection.
		now := time.Now()
		proofElapsed := now.Sub(out.Started)
		if out.Stage == "guard validation" {
			proofElapsed = out.Finished.Sub(out.Started)
		}
		if !policyStarted.IsZero() && out.PolicyElapsed == 0 {
			out.PolicyElapsed = now.Sub(policyStarted)
		}
		// Snapshot first rejection at the same endpoint reported by the
		// existing proof refusal receipt. The fault clock is already latched.
		failureAt := now
		if out.Stage == "guard validation" {
			failureAt = out.Finished
		}
		d.vTrace.reject(failureAt)
		err = fmt.Errorf("%w (stage=%s proof_elapsed=%s native_elapsed=%s outer_elapsed=%s policy_elapsed=%s scopes=%d/%d ancestors=%d/%d)",
			err, out.Stage, proofElapsed, out.NativeElapsed, out.OuterElapsed, out.PolicyElapsed,
			len(out.Scopes), len(d.scopes), out.AncestorCount, len(d.ancestors))
	}()
	out, err = d.observeNative(ctx)
	if err != nil {
		return out, d.fail(err)
	}
	out.Stage = "outer caller/launcher evidence"
	outerStarted := time.Now()
	out.Outer, err = d.measureOuter()
	out.OuterElapsed = time.Since(outerStarted)
	if err != nil {
		return out, d.fail(err)
	}
	out.Finished = time.Now()
	policyStarted = out.Finished
	d.vTrace.phase(vPhasePolicy, policyStarted)
	out.Stage = "policy/settlement"
	if !out.Finished.Before(relevantCutoff) {
		return out, d.failAt(fmt.Errorf("native observation crossed original lease cutoff"), relevantCutoff)
	}
	if out.Inclusive.Peak < out.Inclusive.Current || out.Inclusive.Peak < d.domainPeak {
		return out, d.fail(fmt.Errorf("inclusive domain peak reset/contradiction"))
	}
	d.domainPeak = out.Inclusive.Peak
	d.outer = out.Outer
	d.outerPeak = max(d.outerPeak, out.Outer.SelfBytes+out.Outer.LauncherBytes)
	// The configured work envelope must continue to fit even if the actual
	// outside or retained domain charge grows. It is not a hard inclusive cap.
	capacity, e := d.budget(map[string]uint64{"work-envelope": d.work.limits.MemoryMax})
	if e != nil || capacity > resourceguard.AggregateLimitBytes {
		return out, d.fail(fmt.Errorf("work envelope plus observed outer/headroom charge cannot fit"))
	}
	commits := d.commitments()
	budget, e := d.budget(commits)
	if e != nil {
		return out, d.fail(e)
	}
	remaining, e := committedBytes(commits, d.profile.HeadroomBytes)
	if e != nil {
		return out, d.fail(e)
	}
	if out.Inclusive.Peak > resourceguard.AggregateLimitBytes {
		return out, d.fail(fmt.Errorf("observed D peak exceeded aggregate threshold"))
	}
	if out.Inclusive.TasksMax.Unlimited || out.Inclusive.TasksMax.Bytes > MaxTasks || out.Inclusive.Tasks > MaxTasks {
		return out, d.fail(fmt.Errorf("inclusive D task cap/count outside aggregate threshold"))
	}
	for _, sample := range out.Scopes {
		if d.scopes[sample.Path] == d.work && sample.LocalEvent {
			return out, d.fail(fmt.Errorf("aggregate work controller event"))
		}
	}
	if d.uTrace != nil && len(d.uTrace) == cap(d.uTrace) {
		return out, d.fail(fmt.Errorf("bounded qualification pressure trace exhausted"))
	}
	candidate := d.uPolicy.Evaluate(d.pressure, UObservation{
		Pressure: out.Pressure, PSIReadStart: out.PSIReadStart, PSIReadEnd: out.PSIReadEnd,
		ProofStarted: out.Started, ProofFinished: time.Now(), RelevantCutoff: relevantCutoff, Uncharged: remaining,
	})
	out.U = candidate.Verdict
	uFail := func(err error) error {
		known := earliestTime(time.Now(), candidate.Verdict.FaultAt, candidate.Verdict.IncidentStart)
		v := candidate.Verdict
		if v.ShortError != nil {
			copied := *v.ShortError
			v.ShortError = &copied
		}
		err = &uPressureFailure{cause: err, attempt: v, priorReady: d.uLast.Ready}
		return d.failAt(newHostPressureDiagnostic(err, out, len(d.scopes), false), known)
	}
	if out.U.Err != nil {
		return out, uFail(out.U.Err)
	}
	// Factual completeness and normal-pressure admission are distinct.
	var disposition resourceguard.PressureDisposition
	switch out.U.State {
	case UPriming:
		disposition = resourceguard.PressurePriming
	case UNormal:
		disposition = resourceguard.PressureUNormal
	case UShortEmbargo:
		disposition = resourceguard.PressureShortEmbargo
	case URecoveryEmbargo:
		disposition = resourceguard.PressureRecoveryEmbargo
	default:
		return out, uFail(fmt.Errorf("unknown accepted U pressure disposition"))
	}
	pressureStatus := resourceguard.PressureNormalStatus
	normal := out.U.State != UShortEmbargo
	if !normal {
		pressureStatus = resourceguard.PressureAbnormalStatus
	}
	var newFaults []*Scope
	// Recovery must precede an independently fresh settlement proof.
	settlementBlocked := out.U.Embargo || d.uLast.Embargo
	var settled []*Scope
	var tokens []string
	for _, sample := range out.Scopes {
		s := d.scopes[sample.Path]
		if s != d.work && sample.LocalEvent && !s.fault {
			s.fault = true
			s.localFaultAt = out.Started
			newFaults = append(newFaults, s)
			if e = d.hold(s); e != nil {
				return out, uFail(e)
			}
		}
		if s.child != nil && !s.child.closed {
			terminal, x := s.child.terminal()
			if x != nil {
				return out, uFail(x)
			}
			if terminal && !s.held {
				if e = d.hold(s); e != nil {
					return out, uFail(e)
				}
			}
		}
		if !settlementBlocked && s.held && !sample.Counters.Populated && len(sample.PIDs) == 0 &&
			((s.child != nil && s.child.closed) || (s.child == nil && s.cancelled && !s.interior)) {
			tokens = append(tokens, s.path)
			settled = append(settled, s)
		}
	}
	// Hold an interior failed/cancelled subtree until all registered children
	// have independently closed and neither it nor descendants is populated.
	for _, sample := range out.Scopes {
		s := d.scopes[sample.Path]
		if settlementBlocked || !s.held || !s.interior || sample.Counters.Populated {
			continue
		}
		all := true
		for path, child := range d.scopes {
			if path == s.path || !s.under(path) {
				continue
			}
			if child.child != nil && !child.child.closed || child.child == nil && child.reserved && !child.cancelled {
				all = false
			}
		}
		if all && s.cancelled {
			tokens = append(tokens, s.path)
			settled = append(settled, s)
		}
	}
	out.Finished = time.Now()
	out.PolicyElapsed = out.Finished.Sub(policyStarted)
	if !out.Finished.Before(relevantCutoff) {
		return out, d.failAt(fmt.Errorf("native settlement crossed original lease cutoff"), relevantCutoff)
	}
	out.BudgetBytes = budget
	// Complete/OwnershipExact refer to the known direct-only fixture roster
	// inside D and bracketed caller/launcher identities. The guard does not
	// attest exact attribution of preexisting/outside-provider pages.
	out.Stage = "guard validation"
	// A guard transaction accounts for its own candidate evaluation and
	// final timing decision. No native release precedes acceptance.
	before := relevantCutoff
	if out.U.State == UShortEmbargo {
		before = earliestTime(before, out.U.IncidentDeadline)
	}
	if d.uLast.State == UShortEmbargo {
		before = earliestTime(before, d.uLast.IncidentDeadline)
	}
	var finish func(time.Time)
	// All fallible policy work and bounded trace preparation happen before
	// the guard final clock. Stage provides a bounded one-slot undo.
	var undo func()
	traceLen := len(d.uTrace)
	out.Guard, e = d.guard.ObserveTimed(resourceguard.Observation{
		At: out.Finished, ProofElapsed: out.Finished.Sub(out.Started), Coverage: resourceguard.Complete,
		ObservedBytes: out.Inclusive.Current, BudgetBytes: budget, PressureNormal: normal,
		PressureStatus: pressureStatus, PressureDisposition: disposition, OwnershipExact: true, Settled: tokens,
	}, out.Started, before, func(at time.Time) error {
		// V must join the existing U accepted trace, not invent an alternative
		// proof. Validate all fallible recorder bookkeeping before the guard's
		// final clock and before any private TERM or U transaction.
		if d.vTrace != nil {
			v := d.vTrace
			scopes, ancestors := uint32(len(out.Scopes)), uint32(out.AncestorCount)
			if d.uTrace == nil || !v.current.HasPSIStart || !v.current.HasPSIEnd ||
				scopes == 0 || scopes > MaxScopes || ancestors == 0 || ancestors > MaxScopes ||
				v.current.Counts[vCountScope] != scopes || v.current.Counts[vCountAncestor] != ancestors ||
				v.current.Counts[vCountBound] != 14*ancestors+15*scopes+2 ||
				v.current.Counts[vCountRoster] != scopes+2 || v.current.Counts[vCountIdentity] != 2*(ancestors+scopes+1) ||
				v.current.Counts[vCountMembership] < scopes+3 || v.current.MaxScopeOrdinal == 0 || uint32(v.current.MaxScopeOrdinal) > scopes ||
				v.current.Counts[vCountEOF] != v.current.Counts[vCountBound] ||
				v.current.Counts[vCountRead] < v.current.Counts[vCountEOF] ||
				v.current.Counts[vCountError] != 0 {
				v.current.Invalid = true
				return errVTrace
			}
			if err := v.prepare(at, traceLen); err != nil {
				return err
			}
		}
		if err := candidate.Finalize(at); err != nil {
			return err
		}
		// Initiate private TERM using retained identities only after the guard
		// candidate accepts every hard gate. Bounded Cancel owns actual closure.
		for _, failed := range newFaults {
			for _, scope := range d.scopes {
				if scope.under(failed.path) && scope.child != nil {
					if err := scope.child.requestTERM(); err != nil {
						return err
					}
				}
			}
		}
		if err := candidate.Finalize(time.Now()); err != nil {
			return err
		}
		var err error
		finish, undo, err = d.uPolicy.Stage(candidate)
		if err != nil {
			return err
		}
		if d.uTrace != nil {
			d.uTrace = append(d.uTrace, candidate.Verdict)
		}
		return nil
	})
	if e != nil {
		if undo != nil {
			undo()
		}
		if d.uTrace != nil {
			d.uTrace = d.uTrace[:traceLen]
		}
		out.U = candidate.Verdict
		out.Finished = time.Now()
		fault := uFail(e)
		out.U.State, out.U.Embargo, out.U.Err, out.U.FaultAt = UEssentialUnknown, true, fault, d.faultAt
		out.U.Ready = d.uLast.Ready
		return out, fault
	}
	// No fallible decisions after guard acceptance. Stamp the exact measured
	// endpoint in the validated staged slot, then release settled scopes
	// and advance the raw consecutive baseline under the native lock.
	out.Finished = out.Guard.LastAt
	d.vTrace.accept(out.Finished)
	finish(out.Finished)
	out.U = d.uPolicy.Report()
	if d.uTrace != nil {
		d.uTrace[traceLen] = out.U
	}
	d.uLast = out.U
	d.pressure = out.Pressure
	out.PolicyElapsed = out.Finished.Sub(policyStarted)

	for _, s := range settled {
		s.held = false
		s.reserved = false
	}
	return out, nil
}

func (d *Domain) launchCommitments() uint64 {
	var tasks uint64
	for _, scope := range d.scopes {
		if scope.reserved {
			tasks += scope.limits.Tasks
		}
	}
	return tasks
}

// Baseline must be before all payload launches, with normal pressure measured
// over the next observation. The native D/work cap and caller/headroom are
// independently checked against the same inclusive aggregate limit.
func (d *Domain) initAdmission(c Config) error {
	profile := c.Profile
	if profile.ID == "" || profile.HeadroomBytes == 0 || !time.Now().Before(profile.Cutoff) {
		return fmt.Errorf("NOT_RUN: missing trusted bounded fixture profile")
	}
	d.profile = profile
	g, e := resourceguard.New(resourceguard.Config{LimitBytes: resourceguard.AggregateLimitBytes, Metric: resourceguard.MetricCgroupBytes, Cutoff: profile.Cutoff, PressurePolicy: resourceguard.PressurePolicyLinuxU1})
	if e != nil {
		return e
	}
	d.guard = g
	d.outer, e = d.measureOuter()
	if e != nil {
		return e
	}
	d.outerPeak = d.outer.SelfBytes + d.outer.LauncherBytes
	ctr, e := d.countersBound(d.rootFD)
	if e == nil {
		e = same(d.mount, d.rel, d.rootFD)
	}
	if e != nil {
		return e
	}
	if ctr.TasksMax.Unlimited || ctr.TasksMax.Bytes > MaxTasks || ctr.Tasks > ctr.TasksMax.Bytes {
		return fmt.Errorf("NOT_RUN: provider lacks bounded inclusive D task cap")
	}
	d.domainPeak = ctr.Peak
	budget, e := d.budget(map[string]uint64{"work-envelope": c.Work.MemoryMax})
	if e != nil || budget > resourceguard.AggregateLimitBytes {
		return fmt.Errorf("NOT_RUN: work cap plus outer/cleanup charge cannot fit")
	}
	d.pressure, _, _, e = hostPressure()
	return e
}

// No work is admitted beyond the immutable Open profile cutoff; individual
// leases may only tighten it. The start remains serial through actual bind.
func (d *Domain) within(cutoff time.Time) bool {
	return !cutoff.After(d.profile.Cutoff) && time.Now().Before(cutoff)
}
