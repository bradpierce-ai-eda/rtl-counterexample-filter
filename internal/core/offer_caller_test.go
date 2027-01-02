package core

import (
	"fmt"
	"slices"
	"testing"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

func micros(v Micros) *Micros { return &v }

// The retained AR fixture uses a fixed 100 offers at 1ms release offsets,
// with an earlier 30ms run cap. Queue read/decode/admission cannot affect the
// absolute original deadline, and every offer (including the 70 unreleased)
// must have a measured disposition, not just observed result frames.
func TestFixedARPopulationAndEarlierRunCutoff(t *testing.T) {
	offers := make([]Offer, 100)
	for i := range offers {
		offers[i] = Offer{RequestID: fmt.Sprintf("r%03d", i), CandidateID: fmt.Sprintf("c%03d", i), Release: Micros(i) * 1000}
	}
	p, err := NewOfferPlan(30000, offers)
	if err != nil {
		t.Fatal(err)
	}
	for i, o := range offers {
		var want Micros
		if i < 30 {
			want = 30000
		}
		if got := p.Deadline(o.RequestID, 30000000); got != want {
			t.Fatalf("offer %d deadline %d, want %d", i, got, want)
		}
	}
	if p.Deadline("r010", 5000) != 15000 || p.Deadline("r010", 0) != 0 || p.Deadline("missing", 1) != 0 {
		t.Fatal("offer deadline meaning")
	}
	rows := make([]OfferObservation, 100)
	for i, o := range offers {
		row := OfferObservation{RequestID: o.RequestID, CandidateID: o.CandidateID, ProducerStatus: "none", Handoff: "none"}
		switch {
		case i < 4:
			row.Disposition = Terminal
			row.Admitted = micros(o.Release + 1)
			row.Started = micros(o.Release + 2)
			row.JobDeadline = micros(30000 - o.Release)
			row.Ready = micros(5)
			row.ProducerStatus = "MISMATCH_CONFIRMED"
			row.Handoff = "complete"
		case i < 8:
			row.Disposition = Terminal
			row.Admitted = micros(o.Release + 1)
			row.Started = micros(o.Release + 2)
			row.JobDeadline = micros(30000 - o.Release)
			row.ProducerStatus = "NO_CONCLUSION"
			row.Handoff = "complete"
		case i < 10:
			row.Disposition = Unresolved
			row.ProducerStatus = "unknown"
			row.Handoff = "unknown"
		case i < 15:
			row.Disposition = NotStarted
			row.Admitted = micros(o.Release + 1)
		case i < 20:
			row.Disposition = IngressInvalid
		case i < 30:
			row.Disposition = NotAdmitted
		default:
			row.Disposition = Unreleased
		}
		rows[i] = row
	}
	want := map[OfferDisposition]int{Terminal: 8, Unresolved: 2, NotStarted: 5, IngressInvalid: 5, NotAdmitted: 10, Unreleased: 70}
	for _, arm := range []string{"eager", "pull"} {
		t.Run(arm, func(t *testing.T) {
			ordered := slices.Clone(rows)
			if arm == "pull" {
				slices.Reverse(ordered)
			} // returned row order need not match release order
			summary, err := p.Reconcile(ordered)
			if err != nil {
				t.Fatal(err)
			}
			if summary.Offered != 100 || summary.DeliveredEligible != 4 {
				t.Fatalf("wrong denominator/count %+v", summary)
			}
			for k, v := range want {
				if summary.Dispositions[k] != v {
					t.Fatalf("disposition %s got %d, want %d", k, summary.Dispositions[k], v)
				}
			}
		})
	}
	for _, tc := range []struct {
		name   string
		change func(*[]OfferObservation)
	}{
		{"duplicate/missing", func(r *[]OfferObservation) { (*r)[99] = (*r)[0] }},
		{"short result population", func(r *[]OfferObservation) { *r = (*r)[:30] }},
		{"wrong candidate", func(r *[]OfferObservation) { (*r)[0].CandidateID = "c999" }},
		{"admit before release", func(r *[]OfferObservation) { (*r)[2].Admitted = micros(1999) }},
		{"start at cutoff", func(r *[]OfferObservation) { (*r)[2].Started = micros(30000) }},
		{"admitted not started with missing admission", func(r *[]OfferObservation) { (*r)[10].Admitted = nil }},
		{"unadmitted with start", func(r *[]OfferObservation) { (*r)[20].Started = micros(20000) }},
		{"late ready at cutoff", func(r *[]OfferObservation) { (*r)[2].Ready = micros(28000) }},
		{"extended deadline", func(r *[]OfferObservation) { (*r)[2].JobDeadline = micros(28001) }},
		{"unknown delivery counted as complete", func(r *[]OfferObservation) { (*r)[8].Handoff = "complete" }},
		{"unexpected status", func(r *[]OfferObservation) { (*r)[8].ProducerStatus = "guessed" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rr := slices.Clone(rows)
			tc.change(&rr)
			if _, err := p.Reconcile(rr); err == nil {
				t.Fatal("corrupt offer accounting accepted")
			}
		})
	}
	for _, tc := range []struct {
		name   string
		change func([]Offer)
	}{
		{"duplicate candidate", func(o []Offer) { o[1].CandidateID = o[0].CandidateID }},
		{"duplicate request", func(o []Offer) { o[1].RequestID = o[0].RequestID }},
		{"decreasing releases", func(o []Offer) { o[2].Release = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oo := slices.Clone(offers)
			tc.change(oo)
			if _, err := NewOfferPlan(30000, oo); err == nil {
				t.Fatal("bad manifest admitted")
			}
		})
	}
	offers[0].Release = 29999
	offers[0].RequestID = "mutated"
	if p.Deadline("r000", 1000) != 1000 {
		t.Fatal("mutable input altered stored manifest")
	}
}

// Field projection from retained result literals only. The independent
// canonicalization is tested in wire; these L1 fixtures exercise caller policy
// with the original expected decision ID, never a worker-provided current hash.
func decodedFixture(v obj) DecodedResult {
	out := DecodedResult{RunID: str(v, "run_id"), RequestID: str(v, "request_id"), CandidateID: str(v, "candidate_id"), AttemptID: str(v, "attempt_id"), ComparisonHash: str(v, "comparison_hash"), ResultID: str(v, "result_id"), Authority: api.Authority(str(v, "authority")), Status: str(v, "status"), Deadline: Micros(num(v, "deadline_us"))}
	if _, ok := v["ready_us"]; ok {
		out.Ready = micros(Micros(num(v, "ready_us")))
	}
	if _, ok := v["replay_us"]; ok {
		out.ReplayElapsed = micros(Micros(num(v, "replay_us")))
	}
	if val, ok := v["reason"]; ok {
		out.Reason = val.(string)
	}
	if val, ok := v["evidence_id"]; ok {
		out.EvidenceID = val.(string)
	}
	if val, ok := v["capability_hash"]; ok {
		out.CapabilityHash = val.(string)
	}
	if val, ok := v["witness"]; ok {
		x := val.(obj)
		out.WitnessKind = str(x, "kind")
		out.WitnessHash = str(x, "sha256")
		out.WitnessBytes = uint64(num(x, "bytes"))
	}
	return out
}

func TestTypedCallerCurrentAuthorityAndSingleDecision(t *testing.T) {
	catalog, neg := fixtures(t)
	frame := decodedFixture(catalog[6].(obj))
	binding := CallerBinding{RequestIdentity: requestIdentityFromFixture(catalog[4].(obj)), Authority: api.ExactReference, CapabilityHash: str(catalog[2].(obj), "capability_hash"), ProducerDeadline: 30000000, CallerCutoff: 30000}
	id := str(catalog[6].(obj), "result_id")
	if d, o := pending.acceptDecodedResult(frame, id, binding, 29999); d != rejectCurrent || o != callerAuthorized {
		t.Fatalf("valid authorized fixture not accepted %v %v", d, o)
	}
	for _, name := range []string{"ready_at_cutoff", "wrong_run", "tampered_identity", "reference_only_cannot_spec_reject"} {
		t.Run(name, func(t *testing.T) {
			if d, _ := pending.acceptDecodedResult(decodedFixture(neg[name]), id, binding, 29999); d != pending {
				t.Fatal("retained caller-negative rejected candidate")
			}
		})
	}
	if d, o := pending.acceptDecodedResult(frame, id, binding, 30000); d != pending || o != callerLate {
		t.Fatal("late receiver accepted")
	}
	if d, o := fallback.acceptDecodedResult(frame, id, binding, 1); d != fallback || o != callerAlreadyClosed {
		t.Fatal("reversed closed fallback")
	}
	if d, o := rejectCurrent.acceptDecodedResult(frame, id, binding, 1); d != rejectCurrent || o != callerAlreadyClosed {
		t.Fatal("duplicate changed accepted decision")
	}
	if d, _ := rejectCurrent.acceptDecodedResult(DecodedResult{}, "", binding, 30000); d != rejectCurrent {
		t.Fatal("later transport failure revoked accepted decision")
	}
	// A genuine (synthetic) matching reference-only binding is different
	// from the retained tampered authority fixture; policy cannot reject.
	frame.Authority = api.ReferenceOnly
	binding.Authority = api.ReferenceOnly
	if d, o := pending.acceptDecodedResult(frame, id, binding, 29999); d != pending || o != callerReferenceOnly {
		t.Fatal("reference-only suppressed fallback")
	}
	binding.Authority = api.ExactReference
	no := decodedFixture(catalog[8].(obj))
	if d, o := pending.acceptDecodedResult(no, no.ResultID, binding, 29999); d != pending || o != callerNoConclusion {
		t.Fatal("bounded no-bug was treated as rejection")
	}
	if d := pending.finish(false, true); d != incomplete {
		t.Fatal("unknown cleanup allows fallback")
	}
	if d := pending.finish(true, true); d != fallback {
		t.Fatal("safe fallback refused")
	}
	normal := decodedFixture(catalog[6].(obj))
	normal.CapabilityHash = ""
	if d, _ := pending.acceptDecodedResult(normal, id, binding, 1); d != pending {
		t.Fatal("missing capability accepted")
	}
	normal = decodedFixture(catalog[6].(obj))
	normal.ReplayElapsed = micros(4000)
	if d, _ := pending.acceptDecodedResult(normal, id, binding, 1); d != pending {
		t.Fatal("replay completion after readiness accepted")
	}
}
