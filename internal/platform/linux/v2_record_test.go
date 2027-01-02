package linux

import (
	"math"
	"testing"
	"time"
)

// Arithmetic tests, not evidence that a clock is available or a native
// proof met its bound. The parent phase contains both reads and pin/unpin.
const (
	v2TestScopeStart int64 = 100
	v2TestScopeEnd   int64 = 300
)

func v2TestCompleteRecord() v2ScopeRecord {
	return v2ScopeRecord{
		StartBeforeNS: 120, StartAfterNS: 130,
		EndBeforeNS: 250, EndAfterNS: 260, UnlockAfterNS: 270,
		CPUStartNS: 5000, CPUEndNS: 5110, TIDStart: 23, TIDEnd: 23,
		Flags: v2Pin | v2StartKnown | v2EndKnown | v2Unlocked,
	}
}

func TestV2ScopeRecordCompleteBounds(t *testing.T) {
	// CPU can exceed the elapsed wall lower bound (120) but not the upper
	// bound (140), given the clock read sampling point uncertainty.
	for _, tc := range []struct {
		name  string
		delta int64
		valid bool
	}{
		{"zero-cpu-delta", 0, true},
		{"below-wall-lower", 110, true},
		{"at-wall-lower", 120, true},
		{"between-wall-brackets", 130, true},
		{"at-wall-upper", 140, true},
		{"above-wall-upper", 141, false},
		{"negative-cpu-delta", -1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := v2TestCompleteRecord()
			v.CPUEndNS = v.CPUStartNS + tc.delta
			if got := v.complete(v2TestScopeStart, v2TestScopeEnd); got != tc.valid {
				t.Fatalf("CPU delta %d: complete=%t want=%t", tc.delta, got, tc.valid)
			}
		})
	}
	// Flags, not nonzero sentinels, convey sample presence. Exercise
	// cumulative CPU and monotonic wall clock arithmetic near its limits.
	for _, n := range []int64{0, math.MaxInt64} {
		v := v2ScopeRecord{
			StartBeforeNS: n, StartAfterNS: n, EndBeforeNS: n, EndAfterNS: n,
			UnlockAfterNS: n, CPUStartNS: n, CPUEndNS: n,
			TIDStart: 1, TIDEnd: 1, Flags: v2Pin | v2StartKnown | v2EndKnown | v2Unlocked,
		}
		if !v.complete(n, n) {
			t.Fatalf("valid zero-width bracket at %d refused: %+v", n, v)
		}
	}
}

func TestV2ScopeRecordRefusesMissingContradictoryEvidence(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*v2ScopeRecord)
	}{
		{"no-pin", func(v *v2ScopeRecord) { v.Flags &^= v2Pin }},
		{"no-start", func(v *v2ScopeRecord) { v.Flags &^= v2StartKnown }},
		{"no-end", func(v *v2ScopeRecord) { v.Flags &^= v2EndKnown }},
		{"no-unlock", func(v *v2ScopeRecord) { v.Flags &^= v2Unlocked }},
		{"marked-invalid", func(v *v2ScopeRecord) { v.Flags |= v2Invalid }},
		{"unknown-flag", func(v *v2ScopeRecord) { v.Flags |= 0x80 }},
		{"missing-start-tid", func(v *v2ScopeRecord) { v.TIDStart = 0 }},
		{"missing-end-tid", func(v *v2ScopeRecord) { v.TIDEnd = 0 }},
		{"matching-zero-tids", func(v *v2ScopeRecord) { v.TIDStart, v.TIDEnd = 0, 0 }},
		{"different-tid", func(v *v2ScopeRecord) { v.TIDEnd++ }},
		{"start-outside-scope", func(v *v2ScopeRecord) { v.StartBeforeNS = v2TestScopeStart - 1 }},
		{"start-bracket-reversed", func(v *v2ScopeRecord) { v.StartAfterNS = v.StartBeforeNS - 1 }},
		{"end-before-start-read", func(v *v2ScopeRecord) { v.EndBeforeNS = v.StartAfterNS - 1 }},
		{"end-bracket-reversed", func(v *v2ScopeRecord) { v.EndAfterNS = v.EndBeforeNS - 1 }},
		{"unlock-before-end-read", func(v *v2ScopeRecord) { v.UnlockAfterNS = v.EndAfterNS - 1 }},
		{"unlock-outside-scope", func(v *v2ScopeRecord) { v.UnlockAfterNS = v2TestScopeEnd + 1 }},
		{"negative-cpu-start", func(v *v2ScopeRecord) { v.CPUStartNS = -1; v.CPUEndNS = 10 }},
		{"negative-cpu-end", func(v *v2ScopeRecord) { v.CPUEndNS = -1 }},
		{"cpu-clock-regressed", func(v *v2ScopeRecord) { v.CPUEndNS = v.CPUStartNS - 1 }},
		{"cpu-clock-overflow-trap", func(v *v2ScopeRecord) { v.CPUStartNS, v.CPUEndNS = math.MinInt64, math.MaxInt64 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := v2TestCompleteRecord()
			tc.edit(&v)
			if v.complete(v2TestScopeStart, v2TestScopeEnd) {
				t.Fatalf("malformed V2 record permitted: %+v", v)
			}
		})
	}
	v := v2TestCompleteRecord()
	if v.complete(v2TestScopeEnd, v2TestScopeStart) || v.complete(-1, v2TestScopeEnd) {
		t.Fatal("invalid parent scope interval permitted")
	}
	v.StartBeforeNS = math.MinInt64
	if v.complete(math.MinInt64, math.MaxInt64) {
		t.Fatal("negative wall offsets can overflow interval arithmetic")
	}
}

// vTestPhases records its scope phase at start+400us..500us. The nested
// V2 measure does not add a new permission or proof clock.
func v2TestMeasurement(r *vRecorder, start time.Time) v2ScopeRecord {
	s := int64(start.Sub(r.origin))
	return v2ScopeRecord{
		StartBeforeNS: s + 401000, StartAfterNS: s + 405000,
		EndBeforeNS: s + 485000, EndAfterNS: s + 490000, UnlockAfterNS: s + 495000,
		CPUStartNS: 700000, CPUEndNS: 775000, TIDStart: 22, TIDEnd: 22,
		Flags: v2Pin | v2StartKnown | v2EndKnown | v2Unlocked,
	}
}

func v2TestStage(r *vRecorder, start time.Time, index int) v2ScopeRecord {
	r.begin(start, vContextObserve, index)
	vTestPhases(r, start)
	v := v2TestMeasurement(r, start)
	r.current.V2 = v
	return v
}

func TestV2RecorderCommitJoinAndFirstRefusal(t *testing.T) {
	origin := time.Now()
	r := newVRecorder(origin)
	r.v2Enabled = true
	start := origin.Add(time.Millisecond)
	v := v2TestStage(r, start, 0)
	if e := r.prepare(start.Add(900*time.Microsecond), 0); e != nil || r.accepted != 0 {
		t.Fatalf("valid V2 staging failed or published early: count=%d err=%v", r.accepted, e)
	}
	r.accept(start.Add(time.Millisecond))
	first := r.records[0]
	if first.V2 != v || first.Index != 0 || first.Status != vStatusAccepted || r.accepted != 1 {
		t.Fatalf("V2 record not joined to original V slot: %+v", first)
	}
	start = origin.Add(10 * time.Millisecond)
	v = v2TestStage(r, start, 1)
	if e := r.prepare(start.Add(900*time.Microsecond), 1); e != nil {
		t.Fatal(e)
	}
	// Original final guard rejects after successful recorder preparation.
	// Its refusal owns the disposition, not CPU/wall evidence.
	r.reject(start.Add(5*time.Millisecond + time.Nanosecond))
	refused := r.rejected
	if r.accepted != 1 || !r.hasRejected || r.records[0] != first || refused.V2 != v || refused.Index != 1 || refused.Invalid || refused.Status != vStatusRejected {
		t.Fatalf("V2 late refusal did not retain correct attempted record: %+v", refused)
	}
	start = origin.Add(20 * time.Millisecond)
	v2TestStage(r, start, 1)
	if e := r.prepare(start.Add(time.Millisecond), 1); e == nil {
		t.Fatal("V2 evidence cannot override a first refusal")
	}
	r.reject(start.Add(time.Millisecond))
	if r.rejected != refused || r.records[0] != first || r.accepted != 1 {
		t.Fatal("first V2 refusal or accepted history overwritten")
	}
}

func TestV2RecorderRequiresFreshCompleteMeasurement(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*v2ScopeRecord)
	}{
		{"missing-measurement", func(v *v2ScopeRecord) { *v = v2ScopeRecord{} }},
		{"partial-measurement", func(v *v2ScopeRecord) { v.Flags &^= v2EndKnown }},
		{"invalid-measurement", func(v *v2ScopeRecord) { v.Flags |= v2Invalid }},
		{"different-thread", func(v *v2ScopeRecord) { v.TIDEnd++ }},
		{"escaped-parent-phase", func(v *v2ScopeRecord) { v.UnlockAfterNS += 100000 }},
		{"contradictory-cpu-delta", func(v *v2ScopeRecord) { v.CPUEndNS += 100000 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			origin := time.Now()
			r := newVRecorder(origin)
			r.v2Enabled = true
			start := origin.Add(time.Millisecond)
			v2TestStage(r, start, 0)
			if e := r.prepare(start.Add(time.Millisecond), 0); e != nil {
				t.Fatal(e)
			}
			r.accept(start.Add(2 * time.Millisecond))
			first := r.records[0]
			start = origin.Add(10 * time.Millisecond)
			r.begin(start, vContextObserve, 1)
			if r.current.V2 != (v2ScopeRecord{}) {
				t.Fatal("next proof inherited V2 measurement from prior acceptance")
			}
			vTestPhases(r, start)
			v := v2TestMeasurement(r, start)
			tc.edit(&v)
			r.current.V2 = v
			if e := r.prepare(start.Add(time.Millisecond), 1); e == nil || r.accepted != 1 {
				t.Fatalf("incomplete/contradictory V2 accepted: count=%d err=%v", r.accepted, e)
			}
			r.reject(start.Add(time.Millisecond))
			if !r.hasRejected || r.rejected.V2 != v || !r.rejected.Invalid || r.records[0] != first || r.accepted != 1 {
				t.Fatalf("invalid V2 refusal not retained: %+v", r.rejected)
			}
		})
	}
	// Unarmed V1 retains its original transaction and a zero V2 field.
	r := newVRecorder(time.Now())
	start := r.origin.Add(time.Millisecond)
	if e := vTestPrepare(r, start, 0); e != nil {
		t.Fatal(e)
	}
	r.accept(start.Add(time.Millisecond))
	if r.records[0].V2 != (v2ScopeRecord{}) || r.accepted != 1 {
		t.Fatal("V1-only trace was contaminated by V2")
	}
}

func TestV2RecorderBoundAndNoAllocationPerAttempt(t *testing.T) {
	origin := time.Now()
	r := newVRecorder(origin)
	r.v2Enabled = true
	appendOne := func() error {
		i := r.accepted
		start := origin.Add(time.Duration(i+1) * time.Millisecond)
		v2TestStage(r, start, i)
		if err := r.prepare(start.Add(time.Millisecond), i); err != nil {
			return err
		}
		r.accept(start.Add(time.Millisecond))
		return nil
	}
	if allocs := testing.AllocsPerRun(100, func() {
		if err := appendOne(); err != nil {
			panic(err)
		}
	}); allocs != 0 {
		t.Fatalf("V2 record allocated inside proof: %g allocations per attempt", allocs)
	}
	for r.accepted < v2RecordLimit {
		if err := appendOne(); err != nil {
			t.Fatalf("V2 refused before fixed capacity %d: %v", r.accepted, err)
		}
	}
	first, last := r.records[0], r.records[v2RecordLimit-1]
	start := origin.Add(time.Duration(r.accepted+1) * time.Millisecond)
	v := v2TestStage(r, start, r.accepted)
	if err := r.prepare(start.Add(time.Millisecond), r.accepted); err == nil {
		t.Fatal("V2 capacity exhaustion did not refuse")
	}
	r.reject(start.Add(time.Millisecond))
	if r.accepted != v2RecordLimit || r.records[0] != first || r.records[v2RecordLimit-1] != last || !r.hasRejected || !r.rejected.Invalid || r.rejected.V2 != v {
		t.Fatal("V2 capacity refusal overwrote bounded evidence")
	}
}
