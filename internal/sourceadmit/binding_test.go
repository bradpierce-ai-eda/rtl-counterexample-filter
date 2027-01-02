package sourceadmit

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

// Reviewed original fixtures are deliberately distinct by same-name include
// bytes. Construct the offered declaration from those independent fixture
// manifests, not from an incoming request in production.
func approvedFixture(t *testing.T) (wire.Record, Approval, map[string]string, map[string]string) {
	t.Helper()
	raw, err := os.ReadFile("../../docs/examples-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Accept []json.RawMessage `json:"structural_accept"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	var req map[string]any
	if err := json.Unmarshal(f.Accept[0], &req); err != nil {
		t.Fatal(err)
	}
	ref := map[string]string{"src/dut.sv": topText, "inc/defs.vh": "`define VAL 1'b1\n"}
	cand := map[string]string{"src/dut.sv": topText, "inc/defs.vh": "`define VAL 1'b0\n"}
	cmp := req["comparison"].(map[string]any)
	for _, s := range []struct {
		name string
		d    map[string]string
	}{{"reference", ref}, {"candidate", cand}} {
		c := cmp[s.name].(map[string]any)
		m := reviewedContext(s.d)
		files := []any{}
		for _, x := range m.Files {
			files = append(files, map[string]any{"path": x.Path, "bytes": x.Bytes, "sha256": x.SHA256})
		}
		c["files"] = files
		c["units"] = m.Units
		c["include_dirs"] = m.IncludeDirs
		c["includes"] = []any{map[string]any{"from": "src/dut.sv", "literal": "defs.vh", "resolved": "inc/defs.vh"}}
	}
	v, err := wire.NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	validate := func() wire.Record {
		b, err := json.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		r, err := v.Validate("request", b)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	ids, err := wire.RequestIdentity(validate())
	if err != nil {
		t.Fatal(err)
	}
	req["reference_review"].(map[string]any)["context_hash"] = ids.ReferenceContext
	req["candidate_review"].(map[string]any)["context_hash"] = ids.CandidateContext
	record := validate()
	ids, err = wire.RequestIdentity(record)
	if err != nil {
		t.Fatal(err)
	}
	b := wire.RequestBinding{Identity: core.RequestIdentity{
		RunID: "example_T2", RequestID: "T2_request", CandidateID: "T2_candidate", AttemptID: ids.Attempt, ComparisonHash: ids.Comparison,
		ReferenceHash: ids.ReferenceContext, CandidateHash: ids.CandidateContext, ReferenceReviewHash: ids.ReferenceReview, CandidateReviewHash: ids.CandidateReview},
		Authority: api.ExactReference, Budget: api.Budget{DeadlineMS: 30000, Depth: 1, Seed: 0}}
	ob := func(ctx, review, side string) ObserverApproval {
		// Independently fixed observer bytes, not an actual simulated observer.
		text := []byte("// " + side + " reviewed observer fixture\nmodule __rtlf_tb; endmodule\n")
		return ObserverApproval{ContextHash: ctx, ReviewHash: review, SHA256: fmt.Sprintf("%x", sha256.Sum256(text)), Bytes: text}
	}
	a := Approval{Request: b, Reference: ob(ids.ReferenceContext, ids.ReferenceReview, "reference"), Candidate: ob(ids.CandidateContext, ids.CandidateReview, "candidate")}
	return record, a, ref, cand
}

func TestIndependentObserverBinding(t *testing.T) {
	r, a, _, _ := approvedFixture(t)
	b, err := Bind(r, a)
	if err != nil {
		t.Fatal(err)
	}
	a.Reference.Bytes[0] = '!'
	if b.refObserver.Bytes[0] == '!' {
		t.Fatal("mutable approval bytes escaped")
	}
	if _, err := Bind(r, a); err == nil {
		t.Fatal("altered observer accepted")
	}
	r, a, _, _ = approvedFixture(t)
	a.Reference, a.Candidate = a.Candidate, a.Reference
	if _, err := Bind(r, a); err == nil {
		t.Fatal("swap accepted")
	}
	r, a, _, _ = approvedFixture(t)
	a.Request.Identity.CandidateReviewHash = a.Request.Identity.ReferenceReviewHash
	if _, err := Bind(r, a); err == nil {
		t.Fatal("false current review accepted")
	}
}
