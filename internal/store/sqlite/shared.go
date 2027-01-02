package sqlite

import (
	"context"
	"errors"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
)

// SharedBuilds is the coordinator-owned fixture preparation scheduler. It
// retains only bounded live waiters and current/stopping producer tokens;
// SQLite still owns durable generations and readiness. Its sole owner must
// not bypass it with direct primitive claim/publish, cleanup or close calls.
type SharedBuilds struct {
	store *Store
	files *local.Publisher
	gate  chan struct{}
	jobs  map[string]*sharedBuild
}

type sharedBuild struct {
	prep     Prepared
	producer *Producer
	waiters  map[*Waiter]struct{}
	ready    bool
	stopping bool
	revoked  bool
	stopped  bool
	done     chan struct{}
}

// Producer is an owner-bound current grant. Context cancellation requests
// stopping; it does not establish that a native producer has exited.
type Producer struct {
	owner  *SharedBuilds
	build  *sharedBuild
	ctx    context.Context
	cancel context.CancelFunc
}

func (p *Producer) Context() context.Context { return p.ctx }

// Waiter is an owner-bound subscription with the job's original deadline.
// The coordinator selects on Done and the job's context, calls Cancel on
// expiration/cancellation, and Take only after readiness. No wait holds SQL.
type Waiter struct {
	owner *SharedBuilds
	build *sharedBuild
	ctx   context.Context
}

func (w *Waiter) Done() <-chan struct{} { return w.build.done }

func NewSharedBuilds(ctx context.Context, store *Store, files *local.Publisher) (*SharedBuilds, error) {
	if store == nil || files == nil {
		return nil, errors.New("missing fixture store or artifacts")
	}
	unlock, err := store.enter(ctx)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if store.sharedAttached {
		return nil, errors.New("shared preparation scheduler already attached")
	}
	store.sharedAttached = true
	return &SharedBuilds{store: store, files: files, gate: make(chan struct{}, 1), jobs: make(map[string]*sharedBuild)}, nil
}

// Timer delivery need not be simultaneous with its absolute monotonic cutoff.
// Check observed time in addition to the cancellation flag at each gate.
func contextLive(ctx context.Context) bool {
	deadline, bounded := ctx.Deadline()
	return ctx.Err() == nil && (!bounded || time.Now().Before(deadline))
}

func (s *SharedBuilds) enter(ctx context.Context) (func(), error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case s.gate <- struct{}{}:
		if err := ctx.Err(); err != nil {
			<-s.gate
			return nil, err
		}
		return func() { <-s.gate }, nil
	}
}

func (s *SharedBuilds) reap(b *sharedBuild) {
	if len(b.waiters) == 0 && (b.ready || b.stopped) && (!b.stopping || b.revoked) {
		delete(s.jobs, b.prep.Key)
	}
}

// stop revokes logical publication authority immediately, before attempting
// durable revocation. A failed SQL call cannot reopen admission.
func (s *SharedBuilds) stop(ctx context.Context, b *sharedBuild) error {
	if !b.stopping {
		b.stopping = true
		b.producer.cancel()
		if !b.ready {
			close(b.done)
		}
		b.ready = false
	}
	if !b.revoked {
		if err := s.store.Revoke(ctx, b.prep); err != nil {
			return err
		}
		b.revoked = true
	}
	return nil
}

func (s *SharedBuilds) expire(ctx context.Context, b *sharedBuild) error {
	// A failed cleanup of a grant that never escaped (or an invalidated
	// ready bundle) retains its blocked state until durable revocation.
	if b.stopping && b.stopped && !b.revoked {
		if err := s.store.Revoke(ctx, b.prep); err != nil {
			return err
		}
		b.revoked = true
	}
	for w := range b.waiters {
		if !contextLive(w.ctx) {
			delete(b.waiters, w)
		}
	}
	if b.producer != nil && !b.stopped && (len(b.waiters) == 0 || !contextLive(b.producer.ctx)) {
		return s.stop(ctx, b)
	}
	s.reap(b)
	return nil
}

// Join attaches an interested job or creates the one current producer. The
// caller's producer cutoff is a separate absolute run/build limit, not the
// waiter's deadline; a later join cannot renew it. At most two admitted
// jobs/fixture build slots are allowed, including unresolved stop barriers.
func (s *SharedBuilds) Join(ctx context.Context, key, descriptor string, producerCutoff time.Time) (*Waiter, *Producer, error) {
	if _, ok := ctx.Deadline(); !ok {
		return nil, nil, errors.New("waiter requires original deadline")
	}
	unlock, err := s.enter(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer unlock()
	if s.store == nil || s.files == nil {
		return nil, nil, errors.New("missing fixture store or artifacts")
	}
	if key != digest("rtlfilter.prep/1\n"+descriptor) || len(descriptor) > 1<<20 {
		return nil, nil, errors.New("prep key/descriptor mismatch")
	}
	live := 0
	for _, b := range s.jobs {
		if err := s.expire(ctx, b); err != nil {
			return nil, nil, err
		}
		live += len(b.waiters)
		// An unresolved producer still consumes its own physical slot even
		// if its former interested job has left.
		if len(b.waiters) == 0 && !b.ready && (!b.stopped || !b.revoked) {
			live++
		}
	}
	if live >= 2 {
		return nil, nil, errors.New("shared preparation admission bound")
	}
	b := s.jobs[key]
	var grant *Producer
	if b != nil {
		if b.stopping || b.prep.Descriptor != descriptor {
			return nil, nil, errors.New("stopping or incompatible preparation")
		}
	} else {
		if !time.Now().Before(producerCutoff) {
			return nil, nil, errors.New("producer cutoff expired")
		}
		prep, owner, err := s.store.Claim(ctx, key, descriptor)
		if err != nil {
			return nil, nil, err
		}
		b = &sharedBuild{prep: prep, waiters: make(map[*Waiter]struct{}), done: make(chan struct{})}
		switch {
		case owner:
			pctx, cancel := context.WithDeadline(context.Background(), producerCutoff)
			grant = &Producer{owner: s, build: b, ctx: pctx, cancel: cancel}
			b.producer = grant
		case prep.State == "ready":
			b.ready, b.stopped = true, true
			close(b.done)
		default:
			return nil, nil, errors.New("durable building generation requires independent restart reconciliation")
		}
		s.jobs[key] = b
	}
	// Claim can finish after the job cutoff. Never return a producer
	// grant in that case. Since no grant has escaped, no actual producer
	// exists yet; mark independently known stopped and keep a failed
	// revocation blocked for the next coordinator cleanup.
	if !contextLive(ctx) || (grant != nil && !contextLive(grant.ctx)) {
		err := errors.New("waiter or prospective producer expired during admission")
		if grant != nil {
			b.stopped = true
			err = errors.Join(err, s.stop(ctx, b))
		}
		s.reap(b)
		return nil, nil, err
	}
	w := &Waiter{owner: s, build: b, ctx: ctx}
	b.waiters[w] = struct{}{}
	return w, grant, nil
}

func (s *SharedBuilds) currentWaiter(w *Waiter) bool {
	if w == nil || w.owner != s || s.jobs[w.build.prep.Key] != w.build {
		return false
	}
	_, active := w.build.waiters[w]
	return active
}

func (s *SharedBuilds) currentProducer(p *Producer) bool {
	return p != nil && p.owner == s && p.build.producer == p && s.jobs[p.build.prep.Key] == p.build
}

// Cancel is an explicit event from the coordinator. Use an independent,
// bounded cleanup context, not a job context which has already expired.
func (s *SharedBuilds) Cancel(ctx context.Context, w *Waiter) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	if !s.currentWaiter(w) {
		return errors.New("inactive waiter")
	}
	delete(w.build.waiters, w)
	return s.expire(ctx, w.build)
}

func ref(a Artifact) local.Ref { return local.Ref{SHA256: a.Digest, Bytes: a.Bytes} }

func (s *SharedBuilds) verify(ctx context.Context, model, mapping Artifact) error {
	if err := s.files.Verify(ctx, ref(model)); err != nil {
		return err
	}
	return s.files.Verify(ctx, ref(mapping))
}

// PublishStopped requires independent producer completion before calling.
// It verifies actual immutable files outside both the manager gate and SQL,
// then arbitrates against cancellation/cutoff/current generation. The supplied
// ctx is the bounded coordinator cleanup context; physical preparation and
// hashing use the fixed producer context. This is not a model semantic check.
func (s *SharedBuilds) PublishStopped(ctx context.Context, p *Producer, model, mapping Artifact) error {
	if p == nil || p.owner != s {
		return errors.New("wrong producer owner")
	}
	if err := s.verify(p.ctx, model, mapping); err != nil {
		return err
	}
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	if !s.currentProducer(p) || p.build.stopped {
		return errors.New("stale producer grant")
	}
	b := p.build
	if err := s.expire(ctx, b); err != nil {
		return err
	}
	if b.stopping || !contextLive(p.ctx) {
		return errors.New("revoked or expired producer")
	}
	if err := s.store.PublishPrepared(p.ctx, b.prep, model, mapping); err != nil {
		return errors.Join(err, s.stop(ctx, b))
	}
	// A late successful commit cannot establish eligibility for this shared
	// build. Revoke conservatively before notifying any waiter.
	if err := s.expire(ctx, b); err != nil || b.stopping {
		return errors.Join(err, errors.New("producer completed after cancellation/cutoff"))
	}
	b.prep.Model, b.prep.Mapping, b.prep.State = model, mapping, "ready"
	b.ready, b.stopped = true, true
	p.cancel()
	close(b.done)
	return nil
}

// ProducerStopped records an explicitly independently established cleanup
// after failure or cancellation, not a claim of success based on a SQL flag.
// No replacement can be admitted while revocation or cleanup is unresolved.
func (s *SharedBuilds) ProducerStopped(ctx context.Context, p *Producer) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	if !s.currentProducer(p) || p.build.stopped {
		return errors.New("stale producer cleanup")
	}
	b := p.build
	if err := s.stop(ctx, b); err != nil {
		return err
	}
	b.stopped = true
	s.reap(b)
	return nil
}

// invalidateReady withholds an observed corrupt bundle while the caller still
// holds its generation lease. A newer generation must not be modified.
func (s *SharedBuilds) invalidateReady(ctx context.Context, p Prepared) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	b := s.jobs[p.Key]
	if b == nil {
		done := make(chan struct{})
		close(done)
		b = &sharedBuild{prep: p, waiters: make(map[*Waiter]struct{}), done: done, stopped: true}
		s.jobs[p.Key] = b
	} else if b.prep.Generation != p.Generation {
		return errors.New("prepared generation changed during verification")
	}
	b.stopping, b.ready = true, false
	if !b.revoked {
		if err := s.store.Revoke(ctx, p); err != nil {
			return err
		}
		b.revoked = true
	}
	s.reap(b)
	return nil
}

// Take does not wait. A ready subscription becomes an ordinary Store reader
// lease only when its original context still permits it. Rehash actual bytes
// while that lease protects their lifetime. Caller retains the lease until
// consuming/native work is independently observed safe.
func (s *SharedBuilds) Take(ctx context.Context, w *Waiter) (Prepared, *Lease, error) {
	unlock, err := s.enter(ctx)
	if err != nil {
		return Prepared{}, nil, err
	}
	if !s.currentWaiter(w) || !w.build.ready || !contextLive(w.ctx) {
		unlock()
		return Prepared{}, nil, errors.New("inactive, expired or not-ready waiter")
	}
	expected := w.build.prep
	p, lease, err := s.store.Acquire(w.ctx, expected.Key)
	if err != nil {
		unlock()
		return Prepared{}, nil, err
	}
	delete(w.build.waiters, w)
	s.reap(w.build)
	unlock()
	if p != expected {
		err = errors.New("prepared identity changed before acquisition")
	} else {
		err = s.verify(w.ctx, p.Model, p.Mapping)
		if err != nil && contextLive(w.ctx) {
			err = errors.Join(err, s.invalidateReady(ctx, p))
		}
	}
	if err == nil && !contextLive(w.ctx) {
		err = errors.New("waiter expired during readback")
	}
	if err != nil {
		// A failed release preserves the live lease barrier and thus fails
		// safely; no successful readback is returned.
		return Prepared{}, nil, errors.Join(err, lease.Release(ctx))
	}
	return p, lease, nil
}
