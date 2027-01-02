package linux

import (
	"errors"
	"math"
)

// v2ScopeRecord is nested inside the original scope phase. Offsets use the
// same monotonic origin as V1. Thread CPU clocks are cumulative and use a
// separate source; only their difference inside the wall brackets is useful.
// In particular, wall minus thread CPU is not uniquely scheduler delay.
// Partial/refused measurements retain raw known fields and explicit flags.
type v2ScopeRecord struct {
	StartBeforeNS, StartAfterNS int64
	EndBeforeNS, EndAfterNS     int64
	UnlockAfterNS               int64
	CPUStartNS, CPUEndNS        int64
	TIDStart, TIDEnd            uint32
	Flags                       uint8
}

const (
	v2Pin uint8 = 1 << iota
	v2StartKnown
	v2EndKnown
	v2Unlocked
	v2Invalid
)

var errV2Scope = errors.New("V2 diagnostic scope thread CPU clock unavailable or inconsistent")

// A complete measurement is nested inside the original full scope phase,
// includes both bracketed CPU reads, and proves the pin was released. Equal
// TIDs are a consistency check, not continuity by themselves: the diagnostic
// Linux sampling functions also use a balanced LockOSThread/UnlockOSThread.
// The optimistic outer bracket bounds the CPU sample interval. Contradictory
// clock arithmetic is a diagnostic refusal rather than an invented estimate.
func (m v2ScopeRecord) complete(scopeStart, scopeEnd int64) bool {
	return m.Flags == v2Pin|v2StartKnown|v2EndKnown|v2Unlocked &&
		m.TIDStart != 0 && m.TIDEnd == m.TIDStart &&
		scopeStart >= 0 && scopeStart <= m.StartBeforeNS &&
		m.StartBeforeNS <= m.StartAfterNS && m.StartAfterNS <= m.EndBeforeNS &&
		m.EndBeforeNS <= m.EndAfterNS && m.EndAfterNS <= m.UnlockAfterNS && m.UnlockAfterNS <= scopeEnd &&
		m.CPUStartNS >= 0 && m.CPUEndNS >= m.CPUStartNS &&
		m.CPUEndNS-m.CPUStartNS <= m.EndAfterNS-m.StartBeforeNS
}

func (r vRecord) v2Complete() bool {
	// The original V phases are disjoint monotonic durations. Independently
	// guard the arithmetic here as these diagnostics must also fail closed if
	// presented with contradictory synthetic or corrupted state.
	start := r.StartNS
	if start < 0 {
		return false
	}
	for i := vPhaseIdentity; i < vPhaseScopes; i++ {
		if r.PhaseNS[i] < 0 || r.PhaseNS[i] > math.MaxInt64-start {
			return false
		}
		start += r.PhaseNS[i]
	}
	d := r.PhaseNS[vPhaseScopes]
	return d >= 0 && d <= math.MaxInt64-start && r.V2.complete(start, start+d)
}
