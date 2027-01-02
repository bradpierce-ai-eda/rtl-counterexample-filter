// Package diagnosticfixture binds the assembled S1 synthetic-only workload
// against the frozen D0 catalog. It establishes no production RTL eligibility.
package diagnosticfixture

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
	"github.com/gowebpki/jcs"
)

const (
	RunID               = "s1_assembled_diagnostic"
	BudgetUS      int64 = 30_000_000
	CatalogSHA          = "275ce837193fcee83d9b51c48ddc3f8c6c4f49260cf85e5ffbfb59165a4262f5"
	CapabilitySHA       = "ac16c3e7e68d3aa90f586a9b82dca1dbeda7cb6e1a8d43f1dd8c69a75d6df7c4"
)

type Suite struct {
	Validator   *wire.Validator
	Capability  core.QualifiedCapability
	Hello       wire.Record
	Batch       *wire.Batch
	Cases       []*Case
	DeclinedRaw []byte
	ManifestSHA string
}

type Case struct {
	Request                wire.Record
	Raw                    []byte
	Binding                wire.RequestBinding
	Expected               api.ReplayObservation
	SearchBuild, ToolRunID string
	Caller                 core.CallerBinding
	validator              *wire.Validator
	checked                *core.CheckedRequest
	descriptor, prepKey    string
	model, mapping         []byte
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func obj(raw []byte) (map[string]json.RawMessage, error) {
	var out map[string]json.RawMessage
	err := json.Unmarshal(raw, &out)
	if out == nil {
		err = errors.Join(err, errors.New("diagnostic object missing"))
	}
	return out, err
}
func encode(v *wire.Validator, kind string, data any) (wire.Record, error) {
	b, e := json.Marshal(data)
	if e != nil {
		return wire.Record{}, e
	}
	return v.Validate(kind, b)
}
func recordObj(r wire.Record) (map[string]json.RawMessage, error) {
	b, e := r.JSON()
	if e != nil {
		return nil, e
	}
	return obj(b)
}
func Load(path string) (*Suite, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	data, e := io.ReadAll(io.LimitReader(f, wire.MaxRecordBytes+1))
	if e = errors.Join(e, f.Close()); e != nil || digest(data) != CatalogSHA {
		return nil, errors.New("frozen diagnostic catalog bytes changed")
	}
	var catalog struct {
		Accept []json.RawMessage `json:"structural_accept"`
	}
	if json.Unmarshal(data, &catalog) != nil || len(catalog.Accept) != 21 {
		return nil, errors.New("frozen diagnostic catalog structure")
	}
	v, e := wire.NewBundledValidator()
	if e != nil {
		return nil, e
	}
	hello, e := v.Validate("worker", catalog.Accept[12])
	if e != nil {
		return nil, e
	}
	hash, e := wire.HelloCapabilityIdentity(hello)
	if e != nil || hash != CapabilitySHA {
		return nil, errors.New("frozen capability mismatch")
	}
	cap, e := wire.TypedHelloCapability(hello)
	if e != nil || cap.HostProfile != "synthetic_only" {
		return nil, errors.New("synthetic-only capability required")
	}
	s := &Suite{Validator: v, Hello: hello, Capability: core.QualifiedCapability{Declaration: cap, Hash: hash}}
	offers := make([]map[string]any, 0, 3)
	for i, name := range []string{"T2", "T4"} {
		c, e := loadCase(v, s.Capability, catalog.Accept, i, name)
		if e != nil {
			return nil, fmt.Errorf("load %s: %w", name, e)
		}
		s.Cases = append(s.Cases, c)
		offers = append(offers, map[string]any{"request_id": c.Binding.Identity.RequestID, "candidate_id": c.Binding.Identity.CandidateID, "release_us": 0, "request_path": name + "/request.json", "request_sha256": digest(c.Raw)})
	}
	// The third offer is a structurally valid, independently rebound
	// fixture request; its exact bytes are retained even when not admitted.
	declined, e := recordObj(s.Cases[0].Request)
	if e != nil {
		return nil, e
	}
	declined["request_id"], _ = json.Marshal("diagnostic_declined")
	declined["candidate_id"], _ = json.Marshal("diagnostic_declined_candidate")
	decRec, e := encode(v, "request", declined)
	if e != nil {
		return nil, e
	}
	s.DeclinedRaw, e = decRec.JSON()
	if e != nil {
		return nil, e
	}
	offers = append(offers, map[string]any{"request_id": "diagnostic_declined", "candidate_id": "diagnostic_declined_candidate", "release_us": 0, "request_path": "declined/request.json", "request_sha256": digest(s.DeclinedRaw)})
	rec, e := encode(v, "batch", map[string]any{"kind": "batch", "schema_version": 1, "run_id": RunID, "run_cap_us": BudgetUS, "offers": offers})
	if e != nil {
		return nil, e
	}
	manifest, e := rec.JSON()
	if e != nil {
		return nil, e
	}
	s.ManifestSHA = digest(manifest)
	s.Batch, e = wire.CheckBatch(rec, RunID)
	if e != nil {
		return nil, e
	}
	return s, nil
}
func (s *Suite) Case(requestID string) *Case {
	if s != nil {
		for _, c := range s.Cases {
			if c.Binding.Identity.RequestID == requestID {
				return c
			}
		}
	}
	return nil
}

func loadCase(v *wire.Validator, cap core.QualifiedCapability, a []json.RawMessage, i int, name string) (*Case, error) {
	orig, e := v.Validate("request", a[i])
	if e != nil {
		return nil, e
	}
	original, e := wire.RequestIdentity(orig)
	if e != nil {
		return nil, e
	}
	r, e := v.Validate("replay_observation", a[i+2])
	if e != nil {
		return nil, e
	}
	expect, e := wire.TypedReplay(r)
	if e != nil {
		return nil, e
	}
	w, e := v.Validate("witness", a[i+4])
	if e != nil {
		return nil, e
	}
	prefix, e := wire.WitnessPrefixIdentity(w)
	if e != nil || prefix != expect.PrefixHash || expect.CapabilityHash != cap.Hash {
		return nil, errors.New("frozen oracle binding")
	}
	// Preserve comparison/context/review oracle exactly; rebind only the
	// independently declared shared run and derived current attempt.
	if original.Comparison != expect.ComparisonHash || original.ReferenceContext != expect.Reference.ContextHash || original.CandidateContext != expect.Candidate.ContextHash ||
		original.ReferenceReview != expect.Reference.ReviewHash || original.CandidateReview != expect.Candidate.ReviewHash || original.Attempt != expect.AttemptID {
		return nil, errors.New("frozen request/observation mismatch")
	}
	request, e := recordObj(orig)
	if e != nil {
		return nil, e
	}
	request["run_id"], _ = json.Marshal(RunID)
	rec, e := encode(v, "request", request)
	if e != nil {
		return nil, e
	}
	ids, e := wire.RequestIdentity(rec)
	if e != nil {
		return nil, e
	}
	if ids.Comparison != original.Comparison || ids.ReferenceContext != original.ReferenceContext || ids.CandidateContext != original.CandidateContext ||
		ids.ReferenceReview != original.ReferenceReview || ids.CandidateReview != original.CandidateReview || ids.Attempt == original.Attempt {
		return nil, errors.New("unexpected rebinding")
	}
	identity := core.RequestIdentity{RunID: RunID, RequestID: name + "_request", CandidateID: name + "_candidate", AttemptID: ids.Attempt, ComparisonHash: ids.Comparison,
		ReferenceHash: ids.ReferenceContext, CandidateHash: ids.CandidateContext, ReferenceReviewHash: ids.ReferenceReview, CandidateReviewHash: ids.CandidateReview}
	depth := 1
	if name == "T4" {
		depth = 8
	}
	binding := wire.RequestBinding{Identity: identity, Authority: api.ExactReference, Budget: api.Budget{DeadlineMS: 30000, Depth: depth}}
	checked, e := wire.CheckCurrentRequest(rec, binding)
	if e != nil {
		return nil, e
	}
	expect.RunID, expect.AttemptID = RunID, ids.Attempt
	expect.Reference.InvocationID = RunID + "_" + identity.RequestID + "_reference"
	expect.Candidate.InvocationID = RunID + "_" + identity.RequestID + "_candidate"
	witness, e := recordObj(w)
	if e != nil {
		return nil, e
	}
	var build string
	if json.Unmarshal(witness["search_build"], &build) != nil {
		return nil, errors.New("frozen search build")
	}
	c := &Case{Request: rec, Binding: binding, Expected: expect, SearchBuild: build, ToolRunID: RunID + "_" + identity.RequestID + "_search", validator: v, checked: checked,
		Caller: core.CallerBinding{RequestIdentity: identity, Authority: api.ExactReference, CapabilityHash: cap.Hash, ProducerDeadline: core.Micros(BudgetUS), CallerCutoff: core.Micros(BudgetUS)}}
	c.Raw, e = rec.JSON()
	if e != nil {
		return nil, e
	}
	// The descriptor format tag belongs to the synthetic contract only.
	// The actual model bytes are a harmless fixture, never an RTLIL model.
	descriptor, e := obj(a[9])
	if e != nil {
		return nil, e
	}
	comparison, e := obj(request["comparison"])
	if e != nil {
		return nil, e
	}
	descriptor["reference"] = comparison["reference"]
	descriptor["host_abi"], _ = json.Marshal("synthetic_s1_assembled")
	d, e := encode(v, "prep_descriptor", descriptor)
	if e != nil {
		return nil, e
	}
	c.prepKey, e = wire.PreparationIdentity(d)
	if e != nil {
		return nil, e
	}
	rawDescriptor, e := d.JSON()
	if e != nil {
		return nil, e
	}
	canonical, e := jcs.Transform(rawDescriptor)
	if e != nil {
		return nil, e
	}
	c.descriptor = string(canonical)
	if digest(append([]byte("rtlfilter.prep/1\n"), canonical...)) != c.prepKey {
		return nil, errors.New("prep canonical projection")
	}
	c.model = []byte("S1 synthetic-only model fixture\n" + c.Binding.Identity.ReferenceHash + "\n")
	var ports []struct {
		RefName   string          `json:"ref_name"`
		Direction string          `json:"direction"`
		Width     int             `json:"width"`
		Range     json.RawMessage `json:"ref_range"`
	}
	if json.Unmarshal(comparison["ports"], &ports) != nil {
		return nil, errors.New("fixture ports")
	}
	entries := make([]map[string]any, 0, len(ports))
	for _, p := range ports {
		entries = append(entries, map[string]any{"source_name": p.RefName, "emitted_name": p.RefName, "direction": p.Direction, "width": p.Width, "range": p.Range})
	}
	mapping, e := encode(v, "mapping", map[string]any{"kind": "mapping", "schema_version": 1, "prep_key": c.prepKey, "context_hash": c.Binding.Identity.ReferenceHash, "model_sha256": digest(c.model), "top": "dut", "ports": entries})
	if e != nil {
		return nil, e
	}
	c.mapping, e = mapping.JSON()
	if e != nil {
		return nil, e
	}
	return c, nil
}

func (c *Case) SearchBinding(worker, job string) wire.ProposalBinding {
	id := c.Binding.Identity
	return wire.ProposalBinding{WorkerID: worker, JobID: job, RunID: id.RunID, AttemptID: id.AttemptID, ComparisonHash: id.ComparisonHash, SearchBuild: c.SearchBuild, ToolRunID: c.ToolRunID}
}
func (c *Case) checkedProposal(done wire.Record, worker, job string) (*core.CheckedPrefix, error) {
	p, e := wire.CheckProposalPrefix(done, c.checked, c.SearchBinding(worker, job))
	if e != nil {
		return nil, e
	}
	_, target, prefix, e := wire.TypedProposal(done)
	if e != nil || prefix != c.Expected.PrefixHash || target != c.Expected.Target {
		return nil, errors.New("actual proposal disagrees with independently fixed fixture")
	}
	return p, nil
}
func (c *Case) template(action string, extra map[string]any) (wire.Record, error) {
	id := c.Binding.Identity
	body := map[string]any{"kind": "worker", "schema_version": 1, "protocol": api.WorkerProtocol, "worker_id": "template", "seq": 0, "message": "job", "run_id": id.RunID, "attempt_id": id.AttemptID, "comparison_hash": id.ComparisonHash, "job_id": "template", "remaining_us": BudgetUS, "action": action, "request": json.RawMessage(c.Raw)}
	for k, v := range extra {
		body[k] = v
	}
	return encode(c.validator, "worker", body)
}

// ReplayTemplate projects the actual validated proposal, not frozen bytes.
func (c *Case) ReplayTemplate(done wire.Record, worker, job string) (wire.Record, error) {
	if _, e := c.checkedProposal(done, worker, job); e != nil {
		return wire.Record{}, e
	}
	body, e := recordObj(done)
	if e != nil {
		return wire.Record{}, e
	}
	proposal, e := obj(body["proposal"])
	if e != nil {
		return wire.Record{}, e
	}
	return c.template("replay", map[string]any{"steps": proposal["steps"], "target": proposal["target"], "prefix_hash": c.Expected.PrefixHash})
}
func (c *Case) ReplayIdentity() core.ReplayIdentity {
	side := func(o api.ObservationSide) core.SideExecutionIdentity {
		return core.SideExecutionIdentity{ObserverHash: o.ObserverHash, InvocationID: o.InvocationID, SimulatorBuild: o.SimulatorBuild}
	}
	return core.ReplayIdentity{CapabilityHash: c.Expected.CapabilityHash, Reference: side(c.Expected.Reference), Candidate: side(c.Expected.Candidate)}
}
