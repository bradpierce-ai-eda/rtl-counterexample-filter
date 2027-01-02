package linux

import (
	"math"
	"testing"
	"time"
)

var uTestBase = time.Unix(1700000000, 0)

func uTestSeed() (*UPressurePolicy, Pressure) {
	return &UPressurePolicy{}, Pressure{At: uTestBase, AvailableBytes: 3 << 30}
}

func uTestObservation(prior Pressure, at time.Time, some, full uint64) UObservation {
	p := prior
	p.At = at
	p.Some.TotalUS += some
	p.Full.TotalUS += full
	return UObservation{Pressure: p, PSIReadStart: at.Add(-200 * time.Microsecond),
		PSIReadEnd: at.Add(-100 * time.Microsecond), ProofStarted: at.Add(-300 * time.Microsecond),
		ProofFinished: at.Add(100 * time.Microsecond), RelevantCutoff: uTestBase.Add(30 * time.Second), Uncharged: 2 << 30}
}

func uTestApply(t *testing.T, p *UPressurePolicy, prior *Pressure, o UObservation) UPressureVerdict {
	t.Helper()
	c := p.Evaluate(*prior, o)
	if c.Verdict.Err != nil {
		t.Fatalf("unexpected refusal: %+v", c.Verdict)
	}
	if err := c.Finalize(o.ProofFinished); err != nil {
		t.Fatal(err)
	}
	if err := p.Commit(c); err != nil {
		t.Fatal(err)
	}
	*prior = o.Pressure
	return c.Verdict
}

func uTestReady(t *testing.T) (*UPressurePolicy, Pressure) {
	t.Helper()
	p, prior := uTestSeed()
	for i := 1; i < 110; i++ {
		v := uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0))
		if v.Ready {
			if v.State != UNormal || !v.RollingValid || v.Embargo {
				t.Fatalf("invalid readiness: %+v", v)
			}
			return p, prior
		}
		if v.State != UPriming || v.RollingValid || v.Embargo {
			t.Fatalf("invalid priming: %+v", v)
		}
	}
	t.Fatal("U failed to prime through continuous timely samples")
	return nil, Pressure{}
}

func uTestReject(t *testing.T, p *UPressurePolicy, prior Pressure, o UObservation, state UPressureState) UPressureVerdict {
	t.Helper()
	g, before, report := p.generation, p.prev, p.report
	c := p.Evaluate(prior, o)
	if c.Verdict.State != state || c.Verdict.Err == nil || !c.Verdict.Embargo {
		t.Fatalf("wanted %q refusal, got %+v", state, c.Verdict)
	}
	if c.Finalize(o.ProofFinished) == nil || p.Commit(c) == nil {
		t.Fatal("rejected candidate finalized/committed")
	}
	if g != p.generation || before != p.prev || report != p.report {
		t.Fatal("rejected evaluation advanced evidence")
	}
	return c.Verdict
}

func TestUPressurePrimingStrictSAndSubmicroBoundary(t *testing.T) {
	p, prior := uTestSeed()
	v := uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 1000, 200))
	if v.State != UPriming || v.Ready || v.ShortError != nil {
		t.Fatalf("strict equality failed: %+v", v)
	}
	v = uTestReject(t, p, prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 1001, 201), UHardVeto)
	if v.ShortError == nil || v.ShortError.Clauses != PressureSomeInterval|PressureFullInterval {
		t.Fatalf("original clause arithmetic lost: %+v", v.ShortError)
	}
	// Instant synthetic brackets isolate existing positive submicrosecond S math;
	// zero whole-microsecond interval is not an invalid raw baseline.
	p, prior = uTestSeed()
	at := prior.At.Add(time.Nanosecond)
	o := uTestObservation(prior, at, 0, 0)
	o.ProofStarted, o.PSIReadStart, o.PSIReadEnd, o.ProofFinished = at, at, at, at
	uTestApply(t, p, &prior, o)
	at = prior.At.Add(999 * time.Nanosecond)
	o = uTestObservation(prior, at, 0, 1)
	o.ProofStarted, o.PSIReadStart, o.PSIReadEnd, o.ProofFinished = at, at, at, at
	v = uTestReject(t, p, prior, o, UHardVeto)
	if v.ShortError == nil || v.ShortError.Clauses != PressureFullInterval || v.ShortError.Elapsed.Microseconds() != 0 {
		t.Fatalf("submicro S boundary changed: %+v", v)
	}
}

func TestUPressureReadinessAndRingAnchor(t *testing.T) {
	p, prior := uTestSeed()
	first := uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
	uTestApply(t, p, &prior, first)
	raw := []UObservation{first}
	for prior.At.Sub(first.Pressure.At) < UWindow+20*time.Millisecond {
		o := uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
		v := uTestApply(t, p, &prior, o)
		raw = append(raw, o)
		if v.Ready {
			t.Fatal("used current read or previous end instead of previous complete start")
		}
	}
	o := uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
	// First eligible proof itself must still be strict S-normal.
	uTestReject(t, p, prior, uTestObservation(prior, o.Pressure.At, 2000, 400), UHardVeto)
	v := uTestApply(t, p, &prior, o)
	raw = append(raw, o)
	if !v.Ready || v.Anchor != first || !v.RollingValid {
		t.Fatalf("wrong genuine first anchor: %+v", v)
	}
	// Exercise bucket retention and actual latest eligible anchor across wrap.
	for i := 0; i < 350; i++ {
		o = uTestObservation(prior, prior.At.Add(9*time.Millisecond), 0, 0)
		v = uTestApply(t, p, &prior, o)
		raw = append(raw, o)
		var latest time.Time
		buckets := map[int64]bool{}
		for _, r := range raw {
			b := int64(r.PSIReadEnd.Sub(first.PSIReadEnd) / uBucketWidth)
			if buckets[b] {
				continue
			}
			buckets[b] = true
			if !r.PSIReadEnd.After(v.Previous.PSIReadStart.Add(-UWindow)) {
				latest = r.PSIReadEnd
			}
		}
		if !latest.Equal(v.Anchor.PSIReadEnd) || o.PSIReadEnd.Sub(v.Anchor.PSIReadEnd) > UAnchorMaxAge {
			t.Fatalf("wrong actual bucket anchor after wrap: want %v got %+v", latest, v)
		}
	}
}

func TestUPressureRollingAbsoluteBudgets(t *testing.T) {
	for _, tt := range []struct {
		name       string
		some, full uint64
		fail       bool
	}{
		{"some-eq", USomeBudgetUS, 0, false}, {"some-minus1", USomeBudgetUS - 1, 0, false}, {"some-plus1", USomeBudgetUS + 1, 0, true},
		{"full-eq", 0, UFullBudgetUS, false}, {"full-minus1", 0, UFullBudgetUS - 1, false}, {"full-plus1", 0, UFullBudgetUS + 1, true},
		{"both-eq", USomeBudgetUS, UFullBudgetUS, false}, {"both-plus1", USomeBudgetUS + 1, UFullBudgetUS + 1, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, prior := uTestReady(t)
			// Deterministic arbitrary total growth isolates exact ceilings; no native claim.
			o := uTestObservation(prior, prior.At.Add(20*time.Millisecond), tt.some, tt.full)
			var v UPressureVerdict
			if tt.fail {
				v = uTestReject(t, p, prior, o, UHardVeto)
			} else {
				v = uTestApply(t, p, &prior, o)
				if v.State != UShortEmbargo || !v.Embargo {
					t.Fatalf("rolling equality changed embargo: %+v", v)
				}
			}
			if !v.RollingValid || v.RollingSomeUS != tt.some || v.RollingFullUS != tt.full ||
				o.PSIReadEnd.Sub(v.Anchor.PSIReadEnd) <= UWindow {
				t.Fatalf("absolute budget/overcoverage lost: %+v", v)
			}
		})
	}
}

func TestUPressureEmbargoRecoveryAndOriginalClock(t *testing.T) {
	p, prior := uTestReady(t)
	original := p.prev.PSIReadStart
	v := uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 2000, 400))
	if v.State != UShortEmbargo || !v.Ready || !v.Embargo || v.ShortError == nil ||
		v.ShortError.Clauses != PressureSomeInterval|PressureFullInterval ||
		!v.IncidentStart.Equal(original) || !v.IncidentDeadline.Equal(original.Add(UQuietInterval)) {
		t.Fatalf("short-only incorrect embargo/clock: %+v", v)
	}
	o := uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
	v = uTestApply(t, p, &prior, o)
	if v.State != URecoveryEmbargo || !v.Embargo || !v.RecoveryAt.Equal(o.ProofFinished) {
		t.Fatalf("first normal proof not recovery: %+v", v)
	}
	recovery := v.RecoveryAt
	for i := 1; i <= 5; i++ {
		v = uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0))
		want := URecoveryEmbargo
		if i == 5 {
			want = UNormal
		}
		if v.State != want || v.Embargo != (want != UNormal) || !v.Ready ||
			!v.RecoveryAt.Equal(recovery) || !v.IncidentStart.Equal(original) ||
			v.RollingSomeUS != 2000 || v.RollingFullUS != 400 {
			t.Fatalf("proof %d premature release/renewed history or clock: %+v", i, v)
		}
	}
	if !p.progress.incidentStart.IsZero() || !p.progress.recoveryAt.IsZero() {
		t.Fatal("completed episode active")
	}
	original = p.prev.PSIReadStart
	v = uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 2000, 400))
	if v.State != UShortEmbargo || !v.IncidentStart.Equal(original) {
		t.Fatalf("new episode clock: %+v", v)
	}
}

func TestUPressureEscalationAndHardDominance(t *testing.T) {
	for _, tt := range []struct {
		name     string
		recovery bool
		edit     func(*UObservation)
		want     UPressureState
	}{
		{"second-short", false, func(o *UObservation) { o.Pressure.Some.TotalUS += 2000 }, UHardVeto},
		{"recurrence", true, func(o *UObservation) { o.Pressure.Full.TotalUS += 400 }, UHardVeto},
		{"avg10", true, func(o *UObservation) { o.Pressure.Some.Avg10 = 1.00001 }, UHardVeto},
		{"full-avg10", true, func(o *UObservation) { o.Pressure.Full.Avg10 = .10001 }, UHardVeto},
		{"headroom", true, func(o *UObservation) { o.Pressure.AvailableBytes-- }, UHardVeto},
		{"headroom-overflow", true, func(o *UObservation) { o.Uncharged = math.MaxUint64 }, UEssentialUnknown},
		{"rolling", true, func(o *UObservation) { o.Pressure.Full.TotalUS += UFullBudgetUS }, UHardVeto},
		{"raw-reset", true, func(o *UObservation) { o.Pressure.Full.TotalUS-- }, UEssentialUnknown},
		{"unknown-cutoff", true, func(o *UObservation) { o.RelevantCutoff = o.ProofFinished }, UEssentialUnknown},
		{"invalid-average", true, func(o *UObservation) { o.Pressure.Some.Avg60 = math.NaN() }, UEssentialUnknown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, prior := uTestReady(t)
			original := p.prev.PSIReadStart
			uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 2000, 400))
			if tt.recovery {
				uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0))
			}
			o := uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
			tt.edit(&o)
			v := uTestReject(t, p, prior, o, tt.want)
			if !v.FaultAt.Equal(original) || !v.IncidentStart.Equal(original) {
				t.Fatalf("renewed fault origin: %+v", v)
			}
		})
	}
}

func TestUPressureStrictIncidentAndFinalProofClocks(t *testing.T) {
	for _, offset := range []time.Duration{-time.Nanosecond, 0, time.Nanosecond} {
		p, prior := uTestReady(t)
		v := uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 2000, 400))
		o := uTestObservation(prior, v.IncidentDeadline.Add(offset).Add(-100*time.Microsecond), 0, 0)
		if offset < 0 {
			v = uTestApply(t, p, &prior, o)
			if v.State != URecoveryEmbargo {
				t.Fatalf("before strict deadline: %+v", v)
			}
		} else {
			uTestReject(t, p, prior, o, UHardVeto)
		}
	}
	p, prior := uTestReady(t)
	v := uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 2000, 400))
	o := uTestObservation(prior, v.IncidentDeadline.Add(-200*time.Microsecond), 0, 0)
	c := p.Evaluate(prior, o)
	if c.Verdict.State != URecoveryEmbargo || c.Verdict.Err != nil {
		t.Fatalf("early candidate: %+v", c.Verdict)
	}
	if c.Finalize(v.IncidentDeadline.Add(-time.Nanosecond)) != nil {
		t.Fatalf("early final refused: %+v", c.Verdict)
	}
	if c.Finalize(v.IncidentDeadline) == nil || c.Verdict.State != UHardVeto || p.Commit(c) == nil {
		t.Fatal("late guard endpoint passed")
	}
}

func TestUPressureCadenceBoundsAndHistoryFailure(t *testing.T) {
	p, prior := uTestReady(t)
	uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(100*time.Millisecond), 0, 0))
	uTestReject(t, p, prior, uTestObservation(prior, prior.At.Add(100*time.Millisecond+time.Nanosecond), 0, 0), UEssentialUnknown)
	o := uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
	o.ProofFinished = o.ProofStarted.Add(5 * time.Millisecond)
	uTestApply(t, p, &prior, o)
	o = uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
	o.ProofFinished = o.ProofStarted.Add(5*time.Millisecond + time.Nanosecond)
	uTestReject(t, p, prior, o, UEssentialUnknown)
	o = uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
	o.PSIReadStart = o.PSIReadEnd.Add(time.Nanosecond)
	uTestReject(t, p, prior, o, UEssentialUnknown)
	o = uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
	o.ProofStarted = p.prev.ProofFinished.Add(-time.Nanosecond)
	uTestReject(t, p, prior, o, UEssentialUnknown)
	p.history = [uHistorySize]uHistorySlot{}
	uTestReject(t, p, prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0), UEssentialUnknown)
	if !p.progress.ready {
		t.Fatal("history loss silently reprimed")
	}
}

func TestUPressureTransactionalCandidate(t *testing.T) {
	p, prior := uTestReady(t)
	o := uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
	c := p.Evaluate(prior, o)
	if c.Verdict.Err != nil || p.Commit(c) == nil {
		t.Fatal("unfinalized commit")
	}
	other := p.Evaluate(prior, o)
	if c.Finalize(o.ProofFinished) != nil || other.Finalize(o.ProofFinished) != nil {
		t.Fatal("bad finalize")
	}
	if p.Commit(c) != nil || p.Commit(other) == nil {
		t.Fatal("stale commit allowed")
	}
	prior = o.Pressure
	o = uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
	c = p.Evaluate(prior, o)
	if c.Finalize(o.ProofStarted.Add(5*time.Millisecond)) != nil {
		t.Fatal("exact final elapsed bound rejected")
	}
	if c.Finalize(o.ProofStarted.Add(5*time.Millisecond+time.Nanosecond)) == nil || p.Commit(c) == nil {
		t.Fatal("late final endpoint allowed")
	}
}

func TestUPressureStageRollbackAndCompletionStamp(t *testing.T) {
	p, prior := uTestReady(t)
	uTestApply(t, p, &prior, uTestObservation(prior, prior.At.Add(20*time.Millisecond), 2000, 400))
	o := uTestObservation(prior, prior.At.Add(20*time.Millisecond), 0, 0)
	c := p.Evaluate(prior, o)
	if c.Finalize(o.ProofFinished) != nil {
		t.Fatal(c.Verdict.Err)
	}
	before := *p
	finish, rollback, err := p.Stage(c)
	if err != nil || finish == nil || rollback == nil {
		t.Fatal(err)
	}
	rollback()
	if *p != before {
		t.Fatal("rollback did not restore exact accepted state/history")
	}
	finish, rollback, err = p.Stage(c)
	if err != nil {
		t.Fatal(err)
	}
	finalAt := o.ProofFinished.Add(time.Microsecond)
	finish(finalAt)
	if !p.prev.ProofFinished.Equal(finalAt) || !p.report.Current.ProofFinished.Equal(finalAt) ||
		!p.progress.recoveryAt.Equal(finalAt) || !p.report.RecoveryAt.Equal(finalAt) ||
		!p.history[c.bucket%uHistorySize].obs.ProofFinished.Equal(finalAt) {
		t.Fatal("stage finish did not stamp actual guard endpoint")
	}
	after := *p
	rollback()
	if *p != after {
		t.Fatal("rollback after successful finish changed accepted state")
	}
}
