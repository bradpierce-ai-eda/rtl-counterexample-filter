package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

const currentInventoryMax = 8192

// checkCurrentHistory binds persisted current rows to the original registered
// cutoff and canonical body. Existing fixture-only/legacy diagnostic rows
// remain subject to FK/schema/integrity checks, never viewed as current ones.
// The bounds are conservative startup limits, not aggregate physical caps.
func (s *Store) checkCurrentHistory(ctx context.Context) error {
	crossChecks := []string{
		`SELECT count(*) FROM current_attempt c JOIN attempts a USING(attempt_id)
JOIN offered o USING(run_id,request_id,candidate_id) JOIN runs r USING(run_id)
WHERE o.release_us>=r.budget_us OR c.cutoff_us!=min(c.job_budget_us,r.budget_us-o.release_us)`,
		`SELECT count(*) FROM current_attempt c LEFT JOIN evidence e ON e.attempt_id=c.attempt_id LEFT JOIN current_evidence p ON p.attempt_id=c.attempt_id LEFT JOIN terminal_intent t ON t.attempt_id=c.attempt_id
WHERE (e.evidence_id IS NULL)!=(p.evidence_id IS NULL) OR (e.evidence_id IS NOT NULL AND e.validated_us>=c.cutoff_us)
 OR (t.attempt_id IS NOT NULL AND (t.cutoff_us!=c.cutoff_us OR (t.status='MISMATCH_CONFIRMED' AND e.evidence_id IS NULL) OR (t.status='NO_CONCLUSION' AND e.evidence_id IS NOT NULL)))`,
		`SELECT count(*) FROM terminal_intent t JOIN current_attempt c USING(attempt_id) JOIN delivery d USING(attempt_id) WHERE t.abandoned=1`,
		`SELECT count(*) FROM evaluation_offer eo JOIN offered o USING(run_id,request_id,candidate_id) LEFT JOIN attempts a USING(run_id,request_id,candidate_id) LEFT JOIN current_attempt c ON c.attempt_id=a.attempt_id LEFT JOIN caller_binding b ON b.attempt_id=a.attempt_id
WHERE a.attempt_id IS NOT NULL AND (c.attempt_id IS NULL OR b.attempt_id IS NULL OR eo.comparison_hash!=a.comparison_hash OR eo.authority!=c.authority OR eo.job_budget_us!=c.job_budget_us OR eo.caller_cutoff_us!=b.cutoff_us)`,
		`SELECT count(*) FROM caller_observation co JOIN caller_binding b USING(attempt_id) JOIN current_attempt c USING(attempt_id) LEFT JOIN terminal_intent t USING(attempt_id) LEFT JOIN evidence e USING(attempt_id)
WHERE (co.observation IN ('accepted_authorized','accepted_reference_only','no_conclusion') AND
 (t.attempt_id IS NULL OR t.abandoned=1 OR co.result_id!=t.decision_id OR co.caller_elapsed_us>=b.cutoff_us))
 OR (co.observation IN ('accepted_authorized','accepted_reference_only') AND (e.attempt_id IS NULL OR t.status!='MISMATCH_CONFIRMED' OR co.producer_ready_us>=c.cutoff_us OR co.producer_ready_us<e.validated_us))
 OR (co.observation='accepted_authorized' AND c.authority!='exact_reference') OR (co.observation='accepted_reference_only' AND c.authority!='reference_only')
 OR (co.observation='no_conclusion' AND t.status!='NO_CONCLUSION') OR (co.observation='late' AND (co.caller_elapsed_us IS NULL OR co.caller_elapsed_us<b.cutoff_us))`,
		`SELECT count(*) FROM offer_observation ob JOIN evaluation_offer eo USING(run_id,request_id) JOIN offered o USING(run_id,request_id,candidate_id) JOIN evaluated_run r USING(run_id) JOIN runs USING(run_id)
LEFT JOIN attempts a USING(run_id,request_id,candidate_id) LEFT JOIN current_attempt c ON c.attempt_id=a.attempt_id
LEFT JOIN terminal_intent t ON t.attempt_id=a.attempt_id LEFT JOIN evidence e ON e.attempt_id=a.attempt_id LEFT JOIN delivery d ON d.attempt_id=a.attempt_id LEFT JOIN caller_observation co ON co.attempt_id=a.attempt_id
WHERE r.batch_wall_us IS NULL OR (ob.admitted_us IS NULL)!=(a.attempt_id IS NULL)
OR (a.attempt_id IS NOT NULL AND (ob.job_deadline_us IS NULL OR ob.job_deadline_us!=c.cutoff_us))
OR ob.admitted_us>r.batch_wall_us OR ob.started_us>r.batch_wall_us OR o.release_us+ob.ready_us>r.batch_wall_us OR co.caller_elapsed_us>r.batch_wall_us
OR (ob.producer_status IN ('MISMATCH_CONFIRMED','NO_CONCLUSION') AND (t.attempt_id IS NULL OR ob.producer_status!=t.status OR t.abandoned=1))
OR (ob.producer_status='MISMATCH_CONFIRMED' AND (e.attempt_id IS NULL OR ob.ready_us<e.validated_us))
OR (ob.handoff='complete' AND (d.attempt_id IS NULL OR d.observation!='complete')) OR (d.observation='complete' AND ob.handoff!='complete')
OR (co.observation IN ('accepted_authorized','accepted_reference_only') AND (ob.producer_status!='MISMATCH_CONFIRMED' OR ob.ready_us IS NULL OR ob.ready_us!=co.producer_ready_us))`,
		`SELECT count(*) FROM evaluated_run r WHERE
		(r.offers_hash IS NULL AND (r.batch_wall_us IS NOT NULL OR EXISTS(SELECT 1 FROM sample_case s WHERE s.run_id=r.run_id AND s.screen IS NOT NULL) OR EXISTS(SELECT 1 FROM evaluation_offer e WHERE e.run_id=r.run_id)))
		OR (r.offers_hash IS NOT NULL AND (EXISTS(SELECT 1 FROM sample_case s WHERE s.run_id=r.run_id AND s.screen IS NULL)
		OR (SELECT count(*) FROM sample_case s WHERE s.run_id=r.run_id AND s.screen='eligible')!=(SELECT count(*) FROM evaluation_offer e WHERE e.run_id=r.run_id)
		OR (SELECT count(*) FROM offered o WHERE o.run_id=r.run_id)!=(SELECT count(*) FROM evaluation_offer e WHERE e.run_id=r.run_id)
		OR EXISTS(SELECT 1 FROM evaluation_offer e JOIN sample_case s USING(run_id,candidate_id) WHERE e.run_id=r.run_id AND s.screen!='eligible')))
		OR (r.batch_wall_us IS NOT NULL AND (SELECT count(*) FROM evaluation_offer e WHERE e.run_id=r.run_id)!=(SELECT count(*) FROM offer_observation ob WHERE ob.run_id=r.run_id))`,
	}
	for i, q := range crossChecks {
		var n int
		if err := s.conn.QueryRowContext(ctx, q).Scan(&n); err != nil {
			return err
		}
		if n != 0 {
			return fmt.Errorf("startup operational inconsistency check %d (%d rows)", i, n)
		}
	}
	rows, err := s.conn.QueryContext(ctx, "SELECT attempt_id FROM current_attempt ORDER BY attempt_id LIMIT ?", currentInventoryMax+1)
	if err != nil {
		return err
	}
	var attempts []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		attempts = append(attempts, id)
	}
	err = errors.Join(rows.Err(), rows.Close())
	if err != nil {
		return err
	}
	if len(attempts) > currentInventoryMax {
		return errors.New("startup attempt inventory exceeds bound")
	}
	if err := s.checkEvaluationIdentities(ctx); err != nil {
		return err
	}
	if len(attempts) == 0 {
		return nil
	}
	v, err := wire.NewBundledValidator()
	if err != nil {
		return err
	}
	for _, aid := range attempts {
		st, err := readState(ctx, s.conn, aid)
		if err != nil {
			return err
		}
		if st.Evidence != nil {
			e := st.Evidence
			id, err := wire.EvidenceIdentity(e.Attempt, e.Comparison, e.Capability, e.Witness.Digest, e.Replay.Digest)
			if err != nil || id != e.ID || e.Witness.Bytes < 1 || e.Witness.Bytes > wire.MaxRecordBytes || e.Replay.Bytes < 1 || e.Replay.Bytes > wire.MaxRecordBytes {
				return errors.New("current evidence identity inconsistent")
			}
		}
		if st.Intent == nil {
			continue
		} // includes evidence-only, unresolved or not-yet-terminal
		if err := checkCurrentIntent(v, st); err != nil {
			return fmt.Errorf("startup current intent %s: %w", aid, err)
		}
	}
	return nil
}

// For structural reconstruction only, add validated elapsed as a surrogate
// ready field needed by the frozen result schema. This transient record is
// neither returned to a caller nor used as an observed ready or ACK. Verify
// exact original body and identity, then discard it.
func checkCurrentIntent(v *wire.Validator, st Recovery) error {
	var body map[string]json.RawMessage
	in := st.Intent
	if err := json.Unmarshal([]byte(in.Body), &body); err != nil {
		return err
	}
	if body == nil || body["result_id"] != nil || body["ready_us"] != nil {
		return errors.New("invalid immutable intent body")
	}
	id, err := json.Marshal(in.DecisionID)
	if err != nil {
		return err
	}
	body["result_id"] = id
	capability := ""
	if in.Status == "MISMATCH_CONFIRMED" {
		if st.Evidence == nil {
			return errors.New("missing current intent evidence")
		}
		ready, err := json.Marshal(st.Evidence.ValidatedUS)
		if err != nil {
			return err
		}
		body["ready_us"] = ready
		capability = st.Evidence.Capability
	} else if body["replay_us"] != nil {
		return errors.New("unexpected negative result replay timing")
	}
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	record, err := v.Validate("result", data)
	if err != nil {
		return err
	}
	observed, err := wire.InspectResult(record, resultBinding(*st.Current, capability))
	if err != nil {
		return err
	}
	canonical, err := wire.DecisionBody(record)
	if err != nil {
		return err
	}
	if canonical != in.Body || observed.DecisionID != in.DecisionID || observed.Status != in.Status || observed.Reason != in.Reason {
		return errors.New("canonical current intent mismatch")
	}
	if observed.HasReadiness {
		witness, _ := record.Root().Field("witness")
		size, _ := witness.Field("bytes")
		n, ok := size.Uint()
		if !ok || int64(n) != st.Evidence.Witness.Bytes || observed.EvidenceID != st.Evidence.ID || observed.WitnessSHA256 != st.Evidence.Witness.Digest {
			return errors.New("current intent evidence mismatch")
		}
	}
	return nil
}

// Read back exact sample/offer/bank projections from SQL (not stored hashes
// alone). No screening outside the original sets. This does not establish
// actual corpus provenance or bank lookup authority.
func (s *Store) checkEvaluationIdentities(ctx context.Context) error {
	type savedRun struct {
		id, rule, sampleHash, bankHash, bankMode string
		offersHash                               sql.NullString
		wall                                     sql.NullInt64
		capUS                                    int64
	}
	rows, err := s.conn.QueryContext(ctx, `SELECT run_id,sampling_rule,sample_hash,bank_hash,bank_mode,offers_hash,budget_us,batch_wall_us FROM evaluated_run JOIN runs USING(run_id) ORDER BY run_id LIMIT ?`, currentInventoryMax+1)
	if err != nil {
		return err
	}
	var runs []savedRun
	for rows.Next() {
		var r savedRun
		if err := rows.Scan(&r.id, &r.rule, &r.sampleHash, &r.bankHash, &r.bankMode, &r.offersHash, &r.capUS, &r.wall); err != nil {
			rows.Close()
			return err
		}
		runs = append(runs, r)
	}
	err = errors.Join(rows.Err(), rows.Close())
	if err != nil {
		return err
	}
	if len(runs) > currentInventoryMax {
		return errors.New("startup evaluation run inventory exceeds bound")
	}
	for _, r := range runs {
		rows, err := s.conn.QueryContext(ctx, "SELECT candidate_id,family,provenance,independent_label,source_record,ordinal FROM sample_case WHERE run_id=? ORDER BY ordinal", r.id)
		if err != nil {
			return err
		}
		var sample []SampleCase
		for rows.Next() {
			var c SampleCase
			var ordinal int
			if err := rows.Scan(&c.Candidate, &c.Family, &c.Provenance, &c.Label, &c.SourceRecord, &ordinal); err != nil {
				rows.Close()
				return err
			}
			if ordinal != len(sample) {
				rows.Close()
				return errors.New("sample ordinal gap")
			}
			sample = append(sample, c)
		}
		err = errors.Join(rows.Err(), rows.Close())
		if err != nil {
			return err
		}
		if len(sample) < 1 || len(sample) > 128 {
			return errors.New("invalid sample inventory")
		}
		if h, err := sampleHash(r.rule, sample); err != nil || h != r.sampleHash {
			return errors.New("startup sample hash discrepancy")
		}
		rows, err = s.conn.QueryContext(ctx, "SELECT sequence_hash,input_signature,provenance,partition FROM bank_member WHERE run_id=? ORDER BY sequence_hash LIMIT 129", r.id)
		if err != nil {
			return err
		}
		var bank []BankMember
		for rows.Next() {
			var b BankMember
			if err := rows.Scan(&b.Sequence, &b.Signature, &b.Provenance, &b.Partition); err != nil {
				rows.Close()
				return err
			}
			bank = append(bank, b)
		}
		err = errors.Join(rows.Err(), rows.Close())
		if err != nil {
			return err
		}
		if len(bank) > 128 || r.bankMode == "disabled" && len(bank) != 0 {
			return errors.New("invalid bank inventory")
		}
		if h, err := bankHash(r.bankMode, bank); err != nil || h != r.bankHash {
			return errors.New("startup bank hash discrepancy")
		}
		if !r.offersHash.Valid {
			continue
		}
		rows, err = s.conn.QueryContext(ctx, `SELECT o.candidate_id,o.request_id,o.release_us FROM offered o JOIN sample_case s USING(run_id,candidate_id) WHERE o.run_id=? ORDER BY s.ordinal LIMIT 129`, r.id)
		if err != nil {
			return err
		}
		offers := make([]offerIdentity, 0)
		var previous int64
		for rows.Next() {
			var o offerIdentity
			if err := rows.Scan(&o.Candidate, &o.Request, &o.ReleaseUS); err != nil {
				rows.Close()
				return err
			}
			if o.ReleaseUS < previous {
				rows.Close()
				return errors.New("startup offer order changed")
			}
			previous = o.ReleaseUS
			offers = append(offers, o)
		}
		err = errors.Join(rows.Err(), rows.Close())
		if err != nil {
			return err
		}
		if len(offers) > 128 {
			return errors.New("startup offer inventory bound")
		}
		if h, err := offerHash(r.sampleHash, r.capUS, offers); err != nil || h != r.offersHash.String {
			return errors.New("startup offers hash discrepancy")
		}
		if r.wall.Valid && len(offers) > 0 {
			p := make([]core.Offer, len(offers))
			for i, o := range offers {
				p[i] = core.Offer{RequestID: o.Request, CandidateID: o.Candidate, Release: core.Micros(o.ReleaseUS)}
			}
			plan, err := core.NewOfferPlan(core.Micros(r.capUS), p)
			if err != nil {
				return err
			}
			obs, err := s.readFinalizedObservations(ctx, r.id)
			if err != nil {
				return err
			}
			if _, err := plan.Reconcile(obs); err != nil {
				return fmt.Errorf("startup finalized offers: %w", err)
			}
		}
	}
	return nil
}

func (s *Store) readFinalizedObservations(ctx context.Context, run string) ([]core.OfferObservation, error) {
	rows, err := s.conn.QueryContext(ctx, `SELECT o.request_id,o.candidate_id,ob.disposition,ob.admitted_us,ob.started_us,ob.job_deadline_us,ob.ready_us,ob.producer_status,ob.handoff FROM evaluation_offer o JOIN offer_observation ob USING(run_id,request_id) WHERE o.run_id=? LIMIT 129`, run)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var obs []core.OfferObservation
	for rows.Next() {
		var ob core.OfferObservation
		var admit, start, deadline, ready sql.NullInt64
		if err := rows.Scan(&ob.RequestID, &ob.CandidateID, &ob.Disposition, &admit, &start, &deadline, &ready, &ob.ProducerStatus, &ob.Handoff); err != nil {
			return nil, err
		}
		asMicros := func(x sql.NullInt64) *core.Micros {
			if !x.Valid {
				return nil
			}
			m := core.Micros(x.Int64)
			return &m
		}
		ob.Admitted, ob.Started, ob.JobDeadline, ob.Ready = asMicros(admit), asMicros(start), asMicros(deadline), asMicros(ready)
		obs = append(obs, ob)
	}
	if len(obs) > 128 {
		return nil, errors.New("startup observation inventory bound")
	}
	return obs, rows.Err()
}
