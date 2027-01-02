package resourceguard

import (
	"errors"
	"math"
)

// ScopeCharge consists of disjoint attributable obligations for one exact
// active/pending identity. ReserveBytes is an explicitly justified diagnostic
// commitment supplied by a trusted fixture profile, not a production
// per-worker allocation. ObservedBytes must be a positive measurement or
// measured subtotal, never a historical value represented as current. A
// retained peak/reservation is purely admission accounting.
type ScopeCharge struct {
	Scope         string
	ReserveBytes  uint64
	ObservedBytes uint64
	RetainedBytes uint64
}

// Budget is the reviewed, disjoint aggregate budget input. The caller must
// independently attribute these charges without parent/descendant counting;
// Linux hierarchical total, for example, is not an additional disjoint charge
// on top of its child charges. SharedBytes includes shared/work overhead not
// already charged to scopes; OuterBytes includes caller; ResidualBytes
// includes unassigned and retained actual charges; HeadroomBytes is reviewed
// additional commitment beyond those charges. A numerical safety policy
// cannot itself verify attribution or the authority of a test profile.
type Budget struct {
	ProfileID     string
	Scopes        []ScopeCharge
	SharedBytes   uint64
	OuterBytes    uint64
	ResidualBytes uint64
	HeadroomBytes uint64
}

// ChargeBudget computes a conservative sum of independently attributed
// max(reservation, observed, retained) per scope plus remaining charges and
// headroom, rejecting overflow or unprofiled obligations. It does not measure
// memory or certify that the result is complete. The call site must check the
// same actual aggregate guard and the applicable inclusive aggregate cap.
// No split, reserve default, or per-worker quota is selected here.
func ChargeBudget(b Budget) (uint64, error) {
	if !validToken(b.ProfileID) || b.HeadroomBytes == 0 || len(b.Scopes) > MaxScopeTokens {
		return 0, errors.New("resourceguard: missing/invalid trusted profile or headroom")
	}
	var total uint64
	add := func(v uint64) bool {
		if math.MaxUint64-total < v {
			return false
		}
		total += v
		return true
	}
	for _, v := range []uint64{b.SharedBytes, b.OuterBytes, b.ResidualBytes, b.HeadroomBytes} {
		if !add(v) {
			return 0, errors.New("resourceguard: aggregate charge overflow")
		}
	}
	seen := make(map[string]bool, len(b.Scopes))
	for _, scope := range b.Scopes {
		if !validToken(scope.Scope) || seen[scope.Scope] || scope.ReserveBytes == 0 {
			return 0, errors.New("resourceguard: missing/invalid scoped commitment")
		}
		seen[scope.Scope] = true
		charge := scope.ReserveBytes
		if scope.ObservedBytes > charge {
			charge = scope.ObservedBytes
		}
		if scope.RetainedBytes > charge {
			charge = scope.RetainedBytes
		}
		if !add(charge) {
			return 0, errors.New("resourceguard: aggregate charge overflow")
		}
	}
	return total, nil
}
