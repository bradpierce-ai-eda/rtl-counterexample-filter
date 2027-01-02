package wire

import "github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"

// OfferRecord retains the exact request byte identity and lexical relative
// path from the immutable admitted batch. An independent native owner must
// verify actual path/handle closure before supplying those bytes.
type OfferRecord struct {
	core.Offer
	RequestPath, RequestSHA string
}

// Batch holds the original run cap/release clock facts and complete offered
// population independent of admission or order of later arrivals.
type Batch struct {
	runID string
	plan  *core.OfferPlan
	byID  map[string]OfferRecord
	rows  []OfferRecord
	capUS core.Micros
}

// CheckBatch consumes a strict record against independent run authority.
// The caller owns byte/manifest custody and actual offer-release timestamps.
func CheckBatch(record Record, expectedRun string) (*Batch, error) {
	root, err := object(record, "batch")
	if err != nil {
		return nil, err
	}
	if expectedRun == "" || root["run_id"] != expectedRun {
		return nil, ErrCurrentBinding
	}
	rows := objects(root, "offers", func(m map[string]any) OfferRecord {
		return OfferRecord{
			Offer:       core.Offer{RequestID: str(m, "request_id"), CandidateID: str(m, "candidate_id"), Release: core.Micros(num(m, "release_us"))},
			RequestPath: str(m, "request_path"), RequestSHA: str(m, "request_sha256"),
		}
	})
	offers := make([]core.Offer, len(rows))
	byID := make(map[string]OfferRecord, len(rows))
	for i, row := range rows {
		offers[i] = row.Offer
		byID[row.RequestID] = row
	}
	plan, err := core.NewOfferPlan(core.Micros(num(root, "run_cap_us")), offers)
	if err != nil {
		return nil, err
	}
	return &Batch{runID: expectedRun, plan: plan, byID: byID, rows: rows, capUS: core.Micros(num(root, "run_cap_us"))}, nil
}

func (b *Batch) Offer(requestID string) (OfferRecord, bool) {
	o, ok := b.byID[requestID]
	return o, ok
}

// CheckOfferedRequest verifies exact declared byte identity and current
// independently admitted request, not one selected anew at dequeue time.
// Deadline remains absolute in the original producer run clock.
func (b *Batch) CheckOfferedRequest(v *Validator, raw []byte, binding RequestBinding) (*core.CheckedRequest, core.Micros, error) {
	_, req, deadline, err := b.checkOfferedRecord(v, raw, binding)
	return req, deadline, err
}

// Preserve the exact checked owned structural request for subsequent
// outbound worker construction; no repeated lexical decode at dequeue.
func (b *Batch) checkOfferedRecord(v *Validator, raw []byte, binding RequestBinding) (Record, *core.CheckedRequest, core.Micros, error) {
	o, found := b.byID[binding.Identity.RequestID]
	if !found || o.CandidateID != binding.Identity.CandidateID || b.runID != binding.Identity.RunID ||
		len(raw) > MaxRecordBytes || byteDigest(raw) != o.RequestSHA {
		return Record{}, nil, 0, ErrCurrentBinding
	}
	r, err := v.Validate("request", raw)
	if err != nil {
		return Record{}, nil, 0, err
	}
	req, err := CheckCurrentRequest(r, binding)
	if err != nil {
		return Record{}, nil, 0, err
	}
	deadline := b.plan.Deadline(o.RequestID, core.Micros(binding.Budget.DeadlineMS*1000))
	return r, req, deadline, nil
}

func (b *Batch) Reconcile(rows []core.OfferObservation) (core.OfferSummary, error) {
	return b.plan.Reconcile(rows)
}
