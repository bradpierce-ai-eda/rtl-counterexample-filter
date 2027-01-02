package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

// BindCaller fixes the independent caller-run cutoff before an intent exists.
// Controlled evaluation registration creates this from the prebound offer.
// The database cannot verify the caller's live clock or cleanup observations.
func (s *Store) BindCaller(ctx context.Context, current CurrentAttempt, cutoffUS int64) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return s.tx(ctx, func(tx *sql.Tx) error {
		st, err := readState(ctx, tx, current.ID)
		if err != nil {
			return err
		}
		if st.Current == nil || *st.Current != current || st.Intent != nil {
			return errors.New("binding caller too late or not current")
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO caller_binding VALUES(?,?)", current.ID, cutoffUS)
		return err
	})
}

// CallerReceipt is supplied by the independently acting caller. Only matching
// checked accepted frames can produce accepted-authorized metadata. Recovered
// producer intent, ACK or completed handoff is not an independent observation.
type CallerReceipt struct {
	Observation, Cleanup, Fallback string
	ElapsedUS                      *int64 // caller-run clock, absent when not actually observed
}

func (s *Store) RecordCallerObservation(ctx context.Context, current CurrentAttempt, record wire.Record, receipt CallerReceipt) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return s.tx(ctx, func(tx *sql.Tx) error {
		var cutoff int64
		if err := tx.QueryRowContext(ctx, "SELECT cutoff_us FROM caller_binding WHERE attempt_id=?", current.ID).Scan(&cutoff); err != nil {
			return err
		}
		var closed int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM evaluated_run WHERE run_id=? AND batch_wall_us IS NOT NULL", current.Run).Scan(&closed); err != nil {
			return err
		}
		if closed != 0 {
			return errors.New("evaluation closed")
		}
		st, err := readState(ctx, tx, current.ID)
		if err != nil {
			return err
		}
		if st.Current == nil || *st.Current != current {
			return errors.New("wrong current caller binding")
		}
		if receipt.Fallback == "ran" && (receipt.Cleanup != "complete" || receipt.ElapsedUS == nil || *receipt.ElapsedUS >= cutoff) {
			return errors.New("unsafe or late fallback claimed")
		}
		var resultID any
		var ready any
		switch receipt.Observation {
		case "accepted_authorized", "accepted_reference_only", "no_conclusion":
			if receipt.ElapsedUS == nil || *receipt.ElapsedUS < 0 || *receipt.ElapsedUS >= cutoff || st.Intent == nil || st.Abandoned {
				return errors.New("missing current timely independently observed result")
			}
			capability := ""
			if st.Evidence != nil {
				capability = st.Evidence.Capability
			}
			observation, err := wire.InspectResult(record, resultBinding(current, capability))
			if err != nil {
				return err
			}
			body, err := wire.DecisionBody(record)
			if err != nil {
				return err
			}
			if body != st.Intent.Body || observation.DecisionID != st.Intent.DecisionID || observation.Status != st.Intent.Status {
				return errors.New("caller result differs from current intent")
			}
			resultID = observation.DecisionID
			switch receipt.Observation {
			case "no_conclusion":
				if observation.Status != "NO_CONCLUSION" || observation.HasReadiness {
					return errors.New("caller no-conclusion branch mismatch")
				}
			case "accepted_authorized", "accepted_reference_only":
				if observation.Status != "MISMATCH_CONFIRMED" || st.Evidence == nil || !observation.HasReadiness || observation.ReadyUS < uint64(st.Evidence.ValidatedUS) || observation.EvidenceID != st.Evidence.ID || observation.WitnessSHA256 != st.Evidence.Witness.Digest {
					return errors.New("missing eligible current evidence")
				}
				if receipt.Observation == "accepted_authorized" && (current.Authority != "exact_reference" || receipt.Fallback == "ran") || receipt.Observation == "accepted_reference_only" && current.Authority != "reference_only" {
					return errors.New("wrong caller authority")
				}
				ready = int64(observation.ReadyUS)
			}
		case "invalid", "late", "unknown":
			if record.Kind() != "" {
				return errors.New("nonaccepting diagnostic must not imply a current result")
			}
			if receipt.Observation == "late" && (receipt.ElapsedUS == nil || *receipt.ElapsedUS < cutoff) {
				return errors.New("no observed late caller cutoff")
			}
		default:
			return errors.New("unsupported caller observation")
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO caller_observation VALUES(?,?,?,?,?,?,?)", current.ID, receipt.Observation, resultID, ready, receipt.ElapsedUS, receipt.Cleanup, receipt.Fallback)
		return err
	})
}
