package diagnosticcoordinator

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticfixture"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

func cancellationSlots(t *testing.T) []*slot {
	t.Helper()
	suite, err := diagnosticfixture.Load("../../docs/examples-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	return []*slot{
		{obs: WorkerObservation{ID: "worker1", SearchJob: "j1", SearchChild: 41}, caseData: suite.Cases[0]},
		{obs: WorkerObservation{ID: "worker2", SearchJob: "j2", SearchChild: 42}, caseData: suite.Cases[1]},
	}
}

func writeEvent(s *slot) wire.QueueEvent {
	return wire.QueueEvent{Kind: "write_complete", WorkerID: s.obs.ID, RequestID: s.caseData.Binding.Identity.RequestID, JobID: s.obs.SearchJob}
}

func TestCancellationRequiresBothOriginalWriteCompletions(t *testing.T) {
	slots := cancellationSlots(t)
	expected, err := expectSearchWrites(slots)
	if err != nil {
		t.Fatal(err)
	}
	a, b := writeEvent(slots[0]), writeEvent(slots[1])
	if done, err := expected.observe(b); err != nil || done {
		t.Fatal("one write completion authorized cancel phase", err)
	}
	if done, err := expected.observe(a); err != nil || !done {
		t.Fatal("exact two write completions not recognized", err)
	}
	for name, mutate := range map[string]func(*wire.QueueEvent){
		"wrong worker":   func(ev *wire.QueueEvent) { ev.WorkerID = "unexpected" },
		"wrong request":  func(ev *wire.QueueEvent) { ev.RequestID = b.RequestID },
		"wrong job":      func(ev *wire.QueueEvent) { ev.JobID = b.JobID },
		"failed write":   func(ev *wire.QueueEvent) { ev.Err = errors.New("partial") },
		"early done":     func(ev *wire.QueueEvent) { ev.Kind = "done"; ev.ObservedOutcome = "proposal" },
		"worker fault":   func(ev *wire.QueueEvent) { ev.Kind = "worker_fault" },
		"not a pure ack": func(ev *wire.QueueEvent) { ev.ObservedOutcome = "cancelled" },
	} {
		t.Run(name, func(t *testing.T) {
			expected, err := expectSearchWrites(slots)
			if err != nil {
				t.Fatal(err)
			}
			ev := a
			mutate(&ev)
			if done, err := expected.observe(ev); err == nil || done || len(expected) != 2 {
				t.Fatal("ambiguous event consumed original write obligation")
			}
		})
	}
	expected, _ = expectSearchWrites(slots)
	_, _ = expected.observe(a)
	if done, err := expected.observe(a); err == nil || done {
		t.Fatal("duplicate ack completed two-job requirement")
	}
	if _, err := expectSearchWrites([]*slot{slots[0], slots[0]}); err == nil {
		t.Fatal("duplicate expected worker accepted")
	}
}

func TestCancellationReceiptStrictlyRequiresMatchedPositiveStop(t *testing.T) {
	s := cancellationSlots(t)[0]
	s.dir = t.TempDir()
	dir := filepath.Join(s.dir, s.obs.SearchJob)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "child-cleanup.json")
	ev := writeEvent(s)
	ev.Kind, ev.ObservedOutcome = "cancelled_done", "cancelled"
	receipt := func() map[string]any {
		return map[string]any{"pid": 41, "done": true, "reaped": true, "direct_child": "complete",
			"outer_check_required": true, "reason": "context_cutoff", "exit_code": -1,
			"signal_error": "", "stdout_eof": true, "stderr_eof": true, "output_overflow": false,
			"monitoring_known": true, "peak_rss_bytes": 1024, "samples": 3,
			"lifecycle_required": true, "lifecycle_launch": true, "lifecycle_reap": true, "lifecycle_error": "",
			"unknown_samples": 0, "max_interval_ns": 20_000_000}
	}
	write := func(t *testing.T, m map[string]any) {
		t.Helper()
		b, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(t, receipt())
	if err := checkCleanup(s, "search", ev, s.obs.SearchChild); err != nil {
		t.Fatal("positive cancelled stop refused", err)
	}
	normal := receipt()
	normal["reason"], normal["exit_code"] = "exited", 0
	normalEvent := ev
	normalEvent.Kind, normalEvent.ObservedOutcome = "done", "proposal"
	write(t, normal)
	if err := checkCleanup(s, "search", normalEvent, s.obs.SearchChild); err != nil {
		t.Fatal("normal exit refused", err)
	}
	if err := checkCleanup(s, "search", ev, s.obs.SearchChild); err == nil {
		t.Fatal("normal successful exit qualified as actual controlled cancellation")
	}
	write(t, receipt())
	if err := checkCleanup(s, "search", normalEvent, s.obs.SearchChild); err == nil {
		t.Fatal("cancelled stop qualified as normal exit")
	}
	for name, value := range map[string]any{
		"pid": 42, "done": false, "reaped": false, "direct_child": "unknown", "outer_check_required": false,
		"reason": "native_child_observation_unavailable", "exit_code": 0, "signal_error": "identity lost",
		"stdout_eof": false, "stderr_eof": false, "output_overflow": true, "monitoring_known": false,
		"lifecycle_required": false, "lifecycle_launch": false, "lifecycle_reap": false, "lifecycle_error": "gate failed",
		"peak_rss_bytes": 257 << 20, "samples": 0, "unknown_samples": 1, "max_interval_ns": 100_000_001,
	} {
		t.Run("bad "+name, func(t *testing.T) {
			m := receipt()
			m[name] = value
			write(t, m)
			if err := checkCleanup(s, "search", ev, s.obs.SearchChild); err == nil {
				t.Fatal("unsafe cancellation cleanup accepted")
			}
		})
		t.Run("missing "+name, func(t *testing.T) {
			m := receipt()
			delete(m, name)
			write(t, m)
			if err := checkCleanup(s, "search", ev, s.obs.SearchChild); err == nil {
				t.Fatal("missing cancellation cleanup fact accepted")
			}
		})
	}
	zeroRSS := receipt()
	zeroRSS["peak_rss_bytes"] = 0
	write(t, zeroRSS)
	if err := checkCleanup(s, "search", ev, s.obs.SearchChild); err == nil {
		t.Fatal("held cancelled child without positive measured RSS accepted")
	}
	write(t, receipt())
	for name, mutate := range map[string]func(*wire.QueueEvent){
		"stale job":       func(ev *wire.QueueEvent) { ev.JobID = "j0" },
		"wrong request":   func(ev *wire.QueueEvent) { ev.RequestID = "other" },
		"wrong worker":    func(ev *wire.QueueEvent) { ev.WorkerID = "worker2" },
		"wrong outcome":   func(ev *wire.QueueEvent) { ev.ObservedOutcome = "proposal" },
		"missing outcome": func(ev *wire.QueueEvent) { ev.ObservedOutcome = "" },
	} {
		t.Run(name, func(t *testing.T) {
			x := ev
			mutate(&x)
			if err := checkCleanup(s, "search", x, s.obs.SearchChild); err == nil {
				t.Fatal("ambiguous cancel completion authorized cleanup")
			}
		})
	}
}
