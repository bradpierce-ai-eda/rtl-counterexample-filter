package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

const measureMax = 9007199254740991

// SampleCase supplies pre-screen identities, including the independent label
// (which may be unknown). It does not establish actual source trust.
type SampleCase struct {
	Candidate    string `json:"candidate_id"`
	Family       string `json:"family"`
	Provenance   string `json:"provenance"`
	Label        string `json:"independent_label"`
	SourceRecord string `json:"source_record"`
}
type BankMember struct {
	Sequence   string `json:"sequence"`
	Signature  string `json:"input_signature"`
	Provenance string `json:"provenance"`
	Partition  string `json:"-"` // controlled fixed-bank source partition
}
type Evaluation struct {
	Run                                                                                     Run
	Arm, SamplingRule, SampleHash, TestbenchHash, BankHash, BankMode, CacheMode, Comparator string
	Replicate, Seed, CaseCapUS                                                              int64
	Sample                                                                                  []SampleCase
	Bank                                                                                    []BankMember
}

func canonical(tag string, x any) (string, error) {
	b, err := json.Marshal(x)
	if err != nil {
		return "", err
	}
	return wire.CanonicalHash(tag, b)
}
func sampleHash(rule string, sample []SampleCase) (string, error) {
	return canonical("rtlfilter.sample/1", map[string]any{"sampling_rule": rule, "rows": sample})
}
func bankHash(mode string, bank []BankMember) (string, error) {
	entries := append([]BankMember{}, bank...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Sequence < entries[j].Sequence })
	policy := "fixed_no_updates"
	if mode == "disabled" {
		policy = "disabled"
	}
	return canonical("rtlfilter.bank/1", map[string]any{"mode": mode, "policy": policy, "epoch": 0, "entries": entries})
}

// FreezeEvaluation is a one-shot pre-screen declaration. No offers or
// observations exist yet. The bank is a fixed declared snapshot identity,
// never evidence of eligibility or cached validation. Chronological learning
// and actual witness lookup remain deferred.
func (s *Store) FreezeEvaluation(ctx context.Context, e Evaluation) error {
	if len(e.Sample) < 1 || len(e.Sample) > 128 || len(e.Bank) > 128 || e.Run.BudgetUS < 1 || e.Run.BudgetUS > 3600000000 || (e.BankMode != "frozen" && e.BankMode != "disabled") || (e.BankMode == "disabled" && len(e.Bank) != 0) {
		return errors.New("invalid bounded pre-screen population or bank declaration")
	}
	if h, err := sampleHash(e.SamplingRule, e.Sample); err != nil || h != e.SampleHash {
		return errors.New("wrong independently declared sample hash")
	}
	if h, err := bankHash(e.BankMode, e.Bank); err != nil || h != e.BankHash {
		return errors.New("wrong independently declared bank hash")
	}
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return s.tx(ctx, func(tx *sql.Tx) error {
		r := e.Run
		if _, err := tx.ExecContext(ctx, "INSERT INTO runs VALUES(?,?,?,?)", r.ID, r.Manifest, r.Profile, r.BudgetUS); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO evaluated_run VALUES(?,?,?,?,?,NULL,?,?,?,?,?,?,?,NULL)", r.ID, e.Arm, e.Replicate, e.SamplingRule, e.SampleHash, e.Seed, e.CaseCapUS, e.TestbenchHash, e.BankHash, e.BankMode, e.CacheMode, e.Comparator); err != nil {
			return err
		}
		for i, row := range e.Sample {
			if _, err := tx.ExecContext(ctx, "INSERT INTO sample_case VALUES(?,?,?,?,?,?,?,NULL,NULL,NULL)", r.ID, i, row.Candidate, row.Family, row.Provenance, row.Label, row.SourceRecord); err != nil {
				return err
			}
		}
		for _, b := range e.Bank {
			if _, err := tx.ExecContext(ctx, "INSERT INTO bank_member VALUES(?,?,?,?,?)", r.ID, b.Sequence, b.Signature, b.Provenance, b.Partition); err != nil {
				return err
			}
		}
		return nil
	})
}

type ScreenedCase struct {
	Candidate, Screen, Reason string
	InspectionUS              int64
	// Eligible only, prebound independent original request and caller values.
	Request, Comparison, Authority      string
	ReleaseUS, BudgetUS, CallerCutoffUS int64
}
type offerIdentity struct {
	Candidate string `json:"candidate_id"`
	Request   string `json:"request_id"`
	ReleaseUS int64  `json:"release_us"`
}

func offerHash(sample string, capUS int64, offers []offerIdentity) (string, error) {
	return canonical("rtlfilter.offers/1", map[string]any{"sample_hash": sample, "offers": offers, "run_cap_us": capUS})
}
func readSample(ctx context.Context, tx *sql.Tx, run string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, "SELECT candidate_id FROM sample_case WHERE run_id=? ORDER BY ordinal", run)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// CompleteScreening assigns every frozen sample exactly once and inserts all
// eligible offers, even those released after the run cap and never admitted.
// Original release and caller cutoff now durable; later RegisterCurrent can
// only attach a matching attempt to a pre-existing eligible offer.
func (s *Store) CompleteScreening(ctx context.Context, run, expectedOffersHash string, screens []ScreenedCase) error {
	if len(screens) < 1 || len(screens) > 128 {
		return errors.New("invalid screening population")
	}
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return s.tx(ctx, func(tx *sql.Tx) error {
		var saved sql.NullString
		var hash string
		var capUS, caseCap int64
		if err := tx.QueryRowContext(ctx, "SELECT offers_hash,sample_hash,budget_us,case_cap_us FROM evaluated_run JOIN runs USING(run_id) WHERE run_id=?", run).Scan(&saved, &hash, &capUS, &caseCap); err != nil {
			return err
		}
		if saved.Valid {
			return errors.New("screening already completed")
		}
		ids, err := readSample(ctx, tx, run)
		if err != nil {
			return err
		}
		if len(ids) != len(screens) {
			return errors.New("incomplete screening population")
		}
		offers := make([]offerIdentity, 0, len(ids))
		var prev int64
		for i, row := range screens {
			if ids[i] != row.Candidate {
				return errors.New("screening identity/order changed")
			}
			if row.Screen == "eligible" {
				if row.ReleaseUS < prev || row.BudgetUS < 1 || row.BudgetUS > caseCap {
					return errors.New("wrong original offered release or budget")
				}
				prev = row.ReleaseUS
				offers = append(offers, offerIdentity{row.Candidate, row.Request, row.ReleaseUS})
			} else if row.Request != "" || row.Comparison != "" || row.Authority != "" || row.ReleaseUS != 0 || row.BudgetUS != 0 || row.CallerCutoffUS != 0 {
				return errors.New("screened-out case has offered facts")
			}
		}
		if h, err := offerHash(hash, capUS, offers); err != nil || h != expectedOffersHash {
			return errors.New("wrong independently declared offers hash")
		}
		for _, row := range screens {
			if _, err := tx.ExecContext(ctx, "UPDATE sample_case SET screen=?,screen_reason=?,inspection_us=? WHERE run_id=? AND candidate_id=?", row.Screen, row.Reason, row.InspectionUS, run, row.Candidate); err != nil {
				return err
			}
			if row.Screen == "eligible" {
				if _, err := tx.ExecContext(ctx, "INSERT INTO offered VALUES(?,?,?,?)", run, row.Request, row.Candidate, row.ReleaseUS); err != nil {
					return err
				}
				if _, err := tx.ExecContext(ctx, "INSERT INTO evaluation_offer VALUES(?,?,?,?,?,?,?)", run, row.Request, row.Candidate, row.Comparison, row.Authority, row.BudgetUS, row.CallerCutoffUS); err != nil {
					return err
				}
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE evaluated_run SET offers_hash=? WHERE run_id=?", expectedOffersHash, run)
		return err
	})
}

// registerOfferedAttempt enforces prebound offer identities on controlled
// runs. Ordinary non-evaluation attempts retain the existing one-shot insert.
func registerOfferedAttempt(ctx context.Context, tx *sql.Tx, r Run, o Offer, a Attempt, current *CurrentAttempt) (int64, error) {
	var frozen int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM evaluated_run WHERE run_id=?", r.ID).Scan(&frozen); err != nil {
		return 0, err
	}
	if frozen == 0 {
		_, err := tx.ExecContext(ctx, "INSERT INTO offered VALUES(?,?,?,?)", o.Run, o.Request, o.Candidate, o.ReleaseUS)
		return 0, err
	}
	if current == nil {
		return 0, errors.New("evaluation attempts require current typed admission")
	}
	var saved Offer
	var cmp, auth string
	var budget, caller int64
	err := tx.QueryRowContext(ctx, `SELECT o.run_id,o.request_id,o.candidate_id,o.release_us,e.comparison_hash,e.authority,e.job_budget_us,e.caller_cutoff_us
FROM offered o JOIN evaluation_offer e USING(run_id,request_id,candidate_id)
JOIN evaluated_run er USING(run_id) WHERE o.run_id=? AND o.request_id=? AND er.offers_hash IS NOT NULL AND er.batch_wall_us IS NULL`, o.Run, o.Request).
		Scan(&saved.Run, &saved.Request, &saved.Candidate, &saved.ReleaseUS, &cmp, &auth, &budget, &caller)
	if err != nil {
		return 0, err
	}
	if saved != o || a.Comparison != cmp || current.Authority != auth || current.BudgetUS != budget {
		return 0, errors.New("attempt changed original screened offer binding")
	}
	return caller, nil
}

// Population reports count by original keys rather than a joined phase row.
// Absent screen/final disposition remains explicit; pending rows do not
// become zero-cost or accepted outcomes. No claim from this report alone.
type Population struct {
	Sampled, Unscreened, Eligible, Unsupported, Unknown, RightsMissing, Unreviewed              int
	Offered, Pending, Unreleased, IngressInvalid, NotAdmitted, NotStarted, Terminal, Unresolved int
	ProducerConfirmed, ProducerNoConclusion, AcceptedAuthorized                                 int
	InspectionUS                                                                                int64
	WallUS                                                                                      *int64
}

func (s *Store) Population(ctx context.Context, run string) (Population, error) {
	unlock, err := s.enter(ctx)
	if err != nil {
		return Population{}, err
	}
	defer unlock()
	var p Population
	var wall sql.NullInt64
	if err := s.conn.QueryRowContext(ctx, "SELECT batch_wall_us FROM evaluated_run WHERE run_id=?", run).Scan(&wall); err != nil {
		return p, err
	}
	if wall.Valid {
		p.WallUS = &wall.Int64
	}
	err = s.conn.QueryRowContext(ctx, `SELECT count(*),coalesce(sum(screen IS NULL),0),coalesce(sum(screen='eligible'),0),coalesce(sum(screen='unsupported'),0),coalesce(sum(screen='unknown'),0),coalesce(sum(screen='rights_missing'),0),coalesce(sum(screen='unreviewed'),0),coalesce(sum(inspection_us),0) FROM sample_case WHERE run_id=?`, run).
		Scan(&p.Sampled, &p.Unscreened, &p.Eligible, &p.Unsupported, &p.Unknown, &p.RightsMissing, &p.Unreviewed, &p.InspectionUS)
	if err != nil {
		return p, err
	}
	err = s.conn.QueryRowContext(ctx, `SELECT count(*),coalesce(sum(ob.disposition IS NULL),0),coalesce(sum(ob.disposition='unreleased'),0),coalesce(sum(ob.disposition='ingress_invalid'),0),coalesce(sum(ob.disposition='not_admitted'),0),coalesce(sum(ob.disposition='not_started'),0),coalesce(sum(ob.disposition='terminal'),0),coalesce(sum(ob.disposition='unresolved'),0),coalesce(sum(ob.producer_status='MISMATCH_CONFIRMED'),0),coalesce(sum(ob.producer_status='NO_CONCLUSION'),0),coalesce(sum(co.observation='accepted_authorized'),0)
FROM evaluation_offer o LEFT JOIN offer_observation ob USING(run_id,request_id)
LEFT JOIN attempts a USING(run_id,request_id)
LEFT JOIN caller_observation co ON co.attempt_id=a.attempt_id WHERE o.run_id=?`, run).
		Scan(&p.Offered, &p.Pending, &p.Unreleased, &p.IngressInvalid, &p.NotAdmitted, &p.NotStarted, &p.Terminal, &p.Unresolved, &p.ProducerConfirmed, &p.ProducerNoConclusion, &p.AcceptedAuthorized)
	return p, err
}

type EvaluationResult struct {
	core.OfferObservation
	// Neither an observed terminal nor a completed handoff can be inferred
	// from an intent. Supply independent exact decision and optional ready.
	DecisionID string
}

func sqlMicros(m *core.Micros) any {
	if m == nil {
		return nil
	}
	return uint64(*m)
}

// FinalizeEvaluation checks complete declared-offer disposition using the
// shared core, checks current records and commits all rows atomically.
// No joined phase rows can affect population totals. No measurement accepted
// solely from a recovered commit; caller and producer observation separate.
func (s *Store) FinalizeEvaluation(ctx context.Context, run string, wallUS int64, results []EvaluationResult) error {
	if len(results) > 128 || wallUS < 0 || wallUS > measureMax {
		return errors.New("unbounded observation")
	}
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return s.tx(ctx, func(tx *sql.Tx) error {
		var capUS int64
		var wall sql.NullInt64
		var hash sql.NullString
		if err := tx.QueryRowContext(ctx, "SELECT budget_us,batch_wall_us,offers_hash FROM runs JOIN evaluated_run USING(run_id) WHERE run_id=?", run).Scan(&capUS, &wall, &hash); err != nil {
			return err
		}
		if wall.Valid || !hash.Valid {
			return errors.New("evaluation not screened or already closed")
		}
		type planRow struct {
			core.Offer
			budget core.Micros
		}
		rows, err := tx.QueryContext(ctx, `SELECT o.request_id,o.candidate_id,o.release_us,e.job_budget_us FROM offered o JOIN evaluation_offer e USING(run_id,request_id,candidate_id) JOIN sample_case sc USING(run_id,candidate_id) WHERE o.run_id=? ORDER BY sc.ordinal`, run)
		if err != nil {
			return err
		}
		var plan []planRow
		for rows.Next() {
			var x planRow
			if err := rows.Scan(&x.RequestID, &x.CandidateID, &x.Release, &x.budget); err != nil {
				rows.Close()
				return err
			}
			plan = append(plan, x)
		}
		err = errors.Join(rows.Err(), rows.Close())
		if err != nil {
			return err
		}
		if len(plan) != len(results) {
			return errors.New("incomplete offered population")
		}
		offers := make([]core.Offer, len(plan))
		byID := make(map[string]planRow, len(plan))
		for i, row := range plan {
			offers[i] = row.Offer
			byID[row.RequestID] = row
		}
		if len(plan) > 0 {
			p, err := core.NewOfferPlan(core.Micros(capUS), offers)
			if err != nil {
				return err
			}
			obs := make([]core.OfferObservation, len(results))
			for i, r := range results {
				obs[i] = r.OfferObservation
			}
			if _, err := p.Reconcile(obs); err != nil {
				return err
			}
		}
		for _, r := range results {
			o := byID[r.RequestID]
			cutoff := core.OfferDeadline(o.Release, o.budget, core.Micros(capUS))
			if r.JobDeadline != nil && (cutoff == 0 || *r.JobDeadline != cutoff-o.Release) {
				return errors.New("changed original deadline")
			}
			if r.Admitted != nil && uint64(*r.Admitted) > uint64(wallUS) ||
				r.Started != nil && uint64(*r.Started) > uint64(wallUS) ||
				r.Ready != nil && uint64(o.Release+*r.Ready) > uint64(wallUS) {
				return errors.New("observation exceeds batch wall time")
			}
			var aid string
			err := tx.QueryRowContext(ctx, "SELECT attempt_id FROM attempts WHERE run_id=? AND request_id=?", run, r.RequestID).Scan(&aid)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if (r.Admitted != nil || r.Started != nil) != (aid != "") {
				return errors.New("unexpected missing or extra attempt")
			}
			if aid != "" {
				st, err := readState(ctx, tx, aid)
				if err != nil {
					return err
				}
				if st.Current == nil || r.JobDeadline == nil || uint64(*r.JobDeadline) != uint64(st.Current.CutoffUS) {
					return errors.New("missing current attempt")
				}
				if r.ProducerStatus == "MISMATCH_CONFIRMED" || r.ProducerStatus == "NO_CONCLUSION" {
					if st.Intent == nil || st.Intent.DecisionID != r.DecisionID || st.Intent.Status != r.ProducerStatus || st.Abandoned {
						return errors.New("producer result not current")
					}
				} else if r.DecisionID != "" {
					return errors.New("unexpected decision id")
				}
				if r.ProducerStatus == "MISMATCH_CONFIRMED" && (st.Evidence == nil || r.Ready == nil || uint64(*r.Ready) < uint64(st.Evidence.ValidatedUS)) {
					return errors.New("producer readiness before current validation")
				}
				if r.Handoff == "complete" && st.Delivery != "complete" {
					return errors.New("no observed complete delivery")
				}
				if st.Delivery == "complete" && r.Handoff != "complete" {
					return errors.New("observed complete delivery omitted")
				}
				var caller string
				var observedReady, callerElapsed sql.NullInt64
				e := tx.QueryRowContext(ctx, "SELECT observation,producer_ready_us,caller_elapsed_us FROM caller_observation WHERE attempt_id=?", aid).Scan(&caller, &observedReady, &callerElapsed)
				if e != nil && !errors.Is(e, sql.ErrNoRows) {
					return e
				}
				if callerElapsed.Valid && callerElapsed.Int64 > wallUS {
					return errors.New("caller observation exceeds batch wall time")
				}
				if (caller == "accepted_authorized" || caller == "accepted_reference_only") && (r.ProducerStatus != "MISMATCH_CONFIRMED" || r.Ready == nil || !observedReady.Valid || uint64(observedReady.Int64) != uint64(*r.Ready)) {
					return errors.New("caller result does not match observed producer result")
				}
			} else if r.DecisionID != "" {
				return errors.New("result without attempt")
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO offer_observation VALUES(?,?,?,?,?,?,?,?,?)", run, r.RequestID, r.Disposition, sqlMicros(r.Admitted), sqlMicros(r.Started), sqlMicros(r.JobDeadline), sqlMicros(r.Ready), r.ProducerStatus, r.Handoff); err != nil {
				return err
			}
		}
		var beyond int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM phase_observation WHERE run_id=? AND clock='caller_run' AND (start_us>? OR end_us>?)", run, wallUS, wallUS).Scan(&beyond); err != nil {
			return err
		}
		if beyond != 0 {
			return errors.New("caller-run phase exceeds observed batch wall time")
		}
		_, err = tx.ExecContext(ctx, "UPDATE evaluated_run SET batch_wall_us=? WHERE run_id=?", wallUS, run)
		return err
	})
}

// Phase retains nullable samples. The whole batch of ordered phase observations
// is bounded and committed atomically; a duplicate physical shared build is
// rejected by the indexed SQL constraint across all cases in the same run.
type Phase struct {
	Stage, Profile, Clock, Outcome, SharedBuild string
	StartUS, EndUS, PeakBytes                   *int64
	ChargedPhysical                             *bool
}

func (s *Store) RecordPhases(ctx context.Context, run, candidate string, phases []Phase) error {
	if len(phases) < 1 || len(phases) > 128 {
		return errors.New("invalid phase batch")
	}
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return s.tx(ctx, func(tx *sql.Tx) error {
		var start int
		var wall sql.NullInt64
		if err := tx.QueryRowContext(ctx, "SELECT batch_wall_us FROM evaluated_run WHERE run_id=?", run).Scan(&wall); err != nil {
			return err
		}
		if wall.Valid {
			return errors.New("evaluation closed")
		}
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM phase_observation WHERE run_id=? AND candidate_id=?", run, candidate).Scan(&start); err != nil {
			return err
		}
		if start+len(phases) > 128 {
			return errors.New("phase record cap")
		}
		for i, p := range phases {
			if _, err := tx.ExecContext(ctx, "INSERT INTO phase_observation VALUES(?,?,?,?,?,?,?,?,?,?,?,?)", run, candidate, start+i, p.Stage, p.Profile, p.Clock, p.StartUS, p.EndUS, p.Outcome, p.PeakBytes, nullText(p.SharedBuild), p.ChargedPhysical); err != nil {
				return err
			}
		}
		return nil
	})
}

// Sorted bank member hashes are stable for diagnostic readback, never a
// native lookup or eligibility promise.
func (s *Store) BankMembers(ctx context.Context, run string) ([]BankMember, error) {
	unlock, err := s.enter(ctx)
	if err != nil {
		return nil, err
	}
	defer unlock()
	var exists string
	if err := s.conn.QueryRowContext(ctx, "SELECT bank_hash FROM evaluated_run WHERE run_id=?", run).Scan(&exists); err != nil {
		return nil, err
	}
	rows, err := s.conn.QueryContext(ctx, "SELECT sequence_hash,input_signature,provenance,partition FROM bank_member WHERE run_id=? ORDER BY sequence_hash", run)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BankMember, 0)
	for rows.Next() {
		var b BankMember
		if err := rows.Scan(&b.Sequence, &b.Signature, &b.Provenance, &b.Partition); err != nil {
			return nil, err
		}
		out = append(out, b)
		if len(out) > 128 {
			return nil, fmt.Errorf("bank inventory overflow")
		}
	}
	return out, rows.Err()
}
