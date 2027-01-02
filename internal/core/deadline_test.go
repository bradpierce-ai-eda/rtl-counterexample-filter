package core

import (
	"math"
	"testing"
)

func TestOfferDeadline(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		release, budget, cap, want Micros
	}{
		{"original offer", 40, 10, 100, 50},
		{"clipped", 40, 90, 100, 100},
		{"zero budget", 40, 0, 100, 0},
		{"at run cutoff", 100, 10, 100, 0},
		{"no overflow", math.MaxUint64 - 1, 100, math.MaxUint64, math.MaxUint64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := OfferDeadline(tc.release, tc.budget, tc.cap); got != tc.want {
				t.Fatalf("deadline %d, want %d", got, tc.want)
			}
		})
	}
}

func TestPublicationEligibility(t *testing.T) {
	valid := publicationFacts{
		CurrentAttempt: true, ReplayValidated: true, ArtifactsDurable: true,
		EvidenceACK: true, IntentACK: true, Elapsed: 9, Deadline: 10,
	}
	for _, tc := range []struct {
		name   string
		change func(*publicationFacts)
		want   publicationDisposition
	}{
		{"all prerequisites", func(*publicationFacts) {}, readyToArbitrate},
		{"stale attempt", func(f *publicationFacts) { f.CurrentAttempt = false }, withhold},
		{"replay unvalidated", func(f *publicationFacts) { f.ReplayValidated = false }, withhold},
		{"file not published", func(f *publicationFacts) { f.ArtifactsDurable = false }, withhold},
		{"evidence not acknowledged", func(f *publicationFacts) { f.EvidenceACK = false }, withhold},
		{"evidence only", func(f *publicationFacts) { f.IntentACK = false }, withhold},
		{"ack exactly at cutoff", func(f *publicationFacts) { f.Elapsed = 10 }, withhold},
		{"late ack", func(f *publicationFacts) { f.Elapsed = 11 }, withhold},
		{"missing cutoff", func(f *publicationFacts) { f.Deadline = 0 }, withhold},
		{"prior closed terminal", func(f *publicationFacts) { f.TerminalClosed = true }, closed},
		{"uncertain handoff", func(f *publicationFacts) { f.PriorDeliveryUnknown = true }, unresolved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := valid
			tc.change(&facts)
			if got := publicationEligibility(facts); got != tc.want {
				t.Fatalf("disposition %d, want %d", got, tc.want)
			}
		})
	}
}

func TestCallerCutoffAndSingleDecision(t *testing.T) {
	valid := callerFacts{
		CompleteCurrentFrame: true, ConfirmedMismatch: true, AuthorizedRejection: true,
		ProducerReady: 8, ProducerDeadline: 9, CallerAccepted: 99, CallerCutoff: 100,
	}
	for _, tc := range []struct {
		name   string
		change func(*callerFacts)
		want   callerDecision
	}{
		{"independent clocks", func(*callerFacts) {}, rejectCurrent},
		{"partial or stale", func(f *callerFacts) { f.CompleteCurrentFrame = false }, pending},
		{"no conclusion", func(f *callerFacts) { f.ConfirmedMismatch = false }, pending},
		{"reference only", func(f *callerFacts) { f.AuthorizedRejection = false }, pending},
		{"producer ready at cutoff", func(f *callerFacts) { f.ProducerReady = 9 }, pending},
		{"caller accepted at cutoff", func(f *callerFacts) { f.CallerAccepted = 100 }, pending},
		{"caller accepted late", func(f *callerFacts) { f.CallerAccepted = 101 }, pending},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := valid
			tc.change(&facts)
			if got := pending.accept(facts); got != tc.want {
				t.Fatalf("caller decision %d, want %d", got, tc.want)
			}
		})
	}
	for _, d := range []callerDecision{rejectCurrent, fallback, incomplete} {
		if got := d.accept(valid); got != d {
			t.Errorf("closed decision %d reversed to %d", d, got)
		}
		if got := d.finish(true, true); got != d {
			t.Errorf("closed decision %d reversed to %d", d, got)
		}
	}
	if pending.finish(true, true) != fallback || pending.finish(false, true) != incomplete ||
		pending.finish(true, false) != incomplete {
		t.Fatal("fallback requires both known cleanup and remaining time")
	}
}
