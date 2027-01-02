//go:build linux && (amd64 || arm64)

package linux

import (
	"strings"
	"testing"
)

func TestOuterStatusChargeRequiresAffirmativeFields(t *testing.T) {
	raw := "Uid:\t1000\t1000\t1000\t1000\nVmRSS:\t321 kB\nVmPTE:\t25 kB\nVmSwap:\t17 kB\n"
	if n, e := statusCharge(raw, 1000); e != nil || n != (321+25+17)*1024 {
		t.Fatalf("charge=%d error=%v", n, e)
	}
	for _, bad := range []string{
		strings.ReplaceAll(raw, "VmRSS:\t321 kB", "VmRSS:\t0 kB"),
		strings.ReplaceAll(raw, "VmPTE:\t25 kB\n", ""),
		strings.ReplaceAll(raw, "VmSwap:\t17 kB", "VmSwap:\t17 MB"),
		strings.ReplaceAll(raw, "Uid:\t1000\t1000\t1000\t1000", "Uid:\t1000\t1000\t0\t1000"),
		raw + "VmSwap:\t17 kB\n",
		strings.ReplaceAll(raw, "321 kB", "18446744073709551615 kB"),
	} {
		if _, e := statusCharge(bad, 1000); e == nil {
			t.Fatalf("accepted malformed or unowned status: %q", bad)
		}
	}
}
