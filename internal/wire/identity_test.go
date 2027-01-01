package wire

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func checkIdentity(t *testing.T, label, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %s, want %s", label, got, want)
	}
}
func stringVector(vectors map[string]json.RawMessage, key string) string {
	return strings.Trim(string(vectors[key]), "\"")
}
func checkedRecord(t *testing.T, v *Validator, kind string, raw []byte) Record {
	t.Helper()
	record, err := v.Validate(kind, raw)
	if err != nil {
		t.Fatalf("%s: %v", kind, err)
	}
	return record
}
func mustIdentity(t *testing.T, label string, got string, err error) string {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", label, err)
	}
	return got
}
func TestBundledAndProjectedIdentities(t *testing.T) {
	schema, examples, vectors := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	if byteDigest(schema) != SchemaSHA256 {
		t.Fatal("changed schema")
	}
	request := checkedRecord(t, v, "request", examples.Accept[0])
	before, _ := request.JSON()
	ids, err := RequestIdentity(request)
	if err != nil {
		t.Fatal(err)
	}
	checkIdentity(t, "reference", ids.ReferenceContext, stringVector(vectors, "context_hash"))
	checkIdentity(t, "comparison", ids.Comparison, stringVector(vectors, "comparison_hash"))
	checkIdentity(t, "attempt", ids.Attempt, stringVector(vectors, "attempt_id"))
	// Review IDs are independently frozen in the synthetic witness.
	witness := checkedRecord(t, v, "witness", examples.Accept[4])
	replay, _ := witness.Root().Field("replay")
	refHash, _ := replay.Field("reference_review_hash")
	refWant, _ := refHash.String()
	candHash, _ := replay.Field("candidate_review_hash")
	candWant, _ := candHash.String()
	checkIdentity(t, "ref review", ids.ReferenceReview, refWant)
	checkIdentity(t, "candidate review", ids.CandidateReview, candWant)
	prefix, err := WitnessPrefixIdentity(witness)
	checkIdentity(t, "prefix", mustIdentity(t, "prefix", prefix, err), stringVector(vectors, "prefix_hash"))
	hello := checkedRecord(t, v, "worker", examples.Accept[12])
	capability, err := HelloCapabilityIdentity(hello)
	checkIdentity(t, "capability", mustIdentity(t, "capability", capability, err), stringVector(vectors, "capability_hash"))
	prep := checkedRecord(t, v, "prep_descriptor", examples.Accept[9])
	prepKey, err := PreparationIdentity(prep)
	checkIdentity(t, "prep", mustIdentity(t, "prep", prepKey, err), stringVector(vectors, "prep_key"))
	var artifact struct {
		Hash string `json:"sha256"`
	}
	if err := json.Unmarshal(vectors["witness_bytes"], &artifact); err != nil {
		t.Fatal(err)
	}
	witnessSHA := artifact.Hash
	if err := json.Unmarshal(vectors["replay_bytes"], &artifact); err != nil {
		t.Fatal(err)
	}
	evidence, err := EvidenceIdentity(ids.Attempt, ids.Comparison, capability, witnessSHA, artifact.Hash)
	checkIdentity(t, "evidence", mustIdentity(t, "evidence", evidence, err), stringVector(vectors, "evidence_id"))
	for _, i := range []int{6, 7, 8} {
		r := checkedRecord(t, v, "result", examples.Accept[i])
		want, _ := r.Root().Field("result_id")
		wantID, _ := want.String()
		got, err := DecisionIdentity(r)
		checkIdentity(t, "decision", mustIdentity(t, "decision", got, err), wantID)
	}
	after, _ := request.JSON()
	if string(before) != string(after) {
		t.Fatal("identity projection modified owned request")
	}
	// Check actual compiled bundle via all unchanged structural examples.
	for _, raw := range examples.Accept {
		checkedRecord(t, v, kindOf(t, raw), raw)
	}
}

func mutateRecord(t *testing.T, v *Validator, kind string, raw []byte, change func(map[string]any)) Record {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	change(doc)
	modified, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return checkedRecord(t, v, kind, modified)
}

func TestIdentityOrderAndDependencies(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	raw := examples.Accept[1]
	original := checkedRecord(t, v, "request", raw)
	base, err := RequestIdentity(original)
	if err != nil {
		t.Fatal(err)
	}
	reordered := mutateRecord(t, v, "request", raw, func(root map[string]any) {
		cmp := root["comparison"].(map[string]any)
		slices.Reverse(cmp["ports"].([]any))
		review := root["reference_review"].(map[string]any)
		slices.Reverse(review["signals"].([]any))
		for _, s := range review["signals"].([]any) {
			if ds, ok := s.(map[string]any)["deps"].([]any); ok {
				slices.Reverse(ds)
			}
		}
	})
	got, err := RequestIdentity(reordered)
	if err != nil || got != base {
		t.Fatalf("explicit set order changed: %v", err)
	}
	changedRun := mutateRecord(t, v, "request", raw, func(root map[string]any) { root["run_id"] = "different" })
	changed, err := RequestIdentity(changedRun)
	if err != nil || changed.Comparison != base.Comparison || changed.Attempt == base.Attempt || changed.ReferenceContext != base.ReferenceContext {
		t.Fatal("attempt transport identity separation failed")
	}
	changedCandidate := mutateRecord(t, v, "request", raw, func(root map[string]any) {
		cmp := root["comparison"].(map[string]any)
		file := cmp["candidate"].(map[string]any)["files"].([]any)[0].(map[string]any)
		file["sha256"] = strings.Repeat("0", 64)
	})
	changed, err = RequestIdentity(changedCandidate)
	if err != nil || changed.Comparison == base.Comparison || changed.ReferenceContext != base.ReferenceContext || changed.CandidateContext == base.CandidateContext {
		t.Fatalf("candidate-only identity dependency failed: %v", err)
	}
	// Duplicate logical port with a different source mapping may still be
	// schema-valid but cannot enter normalization as a set.
	duplicate := mutateRecord(t, v, "request", raw, func(root map[string]any) {
		ports := root["comparison"].(map[string]any)["ports"].([]any)
		ports[1].(map[string]any)["name"] = ports[0].(map[string]any)["name"]
	})
	if _, err := RequestIdentity(duplicate); err == nil {
		t.Fatal("duplicate logical port normalized")
	}
}

func TestResultCurrentBindingAndProducerTiming(t *testing.T) {
	_, examples, vectors := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	expect := ResultBinding{
		RunID: "example_T2", RequestID: "T2_request", CandidateID: "T2_candidate",
		AttemptID: stringVector(vectors, "attempt_id"), ComparisonHash: stringVector(vectors, "comparison_hash"),
		Authority: "exact_reference", CapabilityHash: stringVector(vectors, "capability_hash"), DeadlineUS: 30000000,
	}
	good := checkedRecord(t, v, "result", examples.Accept[6])
	out, err := InspectResult(good, expect)
	if err != nil || out.Status != "MISMATCH_CONFIRMED" || !out.HasReadiness || out.ReadyUS != 3000 || out.ReplayUS != 1000 {
		t.Fatalf("current fixture: %+v %v", out, err)
	}
	nc := checkedRecord(t, v, "result", examples.Accept[8])
	out, err = InspectResult(nc, expect)
	if err != nil || out.Status != "NO_CONCLUSION" || out.Reason != "bounded_no_bug" || out.HasReadiness {
		t.Fatalf("no conclusion: %+v %v", out, err)
	}
	catalogRaw, err := os.ReadFile("../../docs/examples-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct {
		Reject []struct {
			Case  string          `json:"case"`
			Value json.RawMessage `json:"value"`
		} `json:"domain_or_caller_reject"`
	}
	if err := json.Unmarshal(catalogRaw, &catalog); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, fixture := range catalog.Reject {
		switch fixture.Case {
		case "ready_at_cutoff", "wrong_run", "tampered_identity", "reference_only_cannot_spec_reject":
			n++
			t.Run(fixture.Case, func(t *testing.T) {
				r := checkedRecord(t, v, "result", fixture.Value)
				if _, err := InspectResult(r, expect); err == nil {
					t.Fatal("invalid current frame accepted")
				}
			})
		}
	}
	if n != 4 {
		t.Fatalf("missing retained result fixture: %d", n)
	}
	for _, change := range []func(*ResultBinding){
		func(b *ResultBinding) { b.RunID = "new" }, func(b *ResultBinding) { b.CapabilityHash = strings.Repeat("a", 64) },
		func(b *ResultBinding) { b.DeadlineUS-- }, func(b *ResultBinding) { b.Authority = "reference_only" },
	} {
		b := expect
		change(&b)
		if _, err := InspectResult(good, b); err == nil {
			t.Fatal("wrong prebound invocation accepted")
		}
	}
}

func TestFrozenExportProjectionAndCallerCutoff(t *testing.T) {
	_, examples, vectors := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	record := checkedRecord(t, v, "export", examples.Accept[20])
	projected, err := InspectExport(record)
	if err != nil {
		t.Fatal(err)
	}
	checkIdentity(t, "sample", projected.SampleHash, stringVector(vectors, "sample_hash"))
	checkIdentity(t, "offers", projected.OffersHash, stringVector(vectors, "offers_hash"))
	checkIdentity(t, "bank", projected.BankSnapshot, stringVector(vectors, "bank_snapshot"))
	// Literal independent expected_sample oracle in the frozen catalog.
	if projected.Sampled != 100 || projected.Eligible != 20 || projected.Noneligible != 80 ||
		projected.Unsupported != 30 || projected.Unknown != 25 || projected.RightsMissing != 15 || projected.Unreviewed != 10 ||
		projected.AcceptedAuthorized != 8 || projected.NotStarted != 2 || projected.ProducerConfirmed != 8 ||
		projected.ProducerNoConclusion != 10 || projected.InspectionTotalUS != 14950 || projected.BatchWallUS != 37000 {
		t.Fatalf("synthetic population did not reconcile: %+v", projected)
	}
	catalogRaw, err := os.ReadFile("../../docs/examples-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct {
		Reject []struct {
			Case  string          `json:"case"`
			Value json.RawMessage `json:"value"`
		} `json:"domain_or_caller_reject"`
	}
	if err := json.Unmarshal(catalogRaw, &catalog); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, fixture := range catalog.Reject {
		switch fixture.Case {
		case "caller_late", "duplicate_screen_row":
			n++
			t.Run(fixture.Case, func(t *testing.T) {
				r := checkedRecord(t, v, "export", fixture.Value)
				if _, err := InspectExport(r); err == nil {
					t.Fatal("invalid export reconciled")
				}
			})
		}
	}
	if n != 2 {
		t.Fatalf("missing retained export negatives: %d", n)
	}
}

func TestInputSignatureAndBankSequenceVectors(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	// Independent hashes from the unchanged ASCII-key D0 fixtures using a
	// separately written jq -cS projection and SHA-256 (no production JCS).
	for _, tc := range []struct {
		request, witness    int
		signature, sequence string
	}{
		{0, 4, "cc0b2d8b68fc7712ce20ba1f71306e0d7a54172ebcd73599e3d21e33c870523e", "67dccc1030cd25bd1b5c819b1e8555bd1f8a3898426da1ef018abab3a19c3a6f"},
		{1, 5, "4d24c32669c4fb2a8b033af7447ca21b53fc946c82aab426a58591b9888a1e5a", "a30afcd371f7441eb37615a472eae8c0fd8a5059d6a2db1e1c6fd2a1eb6dee92"},
	} {
		ids, err := RequestIdentity(checkedRecord(t, v, "request", examples.Accept[tc.request]))
		if err != nil {
			t.Fatal(err)
		}
		checkIdentity(t, "input signature", ids.InputSignature, tc.signature)
		got, err := WitnessSequenceIdentity(checkedRecord(t, v, "witness", examples.Accept[tc.witness]), ids.InputSignature)
		checkIdentity(t, "bank sequence", mustIdentity(t, "bank sequence", got, err), tc.sequence)
	}
}
