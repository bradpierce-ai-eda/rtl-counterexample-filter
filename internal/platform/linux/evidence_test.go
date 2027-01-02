package linux

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

func TestCleanupClockCannotRenewLeaseOrPromotion(t *testing.T) {
	base := time.Unix(100, 0)
	lease := base.Add(30 * time.Millisecond)
	detected := base.Add(85 * time.Millisecond)
	profile := base.Add(100 * time.Millisecond)
	start := cleanupStart(detected, detected, profile, lease, time.Time{})
	if !start.Equal(lease) {
		t.Fatalf("late cleanup started at %v, expected original lease %v", start, lease)
	}
	promoted := cleanupStart(base.Add(150*time.Millisecond), start, base.Add(20*time.Millisecond), profile)
	if !promoted.Equal(base.Add(20 * time.Millisecond)) {
		t.Fatalf("promotion renewed earlier expiry: %v", promoted)
	}
	_, verify, overall := cleanupCutoffs(promoted)
	if !verify.Equal(promoted.Add(TermGrace+KillVerify)) || !overall.Equal(promoted.Add(CleanupAllowance)) {
		t.Fatal("cleanup allowances changed")
	}
	if got := cleanupStart(base, base.Add(time.Second), profile); !got.Equal(base) {
		t.Fatal("future clock extended actual cleanup start")
	}
}

func TestCounterParsingAndMonotonicEvents(t *testing.T) {
	m, err := pairs("low 0\nhigh 2\nmax 0", "high", "max")
	if err != nil || m["high"] != 2 {
		t.Fatalf("%v %v", m, err)
	}
	for _, text := range []string{"high 1\nhigh 2\nmax 0", "high -1\nmax 0", "high 1", "high 18446744073709551616\nmax 0", "high 1 extra\nmax 0"} {
		if _, err := pairs(text, "high", "max"); err == nil {
			t.Fatalf("accepted %q", text)
		}
	}
	if changed, err := increase(m, map[string]uint64{"low": 0, "high": 3, "max": 0}); !changed || err != nil {
		t.Fatalf("event not detected: %v %v", changed, err)
	}
	if _, err := increase(m, map[string]uint64{"low": 0, "high": 1, "max": 0}); err == nil {
		t.Fatal("counter reset accepted")
	}
	if _, err := increase(m, map[string]uint64{"low": 0, "high": 2}); err == nil {
		t.Fatal("missing counter accepted")
	}
	if c, err := ceiling("max\n"); err != nil || !c.Unlimited {
		t.Fatal("unlimited misread")
	}
}
func TestHostPressure(t *testing.T) {
	const psi = "some avg10=0.01 avg60=0.02 avg300=0.03 total=120\nfull avg10=0.00 avg60=0.00 avg300=0.00 total=10\n"
	some, full, err := parsePSI(psi)
	if err != nil || some.TotalUS != 120 || full.TotalUS != 10 {
		t.Fatalf("%v %v %v", some, full, err)
	}
	for _, s := range []string{
		"some avg10=0 avg60=0 avg300=0 total=1",
		psi + psi,
		strings.Replace(psi, "avg10=0.01", "avg10=NaN", 1),
		strings.Replace(psi, "avg10=0.01", "avg10=+Inf", 1),
		strings.Replace(psi, "avg10=0.01", "avg10=-1", 1),
		strings.Replace(psi, "avg10=0.01", "avg10=101", 1),
		strings.Replace(psi, "avg60=0.02", "avg10=0.02", 1),
		strings.Replace(psi, "total=120", "total=-1", 1),
		strings.Replace(psi, "total=120", "total=18446744073709551616", 1),
	} {
		if _, _, err := parsePSI(s); err == nil {
			t.Fatal("accepted malformed PSI")
		}
	}
	now := time.Now()
	prior := Pressure{At: now}
	p := Pressure{Some: some, Full: full, At: now.Add(10 * time.Millisecond), AvailableBytes: 2 << 30}
	if err := p.Normal(prior, 1<<30); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*Pressure){func(p *Pressure) { p.At = now.Add(101 * time.Millisecond) }, func(p *Pressure) { p.AvailableBytes-- }, func(p *Pressure) { p.Some.TotalUS = 501 }, func(p *Pressure) { p.Full.TotalUS = 101 }, func(p *Pressure) { p.Some.Avg10 = 1.01 }} {
		q := p
		mutate(&q)
		if q.Normal(prior, 1<<30) == nil {
			t.Fatalf("unsafe pressure accepted: %+v", q)
		}
	}
	for _, text := range []string{"MemAvailable: -1 kB", "MemAvailable: 1 KB", "MemAvailable: 10 kB\nMemAvailable: 11 kB", "MemFree: 20 kB", "MemAvailable: 18014398509481984 kB"} {
		if _, err := available(text); err == nil {
			t.Fatal("accepted malformed MemAvailable")
		}
	}
	if v, err := available("MemFree: 3 kB\nMemAvailable: 4096 kB\n"); err != nil || v != 4<<20 {
		t.Fatal(v, err)
	}
}

// Independent copy of the exact R screen: changing diagnostic detail must
// never modify its pass/refuse result, arithmetic or baseline precedence.
func rPressureNormal(p, previous Pressure, uncharged uint64) bool {
	elapsed := p.At.Sub(previous.At)
	if previous.At.IsZero() || elapsed <= 0 || elapsed > MonitorInterval ||
		p.Some.TotalUS < previous.Some.TotalUS || p.Full.TotalUS < previous.Full.TotalUS {
		return false
	}
	if uncharged > math.MaxUint64-(1<<30) || p.AvailableBytes < uncharged+(1<<30) ||
		p.Some.Avg10 > 1 || p.Full.Avg10 > .1 ||
		float64(p.Some.TotalUS-previous.Some.TotalUS) > .05*float64(elapsed.Microseconds()) ||
		float64(p.Full.TotalUS-previous.Full.TotalUS) > .01*float64(elapsed.Microseconds()) {
		return false
	}
	return true
}

func TestHostPressureExactDiagnosticBoundaries(t *testing.T) {
	base := Pressure{At: time.Unix(100, 0), Some: PressureLine{Avg10: .9, TotalUS: 1000}, Full: PressureLine{Avg10: .05, TotalUS: 100}}
	boundary := Pressure{At: base.At.Add(20 * time.Millisecond), AvailableBytes: 2 << 30,
		Some: PressureLine{Avg10: 1, TotalUS: 2000}, Full: PressureLine{Avg10: .1, TotalUS: 300}}
	type inputs struct {
		p, prior  Pressure
		uncharged uint64
	}
	zeroDeltas := func(x *inputs) {
		x.p.Some.TotalUS = x.prior.Some.TotalUS
		x.p.Full.TotalUS = x.prior.Full.TotalUS
	}
	cases := []struct {
		name string
		want PressureClause
		edit func(*inputs)
	}{
		{"all equal", 0, nil},
		{"available one above", 0, func(x *inputs) { x.p.AvailableBytes++ }},
		{"available one below", PressureAvailableHeadroom, func(x *inputs) { x.p.AvailableBytes-- }},
		{"some avg10 below", 0, func(x *inputs) { x.p.Some.Avg10 = math.Nextafter(1, 0) }},
		{"some avg10 above", PressureSomeAvg10, func(x *inputs) { x.p.Some.Avg10 = math.Nextafter(1, 2) }},
		{"full avg10 below", 0, func(x *inputs) { x.p.Full.Avg10 = math.Nextafter(.1, 0) }},
		{"full avg10 above", PressureFullAvg10, func(x *inputs) { x.p.Full.Avg10 = math.Nextafter(.1, 1) }},
		{"some total below", 0, func(x *inputs) { x.p.Some.TotalUS-- }},
		{"some total above", PressureSomeInterval, func(x *inputs) { x.p.Some.TotalUS++ }},
		{"full total below", 0, func(x *inputs) { x.p.Full.TotalUS-- }},
		{"full total above", PressureFullInterval, func(x *inputs) { x.p.Full.TotalUS++ }},
		{"interval max minus one ns", 0, func(x *inputs) { x.p.At = x.prior.At.Add(MonitorInterval - time.Nanosecond) }},
		{"interval max", 0, func(x *inputs) { x.p.At = x.prior.At.Add(MonitorInterval) }},
		{"interval max plus one ns", PressureStaleInterval, func(x *inputs) { x.p.At = x.prior.At.Add(MonitorInterval + time.Nanosecond) }},
		{"zero interval", PressureNonpositiveInterval, func(x *inputs) { x.p.At = x.prior.At }},
		{"negative interval", PressureNonpositiveInterval, func(x *inputs) { x.p.At = x.prior.At.Add(-time.Nanosecond) }},
		{"positive submicrosecond zero deltas", 0, func(x *inputs) { zeroDeltas(x); x.p.At = x.prior.At.Add(time.Nanosecond) }},
		{"positive submicrosecond some delta", PressureSomeInterval, func(x *inputs) { zeroDeltas(x); x.p.At = x.prior.At.Add(time.Nanosecond); x.p.Some.TotalUS++ }},
		{"positive submicrosecond full delta", PressureFullInterval, func(x *inputs) { zeroDeltas(x); x.p.At = x.prior.At.Add(time.Nanosecond); x.p.Full.TotalUS++ }},
		{"some truncated short interval", PressureSomeInterval, func(x *inputs) {
			zeroDeltas(x)
			x.p.At = x.prior.At.Add(20*time.Microsecond - time.Nanosecond)
			x.p.Some.TotalUS++
		}},
		{"some truncated equality", 0, func(x *inputs) {
			zeroDeltas(x)
			x.p.At = x.prior.At.Add(20*time.Microsecond + 999*time.Nanosecond)
			x.p.Some.TotalUS++
		}},
		{"full truncated short interval", PressureFullInterval, func(x *inputs) {
			zeroDeltas(x)
			x.p.At = x.prior.At.Add(100*time.Microsecond - time.Nanosecond)
			x.p.Full.TotalUS++
		}},
		{"full truncated equality", 0, func(x *inputs) {
			zeroDeltas(x)
			x.p.At = x.prior.At.Add(100*time.Microsecond + 999*time.Nanosecond)
			x.p.Full.TotalUS++
		}},
		{"largest nonoverflow requirement", 0, func(x *inputs) { x.uncharged = math.MaxUint64 - (1 << 30); x.p.AvailableBytes = math.MaxUint64 }},
		{"largest nonoverflow requirement one below", PressureAvailableHeadroom, func(x *inputs) { x.uncharged = math.MaxUint64 - (1 << 30); x.p.AvailableBytes = math.MaxUint64 - 1 }},
		{"overflow", PressureHeadroomOverflow, func(x *inputs) { x.uncharged = math.MaxUint64 - (1 << 30) + 1; x.p.AvailableBytes = math.MaxUint64 }},
		{"missing baseline overrides other predicates", PressureMissingBaseline, func(x *inputs) { x.prior.At = time.Time{}; x.p.AvailableBytes = 0; x.p.Some.Avg10 = 2 }},
		{"some reset", PressureSomeReset, func(x *inputs) { x.p.Some.TotalUS = x.prior.Some.TotalUS - 1 }},
		{"full reset", PressureFullReset, func(x *inputs) { x.p.Full.TotalUS = x.prior.Full.TotalUS - 1 }},
		{"multiple baseline failures override screen", PressureStaleInterval | PressureSomeReset | PressureFullReset, func(x *inputs) {
			x.p.At = x.prior.At.Add(MonitorInterval + time.Nanosecond)
			x.p.Some.TotalUS, x.p.Full.TotalUS = 0, 0
			x.p.Some.Avg10, x.p.Full.Avg10 = 2, 1
			x.p.AvailableBytes, x.uncharged = 0, math.MaxUint64
		}},
		{"multiple screen breaches", PressureAvailableHeadroom | PressureSomeAvg10 | PressureFullAvg10 | PressureSomeInterval | PressureFullInterval, func(x *inputs) {
			x.p.AvailableBytes--
			x.p.Some.Avg10, x.p.Full.Avg10 = 2, 1
			x.p.Some.TotalUS++
			x.p.Full.TotalUS++
		}},
		{"overflow plus independent screen breaches", PressureHeadroomOverflow | PressureSomeAvg10 | PressureFullInterval, func(x *inputs) {
			x.uncharged, x.p.AvailableBytes = math.MaxUint64, 0
			x.p.Some.Avg10 = 2
			x.p.Full.TotalUS++
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x := inputs{p: boundary, prior: base, uncharged: 1 << 30}
			if tc.edit != nil {
				tc.edit(&x)
			}
			err := x.p.Normal(x.prior, x.uncharged)
			if rPressureNormal(x.p, x.prior, x.uncharged) != (err == nil) {
				t.Fatalf("changed R pressure decision: %v", err)
			}
			if tc.want == 0 {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var refusal *HostPressureError
			if !errors.As(err, &refusal) || refusal.Clauses != tc.want {
				t.Fatalf("expected exact clauses %s, got %v", tc.want, err)
			}
			if refusal.Previous != x.prior || refusal.Current != x.p || refusal.UnchargedBytes != x.uncharged || refusal.Elapsed != x.p.At.Sub(x.prior.At) {
				t.Fatalf("diagnostic did not preserve original operands: %+v", refusal)
			}
			msg := refusal.Error()
			prefix := "host memory pressure screen breached"
			if tc.want&pressureBaselineClauses != 0 {
				prefix = "incomplete, stale or reset host PSI baseline"
				for _, field := range []string{"required_available_bytes=not_evaluated", "some_delta_us=not_evaluated", "full_delta_us=not_evaluated"} {
					if !strings.Contains(msg, field) {
						t.Fatalf("invalid baseline performed screen arithmetic: %s", msg)
					}
				}
			}
			if !strings.HasPrefix(msg, prefix) || !strings.Contains(msg, "clauses="+tc.want.String()+" ") || len(msg) > 1024 {
				t.Fatalf("unbounded or incorrect diagnostic: %s", msg)
			}
			if tc.want&PressureHeadroomOverflow != 0 && !strings.Contains(msg, "required_available_bytes=overflow") {
				t.Fatalf("overflow reported as computed headroom: %s", msg)
			}
		})
	}
}

func TestHostPressureDiagnosticUsesSameOperands(t *testing.T) {
	prior := Pressure{At: time.Unix(100, 0), Some: PressureLine{TotalUS: 123, Avg10: .8}, Full: PressureLine{TotalUS: 234, Avg10: .09}}
	current := Pressure{At: prior.At.Add(1999 * time.Nanosecond), AvailableBytes: 54321, Some: PressureLine{TotalUS: 126, Avg10: 1.2}, Full: PressureLine{TotalUS: 236, Avg10: .11}}
	err := current.Normal(prior, 76543)
	if err == nil {
		t.Fatal("refusal not reported")
	}
	for _, want := range []string{
		"clauses=available_headroom,some_avg10,full_avg10,some_interval,full_interval", "prior_present=true", "elapsed_ns=1999", "elapsed_us=1", "available_bytes=54321", "uncharged_bytes=76543", "required_available_bytes=1073818367",
		"some_total_prior_us=123", "some_total_current_us=126", "some_delta_us=3", "full_total_prior_us=234", "full_total_current_us=236", "full_delta_us=2", "some_avg10_prior=0.8", "some_avg10_current=1.2", "full_avg10_prior=0.09", "full_avg10_current=0.11",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("diagnostic missing original operand %q: %v", want, err)
		}
	}
}

func TestFixedCleanupCutoffs(t *testing.T) {
	start := time.Now()
	term, verify, overall := cleanupCutoffs(start)
	if term.Sub(start) != 200*time.Millisecond || verify.Sub(start) != 400*time.Millisecond || overall.Sub(start) != 500*time.Millisecond {
		t.Fatalf("incorrect fixed cleanup deadlines: %v %v %v", term.Sub(start), verify.Sub(start), overall.Sub(start))
	}
	if !verify.Add(-time.Nanosecond).Before(verify) || verify.Before(verify) || verify.Add(time.Millisecond).Before(verify) {
		t.Fatal("strict verification cutoff violated")
	}
}
