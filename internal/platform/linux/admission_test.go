package linux

import (
	"math"
	"testing"
)

func TestFixtureBudgetRetainsResidualAndOuter(t *testing.T) {
	commits := map[string]uint64{"work/coordinator": 31, "work/s1/tool": 7}
	got, err := fixtureBudget("trusted-shape", 19, 13, 5, commits)
	if err != nil || got != 75 {
		t.Fatalf("conservative charge = %d, %v", got, err)
	}
	// Closing a commitment removes its reserve only; its previous actual
	// allocation still belongs to the unmodified hierarchical retained peak.
	delete(commits, "work/s1/tool")
	got, err = fixtureBudget("trusted-shape", 19, 13, 5, commits)
	if err != nil || got != 68 {
		t.Fatalf("retired residual lost: %d, %v", got, err)
	}
	for _, args := range []struct {
		profile           string
		peak, outer, head uint64
	}{{"", 1, 1, 1}, {"ok", 1, 1, 0}, {"ok", math.MaxUint64, 1, 1}} {
		if _, err := fixtureBudget(args.profile, args.peak, args.outer, args.head, commits); err == nil {
			t.Fatal("invalid fixture budget admitted")
		}
	}
	if _, err := committedBytes(map[string]uint64{"scope": math.MaxUint64}, 1); err == nil {
		t.Fatal("overflowing commitments admitted")
	}
}
