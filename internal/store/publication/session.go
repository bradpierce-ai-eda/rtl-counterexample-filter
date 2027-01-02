// Package publication owns the live current durable-result lower boundary.
// It does not establish source trust, native replay eligibility, storage quota
// or process cleanup. Only the owning coordinator can supply those prerequisites.
package publication

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/sqlite"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

var (
	ErrClosed         = errors.New("current terminal publication already attempted")
	ErrCutoff         = errors.New("original producer cutoff closed")
	ErrUnacknowledged = errors.New("current durable decision is not freshly acknowledged")
)

// Clock is captured by the coordinator before offering any work.
type Clock struct{ origin time.Time }

func StartClock() Clock { return ClockAt(time.Now()) }

// ClockAt shares one original run origin with the queue owner.
func ClockAt(origin time.Time) Clock { return Clock{origin: origin} }
func (c Clock) ReleaseUS() int64     { return time.Since(c.origin).Microseconds() }

// Store interface is deliberately private, permits controlled fault injection
// of late/lost observation of a real underlying ACK in tests.
type store interface {
	RegisterCurrent(context.Context, sqlite.Run, sqlite.Offer, sqlite.CurrentAttempt) error
	CommitCurrentDecision(context.Context, sqlite.CurrentAttempt, *wire.PublicationDraft, int64) (sqlite.Ack, error)
	CommitCurrentNoConclusion(context.Context, sqlite.CurrentAttempt, wire.Record) (sqlite.Ack, error)
	Abandon(context.Context, string, string) error
	RecordDelivery(context.Context, string, string, string, string) error
}

// Session has one coordinator owner, a fixed original cutoff and exactly one
// attempt at terminal publication. It cannot be rebuilt from recovered rows.
type Session struct {
	store           store
	files           *local.Publisher
	validator       *wire.Validator
	bound           *wire.BoundPublicationRequest
	current         sqlite.CurrentAttempt
	release, cutoff time.Time
	attempted       *atomic.Bool
}

// New admits the lower boundary against independent current request binding.
// Offer.ReleaseUS is the existing original release in the pre-started clock;
// neither dequeuing nor invoking this method renews its cutoff.
func New(ctx context.Context, s *sqlite.Store, files *local.Publisher, v *wire.Validator, c Clock, r sqlite.Run, o sqlite.Offer, request wire.Record, binding wire.RequestBinding) (*Session, error) {
	if s == nil {
		return nil, errors.New("missing store")
	}
	return newSession(ctx, s, files, v, c, r, o, request, binding)
}

func newSession(ctx context.Context, s store, files *local.Publisher, v *wire.Validator, c Clock, r sqlite.Run, o sqlite.Offer, request wire.Record, binding wire.RequestBinding) (*Session, error) {
	if c.origin.IsZero() || files == nil || v == nil || o.ReleaseUS < 0 || r.BudgetUS <= 0 || r.BudgetUS > 3600000000 ||
		o.ReleaseUS > c.ReleaseUS() || binding.Budget.DeadlineMS < 1 || binding.Budget.DeadlineMS > 30000 {
		return nil, errors.New("invalid pre-established original offer")
	}
	absolute := core.OfferDeadline(core.Micros(o.ReleaseUS), core.Micros(binding.Budget.DeadlineMS*1000), core.Micros(r.BudgetUS))
	if absolute == 0 {
		return nil, ErrCutoff
	}
	release := c.origin.Add(time.Duration(o.ReleaseUS) * time.Microsecond)
	cutoff := c.origin.Add(time.Duration(absolute) * time.Microsecond)
	if !time.Now().Before(cutoff) {
		return nil, ErrCutoff
	}
	ctx, cancel := context.WithDeadline(ctx, cutoff)
	defer cancel()
	bound, err := wire.BindPublicationRequest(request, binding)
	if err != nil {
		return nil, err
	}
	current := sqlite.NewCurrentAttempt(binding, int64(absolute)-o.ReleaseUS)
	if err := s.RegisterCurrent(ctx, r, o, current); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &Session{store: s, files: files, validator: v, bound: bound, current: current, release: release, cutoff: cutoff, attempted: new(atomic.Bool)}, nil
}

type Observation struct {
	DecisionID, EvidenceID         string
	ReplayUS, ValidatedUS, ReadyUS int64
	ACKObserved                    bool
	Delivery                       string // complete, unknown, or "" (no handoff attempted)
	MetadataErr                    error
}

// PublishObserved consumes one current independently replayed observation
// supplied by the coordinator. Receiving a real bounded, trusted observation
// is a prerequisite (not established by this diagnostic lower boundary).
// The actual return of the single real commit, not a recovered row, is the
// live ACK. Separate observations of handoff never authorize resending.
func (s *Session) PublishObserved(ctx context.Context, proposal wire.Record, search wire.ProposalBinding, observation wire.Record, replay core.ReplayIdentity, w *wire.DeadlineWriter) (out Observation, err error) {
	if s == nil || s.attempted == nil || !s.attempted.CompareAndSwap(false, true) {
		return out, ErrClosed
	}
	if w == nil {
		return out, errors.New("missing result writer")
	}
	ctx, cancel := context.WithDeadline(ctx, s.cutoff)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return out, err
	}
	out.ReplayUS = time.Since(s.release).Microseconds()
	d, err := s.bound.DraftObservedMismatch(s.validator, proposal, search, observation, replay, uint64(out.ReplayUS), uint64(s.current.CutoffUS))
	if err != nil {
		return out, err
	}
	out.ValidatedUS = time.Since(s.release).Microseconds()
	out.DecisionID, out.EvidenceID = d.DecisionID(), d.EvidenceID()
	for _, artifact := range []wire.OwnedArtifact{d.Observation(), d.Witness()} {
		ref := local.Ref{SHA256: artifact.SHA256(), Bytes: artifact.Bytes()}
		if err := s.files.Publish(ctx, artifact.Reader(), ref); err != nil {
			return out, err
		}
		// Publish includes actual final hash/length read-back and directory
		// durability. The exclusive owner prevents replacement between here
		// and the metadata commit; don't redundantly hash again.
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	ack, err := s.store.CommitCurrentDecision(ctx, s.current, d, out.ValidatedUS)
	if err != nil {
		return out, errors.Join(ErrUnacknowledged, err)
	}
	if ack.Existing {
		return out, ErrUnacknowledged
	}
	// Actual current ACK is observed. Measure readiness now, not at SQL
	// entry, inside transaction, or from persisted timing after restart.
	out.ACKObserved = true
	out.ReadyUS = time.Since(s.release).Microseconds()
	if ctx.Err() != nil || !time.Now().Before(s.cutoff) || out.ReadyUS >= s.current.CutoffUS {
		out.MetadataErr = s.abandon(d.DecisionID())
		return out, ErrCutoff
	}
	result, err := d.ResultRecord(s.validator, uint64(out.ReadyUS))
	if err != nil {
		out.MetadataErr = s.abandon(d.DecisionID())
		return out, err
	}
	return s.handoff(ctx, result, w, out)
}

// PublishNoConclusion is the negative terminal counterpart. It uses the same
// one-shot owner, original cutoff, fresh current durable intent ACK and
// non-retriable physical handoff. There is no evidence, replay or public
// readiness field. Only a coordinator with actually observed terminal state
// and safe suppression of conflicting output may call it.
func (s *Session) PublishNoConclusion(ctx context.Context, reason wire.NoConclusionReason, w *wire.DeadlineWriter) (out Observation, err error) {
	if s == nil || s.attempted == nil || !s.attempted.CompareAndSwap(false, true) {
		return out, ErrClosed
	}
	if w == nil {
		return out, errors.New("missing result writer")
	}
	ctx, cancel := context.WithDeadline(ctx, s.cutoff)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return out, err
	}
	result, err := s.bound.NoConclusion(s.validator, reason, uint64(s.current.CutoffUS))
	if err != nil {
		return out, err
	}
	out.DecisionID, err = wire.DecisionIdentity(result)
	if err != nil {
		return out, err
	}
	ack, err := s.store.CommitCurrentNoConclusion(ctx, s.current, result)
	if err != nil {
		return out, errors.Join(ErrUnacknowledged, err)
	}
	if ack.Existing {
		return out, ErrUnacknowledged
	}
	out.ACKObserved = true
	if ctx.Err() != nil || !time.Now().Before(s.cutoff) {
		out.MetadataErr = s.abandon(out.DecisionID)
		return out, ErrCutoff
	}
	return s.handoff(ctx, result, w, out)
}

// handoff is shared by both terminal paths. It attempts one physical frame,
// never substitutes another reason/result after a failed or uncertain write.
func (s *Session) handoff(ctx context.Context, result wire.Record, w *wire.DeadlineWriter, out Observation) (Observation, error) {
	frame, err := result.JSON()
	if err != nil {
		out.MetadataErr = s.abandon(out.DecisionID)
		return out, err
	}
	if ctx.Err() != nil || !time.Now().Before(s.cutoff) {
		out.MetadataErr = s.abandon(out.DecisionID)
		return out, ErrCutoff
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(append(frame, '\n')))
	// One attempt only. A failed write can mean partial or even entire frame
	// delivery; never manufacture conflicting NO_CONCLUSION or retry.
	effectiveCutoff, _ := ctx.Deadline()
	err = w.WriteRecordBefore(result, effectiveCutoff)
	if err == nil {
		out.Delivery = "complete"
	} else {
		digest = ""
		out.Delivery = "unknown"
	}
	meta, done := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer done()
	out.MetadataErr = s.store.RecordDelivery(meta, s.current.ID, out.DecisionID, out.Delivery, digest)
	return out, errors.Join(err, out.MetadataErr)
}

func (s *Session) abandon(decision string) error {
	ctx, done := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer done()
	return s.store.Abandon(ctx, s.current.ID, decision)
}
