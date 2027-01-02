package wire

import (
	"errors"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
)

var ErrWorkerBinding = errors.New("worker session role, sequence, job or cleanup binding failed")

// JobBinding is coordinator-owned and established before the outgoing frame.
// The original remaining interval is not reconstructed from a dequeued job.
type JobBinding struct {
	Request     RequestBinding
	JobID       string
	Operation   core.Operation
	RemainingUS uint64
}

// WorkerSession is the single-owner coordinator-side envelope state for one
// worker invocation. It has one active slot; it does not own a physical IPC
// write, queue, native process or cleanup. A framing/context failure poisons
// this session; callers must terminate/reconcile the bound worker. The
// separate queue and cross-worker job issuance remain coordinator obligations.
type WorkerSession struct {
	workerID        string
	hello           Record
	nextIn, nextOut uint64
	active          JobBinding
	seen            map[[2]string]struct{}
	cancelled       bool
	done            bool
	poisoned        bool
}

func NewWorkerSession(workerID string) *WorkerSession {
	return &WorkerSession{workerID: workerID, seen: make(map[[2]string]struct{})}
}

func (s *WorkerSession) fail() error {
	s.poisoned = true
	return ErrWorkerBinding
}

func (s *WorkerSession) Poisoned() bool { return s == nil || s.poisoned }

func (s *WorkerSession) envelope(record Record, message string, seq uint64) (map[string]any, error) {
	if s == nil || s.poisoned {
		return nil, ErrWorkerBinding
	}
	m, err := object(record, "worker")
	if err != nil || s.workerID == "" || m["worker_id"] != s.workerID ||
		m["message"] != message || m["seq"] != seq {
		return nil, s.fail()
	}
	return m, nil
}

// ReceiveHello accepts exactly one current expected worker hello. The hash
// is separately provisioned (not selected from the first received frame).
// Operation-specific typed capabilities are tested before recording a job.
func (s *WorkerSession) ReceiveHello(record Record, expectedCapabilityHash string) error {
	m, err := s.envelope(record, "hello", 0)
	if err != nil {
		return err
	}
	if s.hello.Kind() != "" || m["protocol"] != "rtlfilter.worker/1" {
		return s.fail()
	}
	hash, err := HelloCapabilityIdentity(record)
	if err != nil || !validSHA(expectedCapabilityHash) || hash != expectedCapabilityHash {
		return s.fail()
	}
	s.hello = record
	s.nextIn = 1
	return nil
}

func matchesJob(m map[string]any, binding JobBinding) bool {
	id := binding.Request.Identity
	return binding.JobID != "" && m["job_id"] == binding.JobID && m["run_id"] == id.RunID &&
		m["attempt_id"] == id.AttemptID && m["comparison_hash"] == id.ComparisonHash
}

// BindJob consumes the candidate outgoing record before it is written. A
// caller must independently issue unique job IDs across its workers/attempts,
// ensure the prepared/replay payload and physical write are qualified, and
// terminate the session on failed writes. It cannot issue another job while
// this slot is occupied, even after done/cancel has been observed.
// Refuse reused IDs on this session; the local bound limits retained identity
// memory to 1024 issued jobs before requiring orderly session retirement.
func (s *WorkerSession) BindJob(record Record, binding JobBinding, capability core.QualifiedCapability) (*core.CheckedRequest, error) {
	return s.bindJob(record, binding, capability, nil)
}

// checked is supplied only by the coordinator constructing the nested job
// from the exact previously checked immutable request. External callers use
// BindJob, which checks the returned nested request itself.
func (s *WorkerSession) bindJob(record Record, binding JobBinding, capability core.QualifiedCapability, checked *core.CheckedRequest) (*core.CheckedRequest, error) {
	if s == nil {
		return nil, ErrWorkerBinding
	}
	m, err := s.envelope(record, "job", s.nextOut)
	if err != nil {
		return nil, err
	}
	if s.hello.Kind() == "" || s.active.JobID != "" || !matchesJob(m, binding) ||
		m["action"] != string(binding.Operation) || binding.RemainingUS == 0 || m["remaining_us"] != binding.RemainingUS {
		return nil, s.fail()
	}
	// Worker job schema references the exact request definition. Do not
	// reparse/copy that immutable nested structural record.
	if checked == nil {
		request := Record{kind: "request", root: Value{obj(m, "request")}}
		checked, err = CheckCurrentRequest(request, binding.Request)
		if err != nil {
			return nil, s.fail()
		}
	}
	if binding.RemainingUS > binding.Request.Budget.DeadlineMS*1000 ||
		CheckHelloCapability(s.hello, checked, capability, binding.Operation) != nil {
		return nil, s.fail()
	}
	key := [2]string{binding.Request.Identity.AttemptID, binding.JobID}
	if _, reused := s.seen[key]; reused || len(s.seen) >= 1024 {
		return nil, s.fail()
	}
	s.seen[key] = struct{}{}
	s.active = binding
	s.nextOut++
	return checked, nil
}

func (s *WorkerSession) BindCancel(record Record) error {
	if s == nil {
		return ErrWorkerBinding
	}
	m, err := s.envelope(record, "cancel", s.nextOut)
	if err != nil {
		return err
	}
	if !matchesJob(m, s.active) || s.cancelled || s.done {
		return s.fail()
	}
	s.cancelled = true
	s.nextOut++
	return nil
}

// ReceiveDone accepts the exact response envelope once. A matching done
// after cancellation may be observed but cannot authorize use of its payload.
// The returned flag means uncancelled only, not current deadline or replay eligibility.
// Neither a complete done nor an acknowledged cancellation is cleanup.
func (s *WorkerSession) ReceiveDone(record Record) (uncancelled bool, err error) {
	if s == nil {
		return false, ErrWorkerBinding
	}
	m, err := s.envelope(record, "done", s.nextIn)
	if err != nil {
		return false, err
	}
	if !matchesJob(m, s.active) || s.done || m["action"] != string(s.active.Operation) {
		return false, s.fail()
	}
	s.done = true
	s.nextIn++
	return !s.cancelled, nil
}

// ReleaseAfterDone receives an independent established cleanup observation.
// A false/unknown observation poisons dispatch rather than freeing an
// occupied slot. This method does not establish cleanup or reap any child.
func (s *WorkerSession) ReleaseAfterDone(cleanupEstablished bool) error {
	if s == nil || s.poisoned {
		return ErrWorkerBinding
	}
	if !s.done || !cleanupEstablished {
		return s.fail()
	}
	s.active = JobBinding{}
	s.cancelled = false
	s.done = false
	return nil
}

// FailTransport must be called by the owner on malformed/incomplete reads or
// failed writes; subsequent frames can never repair that session.
func (s *WorkerSession) FailTransport() {
	if s != nil {
		s.poisoned = true
	}
}
