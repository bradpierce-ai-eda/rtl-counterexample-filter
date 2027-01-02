package linux

import (
	"fmt"
	"math"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/resourceguard"
)

// fixtureBudget never subtracts asynchronously observed child values from an
// ancestor counter. The D peak is retained in full, once. Active/pending
// commitments are additional conservative obligations, even if some are
// already included in D; they are not additional observed memory. Full
// measured caller/launcher charges are conservatively added separately.
// This errs towards refusing, not undercharging, and does not establish
// exact outside-domain/preexisting allocation attribution.
func fixtureBudget(profile string, domainPeak, outerPeak, headroom uint64, commits map[string]uint64) (uint64, error) {
	scopes := make([]resourceguard.ScopeCharge, 0, len(commits))
	for name, reserve := range commits {
		scopes = append(scopes, resourceguard.ScopeCharge{Scope: name, ReserveBytes: reserve})
	}
	return resourceguard.ChargeBudget(resourceguard.Budget{ProfileID: profile, Scopes: scopes,
		OuterBytes: outerPeak, ResidualBytes: domainPeak, HeadroomBytes: headroom})
}

func committedBytes(commits map[string]uint64, headroom uint64) (uint64, error) {
	for _, n := range commits {
		if n == 0 || math.MaxUint64-headroom < n {
			return 0, fmt.Errorf("missing/overflowed fixture commitment")
		}
		headroom += n
	}
	return headroom, nil
}
