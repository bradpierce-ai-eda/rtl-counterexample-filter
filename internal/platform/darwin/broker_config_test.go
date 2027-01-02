//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/lifecycle"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// Pure pre-admission tests. This is a transport-valid but intentionally
// non-launchable profile: the paths are never accessed by the broker
// configuration and refused-slot checks below. No process is created.
func brokerAdmissionProfile() runner.Profile {
	return runner.Profile{
		Executable:        "/nonexistent/qualification-fixture",
		ExecutableSHA256:  strings.Repeat("a", 64),
		Directory:         "/nonexistent/qualification-directory",
		Args:              []string{"fixed"},
		Environment:       []string{"FIXTURE_ROLE=synthetic"},
		CaptureBytes:      4096,
		MonitorInterval:   25 * time.Millisecond,
		MaxRSSBytes:       256 << 20,
		StagedDirectories: []string{"reviewed"},
		StagedInputs: []runner.StagedInput{{
			Name: "reviewed/input", Bytes: 1, SHA256: strings.Repeat("b", 64),
		}},
	}
}

func brokerAdmissionSlots(n int) map[string]runner.Profile {
	slots := make(map[string]runner.Profile, n)
	for i := range n {
		slots[fmt.Sprintf("slot-%d", i)] = brokerAdmissionProfile()
	}
	return slots
}

func TestBrokerConfigurationRejectsBeforeNativeAdmission(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	expired, stopExpired := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stopExpired()

	for _, tc := range []struct {
		name  string
		ctx   context.Context
		slots map[string]runner.Profile
		cap   uint64
	}{
		{"nil-context", nil, brokerAdmissionSlots(1), InitialTreeRSSLimit},
		{"no-deadline", context.Background(), brokerAdmissionSlots(1), InitialTreeRSSLimit},
		{"expired-context", expired, brokerAdmissionSlots(1), InitialTreeRSSLimit},
		{"nil-slots", ctx, nil, InitialTreeRSSLimit},
		{"empty-slots", ctx, brokerAdmissionSlots(0), InitialTreeRSSLimit},
		{"nine-slots", ctx, brokerAdmissionSlots(9), InitialTreeRSSLimit},
		{"zero-cap", ctx, brokerAdmissionSlots(1), 0},
		{"above-reviewed-cap", ctx, brokerAdmissionSlots(1), InitialTreeRSSLimit + 1},
		{"individual-equal-cap", ctx, brokerAdmissionSlots(1), 256 << 20},
		{"individual-over-cap", ctx, brokerAdmissionSlots(1), 128 << 20},
		{"sum-equal-cap", ctx, brokerAdmissionSlots(8), 2 << 30},
		{"sum-over-cap", ctx, brokerAdmissionSlots(8), (2 << 30) - 1},
		{"empty-slot-name", ctx, map[string]runner.Profile{"": brokerAdmissionProfile()}, InitialTreeRSSLimit},
		{"oversized-slot-name", ctx, map[string]runner.Profile{strings.Repeat("a", 65): brokerAdmissionProfile()}, InitialTreeRSSLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := newNativeBroker(tc.ctx, tc.slots, tc.cap)
			if err == nil || b != nil {
				t.Fatalf("invalid broker configuration minted capability: %v", err)
			}
		})
	}

	for _, tc := range []struct {
		name   string
		change func(*runner.Profile)
	}{
		{"reserved-lifecycle-environment", func(p *runner.Profile) {
			p.Environment = append(p.Environment, lifecycle.EnvName+"=forged")
		}},
		{"invalid-executable-digest", func(p *runner.Profile) { p.ExecutableSHA256 = "invalid" }},
		{"zero-capture", func(p *runner.Profile) { p.CaptureBytes = 0 }},
		{"zero-rss", func(p *runner.Profile) { p.MaxRSSBytes = 0 }},
		{"late-monitor", func(p *runner.Profile) { p.MonitorInterval = runner.MaxMonitorInterval + time.Millisecond }},
		{"invalid-source-tree", func(p *runner.Profile) {
			p.StagedInputs[0].Name = "../escaped"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := brokerAdmissionProfile()
			tc.change(&p)
			b, err := newNativeBroker(ctx, map[string]runner.Profile{"invalid": p}, InitialTreeRSSLimit)
			if err == nil || b != nil {
				t.Fatalf("invalid or forbidden broker profile minted capability: %v", err)
			}
		})
	}
}

func TestBrokerConfigurationOwnedAndCutoffAdmission(t *testing.T) {
	// Only pure registration and refusal paths; the original deadline is
	// comfortably in the future and no actor or process is ever started.
	deadline := time.Now().Add(time.Minute)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	later, stopLater := context.WithDeadline(context.Background(), deadline.Add(time.Second))
	defer stopLater()
	expired, stopExpired := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stopExpired()
	cancelled, stopCancelled := context.WithDeadline(context.Background(), deadline)
	stopCancelled()

	slots := brokerAdmissionSlots(8)
	p := slots["slot-0"]
	if err := p.Validate(); err != nil {
		t.Fatalf("invalid deterministic profile: %v", err)
	}
	b, err := newNativeBroker(ctx, slots, InitialTreeRSSLimit)
	if err != nil || b == nil {
		t.Fatalf("valid bounded eight-slot registration rejected: %v", err)
	}
	if len(b.profiles) != 8 || !b.deadline.Equal(deadline) {
		t.Fatal("registration did not retain exact original cutoff and all profiles")
	}
	// Mutate every caller-owned slice as well as the map after registration.
	p.Args[0] = "modified"
	p.Environment[0] = "FIXTURE_ROLE=modified"
	p.StagedDirectories[0] = "modified"
	p.StagedInputs[0].Name = "modified/input"
	delete(slots, "slot-0")
	got := b.profiles["slot-0"]
	if got.Args[0] != "fixed" || got.Environment[0] != "FIXTURE_ROLE=synthetic" ||
		got.StagedDirectories[0] != "reviewed" || got.StagedInputs[0].Name != "reviewed/input" {
		t.Fatal("broker retained mutable caller profile storage")
	}

	for _, tc := range []struct {
		name, slot string
		ctx        context.Context
	}{
		{"nil-context", "slot-0", nil},
		{"unbounded-context", "slot-0", context.Background()},
		{"later-cutoff", "slot-0", later},
		{"expired-context", "slot-0", expired},
		{"cancelled-context", "slot-0", cancelled},
		{"unknown-slot", "not-registered", ctx},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, err := b.StartSlot(tc.ctx, tc.slot)
			if err == nil || h != nil {
				t.Fatalf("invalid scope admission minted handle: %v", err)
			}
			if len(b.used) != 0 || len(b.finished) != 0 ||
				len(b.children) != 0 || len(b.owned) != 0 || b.launched != 0 || b.reaped != 0 {
				t.Fatal("refused request consumed slot, launched, or changed actual ownership")
			}
		})
	}

	// A slot already reserved or completed remains single-use. Logical
	// reservation alone is not native launch/reap evidence.
	b.used["slot-0"] = true
	if h, err := b.StartSlot(ctx, "slot-0"); err == nil || h != nil {
		t.Fatal("duplicate reservation minted another handle")
	}
	b.finished["slot-0"] = true
	if h, err := b.StartSlot(ctx, "slot-0"); err == nil || h != nil {
		t.Fatal("completed one-use slot minted another handle")
	}
	// Admission closure must revoke even an outstanding reservation's
	// launch privilege; unused profile names cannot reopen it.
	b.used["slot-1"] = true
	if !b.canLaunch("slot-1") {
		t.Fatal("valid outstanding reservation was not recognized")
	}
	b.closeAdmission()
	if b.canLaunch("slot-1") || b.canLaunch("slot-2") {
		t.Fatal("closed broker retained launch authority")
	}
	if h, err := b.StartSlot(ctx, "slot-2"); err == nil || h != nil || b.used["slot-2"] {
		t.Fatal("closed broker accepted or consumed a fresh scope")
	}
	// No actor exists in this deterministic test. Closing its completion
	// channel makes a native request fail without any disposition ambiguity.
	close(b.done)
	if _, err := b.call(brokerRequest{ctx: ctx, op: brokerLaunchOp, slot: "slot-1"}); err == nil {
		t.Fatal("closed actor accepted a request")
	}
	if len(b.children) != 0 || len(b.owned) != 0 || b.launched != 0 || b.reaped != 0 {
		t.Fatal("logical scope admission mutated native ownership")
	}
}
