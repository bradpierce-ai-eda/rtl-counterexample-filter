//go:build linux && (amd64 || arm64)

package linux

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"testing"
)

// V2 is diagnostic-only. Do not change the V1 arm or fixture cardinality for
// normal qualification, and reject the incompatible V2 arm before allocation.
func nativeVDiagnosticArm(v, v2 string, slots int, negative, race bool) (bool, bool, error) {
	if v != "" && v != "1" || v2 != "" && v2 != "1" {
		return false, false, fmt.Errorf("invalid V/V2 diagnostic arm")
	}
	if v == "1" && (negative || race) {
		return false, false, fmt.Errorf("V diagnostic requires ordinary positive fixture")
	}
	if v2 == "1" && (v != "1" || slots != 4 || negative || race) {
		return false, false, fmt.Errorf("V2 diagnostic requires V arm and ordinary four-positive fixture")
	}
	return v == "1", v2 == "1", nil
}

// V2 wire is independent of the original 166-byte V1 representation. Each
// 67-byte little-endian row starts with the matching V1 index:u16, flags:u8,
// TID_start:u32, TID_end:u32, then seven i64 values: wall_start_before,
// wall_start_after, wall_end_before, wall_end_after, wall_unlock_after
// (offsets from V's origin), and cumulative thread CPU start/end. Unknown
// values are identified by the flags, not interpreted as measured zero.
const v2WireSize = 67
const v2RowPrefix = "V2_RAW_SAMPLE b64="
const v2MetadataMax = 4096

func v2CheckReceiptBounds() error {
	if e := vCheckReceiptBounds(); e != nil {
		return e
	}
	if v2RecordLimit != 2500 || v2RecordLimit >= vRecordCap {
		return fmt.Errorf("V2 cap inconsistent with bounded V1 record storage")
	}
	// Combined supplemental V1+V2 output (including separate failure slot)
	// stays under V1's existing 1MiB semantic limit. No payload capture or
	// work envelope changes; the original U receipt cap is unchanged.
	rowBytes := len(vRowPrefix) + base64.StdEncoding.EncodedLen(vWireSize) + 1 +
		len(v2RowPrefix) + base64.StdEncoding.EncodedLen(v2WireSize) + 1
	if n := (v2RecordLimit+1)*rowBytes + vMetadataMax + v2MetadataMax; n > 1<<20 {
		return fmt.Errorf("combined V1/V2 supplemental encoded receipt exceeds 1MiB: %d", n)
	}
	return nil
}

func encodeV2Record(r vRecord) string {
	var b [v2WireSize]byte
	binary.LittleEndian.PutUint16(b[0:2], r.Index)
	m := r.V2
	b[2] = uint8(m.Flags)
	binary.LittleEndian.PutUint32(b[3:7], m.TIDStart)
	binary.LittleEndian.PutUint32(b[7:11], m.TIDEnd)
	for i, value := range [...]int64{m.StartBeforeNS, m.StartAfterNS, m.EndBeforeNS,
		m.EndAfterNS, m.UnlockAfterNS, m.CPUStartNS, m.CPUEndNS} {
		offset := 11 + i*8
		binary.LittleEndian.PutUint64(b[offset:offset+8], uint64(value))
	}
	return base64.StdEncoding.EncodeToString(b[:])
}

// Independent validation uses only the emitted V1 row and its same-index V2
// data. It does not call the recorder's in-guard validator. The complete V1/U
// timing join and whole proof bound are checked separately by their oracle.
func checkNativeV2Record(r vRecord, index int, accepted bool) error {
	bad := func(reason string) error { return fmt.Errorf("V2 attempt %d: %s", index, reason) }
	if index < 0 || index > v2RecordLimit || int(r.Index) != index || r.Invalid ||
		r.Phase >= vPhaseCount || r.StartNS < 0 || r.EndNS < r.StartNS ||
		accepted && (r.Status != vStatusAccepted || r.Phase != vPhasePolicy) ||
		!accepted && r.Status != vStatusRejected {
		return bad("invalid V1 index/status/clock join")
	}
	m := r.V2
	if r.Phase < vPhaseScopes {
		if m != (v2ScopeRecord{}) {
			return bad("measurement claimed before scope-sweep phase")
		}
		// A refusal in an earlier phase has no scope measurement.
		return nil
	}
	// A measurement failure retains its raw, explicitly invalid evidence;
	// it cannot qualify either a complete diagnostic or an accepted row.
	const startOnly = v2Pin | v2StartKnown | v2Unlocked
	const complete = startOnly | v2EndKnown
	if m.Flags != startOnly && m.Flags != complete {
		return bad("invalid, incomplete starting measurement, or missing unlock")
	}
	if (accepted || r.Phase > vPhaseScopes) && m.Flags != complete {
		return bad("completed sweep missing ending measurement")
	}
	var scopeStart = r.StartNS
	for i := vPhaseIdentity; i < vPhaseScopes; i++ {
		if r.PhaseNS[i] < 0 || r.PhaseNS[i] > math.MaxInt64-scopeStart {
			return bad("invalid V1 preceding phase sum")
		}
		scopeStart += r.PhaseNS[i]
	}
	if r.PhaseNS[vPhaseScopes] < 0 || r.PhaseNS[vPhaseScopes] > math.MaxInt64-scopeStart {
		return bad("invalid V1 scope phase sum")
	}
	scopeEnd := scopeStart + r.PhaseNS[vPhaseScopes]
	if scopeEnd > r.EndNS || m.TIDStart == 0 || m.CPUStartNS < 0 ||
		m.StartBeforeNS < scopeStart || m.StartAfterNS < m.StartBeforeNS ||
		m.UnlockAfterNS < m.StartAfterNS || m.UnlockAfterNS > scopeEnd {
		return bad("starting CPU read or unlock outside scope phase")
	}
	if m.Flags == startOnly {
		if m.TIDEnd != 0 || m.EndBeforeNS != 0 || m.EndAfterNS != 0 || m.CPUEndNS != 0 {
			return bad("partial scope refusal claimed an unmeasured end")
		}
		return nil
	}
	if m.TIDEnd != m.TIDStart || m.EndBeforeNS < m.StartAfterNS ||
		m.EndAfterNS < m.EndBeforeNS || m.UnlockAfterNS < m.EndAfterNS ||
		m.CPUEndNS < m.CPUStartNS {
		return bad("ending thread identity, CPU clock, or wall bracket mismatch")
	}
	// CPU sample points lie somewhere within their two monotonic read
	// brackets. The possible elapsed interval is [end_before-start_after,
	// end_after-start_before]; no exact off-CPU attribution is implied.
	if m.CPUEndNS-m.CPUStartNS > m.EndAfterNS-m.StartBeforeNS {
		return bad("thread CPU delta outside conservative wall upper bound")
	}
	return nil
}

func verifyNativeV2Trace(v *vRecorder, completed bool) error {
	if v == nil || !v.v2Enabled || v.accepted < 0 || v.accepted > v2RecordLimit || v.active || v.prepared {
		return fmt.Errorf("V2 diagnostic record count/arm/open record mismatch")
	}
	for i := 0; i < v.accepted; i++ {
		if e := checkNativeV2Record(v.records[i], i, true); e != nil {
			return e
		}
	}
	if v.hasRejected {
		if e := checkNativeV2Record(v.rejected, v.accepted, false); e != nil {
			return e
		}
		if completed {
			return fmt.Errorf("completed V2 diagnostic contained a first refusal")
		}
	} else if completed && v.accepted == 0 {
		return fmt.Errorf("missing observations in completed V2 diagnostic")
	}
	return nil
}

func logNativeV2Trace(t *testing.T, v *vRecorder) {
	t.Helper()
	t.Logf("V2_RAW_SCHEMA=v2 accepted=%d rejected=%t wire_bytes=%d encoded_row_bytes=%d cap=%d fields=index,flags,tid_start,tid_end,start_before_ns,start_after_ns,end_before_ns,end_after_ns,unlock_after_ns,cpu_start_ns,cpu_end_ns flags=pin:1,start_known:2,end_known:4,unlocked:8,invalid:16",
		v.accepted, v.hasRejected, v2WireSize, base64.StdEncoding.EncodedLen(v2WireSize), v2RecordLimit)
	n := min(v2RecordLimit, max(0, v.accepted))
	for i := 0; i < n; i++ {
		t.Log(v2RowPrefix + encodeV2Record(v.records[i]))
	}
	if v.hasRejected {
		t.Log(v2RowPrefix + encodeV2Record(v.rejected))
		t.Logf("V2_FIRST_REFUSAL index=%d phase=%d v2_flags=%d", v.rejected.Index, v.rejected.Phase, v.rejected.V2.Flags)
	}
	if n == 0 {
		t.Log("V2_ACCEPTED_DISTRIBUTION n=0")
		return
	}
	// All records are exported even on refusal. A malformed accepted
	// record makes summary arithmetic unavailable, never silently filtered.
	for i := 0; i < n; i++ {
		if e := checkNativeV2Record(v.records[i], i, true); e != nil {
			t.Log("V2_ACCEPTED_DISTRIBUTION=HOLD; malformed accepted row")
			return
		}
	}
	var values [v2RecordLimit]int64
	emit := func(name string, measure func(v2ScopeRecord) int64) {
		for i := 0; i < n; i++ {
			values[i] = measure(v.records[i].V2)
		}
		slices.Sort(values[:n])
		t.Logf("V2_ACCEPTED_DISTRIBUTION metric=%s n=%d min_ns=%d median_lower_ns=%d p95_nearest_rank_ns=%d max_ns=%d",
			name, n, values[0], values[(n-1)/2], values[(95*n+99)/100-1], values[n-1])
	}
	emit("thread_cpu", func(m v2ScopeRecord) int64 { return m.CPUEndNS - m.CPUStartNS })
	emit("scope_wall_lower", func(m v2ScopeRecord) int64 { return m.EndBeforeNS - m.StartAfterNS })
	emit("scope_wall_upper", func(m v2ScopeRecord) int64 { return m.EndAfterNS - m.StartBeforeNS })
	emit("wall_bracket_uncertainty", func(m v2ScopeRecord) int64 {
		return (m.EndAfterNS - m.EndBeforeNS) + (m.StartAfterNS - m.StartBeforeNS)
	})
	emit("wall_minus_thread_cpu_lower", func(m v2ScopeRecord) int64 { return max(0, (m.EndBeforeNS-m.StartAfterNS)-(m.CPUEndNS-m.CPUStartNS)) })
	emit("wall_minus_thread_cpu_upper", func(m v2ScopeRecord) int64 { return (m.EndAfterNS - m.StartBeforeNS) - (m.CPUEndNS - m.CPUStartNS) })
}

func TestV2DiagnosticArmRequiresFourPositive(t *testing.T) {
	for _, tc := range []struct {
		name, v, v2              string
		slots                    int
		negative, race, wantFail bool
		wantV, wantV2            bool
	}{
		{name: "unarmed original", slots: 4, negative: true, race: true},
		{name: "V1 ordinary two", v: "1", slots: 2, wantV: true},
		{name: "V1 ordinary four", v: "1", slots: 4, wantV: true},
		{name: "V2 ordinary four", v: "1", v2: "1", slots: 4, wantV: true, wantV2: true},
		{name: "V2 without V", v2: "1", slots: 4, wantFail: true},
		{name: "V2 ordinary two", v: "1", v2: "1", slots: 2, wantFail: true},
		{name: "V2 negative", v: "1", v2: "1", slots: 4, negative: true, wantFail: true},
		{name: "V2 race", v: "1", v2: "1", slots: 4, race: true, wantFail: true},
		{name: "invalid V", v: "0", slots: 4, wantFail: true},
		{name: "invalid V2", v: "1", v2: "0", slots: 4, wantFail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, v2, e := nativeVDiagnosticArm(tc.v, tc.v2, tc.slots, tc.negative, tc.race)
			if (e != nil) != tc.wantFail || v != tc.wantV || v2 != tc.wantV2 {
				t.Fatalf("unexpected diagnostic arm: V=%t V2=%t err=%v", v, v2, e)
			}
		})
	}
}

func TestV2NativeReceiptIndependentJoinAndBounds(t *testing.T) {
	if e := v2CheckReceiptBounds(); e != nil {
		t.Fatal(e)
	}
	r := vRecord{StartNS: 100, EndNS: 1000, Phase: vPhasePolicy, Context: vContextPreStart, Status: vStatusAccepted,
		V2: v2ScopeRecord{StartBeforeNS: 510, StartAfterNS: 520, EndBeforeNS: 565, EndAfterNS: 570,
			UnlockAfterNS: 580, CPUStartNS: 1000, CPUEndNS: 1045, TIDStart: 42, TIDEnd: 42,
			Flags: v2Pin | v2StartKnown | v2EndKnown | v2Unlocked}}
	for i := range r.PhaseNS {
		r.PhaseNS[i] = 100
	}
	v := &vRecorder{v2Enabled: true, accepted: 1}
	v.records[0] = r
	if e := verifyNativeV2Trace(v, true); e != nil {
		t.Fatal(e)
	}
	b, e := base64.StdEncoding.DecodeString(encodeV2Record(r))
	if e != nil || len(b) != v2WireSize || binary.LittleEndian.Uint16(b[:2]) != 0 ||
		b[2] != r.V2.Flags || binary.LittleEndian.Uint32(b[3:7]) != 42 || binary.LittleEndian.Uint32(b[7:11]) != 42 ||
		int64(binary.LittleEndian.Uint64(b[11:19])) != 510 || int64(binary.LittleEndian.Uint64(b[59:67])) != 1045 {
		t.Fatalf("invalid fixed V2 wire bytes=%d err=%v", len(b), e)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*vRecord)
	}{
		{"index", func(r *vRecord) { r.Index++ }},
		{"wrong thread", func(r *vRecord) { r.V2.TIDEnd++ }},
		{"unknown thread", func(r *vRecord) { r.V2.TIDStart = 0 }},
		{"no unlock", func(r *vRecord) { r.V2.Flags &^= v2Unlocked }},
		{"unknown flag", func(r *vRecord) { r.V2.Flags |= 128 }},
		{"invalid clock", func(r *vRecord) { r.V2.Flags |= v2Invalid }},
		{"missing sample", func(r *vRecord) { r.V2.Flags &^= v2EndKnown }},
		{"before scope", func(r *vRecord) { r.V2.StartBeforeNS = 499 }},
		{"after scope", func(r *vRecord) { r.V2.UnlockAfterNS = 601 }},
		{"unordered start", func(r *vRecord) { r.V2.StartAfterNS = 509 }},
		{"unordered end", func(r *vRecord) { r.V2.EndBeforeNS = 519 }},
		{"regressed CPU", func(r *vRecord) { r.V2.CPUEndNS = 999 }},
		{"impossible CPU", func(r *vRecord) { r.V2.CPUEndNS = 1061 }},
		{"missing measurement", func(r *vRecord) { r.V2 = v2ScopeRecord{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v.records[0] = r
			tc.mutate(&v.records[0])
			if e := verifyNativeV2Trace(v, true); e == nil {
				t.Fatal("corrupt V2 accepted receipt promoted")
			}
		})
	}
	v.records[0] = r
	// Rejections before scope measurement and during the sweep remain
	// distinguishable from complete diagnostic evidence.
	v.hasRejected = true
	v.rejected = vRecord{Index: 1, StartNS: 2000, EndNS: 2100, Phase: vPhaseIdentity,
		Context: vContextObserve, Status: vStatusRejected}
	v.rejected.PhaseNS[vPhaseIdentity] = 100
	if e := verifyNativeV2Trace(v, false); e != nil {
		t.Fatal(e)
	}
	v.rejected.V2 = r.V2
	if e := verifyNativeV2Trace(v, false); e == nil {
		t.Fatal("scope measurement claimed before scope phase")
	}
	v.rejected = vRecord{Index: 1, StartNS: 2000, EndNS: 2500, Phase: vPhaseScopes,
		Context: vContextObserve, Status: vStatusRejected,
		V2: v2ScopeRecord{StartBeforeNS: 2410, StartAfterNS: 2420, UnlockAfterNS: 2470,
			CPUStartNS: 2000, TIDStart: 42, Flags: v2Pin | v2StartKnown | v2Unlocked}}
	for i := vPhaseIdentity; i <= vPhaseScopes; i++ {
		v.rejected.PhaseNS[i] = 100
	}
	if e := verifyNativeV2Trace(v, false); e != nil {
		t.Fatal(e)
	}
	if e := verifyNativeV2Trace(v, true); e == nil {
		t.Fatal("V2 rejected scope promoted to completed diagnostic")
	}
	v.rejected.V2.Flags &^= v2Unlocked
	if e := verifyNativeV2Trace(v, false); e == nil {
		t.Fatal("unreleased diagnostic pin accepted")
	}
	v.rejected.V2.Flags |= v2Unlocked
	v.rejected.V2.CPUEndNS = 1
	if e := verifyNativeV2Trace(v, false); e == nil {
		t.Fatal("unmeasured partial ending clock accepted")
	}
	v.hasRejected = false
	v.accepted = v2RecordLimit + 1
	if e := verifyNativeV2Trace(v, false); e == nil {
		t.Fatal("V2 over-cap receipt accepted")
	}
}
