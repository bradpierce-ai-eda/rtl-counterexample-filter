//go:build linux && (amd64 || arm64)

package linux

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"
	"unsafe"
)

// V1 wire record uses a fixed little-endian representation rather than the
// padded Go memory layout: index:u16, context/status/phase/invalid:u8 each,
// start/end/psi_start/psi_end:i64, psi_start_known/psi_end_known:u8 each,
// phase_ns:[9]i64, counts:[10]u32, max_scope_ns:i64, ordinal:u16, role:u8,
// incomplete_scope_ordinal:u16, incomplete_scope_role:u8.
const vWireSize = 166
const vRowPrefix = "V_RAW_SAMPLE b64="
const vMetadataMax = 4096
const vRecordCap = 4096

func vCheckReceiptBounds() error {
	if vPhaseCount != 9 || vCountCount != 10 ||
		unsafe.Sizeof(vRecord{}) > 256 ||
		unsafe.Sizeof(vRecorder{}.records) > 1<<20 ||
		len(vRecorder{}.records) != vRecordCap ||
		unsafe.Sizeof(vRecorder{}.rejected) != unsafe.Sizeof(vRecord{}) {
		return fmt.Errorf("V1 schema or allocated receipt exceeds reviewed envelope")
	}
	// Bound the supplemental semantic export; outer testing/CI transport
	// adds prefixes. Existing accepted U 4096 rows and 8192-byte capture
	// per payload stream remain; no application output allowance added.
	max := (vRecordCap+1)*(len(vRowPrefix)+base64.StdEncoding.EncodedLen(vWireSize)+1) + vMetadataMax
	if max > 1<<20 {
		return fmt.Errorf("V supplemental encoded receipt exceeds 1MiB")
	}
	return nil
}

func encodeVRecord(r vRecord) string {
	var b [vWireSize]byte
	i := 0
	u8 := func(v uint8) { b[i] = v; i++ }
	u16 := func(v uint16) { binary.LittleEndian.PutUint16(b[i:], v); i += 2 }
	u32 := func(v uint32) { binary.LittleEndian.PutUint32(b[i:], v); i += 4 }
	i64 := func(v int64) { binary.LittleEndian.PutUint64(b[i:], uint64(v)); i += 8 }
	flag := func(v bool) {
		if v {
			u8(1)
		} else {
			u8(0)
		}
	}
	u16(r.Index)
	u8(uint8(r.Context))
	u8(uint8(r.Status))
	u8(uint8(r.Phase))
	flag(r.Invalid)
	i64(r.StartNS)
	i64(r.EndNS)
	i64(r.PSIStartNS)
	i64(r.PSIEndNS)
	flag(r.HasPSIStart)
	flag(r.HasPSIEnd)
	for _, v := range r.PhaseNS {
		i64(v)
	}
	for _, v := range r.Counts {
		u32(v)
	}
	i64(r.MaxScopeNS)
	u16(r.MaxScopeOrdinal)
	u8(r.MaxScopeRole)
	u16(r.ScopeInProgressOrdinal)
	u8(r.ScopeInProgressRole)
	if i != len(b) {
		panic("V wire schema size mismatch")
	}
	return base64.StdEncoding.EncodeToString(b[:])
}

// Independent receipt checks: do not call recorder validation/preparation.
// The unchanged U trace provides independent accepted wall and PSI endpoints.
func checkNativeVRecord(r vRecord, index int, accepted bool, lastNS int64) error {
	bad := func(reason string) error { return fmt.Errorf("V attempt %d: %s", index, reason) }
	if r.Invalid || index < 0 || index > vRecordCap || int(r.Index) != index ||
		r.Context < vContextObserve || r.Context > vContextSettle ||
		r.Phase >= vPhaseCount || r.StartNS < lastNS || r.EndNS < r.StartNS {
		return bad("invalid status/context/clock/ordinal")
	}
	if accepted && (r.Status != vStatusAccepted || r.Phase != vPhasePolicy) ||
		!accepted && r.Status != vStatusRejected {
		return bad("accepted/rejected status or final phase mismatch")
	}
	var total int64
	for i, ns := range r.PhaseNS {
		if ns < 0 || ns > math.MaxInt64-total || (i > int(r.Phase) && ns != 0) {
			return bad("invalid disjoint phase duration")
		}
		total += ns
	}
	if total != r.EndNS-r.StartNS || accepted && total > int64(5*time.Millisecond) {
		return bad("phase sum/unchanged complete wall bound mismatch")
	}
	if r.MaxScopeNS < 0 || r.MaxScopeNS > r.PhaseNS[vPhaseScopes] ||
		uint32(r.MaxScopeOrdinal) > r.Counts[vCountScope] ||
		(r.MaxScopeOrdinal == 0 && (r.MaxScopeNS != 0 || r.MaxScopeRole != 0)) ||
		r.MaxScopeRole > uint8(Tool) ||
		uint32(r.ScopeInProgressOrdinal) > r.Counts[vCountScope] ||
		r.ScopeInProgressRole > uint8(Tool) ||
		r.ScopeInProgressOrdinal == 0 && r.ScopeInProgressRole != 0 ||
		r.ScopeInProgressOrdinal != 0 && (accepted || r.Phase != vPhaseScopes) ||
		r.Counts[vCountEOF] > r.Counts[vCountRead] || r.Counts[vCountEOF] > r.Counts[vCountBound] ||
		r.Counts[vCountAncestor] > MaxScopes || r.Counts[vCountScope] > MaxScopes {
		return bad("invalid nested scope summary or operation inventory")
	}
	var hostStart int64 = r.StartNS
	for i := vPhaseIdentity; i < vPhaseHost; i++ {
		hostStart += r.PhaseNS[i]
	}
	hostEnd := hostStart + r.PhaseNS[vPhaseHost]
	if (r.HasPSIEnd && !r.HasPSIStart) ||
		(!r.HasPSIStart && r.PSIStartNS != 0) ||
		(!r.HasPSIEnd && r.PSIEndNS != 0) ||
		(r.HasPSIStart && (r.Phase < vPhaseHost || r.PSIStartNS < hostStart || r.PSIStartNS > hostEnd)) ||
		(r.HasPSIEnd && (r.PSIEndNS < r.PSIStartNS || r.PSIEndNS > hostEnd)) ||
		(accepted && (!r.HasPSIStart || !r.HasPSIEnd)) {
		return bad("invalid nested PSI read bracket")
	}
	if accepted {
		scopes, ancestors := r.Counts[vCountScope], r.Counts[vCountAncestor]
		// Complete control inventory: 14 controls per scope/ancestor
		// (provider inclusive reused for its ancestor), plus roster
		// cgroup.procs per scope/root/supervisor. Each has fresh EOF.
		if scopes == 0 || ancestors == 0 || r.MaxScopeOrdinal == 0 ||
			r.Counts[vCountBound] != 14*ancestors+15*scopes+2 ||
			r.Counts[vCountEOF] != r.Counts[vCountBound] ||
			r.Counts[vCountError] != 0 ||
			r.Counts[vCountRoster] != scopes+2 {
			return bad("complete proof operation counts disagree with unchanged source structure")
		}
	}
	return nil
}

func verifyNativeVTrace(v *vRecorder, origin time.Time, u []UPressureVerdict, guardSamples uint64, completed bool) error {
	if v == nil || origin.IsZero() || origin == origin.Round(0) || origin != v.origin ||
		v.accepted < 0 || v.accepted > vRecordCap ||
		v.accepted != len(u) || uint64(v.accepted) != guardSamples || v.active || v.prepared {
		return fmt.Errorf("V/U/guard accepted record count, origin or open record mismatch")
	}
	var lastNS int64
	for i := range u {
		r := v.records[i]
		if e := checkNativeVRecord(r, i, true, lastNS); e != nil {
			return e
		}
		c := u[i].Current
		for _, at := range []time.Time{c.ProofStarted, c.ProofFinished, c.PSIReadStart, c.PSIReadEnd} {
			if at.IsZero() || at == at.Round(0) {
				return fmt.Errorf("V attempt %d: U join missing monotonic timestamp", i)
			}
		}
		if r.StartNS != int64(c.ProofStarted.Sub(origin)) ||
			r.EndNS != int64(c.ProofFinished.Sub(origin)) ||
			r.PSIStartNS != int64(c.PSIReadStart.Sub(origin)) ||
			r.PSIEndNS != int64(c.PSIReadEnd.Sub(origin)) ||
			i > 0 && r.EndNS <= lastNS {
			return fmt.Errorf("V attempt %d: independently joined U wall/PSI endpoints mismatch", i)
		}
		lastNS = r.EndNS
	}
	if v.hasRejected {
		if e := checkNativeVRecord(v.rejected, len(u), false, lastNS); e != nil {
			return e
		}
		if completed {
			return fmt.Errorf("completed V trial contained a first refusal")
		}
	} else if completed && len(u) == 0 {
		return fmt.Errorf("missing V observations in completed trial")
	}
	return nil
}

func logNativeVTrace(t *testing.T, v *vRecorder, origin time.Time, initial Pressure, cutoff time.Time) {
	t.Helper()
	t.Logf("V_RAW_SCHEMA=v1 accepted=%d rejected=%t wire_bytes=%d encoded_row_bytes=%d allocated_record_bytes=%d origin_to_initial_ns=%d origin_to_cutoff_ns=%d phases=identity,roster,inclusive,ancestors,scopes,host,recheck,outer,policy counts=bound,read,eof,error,identity,roster,ancestor,scope,membership,members",
		v.accepted, v.hasRejected, vWireSize, base64.StdEncoding.EncodedLen(vWireSize), unsafe.Sizeof(vRecord{}),
		initial.At.Sub(origin), cutoff.Sub(origin))
	// Clamp only to avoid out-of-bounds panic if recorder state corrupt;
	// raw claimed count and verifier force HOLD, never promotion.
	limit := vRecordCap
	if v.v2Enabled {
		// The two supplementary streams share the original semantic cap.
		// Never export excess V1 rows even if the V2 count is corrupt.
		limit = v2RecordLimit
	}
	n := min(limit, max(0, v.accepted))
	for i := 0; i < n; i++ {
		t.Log(vRowPrefix + encodeVRecord(v.records[i]))
	}
	if v.hasRejected {
		t.Log(vRowPrefix + encodeVRecord(v.rejected))
		r := v.rejected
		t.Logf("V_FIRST_REFUSAL index=%d context=%d phase=%d invalid=%t start_ns=%d end_ns=%d", r.Index, r.Context, r.Phase, r.Invalid, r.StartNS, r.EndNS)
	}
	if n == 0 {
		t.Log("V_ACCEPTED_DISTRIBUTION n=0")
		return
	}
	// No filtering of tails; one fixed scratch, used only after cleanup.
	var values [vRecordCap]int64
	emit := func(name string, measure func(vRecord) int64) {
		for i := 0; i < n; i++ {
			values[i] = measure(v.records[i])
		}
		slices.Sort(values[:n])
		t.Logf("V_ACCEPTED_DISTRIBUTION metric=%s n=%d min_ns=%d median_lower_ns=%d p95_nearest_rank_ns=%d max_ns=%d",
			name, n, values[0], values[(n-1)/2], values[(95*n+99)/100-1], values[n-1])
	}
	for i, name := range []string{"identity", "roster", "inclusive", "ancestors", "scopes", "host", "recheck", "outer", "policy"} {
		emit(name, func(r vRecord) int64 { return r.PhaseNS[i] })
	}
	emit("whole", func(r vRecord) int64 { return r.EndNS - r.StartNS })
	emit("max_scope_nested", func(r vRecord) int64 { return r.MaxScopeNS })
}

// Hand-constructed independent accepted record for receiving-logic tests only.
func TestVNativeReceiptJoinAndBounds(t *testing.T) {
	if e := vCheckReceiptBounds(); e != nil {
		t.Fatal(e)
	}
	origin := time.Now()
	v := newVRecorder(origin)
	r := vRecord{StartNS: 100, EndNS: 1000, Phase: vPhasePolicy, Context: vContextPreStart,
		Status: vStatusAccepted, MaxScopeOrdinal: 1, MaxScopeNS: 50, HasPSIStart: true, HasPSIEnd: true,
		PSIStartNS: 620, PSIEndNS: 660}
	for i := range r.PhaseNS {
		r.PhaseNS[i] = 100
	}
	r.Counts[vCountAncestor], r.Counts[vCountScope] = 1, 1
	r.Counts[vCountBound], r.Counts[vCountEOF], r.Counts[vCountRead], r.Counts[vCountRoster] = 31, 31, 62, 3
	v.accepted, v.records[0] = 1, r
	u := []UPressureVerdict{{Current: UObservation{ProofStarted: origin.Add(100), ProofFinished: origin.Add(1000), PSIReadStart: origin.Add(620), PSIReadEnd: origin.Add(660)}}}
	if e := verifyNativeVTrace(v, origin, u, 1, true); e != nil {
		t.Fatal(e)
	}
	b, e := base64.StdEncoding.DecodeString(encodeVRecord(r))
	if e != nil || len(b) != vWireSize || binary.LittleEndian.Uint16(b[0:2]) != 0 || b[2] != uint8(vContextPreStart) ||
		int64(binary.LittleEndian.Uint64(b[6:14])) != r.StartNS || int64(binary.LittleEndian.Uint64(b[14:22])) != r.EndNS ||
		int64(binary.LittleEndian.Uint64(b[22:30])) != r.PSIStartNS || int64(binary.LittleEndian.Uint64(b[30:38])) != r.PSIEndNS ||
		b[38] != 1 || b[39] != 1 || binary.LittleEndian.Uint32(b[112:116]) != 31 ||
		int64(binary.LittleEndian.Uint64(b[152:160])) != r.MaxScopeNS || binary.LittleEndian.Uint16(b[160:162]) != 1 {
		t.Fatalf("fixed wire schema mismatch bytes=%d err=%v", len(b), e)
	}
	for _, mutate := range []func(*vRecord){
		func(r *vRecord) { r.Invalid = true },
		func(r *vRecord) { r.Index++ },
		func(r *vRecord) { r.PhaseNS[0]++ },
		func(r *vRecord) { r.Counts[vCountBound]++ },
		func(r *vRecord) { r.PSIEndNS++ },
		func(r *vRecord) { r.StartNS++; r.EndNS++; r.PSIStartNS++; r.PSIEndNS++ },
		func(r *vRecord) { r.ScopeInProgressOrdinal = 1 },
	} {
		v.records[0] = r
		mutate(&v.records[0])
		if e := verifyNativeVTrace(v, origin, u, 1, true); e == nil {
			t.Fatal("corrupt V receipt accepted")
		}
	}
	v.records[0] = r
	v.hasRejected = true
	v.rejected = vRecord{Index: 1, Context: vContextObserve, Status: vStatusRejected, Phase: vPhaseScopes,
		StartNS: 2000, EndNS: 4000, ScopeInProgressOrdinal: 1, ScopeInProgressRole: uint8(Slot)}
	v.rejected.PhaseNS[vPhaseScopes] = 2000
	v.rejected.Counts[vCountScope] = 1
	if e := verifyNativeVTrace(v, origin, u, 1, false); e != nil {
		t.Fatal(e)
	}
	if e := verifyNativeVTrace(v, origin, u, 1, true); e == nil {
		t.Fatal("rejected proof promoted")
	}
	v.rejected.Index++
	if e := verifyNativeVTrace(v, origin, u, 1, false); e == nil {
		t.Fatal("out-of-order refusal accepted")
	}
}

// No native evidence: the independent U oracle accepts an authentic priming
// prefix only in diagnostic failure analysis, never as complete U qualification.
func TestVNativeUPrefixDoesNotQualifyUnready(t *testing.T) {
	start := time.Unix(1700000000, 0)
	initial := Pressure{At: start, AvailableBytes: 3 << 30}
	p := initial
	p.At = start.Add(2 * time.Millisecond)
	cutoff := start.Add(3 * time.Second)
	c := UObservation{Pressure: p, PSIReadStart: start.Add(1200 * time.Microsecond),
		PSIReadEnd: start.Add(1800 * time.Microsecond), ProofStarted: start.Add(time.Millisecond),
		ProofFinished: start.Add(2500 * time.Microsecond), RelevantCutoff: cutoff, Uncharged: 1 << 30}
	trace := []UPressureVerdict{{Current: c, PriorPressure: initial, State: UPriming}}
	if v, e := replayNativeUPrefix(trace, initial, cutoff, false); e != nil || v.readyAt >= 0 {
		t.Fatalf("valid unready diagnostic prefix rejected or promoted: %+v %v", v, e)
	}
	if _, e := replayNativeU(trace, initial, cutoff); e == nil {
		t.Fatal("ordinary U oracle accepted unready prefix")
	}
	trace[0].Current.ProofFinished = c.ProofStarted.Add(5*time.Millisecond + 1)
	if _, e := replayNativeUPrefix(trace, initial, cutoff, false); e == nil {
		t.Fatal("diagnostic prefix accepted invalid wall bound")
	}
}
