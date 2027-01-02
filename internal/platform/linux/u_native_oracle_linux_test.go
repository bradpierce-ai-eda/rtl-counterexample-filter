//go:build linux && (amd64 || arm64)

package linux

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
)

// nativeUView checks the *actual* composed guard, not merely the pressure
// evaluator's disposition. Refusal checks do not observe again, start work,
// mutate a reservation, or postpone cancellation of a detected local fault.
func nativeUView(d *Domain, obs Evidence) error {
	if !obs.NativeComplete || obs.Guard.Unsafe || obs.Guard.Coverage != resourceguard.Complete ||
		!obs.Guard.OwnershipExact || obs.Guard.ObservedBytes != obs.Inclusive.Current ||
		obs.BudgetBytes < obs.Inclusive.Peak || obs.BudgetBytes > MaxWorkBytes ||
		obs.Outer.SelfBytes == 0 || obs.Outer.LauncherBytes == 0 || obs.U.Err != nil {
		return fmt.Errorf("actual lower resource evidence incomplete: guard=%+v U=%+v", obs.Guard, obs.U)
	}
	for _, at := range []time.Time{obs.U.PriorPressure.At, obs.U.Current.ProofStarted, obs.U.Current.PSIReadStart,
		obs.U.Current.PSIReadEnd, obs.U.Current.Pressure.At, obs.U.Current.ProofFinished, obs.U.Current.RelevantCutoff} {
		if at.IsZero() || at == at.Round(0) {
			return fmt.Errorf("native U proof lacks actual monotonic timestamp")
		}
	}
	var expected resourceguard.PressureDisposition
	switch obs.U.State {
	case UPriming:
		expected = resourceguard.PressurePriming
		if obs.U.Ready || obs.U.Embargo || obs.U.RollingValid {
			return fmt.Errorf("priming falsely claims U authority")
		}
	case UNormal:
		expected = resourceguard.PressureUNormal
	case UShortEmbargo:
		expected = resourceguard.PressureShortEmbargo
	case URecoveryEmbargo:
		expected = resourceguard.PressureRecoveryEmbargo
	default:
		return fmt.Errorf("unaccepted pressure state: %v", obs.U.State)
	}
	embargo := obs.U.State == UShortEmbargo || obs.U.State == URecoveryEmbargo
	normal := obs.U.State != UShortEmbargo
	if (obs.U.State != UPriming && (!obs.U.Ready || !obs.U.RollingValid)) ||
		obs.U.Embargo != embargo || obs.Guard.PressureDisposition != expected ||
		obs.Guard.PressureNormal != normal ||
		(normal && obs.Guard.PressureStatus != resourceguard.PressureNormalStatus) ||
		(!normal && obs.Guard.PressureStatus != resourceguard.PressureAbnormalStatus) {
		return fmt.Errorf("inconsistent U raw pressure/authority: guard=%+v U=%+v", obs.Guard, obs.U)
	}
	if embargo {
		d.mu.Lock()
		defer d.mu.Unlock()
		if !obs.Guard.Frozen || !d.pressureEmbargo() {
			return fmt.Errorf("accepted embargo did not freeze actual guard")
		}
		if e := d.guard.CanAdmit(time.Now(), obs.BudgetBytes); e == nil || d.guard.State().Unsafe {
			return fmt.Errorf("embargo neither safely denied actual admission nor retained safe state: %v", e)
		}
		for _, s := range d.scopes {
			if s.positiveResultLocked() {
				return fmt.Errorf("embargo permitted scoped positive result: %s", s.path)
			}
		}
	}
	return nil
}

type nativeUReplay struct {
	readyAt                  int
	shorts, recoveries, ends int
}

func replayValidPressure(p Pressure) bool {
	for _, f := range []float64{p.Some.Avg10, p.Some.Avg60, p.Some.Avg300, p.Full.Avg10, p.Full.Avg60, p.Full.Avg300} {
		if !(f >= 0 && f <= 100) {
			return false
		}
	}
	return true
}

// replayNativeU receives the bounded ordered actual accepted trace, including
// observations performed inside admission, placement, cancellation and await.
// It deliberately does not call the U evaluator, Pressure.Normal, production
// history search, or production episode helper. Instead it reconstructs the
// first sample per time bucket using a linear list and independently derives
// every accepted state from absolute raw counters and bracketed times.
func replayNativeU(trace []UPressureVerdict, initial Pressure, cutoff time.Time) (nativeUReplay, error) {
	return replayNativeUPrefix(trace, initial, cutoff, true)
}

// The diagnostic-only prefix path preserves every existing per-record check.
// Only the final readiness/resolved-episode gate is inapplicable when the
// unchanged guard or fixture refused before readiness/completion.
func replayNativeUPrefix(trace []UPressureVerdict, initial Pressure, cutoff time.Time, requireComplete bool) (nativeUReplay, error) {
	const w = 2 * time.Second
	const someBudget, fullBudget = uint64(100000), uint64(20000)
	const bucketWidth = 10 * time.Millisecond
	const maxAnchorAge = 2250 * time.Millisecond
	const cadence = 100 * time.Millisecond
	const proofBound = 5 * time.Millisecond
	out := nativeUReplay{readyAt: -1}
	if len(trace) == 0 || len(trace) > 4096 || initial.At.IsZero() || !replayValidPressure(initial) {
		return out, fmt.Errorf("missing/bad complete receiving trace")
	}
	origin := trace[0].Current.PSIReadEnd
	var firstInBucket []UObservation
	retainedBucket := make(map[int64]int64, 256)
	var lastBucket int64 = -1
	prior := initial
	var previous UObservation
	var incident, deadline, quiet time.Time
	state := UPriming
	for i, reported := range trace {
		current := reported.Current
		p := current.Pressure
		bad := func(msg string) (nativeUReplay, error) { return out, fmt.Errorf("U raw replay sample %d: %s", i, msg) }
		if reported.Err != nil || !reported.FaultAt.IsZero() || reported.PriorPressure != prior || reported.Previous != previous {
			return bad("nonconsecutive raw receipt/baseline or rejected observation in accepted trace")
		}
		if current.ProofStarted.IsZero() || current.ProofFinished.Before(current.ProofStarted) ||
			current.ProofStarted.Before(prior.At) ||
			current.ProofFinished.Sub(current.ProofStarted) > proofBound ||
			current.PSIReadStart.Before(current.ProofStarted) || current.PSIReadEnd.Before(current.PSIReadStart) ||
			p.At.Before(current.PSIReadEnd) || p.At.After(current.ProofFinished) ||
			current.RelevantCutoff.IsZero() || current.RelevantCutoff.After(cutoff) ||
			!current.ProofFinished.Before(current.RelevantCutoff) || !current.ProofFinished.Before(cutoff) ||
			(i > 0 && (!current.ProofFinished.After(previous.ProofFinished) ||
				current.ProofFinished.Sub(previous.ProofFinished) > cadence ||
				current.PSIReadStart.Before(previous.PSIReadEnd) || !current.PSIReadStart.After(previous.PSIReadStart) ||
				current.ProofStarted.Before(previous.ProofFinished))) {
			return bad("native bracket, cutoff, complete proof or cadence invalid")
		}
		dt := p.At.Sub(prior.At)
		if dt <= 0 || dt > cadence || p.Some.TotalUS < prior.Some.TotalUS || p.Full.TotalUS < prior.Full.TotalUS ||
			current.Uncharged > math.MaxUint64-(1<<30) || p.AvailableBytes < current.Uncharged+(1<<30) ||
			!replayValidPressure(p) || p.Some.Avg10 > 1 || p.Full.Avg10 > .1 {
			return bad("hard/unknown S host predicate accepted")
		}
		someDelta := p.Some.TotalUS - prior.Some.TotalUS
		fullDelta := p.Full.TotalUS - prior.Full.TotalUS
		someShort := float64(someDelta) > 0.05*float64(dt.Microseconds())
		fullShort := float64(fullDelta) > 0.01*float64(dt.Microseconds())
		short := someShort || fullShort
		var clauses PressureClause
		if someShort {
			clauses |= PressureSomeInterval
		}
		if fullShort {
			clauses |= PressureFullInterval
		}
		if short != (reported.ShortError != nil) ||
			(short && (reported.ShortError.Clauses != clauses || reported.ShortError.Previous != prior ||
				reported.ShortError.Current != p || reported.ShortError.UnchargedBytes != current.Uncharged ||
				reported.ShortError.Elapsed != dt)) {
			return bad("reported S short clauses do not match original arithmetic")
		}
		// Search the previous endpoint's fixed window with the retained
		// first actual sample of each occupied bucket.
		var anchor UObservation
		have := false
		if i != 0 {
			threshold := previous.PSIReadStart.Add(-w)
			for _, candidate := range firstInBucket {
				// Reconstruct bounded modulo retention without reading the
				// production ring, including sparse occupied buckets.
				candidateBucket := int64(candidate.PSIReadEnd.Sub(origin) / bucketWidth)
				if retainedBucket[candidateBucket%256] != candidateBucket {
					continue
				}
				if !candidate.PSIReadEnd.After(threshold) {
					anchor, have = candidate, true
				}
			}
		}
		if !have && out.readyAt >= 0 {
			return bad("U history silently lost after readiness")
		}
		if have {
			if current.PSIReadEnd.Sub(anchor.PSIReadEnd) > maxAnchorAge ||
				p.Some.TotalUS < anchor.Pressure.Some.TotalUS ||
				p.Full.TotalUS < anchor.Pressure.Full.TotalUS {
				return bad("invalid bounded anchor/cumulative reset")
			}
			rs, rf := p.Some.TotalUS-anchor.Pressure.Some.TotalUS, p.Full.TotalUS-anchor.Pressure.Full.TotalUS
			if rs > someBudget || rf > fullBudget || !reported.RollingValid ||
				reported.Anchor != anchor || reported.RollingSomeUS != rs || reported.RollingFullUS != rf {
				return bad("rolling envelope exceeded or does not match independently chosen anchor")
			}
			if out.readyAt < 0 {
				if short {
					return bad("first anchor-eligible proof did not remain strictly S-normal")
				}
				out.readyAt = i
				state = UNormal
			}
		} else if reported.RollingValid || reported.Anchor != (UObservation{}) ||
			reported.RollingSomeUS != 0 || reported.RollingFullUS != 0 ||
			(i > 0 && !origin.After(previous.PSIReadStart.Add(-w))) {
			return bad("claimed rolling evidence before actual eligible history")
		}
		released := false
		if !have {
			if short {
				return bad("strict S priming short breach accepted")
			}
		} else {
			switch state {
			case UNormal:
				if short {
					state = UShortEmbargo
					incident = previous.PSIReadStart
					deadline = incident.Add(cadence)
					quiet = time.Time{}
					if !current.ProofFinished.Before(deadline) {
						return bad("expired initial short incident accepted")
					}
					out.shorts++
				}
			case UShortEmbargo:
				if short || !current.ProofFinished.Before(deadline) {
					return bad("repeated/late short incident accepted")
				}
				state = URecoveryEmbargo
				quiet = current.ProofFinished
				out.recoveries++
			case URecoveryEmbargo:
				if short {
					return bad("recurrence during quiet recovery accepted")
				}
				if current.ProofFinished.Sub(quiet) >= cadence {
					if reported.State == URecoveryEmbargo && current.ProofStarted.Before(quiet.Add(cadence)) {
						// Threshold may have crossed only during final guard
						// validation. One boundary proof may conservatively
						// remain embargoed; the next cannot.
						break
					}
					// This transition preserves just-completed clocks in
					// the returned receipt but clears active episode state.
					if !reported.IncidentStart.Equal(incident) || !reported.IncidentDeadline.Equal(deadline) ||
						!reported.RecoveryAt.Equal(quiet) {
						return bad("resolved episode clocks were not retained")
					}
					state = UNormal
					released = true
					incident, deadline, quiet = time.Time{}, time.Time{}, time.Time{}
					out.ends++
				}
			default:
				return bad("unknown accepted episode state")
			}
		}
		embargo := state == UShortEmbargo || state == URecoveryEmbargo
		if reported.State != state || reported.Embargo != embargo || reported.Ready != (out.readyAt >= 0) ||
			(embargo && (!reported.IncidentStart.Equal(incident) || !reported.IncidentDeadline.Equal(deadline) ||
				!reported.RecoveryAt.Equal(quiet))) || (!embargo && !released &&
			(!reported.IncidentStart.IsZero() || !reported.IncidentDeadline.IsZero() || !reported.RecoveryAt.IsZero())) {
			return bad("reported U disposition or embargo clocks differ from raw replay")
		}
		// All samples were actually observed; no manufactured bucket edge.
		bucket := int64(current.PSIReadEnd.Sub(origin) / bucketWidth)
		if bucket < lastBucket {
			return bad("bucket chronology regressed")
		}
		if bucket != lastBucket {
			firstInBucket = append(firstInBucket, current)
			retainedBucket[bucket%256] = bucket
			lastBucket = bucket
		}
		prior, previous = p, current
	}
	if requireComplete && (state != UNormal || out.readyAt < 0 || out.shorts != out.recoveries || out.shorts != out.ends) {
		return out, fmt.Errorf("U replay ended with unready, unresolved or truncated episode")
	}
	return out, nil
}

// Emit every ordered bounded raw fact after the trial / cleanup, not from
// within a native proof. All time values are monotonic ns relative to the
// initial raw S reading; the full sequence permits an external replay.
func logNativeUTrace(t *testing.T, trace []UPressureVerdict, initial Pressure, cutoff time.Time) {
	t.Helper()
	rel := func(at time.Time) int64 {
		if at.IsZero() {
			return -1
		}
		return int64(at.Sub(initial.At))
	}
	t.Logf("U_RAW_INITIAL count=%d policy=linux-psi-u1 cutoff_ns=%d some_us=%d full_us=%d some_avg10=%.17g some_avg60=%.17g some_avg300=%.17g full_avg10=%.17g full_avg60=%.17g full_avg300=%.17g available=%d", len(trace), rel(cutoff),
		initial.Some.TotalUS, initial.Full.TotalUS, initial.Some.Avg10, initial.Some.Avg60, initial.Some.Avg300,
		initial.Full.Avg10, initial.Full.Avg60, initial.Full.Avg300, initial.AvailableBytes)
	for i, v := range trace {
		c := v.Current
		sc := PressureClause(0)
		if v.ShortError != nil {
			sc = v.ShortError.Clauses
		}
		t.Logf("U_RAW_SAMPLE i=%d proof_start_ns=%d read_start_ns=%d read_end_ns=%d pressure_at_ns=%d proof_end_ns=%d cutoff_ns=%d some_us=%d full_us=%d some_avg10=%.17g some_avg60=%.17g some_avg300=%.17g full_avg10=%.17g full_avg60=%.17g full_avg300=%.17g available=%d uncharged=%d state=%v ready=%t embargo=%t short_clauses=%d rolling=%t anchor_end_ns=%d roll_some_us=%d roll_full_us=%d incident_ns=%d deadline_ns=%d quiet_ns=%d fault_ns=%d",
			i, rel(c.ProofStarted), rel(c.PSIReadStart), rel(c.PSIReadEnd), rel(c.Pressure.At), rel(c.ProofFinished), rel(c.RelevantCutoff),
			c.Pressure.Some.TotalUS, c.Pressure.Full.TotalUS, c.Pressure.Some.Avg10, c.Pressure.Some.Avg60, c.Pressure.Some.Avg300,
			c.Pressure.Full.Avg10, c.Pressure.Full.Avg60, c.Pressure.Full.Avg300, c.Pressure.AvailableBytes, c.Uncharged,
			v.State, v.Ready, v.Embargo, sc, v.RollingValid, rel(v.Anchor.PSIReadEnd), v.RollingSomeUS, v.RollingFullUS,
			rel(v.IncidentStart), rel(v.IncidentDeadline), rel(v.RecoveryAt), rel(v.FaultAt))
	}
}

// Exercise the independent receiving oracle with hand-constructed data;
// this test is deterministic logic evidence only, never native PSI evidence.
// In particular no expected verdict comes from UPressurePolicy.Evaluate.
func TestIndependentNativeUReplayRejectsCorruptTrace(t *testing.T) {
	base := time.Unix(1700000000, 0)
	cutoff := base.Add(3 * time.Second)
	initial := Pressure{At: base, AvailableBytes: 3 << 30}
	prior, previous := initial, UObservation{}
	trace := make([]UPressureVerdict, 0, 59)
	var incident, deadline, quiet time.Time
	for i := 0; i < 59; i++ {
		start := base.Add(10*time.Millisecond + time.Duration(i)*40*time.Millisecond)
		p := prior
		p.At = start.Add(300 * time.Microsecond)
		if i == 53 {
			p.Some.TotalUS, p.Full.TotalUS = 3000, 1000
		}
		o := UObservation{Pressure: p, PSIReadStart: start.Add(100 * time.Microsecond),
			PSIReadEnd: start.Add(200 * time.Microsecond), ProofStarted: start,
			ProofFinished: start.Add(500 * time.Microsecond), RelevantCutoff: cutoff, Uncharged: 1 << 30}
		v := UPressureVerdict{Current: o, PriorPressure: prior, Previous: previous, State: UPriming}
		// 40ms spacing, query previous read-start minus 2s. The
		// latest real read-end eligible at i=52 is record zero.
		if i >= 52 {
			v.State, v.Ready, v.RollingValid = UNormal, true, true
			v.Anchor = trace[i-52].Current
			v.RollingSomeUS = p.Some.TotalUS - v.Anchor.Pressure.Some.TotalUS
			v.RollingFullUS = p.Full.TotalUS - v.Anchor.Pressure.Full.TotalUS
		}
		if i == 53 {
			v.State, v.Embargo = UShortEmbargo, true
			incident, deadline = previous.PSIReadStart, previous.PSIReadStart.Add(100*time.Millisecond)
			v.ShortError = &HostPressureError{Previous: prior, Current: p, UnchargedBytes: o.Uncharged,
				Elapsed: p.At.Sub(prior.At), Clauses: PressureSomeInterval | PressureFullInterval}
		}
		if i >= 54 && i <= 56 {
			v.State, v.Embargo = URecoveryEmbargo, true
			if i == 54 {
				quiet = o.ProofFinished
			}
		}
		if i >= 53 && i <= 57 {
			v.IncidentStart, v.IncidentDeadline, v.RecoveryAt = incident, deadline, quiet
		}
		trace = append(trace, v)
		prior, previous = p, o
	}
	out, err := replayNativeU(trace, initial, cutoff)
	if err != nil || out != (nativeUReplay{readyAt: 52, shorts: 1, recoveries: 1, ends: 1}) {
		t.Fatalf("hand-constructed receiving trace: %+v %v", out, err)
	}
	for _, tc := range []struct {
		name, want string
		corrupt    func([]UPressureVerdict)
	}{
		{"wrong eligible anchor", "rolling envelope", func(a []UPressureVerdict) {
			a[52].Anchor = a[1].Current
		}},
		{"wrong rolling delta", "rolling envelope", func(a []UPressureVerdict) {
			a[53].RollingFullUS--
		}},
		{"unreported short clause", "reported S short clauses", func(a []UPressureVerdict) {
			a[53].ShortError = nil
		}},
		{"first-ready short", "first anchor-eligible", func(a []UPressureVerdict) {
			v := &a[52]
			v.Current.Pressure.Some.TotalUS, v.Current.Pressure.Full.TotalUS = 3000, 1000
			v.RollingSomeUS, v.RollingFullUS = 3000, 1000
			v.ShortError = &HostPressureError{Previous: v.PriorPressure, Current: v.Current.Pressure,
				UnchargedBytes: v.Current.Uncharged, Elapsed: v.Current.Pressure.At.Sub(v.PriorPressure.At),
				Clauses: PressureSomeInterval | PressureFullInterval}
		}},
		{"premature normal", "disposition", func(a []UPressureVerdict) {
			a[55].State, a[55].Embargo = UNormal, false
		}},
		{"renewed incident clock", "embargo clocks", func(a []UPressureVerdict) {
			a[54].IncidentDeadline = a[54].IncidentDeadline.Add(time.Millisecond)
		}},
		{"missing previous whole proof", "nonconsecutive", func(a []UPressureVerdict) {
			a[53].Previous = a[51].Current
		}},
		{"invalid raw average", "hard/unknown", func(a []UPressureVerdict) {
			a[50].Current.Pressure.Full.Avg60 = math.NaN()
		}},
		{"overlong final proof", "native bracket", func(a []UPressureVerdict) {
			a[58].Current.ProofFinished = a[58].Current.ProofStarted.Add(5001 * time.Microsecond)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			corrupt := append([]UPressureVerdict(nil), trace...)
			tc.corrupt(corrupt)
			_, err := replayNativeU(corrupt, initial, cutoff)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("corrupt trace got %v, expected %q", err, tc.want)
			}
		})
	}
}
