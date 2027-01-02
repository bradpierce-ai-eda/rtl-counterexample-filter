package linux

import (
	"errors"
	"time"
	"unsafe"
)

// V's fixed qualification-only recorder uses monotonic offsets from one
// origin. It has no native I/O, formatting or unbounded storage. Domain's
// existing lock serializes its use. It is nil in normal operation.
const vRecordLimit = 4096

// V2 adds a second lossless export row for each original V row. A tighter
// diagnostic-only cap preserves the original combined 1MiB export envelope.
// The ordinary V1 and U trace capacities remain unchanged.
const v2RecordLimit = 2500

type vPhase uint8

const (
	vPhaseIdentity vPhase = iota
	vPhaseRoster
	vPhaseInclusive
	vPhaseAncestors
	vPhaseScopes
	vPhaseHost
	vPhaseRecheck
	vPhaseOuter
	vPhasePolicy // includes guard candidate validation up to the final clock
	vPhaseCount
)

type vContext uint8

const (
	vContextObserve vContext = iota + 1
	vContextReserve
	vContextPreStart
	vContextPostStart
	vContextCancel
	vContextSettle
)

type vStatus uint8

const (
	vStatusAccepted vStatus = iota + 1
	vStatusRejected
)

type vCount uint8

const (
	vCountBound      vCount = iota // attempted fresh descriptor-relative control read
	vCountRead                     // actual syscall.Read attempts
	vCountEOF                      // affirmative EOF, including empty control
	vCountError                    // failed source operations (not policy refusals)
	vCountIdentity                 // attempted bound identity check
	vCountRoster                   // attempted fresh directory stream
	vCountAncestor                 // attempted ancestor evaluation
	vCountScope                    // attempted scope evaluation
	vCountMembership               // attempted roster/membership validation
	vCountMembers                  // observed entries considered for membership
	vCountCount
)

// PhaseNS partitions StartNS..EndNS without overlaps. MaxScopeNS is a nested
// maximum within vPhaseScopes, not an additional elapsed phase; its ordinal is
// the actual traversal ordinal in this proof, not a stable scope identity.
type vRecord struct {
	StartNS, EndNS         int64
	PSIStartNS, PSIEndNS   int64
	HasPSIStart, HasPSIEnd bool
	PhaseNS                [vPhaseCount]int64
	MaxScopeNS             int64
	Counts                 [vCountCount]uint32
	Index                  uint16 // join to accepted U trace; rejected uses next index
	MaxScopeOrdinal        uint16
	ScopeInProgressOrdinal uint16 // nonzero only on refusal during a scope
	MaxScopeRole           uint8
	ScopeInProgressRole    uint8
	Phase                  vPhase
	Context                vContext
	Status                 vStatus
	Invalid                bool          // recorder inconsistency; ordinary partial failure is valid
	V2                     v2ScopeRecord // opt-in nested scope thread CPU brackets only
}

// Enforced at compile time on every supported architecture.
var _ [256 - int(unsafe.Sizeof(vRecord{}))]byte
var errVTrace = errors.New("bounded V observation diagnostic trace unavailable or inconsistent")

type vRecorder struct {
	records     [vRecordLimit]vRecord
	accepted    int
	rejected    vRecord
	hasRejected bool
	v2Enabled   bool // qualification-only; never enabled by operational callers
	origin      time.Time

	// One transactional staging record. Only accept publishes an accepted row
	// after all prior U and guard validations.
	current                            vRecord
	active, prepared                   bool
	phaseStart, scopeStart, lastOffset int64
	lastScopeOrdinal                   uint16
	v2FaultAt                          time.Time // earliest diagnostic failure before pin unwind, not an authority clock
}

func newVRecorder(origin time.Time) *vRecorder { return &vRecorder{origin: origin} }

// Round(0) discards monotonic clock data without changing wall time.
func (r *vRecorder) offset(at time.Time) (int64, bool) {
	if at.IsZero() || r.origin.IsZero() || at == at.Round(0) || r.origin == r.origin.Round(0) || at.Before(r.origin) {
		return 0, false
	}
	return int64(at.Sub(r.origin)), true
}

func (r *vRecorder) begin(start time.Time, ctx vContext, index int) {
	if r == nil {
		return
	}
	invalid := r.active || r.hasRejected || index < 0 || index > vRecordLimit || index != r.accepted ||
		r.accepted >= len(r.records) || ctx < vContextObserve || ctx > vContextSettle
	if r.v2Enabled && r.accepted >= v2RecordLimit {
		invalid = true
	}
	offset, ok := r.offset(start)
	if r.accepted > 0 && r.accepted <= len(r.records) && offset < r.records[r.accepted-1].EndNS {
		invalid = true
	}
	r.current = vRecord{StartNS: offset, Index: uint16(index), Context: ctx, Invalid: invalid || !ok}
	r.active, r.prepared = true, false
	r.v2FaultAt = time.Time{}
	r.phaseStart, r.scopeStart, r.lastOffset = offset, 0, offset
	r.lastScopeOrdinal = 0
}

func (r *vRecorder) phase(next vPhase, at time.Time) {
	if r == nil || !r.active {
		return
	}
	offset, ok := r.offset(at)
	if !ok || offset < r.lastOffset || next >= vPhaseCount || next != r.current.Phase+1 || r.current.ScopeInProgressOrdinal != 0 || r.prepared {
		r.current.Invalid = true
		return
	}
	r.current.PhaseNS[r.current.Phase] = offset - r.phaseStart
	r.phaseStart, r.lastOffset = offset, offset
	r.current.Phase = next
}

func (r *vRecorder) count(kind vCount, n uint32) {
	if r == nil || !r.active {
		return
	}
	if kind >= vCountCount || r.prepared || ^uint32(0)-r.current.Counts[kind] < n {
		r.current.Invalid = true
		return
	}
	r.current.Counts[kind] += n
}

func (r *vRecorder) psi(start, end time.Time) {
	if r == nil || !r.active {
		return
	}
	if start.IsZero() {
		if !end.IsZero() {
			r.current.Invalid = true
		}
		return // source refusal before the PSI bracket began
	}
	a, ok := r.offset(start)
	if !ok || a < r.lastOffset || r.current.Phase != vPhaseHost {
		r.current.Invalid = true
		return
	}
	r.current.PSIStartNS, r.current.HasPSIStart, r.lastOffset = a, true, a
	if end.IsZero() {
		return
	} // preserve an open partial read bracket
	b, ok := r.offset(end)
	if !ok || b < a {
		r.current.Invalid = true
		return
	}
	r.current.PSIEndNS, r.current.HasPSIEnd, r.lastOffset = b, true, b
}

func (r *vRecorder) scopeBegin(ordinal uint16, role uint8, at time.Time) {
	if r == nil || !r.active {
		return
	}
	offset, ok := r.offset(at)
	if !ok || offset < r.lastOffset || r.current.Phase != vPhaseScopes || ordinal == 0 || ordinal != r.lastScopeOrdinal+1 || role > 4 ||
		r.current.ScopeInProgressOrdinal != 0 || r.prepared {
		r.current.Invalid = true
		return
	}
	r.current.ScopeInProgressOrdinal, r.current.ScopeInProgressRole = ordinal, role
	r.scopeStart, r.lastOffset = offset, offset
}

func (r *vRecorder) scopeEnd(at time.Time) {
	if r == nil || !r.active {
		return
	}
	offset, ok := r.offset(at)
	ordinal := r.current.ScopeInProgressOrdinal
	if !ok || offset < r.lastOffset || ordinal == 0 || r.prepared {
		r.current.Invalid = true
		return
	}
	if elapsed := offset - r.scopeStart; r.current.MaxScopeOrdinal == 0 || elapsed > r.current.MaxScopeNS {
		r.current.MaxScopeNS, r.current.MaxScopeOrdinal, r.current.MaxScopeRole = elapsed, ordinal, r.current.ScopeInProgressRole
	}
	r.current.ScopeInProgressOrdinal, r.current.ScopeInProgressRole = 0, 0
	r.lastScopeOrdinal = ordinal
	r.lastOffset = offset
}

// Prepare is the final fallible recorder operation. It is performed within
// ObserveTimed's existing validator before the guard's final timing decision.
// No clock or resource permission is created by recording this checkpoint.
func (r *vRecorder) prepare(at time.Time, traceIndex int) error {
	if r == nil {
		return nil
	}
	offset, ok := r.offset(at)
	if !r.active || r.prepared || r.current.Invalid || !ok || offset < r.lastOffset ||
		r.current.Phase != vPhasePolicy || r.current.ScopeInProgressOrdinal != 0 ||
		!r.current.HasPSIStart || !r.current.HasPSIEnd ||
		uint32(r.lastScopeOrdinal) != r.current.Counts[vCountScope] || r.current.MaxScopeNS > r.current.PhaseNS[vPhaseScopes] ||
		r.accepted >= len(r.records) || traceIndex != r.accepted || int(r.current.Index) != traceIndex ||
		r.v2Enabled && (r.accepted >= v2RecordLimit || !r.current.v2Complete()) {
		r.current.Invalid = true
		return errVTrace
	}
	r.current.EndNS, r.lastOffset = offset, offset
	// Keep phaseStart as the start of policy; accept stamps its final duration
	// with the exact already-validated guard endpoint.
	r.records[r.accepted] = r.current // stage fixed-size slot before guard's final clock
	r.prepared = true
	return nil
}

func (r *vRecorder) accept(at time.Time) {
	if r == nil {
		return
	}
	// Called solely after the exact ObserveTimed guard check and successful
	// prepare. The guarded clock is monotonic and later than prepare. Only
	// fixed-size stamping/copying happens after that existing final clock.
	slot := &r.records[r.accepted]
	slot.EndNS = int64(at.Sub(r.origin))
	slot.PhaseNS[vPhasePolicy] = slot.EndNS - r.phaseStart
	slot.Status = vStatusAccepted
	r.accepted++
	r.active, r.prepared = false, false
}

// Rejected is a separate first-refusal slot. A partial phase is measured to
// the supplied failure-detection endpoint. An incomplete scope is identified
// explicitly and is not misreported as a completed scope maximum.
func (r *vRecorder) reject(at time.Time) {
	if r == nil || !r.active {
		return
	}
	if !r.hasRejected {
		offset, ok := r.offset(at)
		if !ok || offset < r.lastOffset || (r.prepared && offset < r.current.EndNS) {
			r.current.Invalid = true
		} else {
			r.current.EndNS = offset
			r.current.PhaseNS[r.current.Phase] = offset - r.phaseStart
		}
		r.current.Status = vStatusRejected
		r.rejected = r.current
		r.hasRejected = true
	}
	r.active, r.prepared = false, false
}
