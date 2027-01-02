package diagnosticrun

import (
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticcaller"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/diagnosticcoordinator"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

func expectedBindings() []core.CallerBinding {
	return []core.CallerBinding{
		{RequestIdentity: core.RequestIdentity{RequestID: "T2_request"}},
		{RequestIdentity: core.RequestIdentity{RequestID: "T4_request"}},
	}
}

func normalReceipt() Qualification {
	return Qualification{
		Scenario: "normal", Mode: "managed-fixture", CoordinatorReportObserved: true,
		Outcome: diagnosticcaller.Outcome{
			Report: runner.Report{Done: true, Cleanup: runner.Complete, Reaped: true, RootPID: 100, Reason: "exited",
				Stdout: runner.Stream{EOF: true}, Stderr: runner.Stream{EOF: true}},
			Callers: []diagnosticcaller.CallerOutcome{
				{RequestID: "T2_request", Decision: core.DecisionReject, Observation: "accepted_authorized", AcceptedBeforeCleanup: true},
				{RequestID: "T4_request", Decision: core.DecisionReject, Observation: "accepted_authorized", AcceptedBeforeCleanup: true},
			},
		},
		Coordinator: diagnosticcoordinator.Report{Scenario: "normal", CoordinatorPID: 100,
			SearchOverlap: true, ReplayOverlap: true, DurableComplete: 2, Offered: 3, Eligible: 2, QueueFull: true, Declined: true,
			Workers: []diagnosticcoordinator.WorkerObservation{
				{ID: "worker1", PID: 101, SearchChild: 103, ReplayChild: 105, SearchJob: "search1", ReplayJob: "replay1", SearchDone: true, ReplayDone: true, Reaped: true, HelloAccepted: true, SearchCleanup: true, ReplayCleanup: true, SearchEvent: "done", SearchOutcome: "proposal", ReplayEvent: "done", ReplayOutcome: "observed"},
				{ID: "worker2", PID: 102, SearchChild: 104, ReplayChild: 106, SearchJob: "search2", ReplayJob: "replay2", SearchDone: true, ReplayDone: true, Reaped: true, HelloAccepted: true, SearchCleanup: true, ReplayCleanup: true, SearchEvent: "done", SearchOutcome: "proposal", ReplayEvent: "done", ReplayOutcome: "observed"},
			},
		},
	}
}

// These are validator-only controls, never evidence of actual composition.
func TestAssessRequiresNormalEvidence(t *testing.T) {
	if q := normalReceipt(); assess(&q, expectedBindings()) != nil {
		t.Fatal("complete managed fixture receipt did not assess")
	}
	for name, change := range map[string]func(*Qualification){
		"no report":          func(q *Qualification) { q.CoordinatorReportObserved = false },
		"no cleanup":         func(q *Qualification) { q.Outcome.Report.Cleanup = runner.Unknown },
		"no overlap":         func(q *Qualification) { q.Coordinator.SearchOverlap = false },
		"no replay overlap":  func(q *Qualification) { q.Coordinator.ReplayOverlap = false },
		"no decline":         func(q *Qualification) { q.Coordinator.Declined = false },
		"no ACK":             func(q *Qualification) { q.Coordinator.DurableComplete-- },
		"wrong denominator":  func(q *Qualification) { q.Coordinator.Offered-- },
		"no reap":            func(q *Qualification) { q.Coordinator.Workers[0].Reaped = false },
		"wrong caller":       func(q *Qualification) { q.Outcome.Callers[0].RequestID = "other" },
		"after cleanup":      func(q *Qualification) { q.Outcome.Callers[1].AcceptedBeforeCleanup = false },
		"native no pressure": func(q *Qualification) { q.Mode = "native" },
		"physical managed":   func(q *Qualification) { q.Outcome.ResourcesEstablished = true },
		"unsafe fallback":    func(q *Qualification) { q.Outcome.FallbackSafe = true },
	} {
		t.Run(name, func(t *testing.T) {
			q := normalReceipt()
			change(&q)
			if err := assess(&q, expectedBindings()); err == nil {
				t.Fatal("missing evidence accepted")
			}
		})
	}
}

func TestAssessFaultDoesNotUseMereScenarioLabel(t *testing.T) {
	q := normalReceipt()
	q.Scenario, q.Coordinator.Scenario = "crash", "crash"
	if err := assess(&q, expectedBindings()); err == nil {
		t.Fatal("normal result with fault label accepted")
	}
	q.Coordinator.DurableComplete = 0
	q.Coordinator.Eligible = 0
	q.Coordinator.UnsafeStop = true
	q.Coordinator.Workers[0].SearchDone = false
	q.Coordinator.Workers[0].ReplayDone = false
	q.Coordinator.Workers[1].ReplayDone = false
	for i := range q.Outcome.Callers {
		c := &q.Outcome.Callers[i]
		c.Decision, c.Observation, c.AcceptedBeforeCleanup = core.DecisionIncomplete, "", false
	}
	if err := assess(&q, expectedBindings()); err == nil {
		t.Fatal("fault not observed")
	}
	q.Coordinator.Workers[0].Fault = true
	q.Coordinator.Workers[0].SearchEvent = "worker_fault"
	q.Coordinator.Workers[0].SearchError = "EOF"
	if err := assess(&q, expectedBindings()); err != nil {
		t.Fatalf("controlled fault receipt not assessed: %v", err)
	}
	q.Outcome.Report.Reaped = false
	if err := assess(&q, expectedBindings()); err == nil {
		t.Fatal("fault did not require owned cleanup")
	}
}

// Receipt-validator controls only; actual worker/pipe/DB qualification is
// still required. The third offered item must remain in the denominator.
func TestAssessWrongHelloPredispatch(t *testing.T) {
	q := normalReceipt()
	q.Scenario, q.Coordinator.Scenario = "wrong-identity", "wrong-identity"
	r := &q.Coordinator
	r.SearchOverlap, r.ReplayOverlap, r.QueueFull, r.Declined, r.UnsafeStop = false, false, false, false, true
	r.DurableComplete, r.Eligible = 0, 0
	r.Workers = []diagnosticcoordinator.WorkerObservation{
		{ID: "worker1", PID: 101, Fault: true, HelloEvent: "worker_fault", HelloError: wire.ErrWorkerBinding.Error()},
		{ID: "worker2", PID: 102},
	}
	for i := range q.Outcome.Callers {
		q.Outcome.Callers[i].Decision = core.DecisionIncomplete
		q.Outcome.Callers[i].Observation = ""
		q.Outcome.Callers[i].AcceptedBeforeCleanup = false
	}
	if err := assess(&q, expectedBindings()); err != nil {
		t.Fatalf("exact wrong HELLO refused: %v", err)
	}
	r.Workers[0].HelloError = "EOF"
	if err := assess(&q, expectedBindings()); err == nil {
		t.Fatal("generic disappearance substituted for HELLO identity refusal")
	}
	r.Workers[0].HelloError = wire.ErrWorkerBinding.Error()
	r.Workers[1].SearchJob = "j1"
	if err := assess(&q, expectedBindings()); err == nil {
		t.Fatal("job dispatched after invalid HELLO")
	}
}

func TestAssessCurrentNoConclusionSibling(t *testing.T) {
	q := normalReceipt()
	q.Scenario, q.Coordinator.Scenario = "tool_failure", "tool_failure"
	r := &q.Coordinator
	r.DurableComplete, r.DurableNegative, r.Eligible = 1, 1, 1
	r.ReplayOverlap = false
	w := &r.Workers[0]
	w.SearchOutcome, w.SearchDone = "tool_failure", false
	w.ReplayChild, w.ReplayJob, w.ReplayOutcome, w.ReplayEvent, w.ReplayDone, w.ReplayCleanup = 0, "", "", "", false, false
	c := &q.Outcome.Callers[0]
	c.Decision, c.Observation, c.AcceptedBeforeCleanup = core.DecisionIncomplete, "no_conclusion", false
	if err := assess(&q, expectedBindings()); err != nil {
		t.Fatalf("positive current-no-conclusion and sibling receipt refused: %v", err)
	}
	r.Workers[1].ReplayDone = false
	if err := assess(&q, expectedBindings()); err == nil {
		t.Fatal("negative receipt passed without useful sibling")
	}
	r.Workers[1].ReplayDone = true
	r.DurableNegative = 0
	if err := assess(&q, expectedBindings()); err == nil {
		t.Fatal("negative receipt passed without durable no-conclusion")
	}
	r.DurableNegative = 1
	w.SearchOutcome = "bounded_no_bug"
	if err := assess(&q, expectedBindings()); err == nil {
		t.Fatal("wrong current negative outcome accepted")
	}
}

func TestAssessCancellationRequiresActualStopAndAllObligations(t *testing.T) {
	cancelReceipt := func() Qualification {
		q := normalReceipt()
		q.Scenario, q.Coordinator.Scenario = "cancel", "cancel"
		r := &q.Coordinator
		r.DurableComplete, r.Eligible, r.DurableNegative = 0, 0, 0
		r.UnsafeStop, r.ReplayOverlap = true, false
		for i := range r.Workers {
			w := &r.Workers[i]
			w.ReplayDone, w.ReplayCleanup, w.ReplayEvent, w.ReplayOutcome, w.ReplayJob, w.ReplayChild = false, false, "", "", "", 0
			w.SearchPermitSettled, w.SearchLeaseReleased, w.SearchSlotReleased = true, true, true
			q.Outcome.Callers[i].Decision, q.Outcome.Callers[i].Observation, q.Outcome.Callers[i].AcceptedBeforeCleanup = core.DecisionIncomplete, "", false
		}
		a := &r.Workers[0]
		a.SearchDone, a.UnsafeDone, a.SearchEvent, a.SearchOutcome = false, true, "cancelled_done", "cancelled"
		return q
	}
	q := cancelReceipt()
	if e := assess(&q, expectedBindings()); e != nil {
		t.Fatal("independently established cancellation receipt refused", e)
	}
	for name, change := range map[string]func(*Qualification){
		"no exact cancelled outcome": func(q *Qualification) { q.Coordinator.Workers[0].SearchOutcome = "proposal" },
		"no positive stopped child":  func(q *Qualification) { q.Coordinator.Workers[0].SearchCleanup = false },
		"cancel job success":         func(q *Qualification) { q.Coordinator.Workers[0].SearchDone = true },
		"pending IPC":                func(q *Qualification) { q.Coordinator.Error = "coordinator physical IPC operation in flight" },
		"lease held":                 func(q *Qualification) { q.Coordinator.Workers[0].SearchLeaseReleased = false },
		"permit unresolved":          func(q *Qualification) { q.Coordinator.Workers[0].SearchPermitSettled = false },
		"slot unresolved":            func(q *Qualification) { q.Coordinator.Workers[0].SearchSlotReleased = false },
		"sibling not proposal":       func(q *Qualification) { q.Coordinator.Workers[1].SearchOutcome = "tool_failure" },
		"sibling worker fault":       func(q *Qualification) { q.Coordinator.Workers[1].Fault = true },
		"sibling lease held":         func(q *Qualification) { q.Coordinator.Workers[1].SearchLeaseReleased = false },
		"unreaped cancelled worker":  func(q *Qualification) { q.Coordinator.Workers[0].Reaped = false },
		"unreaped sibling":           func(q *Qualification) { q.Coordinator.Workers[1].Reaped = false },
		"worker fault":               func(q *Qualification) { q.Coordinator.Workers[0].Fault = true },
		"storage close unresolved":   func(q *Qualification) { q.Coordinator.Error = "state owner still has reader leases" },
	} {
		t.Run(name, func(t *testing.T) {
			q := cancelReceipt()
			change(&q)
			if e := assess(&q, expectedBindings()); e == nil {
				t.Fatal("cancellation passed with incomplete obligation")
			}
		})
	}
}
