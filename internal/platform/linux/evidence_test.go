package linux

import (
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
	for _, s := range []string{"some avg10=0 avg60=0 avg300=0 total=1", psi + psi, "some avg10=NaN avg60=0 avg300=0 total=1\nfull avg10=0 avg60=0 avg300=0 total=0"} {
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
	for _, text := range []string{"MemAvailable: -1 kB", "MemAvailable: 1 KB", "MemAvailable: 10 kB\nMemAvailable: 11 kB", "MemFree: 20 kB"} {
		if _, err := available(text); err == nil {
			t.Fatal("accepted malformed MemAvailable")
		}
	}
	if v, err := available("MemFree: 3 kB\nMemAvailable: 4096 kB\n"); err != nil || v != 4<<20 {
		t.Fatal(v, err)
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
