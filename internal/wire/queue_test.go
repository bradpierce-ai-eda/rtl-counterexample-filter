package wire

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
)

type queueFixture struct {
	v           *Validator
	batch       *Batch
	rawTemplate []byte
}

func (f *queueFixture) request(t *testing.T, n int) ([]byte, RequestBinding) {
	t.Helper()
	requestID, candidateID := fmt.Sprintf("r%03d", n), fmt.Sprintf("c%03d", n)
	d := json.NewDecoder(bytes.NewReader(f.rawTemplate))
	d.UseNumber()
	var root map[string]any
	if err := d.Decode(&root); err != nil {
		t.Fatal(err)
	}
	root["run_id"], root["request_id"], root["candidate_id"] = "queue_run", requestID, candidateID
	raw, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	// Independent hand-projected canonical attempt body with reviewed
	// fixed keys/order and simple ASCII fixture names.
	attempt := fmt.Sprintf("rtlfilter.attempt/1\n{\"attempt_no\":1,\"candidate_id\":\"%s\",\"request_id\":\"%s\",\"run_id\":\"queue_run\"}", candidateID, requestID)
	b := frozenT2Binding()
	b.Identity.RunID, b.Identity.RequestID, b.Identity.CandidateID, b.Identity.AttemptID = "queue_run", requestID, candidateID, byteDigest([]byte(attempt))
	return raw, b
}

func newQueueFixture(t *testing.T, count int, runCap, offset core.Micros) *queueFixture {
	t.Helper()
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	f := &queueFixture{v: v, rawTemplate: examples.Accept[0]}
	batch := mutateRecord(t, v, "batch", examples.Accept[11], func(m map[string]any) {
		m["run_id"], m["run_cap_us"] = "queue_run", uint64(runCap)
		rows := make([]any, count)
		for n := range count {
			raw, b := f.request(t, n)
			rows[n] = map[string]any{"request_id": b.Identity.RequestID, "candidate_id": b.Identity.CandidateID,
				"request_path":   fmt.Sprintf("case%03d/request.json", n),
				"request_sha256": byteDigest(raw), "release_us": uint64(offset) * uint64(n)}
		}
		m["offers"] = rows
	})
	f.batch, err = CheckBatch(batch, "queue_run")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func newQueue(t *testing.T, f *queueFixture) *Coordinator {
	t.Helper()
	q, err := NewCoordinator(StartProducerClock(), f.batch, f.v)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(q.StopDispatch)
	return q
}

func untilEvent(t *testing.T, q *Coordinator, kind, worker, request string) QueueEvent {
	t.Helper()
	end := time.Now().Add(6 * time.Second)
	for time.Now().Before(end) {
		for _, ev := range q.Poll() {
			if ev.Kind == kind && (worker == "" || ev.WorkerID == worker) && (request == "" || ev.RequestID == request) {
				return ev
			}
			if ev.Kind == "worker_fault" || ev.Kind == "ingress_refused" {
				t.Fatalf("unexpected event waiting %s: %+v", kind, ev)
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("missing event %s worker=%s request=%s", kind, worker, request)
	return QueueEvent{}
}

func offerPipe(t *testing.T, raw []byte) (*FrameReader, *os.File) {
	t.Helper()
	r, w := openTestPipe(t)
	return NewFrameReader(r), w
}

func writeFixture(t *testing.T, w *os.File, raw []byte) {
	t.Helper()
	if err := w.SetWriteDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := WriteFrame(w, raw); err != nil {
		t.Fatal(err)
	}
}

func (f *queueFixture) startOffer(t *testing.T, q *Coordinator, n int) {
	t.Helper()
	raw, b := f.request(t, n)
	r, w := offerPipe(t, raw)
	if err := q.BeginIngress(r, b); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, w, raw)
}

func (f *queueFixture) admit(t *testing.T, q *Coordinator, n int) {
	t.Helper()
	f.startOffer(t, q, n)
	untilEvent(t, q, "admitted", "", fmt.Sprintf("r%03d", n))
}

type fixtureWorker struct {
	id              string
	toCoordinator   *os.File
	fromCoordinator *FrameReader
}

func makeFixtureWorker(t *testing.T, q *Coordinator, id string, fill bool) *fixtureWorker {
	t.Helper()
	inR, inW := openTestPipe(t)
	outR, outW := openTestPipe(t)
	if fill {
		// An intentionally non-reading fixture with an actually full OS
		// pipe, so the coordinator writer is forced to block at the OS.
		if err := outW.SetWriteDeadline(time.Now().Add(10 * time.Millisecond)); err != nil {
			t.Fatal(err)
		}
		n, err := outW.Write(bytes.Repeat([]byte("x"), 2*MaxFrameBytes))
		if !errors.Is(err, os.ErrDeadlineExceeded) || n == 0 {
			t.Fatalf("did not create actual full pipe: n=%d %v", n, err)
		}
	}
	if err := q.AttachWorker(id, inR, outW, frozenCapability(), 2000000); err != nil {
		t.Fatal(err)
	}
	_, examples, _ := fixtures(t)
	hello := mutateRecord(t, q.validator, "worker", examples.Accept[12], func(m map[string]any) {
		m["worker_id"] = id
	})
	b, err := hello.JSON()
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, inW, b)
	untilEvent(t, q, "hello", id, "")
	return &fixtureWorker{id: id, toCoordinator: inW, fromCoordinator: NewFrameReader(outR)}
}

func (w *fixtureWorker) message(t *testing.T, q *Coordinator) Record {
	t.Helper()
	r, err := w.fromCoordinator.ReadRecordBefore(q.validator, "worker", time.Now().Add(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	m, _ := object(r, "worker")
	if m["worker_id"] != w.id {
		t.Fatal("wrong worker output")
	}
	return r
}

func doneBytes(t *testing.T, job Record, inSeq uint64, outcome string, mutate func(map[string]any)) []byte {
	t.Helper()
	m, _ := object(job, "worker")
	root := map[string]any{
		"kind": "worker", "schema_version": 1, "protocol": "rtlfilter.worker/1",
		"worker_id": m["worker_id"], "seq": inSeq, "message": "done", "action": m["action"],
		"run_id": m["run_id"], "attempt_id": m["attempt_id"], "job_id": m["job_id"],
		"comparison_hash": m["comparison_hash"], "outcome": outcome,
	}
	if mutate != nil {
		mutate(root)
	}
	b, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestPhysicalQueueAndWorkerOwnership(t *testing.T) {
	f := newQueueFixture(t, 100, 5000000, 0)
	q := newQueue(t, f)
	a := makeFixtureWorker(t, q, "w1", false)
	b := makeFixtureWorker(t, q, "w2", false)
	f.startOffer(t, q, 0)
	_, binding := f.request(t, 1)
	r, _ := offerPipe(t, nil)
	if err := q.BeginIngress(r, binding); !errors.Is(err, ErrIPCInFlight) {
		t.Fatalf("concurrent physical ingress accepted: %v", err)
	}
	untilEvent(t, q, "admitted", "", "r000")
	f.admit(t, q, 1)
	_, third := f.request(t, 2)
	if err := q.BeginIngress(r, third); !errors.Is(err, ErrQueueFull) || q.Waiting() != 2 {
		t.Fatalf("third waiting object admitted: %v", err)
	}
	// Real prepare job consumes one of the very same heavy slots.
	_, examples, _ := fixtures(t)
	prepTemplate := checkedRecord(t, f.v, "worker", examples.Accept[13])
	j1, err := q.Dispatch("w1", core.Prepare, prepTemplate)
	if err != nil {
		t.Fatal(err)
	}
	j2, err := q.Dispatch("w2", core.Search, Record{})
	if err != nil {
		t.Fatal(err)
	}
	if j1 != "j1" || j2 != "j2" || j1 == j2 {
		t.Fatalf("bad global job IDs %q %q", j1, j2)
	}
	job1, job2 := a.message(t, q), b.message(t, q)
	m1, _ := object(job1, "worker")
	m2, _ := object(job2, "worker")
	if m1["action"] != "prepare" || m2["action"] != "search" ||
		obj(m1, "request")["request_id"] != "r000" || obj(m2, "request")["request_id"] != "r001" {
		t.Fatal("wrong offer/worker assignment")
	}
	if _, err := q.Dispatch("w1", core.Search, Record{}); !errors.Is(err, ErrQueueState) {
		t.Fatalf("overlap in occupied worker slot: %v", err)
	}
	// Actual waiting capacity is independent of the two active slots.
	f.admit(t, q, 2)
	f.admit(t, q, 3)
	_, fifth := f.request(t, 4)
	if err := q.BeginIngress(r, fifth); !errors.Is(err, ErrQueueFull) || q.Waiting() != 2 {
		t.Fatalf("more than two active + two waiting: %v", err)
	}
	// A third heavy worker/prepare slot cannot be attached.
	iR, _ := openTestPipe(t)
	_, oW := openTestPipe(t)
	if err := q.AttachWorker("w3", iR, oW, frozenCapability(), 1000000); err == nil {
		t.Fatal("third slot admitted")
	}
	// Useful sibling completes with first worker still waiting.
	writeFixture(t, b.toCoordinator, doneBytes(t, job2, 1, "bounded_no_bug", nil))
	event := untilEvent(t, q, "done", "w2", "r001")
	if event.Candidate.Kind() != "worker" || event.JobID != j2 {
		t.Fatalf("sibling lost: %+v", event)
	}
	if err := q.ReleaseStage("w2", true, false); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	j3, err := q.Dispatch("w2", core.Search, Record{})
	if err != nil {
		t.Fatal(err)
	}
	job3 := b.message(t, q)
	m3, _ := object(job3, "worker")
	if j3 != "j3" || obj(m3, "request")["request_id"] != "r001" || num(m3, "remaining_us") >= num(m2, "remaining_us") {
		t.Fatalf("new stage renewed budget or rebound offer")
	}
	writeFixture(t, b.toCoordinator, doneBytes(t, job3, 2, "bounded_no_bug", nil))
	untilEvent(t, q, "done", "w2", "r001")
	if err := q.ReleaseStage("w2", true, true); err != nil {
		t.Fatal(err)
	}
	// The released second slot pulls the oldest waiting offer; first
	// job's independent lifetime is untouched.
	j4, err := q.Dispatch("w2", core.Search, Record{})
	if err != nil {
		t.Fatal(err)
	}
	job4 := b.message(t, q)
	m4, _ := object(job4, "worker")
	if j4 != "j4" || obj(m4, "request")["request_id"] != "r002" {
		t.Fatal("FIFO not retained")
	}
	writeFixture(t, a.toCoordinator, doneBytes(t, job1, 1, "tool_failure", nil))
	untilEvent(t, q, "done", "w1", "r000")
	if err := q.ReleaseStage("w1", true, true); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, b.toCoordinator, doneBytes(t, job4, 3, "bounded_no_bug", nil))
	untilEvent(t, q, "done", "w2", "r002")
	if err := q.ReleaseStage("w2", true, true); err != nil {
		t.Fatal(err)
	}
	// All 100 declared cases represented; no synthetic verdict/handoff.
	rows := q.Observations()
	summary, err := f.batch.Reconcile(rows)
	if err != nil || summary.Offered != 100 || summary.DeliveredEligible != 0 ||
		summary.Dispositions[core.Unresolved] != 3 || summary.Dispositions[core.NotStarted] != 1 ||
		summary.Dispositions[core.NotAdmitted] != 96 {
		t.Fatalf("wrong offered accounting: %+v %v", summary, err)
	}
	if *rows[0].JobDeadline != 5000000 || rows[0].Started == nil || rows[1].Started == nil ||
		rows[3].Started != nil || rows[3].Admitted == nil {
		t.Fatal("wrong original timestamps")
	}
	// Returned observation pointers are detached.
	*rows[0].JobDeadline = 1
	if *q.Observations()[0].JobDeadline != 5000000 {
		t.Fatal("mutable retained facts")
	}
}

func TestPhysicalQueueEagerPullOriginalReleaseSchedule(t *testing.T) {
	// Freeze the same actual 100 offers at 1ms increments and 30ms run cap.
	// The precise number of reads fit before cutoff is machine-dependent;
	// no test classification infers work beyond the bound.
	for _, eager := range []bool{true, false} {
		name := "pull"
		if eager {
			name = "eager"
		}
		t.Run(name, func(t *testing.T) {
			f := newQueueFixture(t, 100, 30000, 1000)
			q := newQueue(t, f)
			// Queue stays stalled without workers, actual raw ingress
			// through pipes for available waiting positions only.
			for i := 0; i < 30; i++ {
				for q.clock.elapsed() < core.Micros(i*1000) {
					time.Sleep(50 * time.Microsecond)
				}
				if q.Stopped() {
					break
				}
				raw, b := f.request(t, i)
				r, w := offerPipe(t, raw)
				err := q.BeginIngress(r, b)
				switch {
				case err == nil:
					writeFixture(t, w, raw)
					for q.intake != nil && !q.Stopped() {
						q.Poll()
						time.Sleep(100 * time.Microsecond)
					}
				case errors.Is(err, ErrQueueFull):
					if eager && !q.Stopped() {
						// At cap, decline may race the cutoff;
						// leave all remaining rows explicitly unread.
						if err := q.Decline(b.Identity.RequestID); err != nil && !errors.Is(err, ErrQueueStopped) {
							t.Fatal(err)
						}
					}
				case errors.Is(err, ErrQueueStopped), errors.Is(err, ErrOfferExpired), errors.Is(err, ErrIPCInFlight):
				default:
					t.Fatal(err)
				}
			}
			for !q.Stopped() {
				q.Poll()
				time.Sleep(time.Millisecond)
			}
			// Independently bounded read completion, if the last
			// admitted read crossed cutoff. No hidden live reader.
			for end := time.Now().Add(time.Second); q.intake != nil && time.Now().Before(end); {
				q.Poll()
				time.Sleep(time.Millisecond)
			}
			if q.intake != nil {
				t.Fatal("ingress not bounded")
			}
			rows := q.Observations()
			sum, err := f.batch.Reconcile(rows)
			if err != nil || sum.Offered != 100 || sum.Dispositions[core.Unreleased] != 70 ||
				sum.DeliveredEligible != 0 || sum.Dispositions[core.NotStarted] > 2 {
				t.Fatalf("wrong original fixed population: %+v %v", sum, err)
			}
			for i, row := range rows {
				if row.RequestID != fmt.Sprintf("r%03d", i) || row.CandidateID != fmt.Sprintf("c%03d", i) {
					t.Fatal("population identity/order changed")
				}
				if row.JobDeadline != nil && *row.JobDeadline != core.Micros(30000-i*1000) {
					t.Fatal("queue deadline renewed")
				}
				if row.Admitted != nil && *row.Admitted < core.Micros(i*1000) {
					t.Fatal("read prior to release")
				}
			}
			t.Logf("%s actual fixed-case dispositions: %+v", name, sum.Dispositions)
		})
	}
}

func TestPhysicalQueueCancelDeadlineAndTransportFaults(t *testing.T) {
	for _, mode := range []string{"cancel_done", "stale_id", "wrong_sequence", "wrong_sibling", "wrong_action", "malformed", "partial", "late_owner", "cleanup_unknown", "write_stall", "cancel_inflight_write"} {
		t.Run(mode, func(t *testing.T) {
			f := newQueueFixture(t, 2, 750000, 0)
			q := newQueue(t, f)
			fill := mode == "write_stall" || mode == "cancel_inflight_write"
			w := makeFixtureWorker(t, q, "w1", fill)
			if mode == "write_stall" {
				other := makeFixtureWorker(t, q, "w2", false)
				f.admit(t, q, 0)
				f.admit(t, q, 1)
				if _, err := q.Dispatch("w1", core.Search, Record{}); err != nil {
					t.Fatal(err)
				}
				if _, err := q.Dispatch("w2", core.Search, Record{}); err != nil {
					t.Fatal(err)
				}
				j := other.message(t, q)
				writeFixture(t, other.toCoordinator, doneBytes(t, j, 1, "bounded_no_bug", nil))
				e := untilEvent(t, q, "done", "w2", "r001")
				if e.Candidate.Kind() != "worker" {
					t.Fatal("blocked sibling suppressed useful result")
				}
				e = untilEvent(t, q, "worker_fault", "w1", "r000")
				if !errors.Is(e.Err, ErrFrameTimeout) && !errors.Is(e.Err, ErrOfferExpired) {
					t.Fatalf("wrong blocked write fault %+v", e)
				}
				if !q.Stopped() {
					t.Fatal("unknown cleanup allowed new dispatch")
				}
				return
			}
			f.admit(t, q, 0)
			if _, err := q.Dispatch("w1", core.Search, Record{}); err != nil {
				t.Fatal(err)
			}
			if mode == "cancel_inflight_write" {
				if err := q.Cancel("w1", "cancelled"); !errors.Is(err, ErrIPCInFlight) || !q.Stopped() {
					t.Fatalf("second writer queued: %v", err)
				}
				return
			}
			j := w.message(t, q)
			untilEvent(t, q, "write_complete", "w1", "r000")
			switch mode {
			case "cancel_done":
				if err := q.Cancel("w1", "cancelled"); err != nil {
					t.Fatal(err)
				}
				cancel := w.message(t, q)
				m, _ := object(cancel, "worker")
				if m["message"] != "cancel" || m["job_id"] != "j1" || num(m, "seq") != 1 {
					t.Fatal("wrong cancel")
				}
				writeFixture(t, w.toCoordinator, doneBytes(t, j, 1, "bounded_no_bug", nil))
				e := untilEvent(t, q, "cancelled_done", "w1", "r000")
				if e.Candidate.Kind() != "" || e.ObservedOutcome != "bounded_no_bug" {
					t.Fatal("cancelled response became candidate or lost observation-only outcome")
				}
				if err := q.ReleaseStage("w1", true, false); err != nil {
					t.Fatal(err)
				}
				if q.worker("w1").active != nil {
					t.Fatal("cancelled offer reused")
				}
			case "late_owner":
				writeFixture(t, w.toCoordinator, doneBytes(t, j, 1, "bounded_no_bug", nil))
				// Wait for the physical result, without accepting it;
				// then delay owner polling beyond the original cutoff.
				end := time.Now().Add(300 * time.Millisecond)
				for len(q.worker("w1").read) == 0 && time.Now().Before(end) {
					time.Sleep(time.Millisecond)
				}
				if len(q.worker("w1").read) == 0 {
					t.Fatal("physical response did not finish before delay")
				}
				time.Sleep(time.Until(q.clock.cutoff(750000)) + 2*time.Millisecond)
				e := untilEvent(t, q, "late_done", "w1", "r000")
				if e.Candidate.Kind() != "" {
					t.Fatal("late owner accepted response")
				}
			case "cleanup_unknown":
				writeFixture(t, w.toCoordinator, doneBytes(t, j, 1, "bounded_no_bug", nil))
				untilEvent(t, q, "done", "w1", "r000")
				if err := q.ReleaseStage("w1", false, true); err == nil || !q.Stopped() {
					t.Fatal("unknown cleanup freed slot")
				}
			default:
				switch mode {
				case "stale_id":
					writeFixture(t, w.toCoordinator, doneBytes(t, j, 1, "bounded_no_bug", func(m map[string]any) { m["job_id"] = "old" }))
				case "wrong_sequence":
					writeFixture(t, w.toCoordinator, doneBytes(t, j, 2, "bounded_no_bug", nil))
				case "wrong_sibling":
					writeFixture(t, w.toCoordinator, doneBytes(t, j, 1, "bounded_no_bug", func(m map[string]any) { m["worker_id"] = "w2" }))
				case "wrong_action":
					writeFixture(t, w.toCoordinator, doneBytes(t, j, 1, "tool_failure", func(m map[string]any) { m["action"] = "replay" }))
				case "malformed":
					if _, err := io.WriteString(w.toCoordinator, "{\"kind\":\"worker\"}\n"); err != nil {
						t.Fatal(err)
					}
				case "partial":
					if _, err := io.WriteString(w.toCoordinator, "{\"kind\":\"worker\""); err != nil {
						t.Fatal(err)
					}
				}
				e := untilEvent(t, q, "worker_fault", "w1", "r000")
				if !q.Stopped() || e.Candidate.Kind() != "" {
					t.Fatal("fault failed to stop")
				}
				if mode == "partial" && !errors.Is(e.Err, ErrFrameTimeout) {
					t.Fatalf("wrong partial frame failure: %v", e.Err)
				}
				if (mode == "stale_id" || mode == "wrong_sequence") && !errors.Is(e.Err, ErrWorkerBinding) {
					t.Fatalf("wrong stale/seq failure %v", e.Err)
				}
			}
		})
	}
}

func TestPhysicalQueueIngressAndExpiry(t *testing.T) {
	t.Run("reservation_and_current_manifest_bytes", func(t *testing.T) {
		f := newQueueFixture(t, 2, 5000000, 0)
		q := newQueue(t, f)
		f.admit(t, q, 0)
		raw, b := f.request(t, 1)
		r, w := offerPipe(t, raw)
		if err := q.BeginIngress(r, b); err != nil {
			t.Fatal(err)
		}
		if q.Waiting() != 2 || q.Quiescent() {
			t.Fatal("reserved ingress not counted")
		}
		// A valid but byte-distinct frame does not match the declared source.
		raw = append([]byte(" "), raw...)
		writeFixture(t, w, raw)
		e := untilEvent(t, q, "ingress_refused", "", "r001")
		if !errors.Is(e.Err, ErrCurrentBinding) || q.Waiting() != 1 || !q.Quiescent() {
			t.Fatalf("wrong bytes admitted: %v", e)
		}
		if _, err := r.ReadFrame(); !errors.Is(err, ErrCurrentBinding) {
			t.Fatal("ambiguous intake stream reset")
		}
		s, err := f.batch.Reconcile(q.Observations())
		if err != nil || s.Dispositions[core.NotStarted] != 1 || s.Dispositions[core.IngressInvalid] != 1 {
			t.Fatalf("%+v %v", s, err)
		}
	})
	t.Run("not_released_and_actual_partial", func(t *testing.T) {
		f := newQueueFixture(t, 2, 250000, 1000000)
		q := newQueue(t, f)
		raw, b := f.request(t, 1)
		r, w := offerPipe(t, raw)
		if err := q.BeginIngress(r, b); !errors.Is(err, ErrNotReleased) {
			t.Fatalf("early read: %v", err)
		}
		raw, b = f.request(t, 0)
		if err := q.BeginIngress(r, b); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(raw[:10]); err != nil {
			t.Fatal(err)
		}
		e := untilEvent(t, q, "ingress_refused", "", "r000")
		if !errors.Is(e.Err, ErrFrameTimeout) || !q.Quiescent() {
			t.Fatalf("partial frame failed bounded cleanup: %v", e)
		}
		s, err := f.batch.Reconcile(q.Observations())
		if err != nil || s.Dispositions[core.IngressInvalid] != 1 || s.Dispositions[core.Unreleased] != 1 {
			t.Fatalf("%+v %v", s, err)
		}
	})
	t.Run("expired_queued_offer_no_renewal", func(t *testing.T) {
		f := newQueueFixture(t, 2, 500000, 0)
		q := newQueue(t, f)
		_ = makeFixtureWorker(t, q, "w1", false)
		f.admit(t, q, 0)
		time.Sleep(time.Until(q.clock.cutoff(500000)) + 2*time.Millisecond)
		if _, err := q.Dispatch("w1", core.Search, Record{}); !errors.Is(err, ErrQueueStopped) {
			t.Fatalf("queued offer dispatched after cap: %v", err)
		}
		s, err := f.batch.Reconcile(q.Observations())
		if err != nil || s.Dispositions[core.NotStarted] != 1 || s.Dispositions[core.NotAdmitted] != 1 {
			t.Fatalf("%+v %v", s, err)
		}
	})
	t.Run("descriptor_alias_and_local_operation_drain", func(t *testing.T) {
		f := newQueueFixture(t, 1, 5000000, 0)
		q := newQueue(t, f)
		inR, _ := openTestPipe(t)
		_, outW := openTestPipe(t)
		badR, _ := openTestPipe(t)
		_ = badR.Fd() // deliberately disables nonblocking polling
		if err := q.AttachWorker("blocking", badR, outW, frozenCapability(), 2000000); !errors.Is(err, ErrQueueState) {
			t.Fatalf("blocking descriptor transferred: %v", err)
		}
		if err := q.AttachWorker("bad", inR, inR, frozenCapability(), 2000000); !errors.Is(err, ErrQueueState) {
			t.Fatal("alias accepted")
		}
		if err := q.AttachWorker("w1", inR, outW, frozenCapability(), 2000000); err != nil {
			t.Fatal(err)
		}
		if err := q.AttachWorker("w2", inR, outW, frozenCapability(), 2000000); !errors.Is(err, ErrQueueState) {
			t.Fatal("cross-worker pipe alias accepted")
		}
		raw, b := f.request(t, 0)
		r, _ := offerPipe(t, raw)
		if err := q.BeginIngress(r, b); err != nil {
			t.Fatal(err)
		}
		q.StopDispatch()
		end := time.Now().Add(time.Second)
		for !q.Quiescent() && time.Now().Before(end) {
			q.Poll()
			time.Sleep(time.Millisecond)
		}
		if !q.Quiescent() {
			t.Fatal("stopped owned IPC remained in flight")
		}
	})
}

// TestOwnedQueueFixtureChild is invoked as a distinct harmless process by
// the isolated lower-component test, never by a normal application.
func TestOwnedQueueFixtureChild(t *testing.T) {
	if os.Getenv("RTLFILTER_QUEUE_FIXTURE_CHILD") != "yes" {
		return
	}
	v, err := NewBundledValidator()
	if err != nil {
		os.Exit(91)
	}
	_, examples, _ := fixtures(t)
	hello := checkedRecord(t, v, "worker", examples.Accept[12])
	if err := hello.WriteFrame(os.Stdout); err != nil {
		os.Exit(92)
	}
	r := NewFrameReader(os.Stdin)
	// The harmless child fixture is bounded by its independent parent
	// CommandContext. Inherited standard descriptors need not themselves
	// support polling deadlines; coordinator-owned ends must.
	job, err := r.ReadRecord(v, "worker")
	if err != nil {
		os.Exit(93)
	}
	if err := WriteFrame(os.Stdout, doneBytes(t, job, 1, "bounded_no_bug", nil)); err != nil {
		os.Exit(94)
	}
	os.Exit(0)
}

func TestPhysicalQueueIsolatedChild(t *testing.T) {
	f := newQueueFixture(t, 1, 5000000, 0)
	q := newQueue(t, f)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestOwnedQueueFixtureChild$")
	cmd.Env = append(os.Environ(), "RTLFILTER_QUEUE_FIXTURE_CHILD=yes", "GORACE=atexit_sleep_ms=0")
	inR, inW := openTestPipe(t)
	outR, outW := openTestPipe(t)
	cmd.Stdin, cmd.Stdout = outR, inW
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	_ = outR.Close()
	_ = inW.Close()
	if err := q.AttachWorker("w1", inR, outW, frozenCapability(), 3000000); err != nil {
		t.Fatal(err)
	}
	untilEvent(t, q, "hello", "w1", "")
	f.admit(t, q, 0)
	if _, err := q.Dispatch("w1", core.Search, Record{}); err != nil {
		t.Fatal(err)
	}
	ev := untilEvent(t, q, "done", "w1", "r000")
	if ev.Candidate.Kind() != "worker" {
		t.Fatal("isolated typed child response refused")
	}
	err = cmd.Wait()
	waited = true
	if err != nil || cmd.ProcessState == nil || !cmd.ProcessState.Exited() {
		t.Fatalf("fixture direct child not reaped: %v", err)
	}
	// Direct-child reaping is not a production descendant cleanup
	// receipt. Leave no normal connection or result authority.
	if err := q.ReleaseStage("w1", false, true); err == nil || !q.Stopped() {
		t.Fatal("direct reap bypassed independent cleanup requirement")
	}
}

func TestTypedProjectionAccessors(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	request := checkedRecord(t, v, "request", examples.Accept[0])
	checked, err := CheckCurrentRequest(request, frozenT2Binding())
	if err != nil {
		t.Fatal(err)
	}
	copy := checked.OwnedRequest()
	copy.Comparison.Ports[0].Name = "changed"
	if checked.OwnedRequest().Comparison.Ports[0].Name == "changed" {
		t.Fatal("mutable checked request")
	}
	proposal := checkedRecord(t, v, "worker", examples.Accept[16])
	steps, _, hash, err := TypedProposal(proposal)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := PrefixIdentityForSteps(frozenT2Binding().Identity.ComparisonHash, steps)
	if err != nil || digest != hash {
		t.Fatalf("typed prefix identity drift: %s %s %v", hash, digest, err)
	}
	steps[0].Inputs = append(steps[0].Inputs, steps[0].Inputs[0])
	if _, err := PrefixIdentityForSteps(frozenT2Binding().Identity.ComparisonHash, steps); err == nil {
		t.Fatal("duplicate typed inputs accepted")
	}
	if _, err := TypedReplay(proposal); err == nil {
		t.Fatal("wrong role typed projection accepted")
	}
	if _, err := TypedHelloCapability(proposal); err == nil {
		t.Fatal("wrong hello role accepted")
	}
}
