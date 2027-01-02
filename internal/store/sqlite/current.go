package sqlite

import (
	"context"
	"database/sql"
	"errors"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

// CurrentAttempt persists independently supplied admission identity, not a
// declaration that source custody, native execution, or output is qualified.
type CurrentAttempt struct {
	Attempt
	ReferenceHash, CandidateHash, ReferenceReview, CandidateReview string
	Authority, Contract                                            string
	BudgetUS, CutoffUS, Depth, Seed                                int64
}

func NewCurrentAttempt(b wire.RequestBinding, cutoffUS int64) CurrentAttempt {
	i := b.Identity
	return CurrentAttempt{Attempt: Attempt{ID: i.AttemptID, Run: i.RunID, Request: i.RequestID, Candidate: i.CandidateID, Comparison: i.ComparisonHash},
		ReferenceHash: i.ReferenceHash, CandidateHash: i.CandidateHash, ReferenceReview: i.ReferenceReviewHash, CandidateReview: i.CandidateReviewHash,
		Authority: string(b.Authority), Contract: api.ComparisonContract, BudgetUS: int64(b.Budget.DeadlineMS) * 1000, CutoffUS: cutoffUS, Depth: int64(b.Budget.Depth), Seed: int64(b.Budget.Seed)}
}

// RegisterCurrent binds the original (job-relative) deadline to the original
// offer release and run cutoff. No old attempt is reopened on a retry.
func (s *Store) RegisterCurrent(ctx context.Context, r Run, o Offer, a CurrentAttempt) error {
	if o.ReleaseUS < 0 || o.ReleaseUS >= r.BudgetUS || a.BudgetUS <= 0 || a.BudgetUS > 30000000 ||
		a.CutoffUS != min(a.BudgetUS, r.BudgetUS-o.ReleaseUS) {
		return errors.New("invalid current original cutoff")
	}
	return s.register(ctx, r, o, a.Attempt, &a)
}

type currentQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readCurrent(ctx context.Context, q currentQuerier, attempt string) (*CurrentAttempt, error) {
	var a CurrentAttempt
	err := q.QueryRowContext(ctx, `SELECT a.attempt_id,a.run_id,a.request_id,a.candidate_id,a.comparison_hash,c.reference_hash,c.candidate_hash,c.reference_review,c.candidate_review,c.authority,c.contract,c.job_budget_us,c.cutoff_us,c.depth,c.seed FROM current_attempt c JOIN attempts a ON a.attempt_id=c.attempt_id WHERE c.attempt_id=?`, attempt).
		Scan(&a.ID, &a.Run, &a.Request, &a.Candidate, &a.Comparison, &a.ReferenceHash, &a.CandidateHash, &a.ReferenceReview, &a.CandidateReview, &a.Authority, &a.Contract, &a.BudgetUS, &a.CutoffUS, &a.Depth, &a.Seed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func insertCurrent(ctx context.Context, tx *sql.Tx, a CurrentAttempt) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO current_attempt VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", a.ID, a.Comparison, a.ReferenceHash, a.CandidateHash, a.ReferenceReview, a.CandidateReview, a.Authority, a.Contract, a.BudgetUS, a.CutoffUS, a.Depth, a.Seed)
	return err
}

type CurrentProvenance struct {
	EvidenceID, Attempt, PrefixHash, SearchBuild, ToolRun, SearchWorker, SearchJob string
	RefObserver, RefInvocation, RefBuild, CandObserver, CandInvocation, CandBuild  string
}

func readProvenance(ctx context.Context, q currentQuerier, attempt string) (*CurrentProvenance, error) {
	var p CurrentProvenance
	err := q.QueryRowContext(ctx, `SELECT evidence_id,attempt_id,prefix_hash,search_build,tool_run_id,search_worker,search_job,ref_observer,ref_invocation,ref_build,cand_observer,cand_invocation,cand_build FROM current_evidence WHERE attempt_id=?`, attempt).
		Scan(&p.EvidenceID, &p.Attempt, &p.PrefixHash, &p.SearchBuild, &p.ToolRun, &p.SearchWorker, &p.SearchJob, &p.RefObserver, &p.RefInvocation, &p.RefBuild, &p.CandObserver, &p.CandInvocation, &p.CandBuild)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func insertProvenance(ctx context.Context, tx *sql.Tx, p CurrentProvenance) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO current_evidence VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)", p.EvidenceID, p.Attempt, p.PrefixHash, p.SearchBuild, p.ToolRun, p.SearchWorker, p.SearchJob, p.RefObserver, p.RefInvocation, p.RefBuild, p.CandObserver, p.CandInvocation, p.CandBuild)
	return err
}

func equalPtr[T comparable](a, b *T) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

// CommitCurrentDecision accepts only the opaque checked wire draft. The
// durable store records identity; trusted independent live observation, actual
// artifact publication and ACK/cutoff arbitration remain the consumer's job.
func (s *Store) CommitCurrentDecision(ctx context.Context, current CurrentAttempt, d *wire.PublicationDraft, validatedUS int64) (Ack, error) {
	if d == nil || NewCurrentAttempt(d.Request(), int64(d.DeadlineUS())) != current ||
		validatedUS < 0 || uint64(validatedUS) < d.ReplayUS() || validatedUS >= current.CutoffUS {
		return Ack{}, errors.New("inconsistent current evidence or cutoff")
	}
	w, r := d.Witness(), d.Observation()
	if err := wire.RequireArtifactRole(w, "witness"); err != nil {
		return Ack{}, err
	}
	if err := wire.RequireArtifactRole(r, "replay"); err != nil {
		return Ack{}, err
	}
	search, replay := d.Proposal(), d.Replay()
	e := Evidence{ID: d.EvidenceID(), Attempt: current.ID, Comparison: current.Comparison, Capability: replay.CapabilityHash,
		Witness: Artifact{Digest: w.SHA256(), Bytes: w.Bytes()}, Replay: Artifact{Digest: r.SHA256(), Bytes: r.Bytes()}, ValidatedUS: validatedUS}
	p := CurrentProvenance{EvidenceID: e.ID, Attempt: current.ID, PrefixHash: d.PrefixHash(), SearchBuild: search.SearchBuild, ToolRun: search.ToolRunID,
		SearchWorker: search.WorkerID, SearchJob: search.JobID, RefObserver: replay.Reference.ObserverHash, RefInvocation: replay.Reference.InvocationID, RefBuild: replay.Reference.SimulatorBuild,
		CandObserver: replay.Candidate.ObserverHash, CandInvocation: replay.Candidate.InvocationID, CandBuild: replay.Candidate.SimulatorBuild}
	i := Intent{Attempt: current.ID, DecisionID: d.DecisionID(), Body: d.DecisionBody(), Status: "MISMATCH_CONFIRMED", EvidenceID: e.ID, CutoffUS: current.CutoffUS}
	return s.commitDecision(ctx, &e, i, &current, &p)
}
