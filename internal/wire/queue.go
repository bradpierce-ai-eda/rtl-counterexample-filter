package wire

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
)

var (
	ErrQueueFull    = errors.New("coordinator waiting capacity exhausted")
	ErrNotReleased  = errors.New("offer has not been released")
	ErrQueueState   = errors.New("invalid coordinator offer or slot state")
	ErrQueueStopped = errors.New("coordinator dispatch stopped")
	ErrIPCInFlight  = errors.New("coordinator physical IPC operation in flight")
	ErrOfferExpired = errors.New("original offer deadline expired")
)

const (
	waitingLimit = 2
	workerLimit  = 2
)

type ProducerClock struct{ origin time.Time }

// StartProducerClock precedes intake of any declared offered request.
func StartProducerClock() ProducerClock { return ProducerClockAt(time.Now()) }

// ProducerClockAt shares the original monotonic run origin with the durable owner.
func ProducerClockAt(origin time.Time) ProducerClock { return ProducerClock{origin: origin} }

func (c ProducerClock) elapsed() core.Micros { return core.Micros(time.Since(c.origin).Microseconds()) }
func (c ProducerClock) cutoff(us core.Micros) time.Time {
	return c.origin.Add(time.Duration(us) * time.Microsecond)
}

type admittedOffer struct {
	observation core.OfferObservation
	offer       OfferRecord
	binding     RequestBinding
	record      Record
	checked     *core.CheckedRequest
	deadline    core.Micros
	seen        bool
}

type intakeResult struct {
	record   Record
	checked  *core.CheckedRequest
	deadline core.Micros
	err      error
}

type intake struct {
	offer   *admittedOffer
	binding RequestBinding
	reader  *FrameReader
	result  <-chan intakeResult
}

type receiveEvent struct {
	record Record
	err    error
}

type pipeDescriptor struct {
	fd       uintptr
	fileInfo os.FileInfo
}

func samePipe(a, b pipeDescriptor) bool {
	return a.fd == b.fd || os.SameFile(a.fileInfo, b.fileInfo)
}

type ownedWorker struct {
	id                string
	input             *os.File
	output            *os.File
	inputFD, outputFD pipeDescriptor
	reader            *FrameReader
	writer            *DeadlineWriter
	expected          core.QualifiedCapability
	session           *WorkerSession
	read              <-chan receiveEvent
	write             <-chan error
	active            *admittedOffer
	hello             bool
	helloCutoff       core.Micros
	stageDone         bool
	fault             bool
	closed            bool
	cancelled         bool
	jobID             string
}

// QueueEvent comes from one physical completion or queue transition. Only a
// current, fully written, uncancelled and timely matching done may contain
// a candidate record. This record is NOT replay evidence or a verdict.
type QueueEvent struct {
	Kind, WorkerID, RequestID, JobID string
	// ObservedOutcome is the schema-checked outcome of an exactly bound
	// done, even if the result is cancelled, late or unsafe. It carries
	// no payload, eligibility or cleanup authority; Candidate remains the
	// only eligible payload.
	ObservedOutcome string
	Candidate       Record
	Err             error
}

// Coordinator is the single-owner state of one finite offered run and up to
// two independently launched workers. Its methods are called serially by
// the coordinator event loop. Physical bounded reads and writes have their
// own single-operation goroutines and one-result channels; none accesses
// mutable owner state. It does not own native process/group cleanup, durable
// evidence or terminal selection. File handles are exclusively transferred
// by the independently qualified native owner.
type Coordinator struct {
	clock     ProducerClock
	batch     *Batch
	validator *Validator
	offers    map[string]*admittedOffer
	waiting   []*admittedOffer
	intake    *intake
	workers   []*ownedWorker
	nextJob   uint64
	stopped   bool
}

func NewCoordinator(clock ProducerClock, batch *Batch, validator *Validator) (*Coordinator, error) {
	if clock.origin.IsZero() || batch == nil || batch.plan == nil || validator == nil {
		return nil, ErrQueueState
	}
	c := &Coordinator{clock: clock, batch: batch, validator: validator,
		offers: make(map[string]*admittedOffer, len(batch.rows))}
	for _, row := range batch.rows {
		c.offers[row.RequestID] = &admittedOffer{
			offer: row, observation: core.OfferObservation{
				RequestID: row.RequestID, CandidateID: row.CandidateID, ProducerStatus: "none", Handoff: "none",
			},
		}
	}
	return c, nil
}

// Waiting counts the reserved ingress slot until its physical result is
// consumed. A complete payload never appears in a third waiting slot.
func (c *Coordinator) Waiting() int {
	if c.intake != nil {
		return len(c.waiting) + 1
	}
	return len(c.waiting)
}

// Quiescent refers only to the owned IPC operation results, not child or
// descendant exit. Poll must consume the final completion after a stop.
func (c *Coordinator) Quiescent() bool {
	if c.intake != nil {
		return false
	}
	for _, w := range c.workers {
		if w.read != nil || w.write != nil {
			return false
		}
	}
	return true
}

func (c *Coordinator) Stopped() bool { return !c.accepting() }
func (c *Coordinator) accepting() bool {
	return !c.stopped && c.clock.elapsed() < c.batch.capUS
}

func (c *Coordinator) available(requestID string) (*admittedOffer, error) {
	if !c.accepting() {
		return nil, ErrQueueStopped
	}
	o := c.offers[requestID]
	if o == nil || o.seen {
		return nil, ErrQueueState
	}
	if c.clock.elapsed() < o.offer.Release {
		return nil, ErrNotReleased
	}
	return o, nil
}

// Decline records a released offer explicitly discarded by eager ingress.
// Pull-based ingress can instead retry a capacity refusal without hiding the
// offer or renewing its deadline.
func (c *Coordinator) Decline(requestID string) error {
	o, err := c.available(requestID)
	if err != nil {
		return err
	}
	o.seen = true
	o.observation.Disposition = core.NotAdmitted
	return nil
}

// BeginIngress reserves a waiting position before starting exactly one
// actual bounded LF read on the caller's transferred OS pipe reader.
// The owner may close the in-flight read endpoint on StopDispatch;
// caller cannot access the reader until its completion. The byte
// identity of the unchanged payload is checked before conversion. A
// partial/invalid frame may poison that reader; caller must not continue
// an ambiguous stream. No request is read while the waiting queue is full.
func (c *Coordinator) BeginIngress(r *FrameReader, binding RequestBinding) error {
	if c.intake != nil {
		return ErrIPCInFlight
	}
	if r == nil || r.file == nil {
		return ErrQueueState
	}
	fd, err := descriptor(r.file, true)
	if err != nil {
		return ErrQueueState
	}
	for _, w := range c.workers {
		if samePipe(w.inputFD, fd) || samePipe(w.outputFD, fd) {
			return ErrQueueState
		}
	}
	if len(c.waiting) >= waitingLimit {
		return ErrQueueFull
	}
	o, err := c.available(binding.Identity.RequestID)
	if err != nil {
		return err
	}
	if binding.Identity.RunID != c.batch.runID || binding.Identity.CandidateID != o.offer.CandidateID ||
		binding.Budget.DeadlineMS == 0 || binding.Budget.DeadlineMS > 30000 {
		return ErrQueueState
	}
	deadline := c.batch.plan.Deadline(o.offer.RequestID, core.Micros(binding.Budget.DeadlineMS*1000))
	o.seen = true
	if !core.BeforeCutoff(c.clock.elapsed(), deadline) {
		o.observation.Disposition = core.NotAdmitted
		return ErrOfferExpired
	}
	// Deadline is bound before frame retrieval from the original offer.
	rdeadline := c.clock.cutoff(deadline)
	result := make(chan intakeResult, 1)
	c.intake = &intake{offer: o, binding: binding, reader: r, result: result}
	batch, v := c.batch, c.validator
	go func() {
		raw, err := r.readFrameBefore(rdeadline)
		if err != nil {
			result <- intakeResult{err: err}
			return
		}
		record, checked, actual, err := batch.checkOfferedRecord(v, raw, binding)
		if err != nil {
			// The manifest binds request identity/order. Do not try to
			// repair a stream with a wrong or malformed declared payload.
			r.failed = err
		}
		if err == nil && !time.Now().Before(rdeadline) {
			r.failed = ErrFrameTimeout
			err = ErrFrameTimeout
		}
		result <- intakeResult{record: record, checked: checked, deadline: actual, err: err}
	}()
	return nil
}

func (c *Coordinator) pollIntake(events []QueueEvent) []QueueEvent {
	if c.intake == nil {
		return events
	}
	in := c.intake
	select {
	case result := <-in.result:
		c.intake = nil
		o := in.offer
		now := c.clock.elapsed()
		if result.err != nil || !c.accepting() || !core.BeforeCutoff(now, result.deadline) {
			err := result.err
			if err == nil {
				// Structurally valid ingress physically completed, but
				// the owner could not admit it before the cutoff.
				o.observation.Disposition = core.NotAdmitted
				err = ErrOfferExpired
			} else {
				o.observation.Disposition = core.IngressInvalid
			}
			return append(events, QueueEvent{Kind: "ingress_refused", RequestID: o.offer.RequestID, Err: err})
		}
		o.binding, o.record, o.checked, o.deadline = in.binding, result.record, result.checked, result.deadline
		jobDeadline := result.deadline - o.offer.Release
		o.observation.Admitted, o.observation.JobDeadline = &now, &jobDeadline
		o.observation.Disposition = core.NotStarted
		c.waiting = append(c.waiting, o)
		return append(events, QueueEvent{Kind: "admitted", RequestID: o.offer.RequestID})
	default:
		return events
	}
}

func (c *Coordinator) worker(id string) *ownedWorker {
	for _, w := range c.workers {
		if w.id == id {
			return w
		}
	}
	return nil
}

func eligibleID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

func startReceive(r *FrameReader, v *Validator, cutoff time.Time) <-chan receiveEvent {
	result := make(chan receiveEvent, 1)
	go func() {
		record, err := r.ReadRecordBefore(v, "worker", cutoff)
		result <- receiveEvent{record, err}
	}()
	return result
}

func startWrite(w *DeadlineWriter, record Record, cutoff time.Time) <-chan error {
	result := make(chan error, 1)
	go func() { result <- w.WriteRecordBefore(record, cutoff) }()
	return result
}

// AttachWorker transfers distinct coordinator-owned ends of a worker's
// stdout (input) and stdin (output), and a separately qualified capability.
// It does not launch or qualify the process; it starts the bounded hello.
func (c *Coordinator) AttachWorker(id string, input, output *os.File, expected core.QualifiedCapability, helloUS core.Micros) error {
	if !c.accepting() || len(c.workers) >= workerLimit || c.worker(id) != nil ||
		!eligibleID(id) || !validSHA(expected.Hash) || helloUS == 0 || helloUS > 30000000 {
		return ErrQueueState
	}
	inFD, err := descriptor(input, true)
	if err != nil {
		return ErrQueueState
	}
	outFD, err := descriptor(output, false)
	if err != nil || samePipe(inFD, outFD) {
		return ErrQueueState
	}
	if c.intake != nil {
		fd, err := descriptor(c.intake.reader.file, true)
		if err != nil || samePipe(fd, inFD) || samePipe(fd, outFD) {
			return ErrQueueState
		}
	}
	for _, worker := range c.workers {
		if samePipe(worker.inputFD, inFD) || samePipe(worker.inputFD, outFD) ||
			samePipe(worker.outputFD, inFD) || samePipe(worker.outputFD, outFD) {
			return ErrQueueState
		}
	}
	// Own the mutable declaration arrays independently of the caller.
	expected.Declaration.Features = slices.Clone(expected.Declaration.Features)
	expected.Declaration.ToolBuilds = slices.Clone(expected.Declaration.ToolBuilds)
	w := &ownedWorker{id: id, input: input, output: output, inputFD: inFD, outputFD: outFD, expected: expected,
		reader: NewFrameReader(input), writer: NewDeadlineWriter(output), session: NewWorkerSession(id)}
	cutoff := min(c.batch.capUS, c.clock.elapsed()+helloUS)
	w.helloCutoff = cutoff
	w.read = startReceive(w.reader, c.validator, c.clock.cutoff(cutoff))
	c.workers = append(c.workers, w)
	return nil
}

func (c *Coordinator) closeWorker(w *ownedWorker) {
	if !w.closed {
		w.closed = true
		_ = w.input.Close()
		_ = w.output.Close()
	}
}

func (c *Coordinator) failWorker(w *ownedWorker, err error) QueueEvent {
	w.session.FailTransport()
	w.fault = true
	c.stopped = true // uncertain actual process/cleanup: no new dispatch.
	if w.active != nil {
		w.active.observation.Disposition = core.Unresolved
		w.active.observation.ProducerStatus = "unknown"
		w.active.observation.Handoff = "unknown"
	}
	c.closeWorker(w)
	event := QueueEvent{Kind: "worker_fault", WorkerID: w.id, JobID: w.jobID, Err: err}
	if w.active != nil {
		event.RequestID = w.active.offer.RequestID
	}
	return event
}

func (c *Coordinator) pollWorker(events []QueueEvent, w *ownedWorker) []QueueEvent {
	if w.write != nil {
		select {
		case err := <-w.write:
			w.write = nil
			if w.fault {
				break // a closed stream's late I/O result cannot repair it
			}
			if err != nil || w.active == nil || !core.BeforeCutoff(c.clock.elapsed(), w.active.deadline) {
				if err == nil {
					err = ErrOfferExpired
				}
				return append(events, c.failWorker(w, err))
			}
			// Record coordinator start only on a complete acknowledged
			// local write, not on partial writes or uncertain delivery.
			if w.active.observation.Started == nil {
				now := c.clock.elapsed()
				if !core.BeforeCutoff(now, w.active.deadline) {
					return append(events, c.failWorker(w, ErrOfferExpired))
				}
				w.active.observation.Started = &now
				w.active.observation.Disposition = core.Unresolved
				w.active.observation.ProducerStatus = "unknown"
				w.active.observation.Handoff = "unknown"
			}
			events = append(events, QueueEvent{Kind: "write_complete", WorkerID: w.id,
				RequestID: w.active.offer.RequestID, JobID: w.jobID})
		default:
			// A complete response cannot authorize a result until the
			// outgoing full frame receipt is known independently.
			if !w.fault {
				return events
			}
		}
	}
	if w.read == nil {
		return events
	}
	select {
	case result := <-w.read:
		w.read = nil
		if w.fault {
			return events
		}
		if result.err != nil {
			return append(events, c.failWorker(w, result.err))
		}
		if !w.hello {
			if c.clock.elapsed() >= w.helloCutoff {
				return append(events, c.failWorker(w, ErrOfferExpired))
			}
			if err := w.session.ReceiveHello(result.record, w.expected.Hash); err != nil {
				return append(events, c.failWorker(w, err))
			}
			w.hello = true
			return append(events, QueueEvent{Kind: "hello", WorkerID: w.id})
		}
		if w.active == nil {
			return append(events, c.failWorker(w, ErrQueueState))
		}
		uncancelled, err := w.session.ReceiveDone(result.record)
		if err != nil {
			return append(events, c.failWorker(w, err))
		}
		w.stageDone = true
		body, err := object(result.record, "worker")
		if err != nil {
			return append(events, c.failWorker(w, err))
		}
		outcome, ok := body["outcome"].(string)
		if !ok || outcome == "" {
			return append(events, c.failWorker(w, ErrWorkerBinding))
		}
		event := QueueEvent{Kind: "done", WorkerID: w.id, RequestID: w.active.offer.RequestID, JobID: w.jobID, ObservedOutcome: outcome}
		if !uncancelled || w.cancelled {
			event.Kind = "cancelled_done"
		} else if !core.BeforeCutoff(c.clock.elapsed(), w.active.deadline) {
			event.Kind = "late_done"
		} else if c.stopped {
			event.Kind = "unsafe_done"
		} else {
			event.Candidate = result.record
		}
		return append(events, event)
	default:
		return events
	}
}

// Poll consumes each physical operation once, without serial waiting on a
// blocked pipe or untrusted worker. It never reads more than one frame per
// bound operation. Returned candidate data still needs action-specific
// custody and native replay/durability checks.
func (c *Coordinator) Poll() []QueueEvent {
	events := c.pollIntake(nil)
	for _, worker := range c.workers {
		events = c.pollWorker(events, worker)
	}
	if c.stopped {
		// If another worker's fault is observed in this same owner
		// turn, expose no sibling candidate from this turn as safe.
		for i := range events {
			if events[i].Candidate.Kind() != "" {
				events[i].Candidate = Record{}
				events[i].Kind = "unsafe_done"
			}
		}
	}
	return events
}

func (c *Coordinator) popWaiting() *admittedOffer {
	for len(c.waiting) != 0 {
		o := c.waiting[0]
		c.waiting[0] = nil
		c.waiting = c.waiting[1:]
		if core.BeforeCutoff(c.clock.elapsed(), o.deadline) {
			return o
		}
		o.record = Record{} // release expired admitted payload
		o.checked = nil
	}
	return nil
}

func (c *Coordinator) job(w *ownedWorker, op core.Operation, payload Record, jobID string, remaining uint64) (Record, error) {
	o := w.active
	id := o.binding.Identity
	root := map[string]any{
		"kind": "worker", "schema_version": uint64(1), "protocol": "rtlfilter.worker/1",
		"worker_id": w.id, "seq": w.session.nextOut, "message": "job",
		"run_id": id.RunID, "attempt_id": id.AttemptID, "comparison_hash": id.ComparisonHash,
		"job_id": jobID, "remaining_us": remaining, "action": string(op), "request": o.record.root.value,
	}
	if payload.Kind() != "" {
		m, err := object(payload, "worker")
		if err != nil || m["message"] != "job" || m["action"] != string(op) {
			return Record{}, ErrQueueState
		}
		// Only action-specific immutable data from a previously validated
		// job template. Current artifact custody is the caller's separate
		// prerequisite. Do not accept its envelope or request authority.
		for _, key := range []string{"descriptor", "prep_key", "generation", "bundle", "steps", "target", "prefix_hash"} {
			if value, ok := m[key]; ok {
				root[key] = value
			}
		}
	}
	return c.validator.validateOwned("worker", root)
}

// Dispatch uses one ordinary slot for every operation, including prepare.
// It picks the earliest waiting admitted offer if the worker has no active
// offer; otherwise another stage of that same offer may run only after
// prior independent cleanup and slot release. No separate producer slot
// or stage-level renewed budget exists.
func (c *Coordinator) Dispatch(workerID string, op core.Operation, payload Record) (string, error) {
	w := c.worker(workerID)
	if !c.accepting() {
		return "", ErrQueueStopped
	}
	if w == nil || !w.hello || w.fault || w.stageDone || w.read != nil || w.write != nil || w.session.active.JobID != "" ||
		(op != core.Prepare && op != core.Search && op != core.Replay) {
		return "", ErrQueueState
	}
	if w.active == nil {
		w.active = c.popWaiting()
	}
	if w.active == nil {
		return "", ErrQueueState
	}
	now := c.clock.elapsed()
	if !core.BeforeCutoff(now, w.active.deadline) {
		w.active.record, w.active.checked = Record{}, nil
		w.active = nil
		return "", ErrOfferExpired
	}
	// Prepare the record at the observed original remaining budget,
	// then bind and enforce the same absolute cutoff (including the
	// time to build/validate/write the outgoing frame).
	if c.nextJob >= 1024 {
		c.stopped = true
		return "", ErrQueueStopped
	}
	c.nextJob++
	jobID := fmt.Sprintf("j%d", c.nextJob)
	remaining := uint64(w.active.deadline - now)
	record, err := c.job(w, op, payload, jobID, remaining)
	if err != nil {
		return "", err
	}
	// Resample after structural construction. Updating this private,
	// previously schema-checked bounded scalar cannot introduce an
	// invalid value; it may only decrease the original allowance.
	now = c.clock.elapsed()
	if !core.BeforeCutoff(now, w.active.deadline) {
		w.active.record, w.active.checked = Record{}, nil
		w.active = nil
		return "", ErrOfferExpired
	}
	remaining = uint64(w.active.deadline - now)
	record.root.value.(map[string]any)["remaining_us"] = remaining
	binding := JobBinding{Request: w.active.binding, JobID: jobID, Operation: op, RemainingUS: remaining}
	if _, err := w.session.bindJob(record, binding, w.expected, w.active.checked); err != nil {
		c.failWorker(w, err)
		return "", err
	}
	now = c.clock.elapsed()
	if !core.BeforeCutoff(now, w.active.deadline) {
		c.failWorker(w, ErrOfferExpired)
		return "", ErrOfferExpired
	}
	// Capability/session checks also consume the interval. Freeze the
	// final issuance value just before scheduling the physical write.
	remaining = uint64(w.active.deadline - now)
	record.root.value.(map[string]any)["remaining_us"] = remaining
	w.session.active.RemainingUS = remaining
	w.jobID, w.cancelled = jobID, false
	cutoff := c.clock.cutoff(w.active.deadline)
	w.write = startWrite(w.writer, record, cutoff)
	w.read = startReceive(w.reader, c.validator, cutoff)
	return jobID, nil
}

// Cancel seals acceptance immediately for the bound current job. It is
// unsafe to enqueue a second write behind a pending physical write. A
// late/in-flight cancellation therefore poisons the session, closes pipes,
// and requires independently established cleanup, rather than a renewed
// result interval or hidden buffered cancellation.
func (c *Coordinator) Cancel(workerID, reason string) error {
	w := c.worker(workerID)
	if w == nil || w.active == nil || w.session.active.JobID == "" || w.stageDone || w.cancelled || w.fault {
		return ErrQueueState
	}
	if reason != "deadline" && reason != "cancelled" && reason != "sibling_won" {
		return ErrQueueState
	}
	w.cancelled = true
	if w.write != nil {
		c.failWorker(w, ErrIPCInFlight)
		return ErrIPCInFlight
	}
	if !core.BeforeCutoff(c.clock.elapsed(), w.active.deadline) {
		c.failWorker(w, ErrOfferExpired)
		return ErrOfferExpired
	}
	id := w.active.binding.Identity
	root := map[string]any{"kind": "worker", "schema_version": uint64(1), "protocol": "rtlfilter.worker/1",
		"worker_id": w.id, "seq": w.session.nextOut, "message": "cancel",
		"run_id": id.RunID, "attempt_id": id.AttemptID, "comparison_hash": id.ComparisonHash,
		"job_id": w.jobID, "reason": reason}
	record, err := c.validator.validateOwned("worker", root)
	if err != nil {
		c.failWorker(w, err)
		return err
	}
	if err := w.session.BindCancel(record); err != nil {
		c.failWorker(w, err)
		return err
	}
	w.write = startWrite(w.writer, record, c.clock.cutoff(w.active.deadline))
	return nil
}

// ReleaseStage permits either another stage of this same offer or final
// retirement of the offer from the active slot. The cleanup observation
// must be supplied by the independent qualified owner. This method never
// records a verdict, observes a native PID or grants a new budget.
func (c *Coordinator) ReleaseStage(workerID string, cleanupEstablished, finishOffer bool) error {
	w := c.worker(workerID)
	if w == nil || w.fault || !w.stageDone || w.read != nil || w.write != nil {
		return ErrQueueState
	}
	if !cleanupEstablished {
		c.failWorker(w, ErrWorkerBinding)
		return ErrWorkerBinding
	}
	if err := w.session.ReleaseAfterDone(true); err != nil {
		c.failWorker(w, err)
		return err
	}
	w.stageDone, w.jobID = false, ""
	// Canceled stage is terminal at this lower connection; no new job
	// is permitted for the cancelled offer.
	if finishOffer || w.cancelled || !core.BeforeCutoff(c.clock.elapsed(), w.active.deadline) {
		w.active.record, w.active.checked = Record{}, nil
		w.active = nil
	}
	w.cancelled = false
	return nil
}

// Observations covers the entire immutable offered population, including
// unread/unreleased offers and pending/uncertain work. It never invents
// terminal or handoff status; a qualified separate result owner reconciles
// its actual evidence/intent/ack observations with these intake/start facts.
func (c *Coordinator) Observations() []core.OfferObservation {
	out := make([]core.OfferObservation, 0, len(c.batch.rows))
	now := min(c.clock.elapsed(), c.batch.capUS)
	for _, row := range c.batch.rows {
		state := c.offers[row.RequestID]
		obs := state.observation
		if obs.Disposition == "" {
			switch {
			case now < row.Release || row.Release >= c.batch.capUS:
				obs.Disposition = core.Unreleased
			case state.seen:
				obs.Disposition = core.Unresolved
				obs.ProducerStatus, obs.Handoff = "unknown", "unknown"
			default:
				obs.Disposition = core.NotAdmitted
			}
		}
		// Preserve ownership of elapsed observations; callers cannot
		// change retained coordinator facts through returned pointers.
		if obs.Admitted != nil {
			n := *obs.Admitted
			obs.Admitted = &n
		}
		if obs.Started != nil {
			n := *obs.Started
			obs.Started = &n
		}
		if obs.JobDeadline != nil {
			n := *obs.JobDeadline
			obs.JobDeadline = &n
		}
		out = append(out, obs)
	}
	return out
}

// StopDispatch is the independent resource/cleanup owner's conservative
// stop. Close the owned pipes to unblock local I/O; no claim is made about
// descendant lifecycle. Existing goroutines have one buffered result each;
// the event loop still polls their completion and native owner reconciles.
func (c *Coordinator) StopDispatch() {
	c.stopped = true
	if c.intake != nil {
		_ = c.intake.reader.file.Close()
	}
	for _, w := range c.workers {
		if !w.fault {
			c.failWorker(w, ErrQueueStopped)
		}
	}
}
