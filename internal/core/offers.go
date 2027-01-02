package core

import "fmt"

// Offer is one immutable declared release in the producer run clock. The
// request budget is established separately from validated request data, not
// inferred from the dequeue/start timestamp or from a possibly unread frame.
type Offer struct {
	RequestID, CandidateID string
	Release                Micros
}

type OfferPlan struct {
	runCap Micros
	offers []Offer
	byID   map[string]Offer
}

func NewOfferPlan(runCap Micros, offers []Offer) (*OfferPlan, error) {
	if runCap < 1 || runCap > 3600000000 || len(offers) < 1 || len(offers) > 128 {
		return nil, fmt.Errorf("invalid bounded offer plan")
	}
	byID := make(map[string]Offer, len(offers))
	candidates := make(map[string]bool, len(offers))
	for i, o := range offers {
		if !validID(o.RequestID) || !validID(o.CandidateID) || o.Release > 9007199254740991 ||
			(i != 0 && o.Release < offers[i-1].Release) || byID[o.RequestID].RequestID != "" || candidates[o.CandidateID] {
			return nil, fmt.Errorf("invalid or duplicate offer identity/order")
		}
		byID[o.RequestID] = o
		candidates[o.CandidateID] = true
	}
	// The sorted manifest order is retained including ties and unreleased IDs.
	return &OfferPlan{runCap: runCap, offers: append([]Offer(nil), offers...), byID: byID}, nil
}

// Deadline is absolute in the producer run clock. It is derived from the
// original offered release and validated request budget. A zero return means
// no dispatch interval. It never uses ingress/dequeue/admission time.
func (p *OfferPlan) Deadline(requestID string, jobBudget Micros) Micros {
	if p == nil || jobBudget == 0 || jobBudget > 30000000 {
		return 0
	}
	o, present := p.byID[requestID]
	if !present {
		return 0
	}
	return OfferDeadline(o.Release, jobBudget, p.runCap)
}

type OfferDisposition string

const (
	Unreleased     OfferDisposition = "unreleased"
	IngressInvalid OfferDisposition = "ingress_invalid"
	NotAdmitted    OfferDisposition = "not_admitted"
	NotStarted     OfferDisposition = "not_started"
	Terminal       OfferDisposition = "terminal"
	Unresolved     OfferDisposition = "unresolved"
)

// OfferObservation describes observed producer facts only, not a caller
// decision. Admission and start are optional times in producer-run clock;
// readiness/producer deadline are job-relative and are never subtracted
// against a timestamp from another clock domain. An absent fact is not zero.
type OfferObservation struct {
	RequestID, CandidateID  string
	Disposition             OfferDisposition
	Admitted, Started       *Micros
	JobDeadline, Ready      *Micros
	ProducerStatus, Handoff string
}

type OfferSummary struct {
	Offered, DeliveredEligible int
	Dispositions               map[OfferDisposition]int
}

// Reconcile checks that every declared offer has exactly one explicit
// observation including unread, unreleased and unknown delivery cases.
// Completed handoff is counted independently of later caller acceptance.
func (p *OfferPlan) Reconcile(rows []OfferObservation) (OfferSummary, error) {
	if p == nil || p.byID == nil || len(rows) != len(p.offers) {
		return OfferSummary{}, fmt.Errorf("incomplete offered population")
	}
	out := OfferSummary{Offered: len(p.offers), Dispositions: make(map[OfferDisposition]int)}
	seen := make(map[string]bool, len(rows))
	for _, row := range rows {
		o, present := p.byID[row.RequestID]
		if !present || seen[row.RequestID] || row.CandidateID != o.CandidateID {
			return OfferSummary{}, fmt.Errorf("wrong or duplicate offer observation")
		}
		seen[row.RequestID] = true
		switch row.ProducerStatus {
		case "MISMATCH_CONFIRMED", "NO_CONCLUSION", "none", "unknown":
		default:
			return OfferSummary{}, fmt.Errorf("unknown producer status")
		}
		switch row.Handoff {
		case "complete", "failed", "none", "unknown":
		default:
			return OfferSummary{}, fmt.Errorf("unknown handoff observation")
		}
		if row.Admitted != nil && (*row.Admitted < o.Release || *row.Admitted >= p.runCap) ||
			row.Started != nil && (row.Admitted == nil || *row.Started < *row.Admitted || *row.Started >= p.runCap) {
			return OfferSummary{}, fmt.Errorf("offer admission/start clock order")
		}
		switch row.Disposition {
		case Unreleased, IngressInvalid, NotAdmitted:
			if row.Admitted != nil || row.Started != nil || row.ProducerStatus != "none" || row.Handoff == "complete" {
				return OfferSummary{}, fmt.Errorf("unadmitted offer has admitted/result facts")
			}
		case NotStarted:
			if row.Admitted == nil || row.Started != nil || row.ProducerStatus != "none" || row.Handoff == "complete" {
				return OfferSummary{}, fmt.Errorf("not-started offer facts")
			}
		case Terminal:
			if row.Admitted == nil || (row.ProducerStatus != "MISMATCH_CONFIRMED" && row.ProducerStatus != "NO_CONCLUSION") {
				return OfferSummary{}, fmt.Errorf("terminal offer lacks disposition")
			}
		case Unresolved:
			// May have a committed result or possible prior delivery; retain
			// uncertainty and do not count that as completed handoff.
			if row.Handoff == "complete" {
				return OfferSummary{}, fmt.Errorf("unresolved offer asserts complete handoff")
			}
		default:
			return OfferSummary{}, fmt.Errorf("unknown offer disposition")
		}
		if row.JobDeadline != nil && (*row.JobDeadline == 0 || *row.JobDeadline > 30000000 || o.Release >= p.runCap || *row.JobDeadline > p.runCap-o.Release) {
			return OfferSummary{}, fmt.Errorf("deadline exceeds original run cutoff")
		}
		if row.JobDeadline != nil && (row.Admitted != nil && *row.Admitted >= o.Release+*row.JobDeadline || row.Started != nil && *row.Started >= o.Release+*row.JobDeadline) {
			return OfferSummary{}, fmt.Errorf("admission/start after original deadline")
		}
		if row.ProducerStatus == "MISMATCH_CONFIRMED" {
			if row.Started == nil || row.Ready == nil || row.JobDeadline == nil || !BeforeCutoff(*row.Ready, *row.JobDeadline) || *row.Ready < *row.Started-o.Release {
				return OfferSummary{}, fmt.Errorf("confirmation without eligible readiness")
			}
			if row.Disposition == Terminal && row.Handoff == "complete" {
				out.DeliveredEligible++
			}
		} else if row.Ready != nil {
			return OfferSummary{}, fmt.Errorf("readiness on non-confirmation")
		}
		out.Dispositions[row.Disposition]++
	}
	return out, nil
}
