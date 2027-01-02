// Package diagnosticworker binds controlled synthetic adapter operations to
// the assembly's actual framed worker stream. It does not execute RTL.
package diagnosticworker

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

const CapabilityHash = "ac16c3e7e68d3aa90f586a9b82dca1dbeda7cb6e1a8d43f1dd8c69a75d6df7c4"
const SearchBuild = "f191c6da2e2d983ad000ff9fc42aaabf7d4cd77082fb43a1d51f6118239ab60b"
const FixtureSimulatorBuild = "769cf0d02488f80a765e5f54d28fb61e0c0bc688d65db5a107439bc0db598eec"

func capBody(c api.Capability) map[string]any {
	tools := make([]map[string]any, len(c.ToolBuilds))
	for i, t := range c.ToolBuilds {
		tools[i] = map[string]any{"tool": t.Tool, "build_hash": t.BuildHash}
	}
	return map[string]any{"protocol": c.Protocol, "semantic": c.Semantic, "adapter_build": c.AdapterBuild,
		"tool_builds": tools, "host_profile": c.HostProfile, "scope": c.Scope, "prep_format": c.PrepFormat,
		"max_depth": c.MaxDepth, "max_width": c.MaxWidth, "configuration_hash": c.ConfigurationHash,
		"qualification_hash": c.QualificationHash, "features": c.Features}
}

func record(v *wire.Validator, kind string, body any) (wire.Record, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return wire.Record{}, err
	}
	return v.Validate(kind, raw)
}

func hello(v *wire.Validator, id string, c api.Capability) (wire.Record, error) {
	return record(v, "worker", map[string]any{"kind": "worker", "schema_version": 1, "protocol": api.WorkerProtocol,
		"worker_id": id, "seq": 0, "message": "hello", "capability": capBody(c)})
}

// ExpectedCapability comes from independently authored synthetic-only default
// configuration, not the first record observed over a worker pipe.
func ExpectedCapability(id string) (core.QualifiedCapability, wire.Record, error) {
	v, err := wire.NewBundledValidator()
	if err != nil {
		return core.QualifiedCapability{}, wire.Record{}, err
	}
	c := app.DefaultDiagnosticCapability()
	r, err := hello(v, id, c)
	if err != nil {
		return core.QualifiedCapability{}, wire.Record{}, err
	}
	hash, err := wire.HelloCapabilityIdentity(r)
	if err != nil || hash != CapabilityHash {
		return core.QualifiedCapability{}, wire.Record{}, errors.New("controlled capability identity differs")
	}
	return core.QualifiedCapability{Declaration: c, Hash: hash}, r, nil
}

type jobMessage struct {
	Worker     string          `json:"worker_id"`
	Seq        uint64          `json:"seq"`
	Message    string          `json:"message"`
	Run        string          `json:"run_id"`
	Attempt    string          `json:"attempt_id"`
	Comparison string          `json:"comparison_hash"`
	Job        string          `json:"job_id"`
	Action     string          `json:"action"`
	Remaining  uint64          `json:"remaining_us"`
	Request    json.RawMessage `json:"request"`
	Bundle     bundle          `json:"bundle"`
	Steps      []struct {
		Index  int `json:"index"`
		Inputs []struct {
			Port  string `json:"port"`
			Value struct {
				Width int    `json:"width"`
				Bits  string `json:"bits"`
			} `json:"value"`
		} `json:"inputs"`
	} `json:"steps"`
	Target target `json:"target"`
	Prefix string `json:"prefix_hash"`
}
type target struct {
	Step   int       `json:"step"`
	Event  api.Event `json:"event"`
	Output string    `json:"output"`
	Bit    int       `json:"bit"`
}

func (t target) typed() api.Target {
	return api.Target{Step: t.Step, Event: t.Event, Output: t.Output, Bit: t.Bit}
}

type artifact struct {
	Kind   string `json:"kind"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}
type bundle struct {
	Key        string   `json:"prep_key"`
	Generation uint64   `json:"generation"`
	Model      artifact `json:"model"`
	Mapping    artifact `json:"mapping"`
}

func decodeJob(r wire.Record) (jobMessage, error) {
	var j jobMessage
	b, err := r.JSON()
	if err != nil {
		return j, err
	}
	err = json.Unmarshal(b, &j)
	return j, err
}
func checked(v *wire.Validator, j jobMessage) (*core.CheckedRequest, wire.RequestIdentities, error) {
	r, err := v.Validate("request", j.Request)
	if err != nil {
		return nil, wire.RequestIdentities{}, err
	}
	id, err := wire.RequestIdentity(r)
	if err != nil {
		return nil, id, err
	}
	req, err := wire.TypedRequest(r)
	if err != nil {
		return nil, id, err
	}
	if j.Run != req.RunID || j.Attempt != id.Attempt || j.Comparison != id.Comparison || j.Remaining == 0 || j.Remaining > uint64(req.Budget.DeadlineMS)*1000 {
		return nil, id, wire.ErrCurrentBinding
	}
	b := wire.RequestBinding{Identity: core.RequestIdentity{RunID: req.RunID, RequestID: req.RequestID, CandidateID: req.CandidateID,
		AttemptID: id.Attempt, ComparisonHash: id.Comparison, ReferenceHash: id.ReferenceContext, CandidateHash: id.CandidateContext,
		ReferenceReviewHash: id.ReferenceReview, CandidateReviewHash: id.CandidateReview}, Authority: req.Comparison.Authority, Budget: req.Budget}
	ck, err := wire.CheckCurrentRequest(r, b)
	return ck, id, err
}
func (j jobMessage) typedSteps() ([]api.Step, error) {
	steps := make([]api.Step, len(j.Steps))
	for i, s := range j.Steps {
		steps[i].Index = s.Index
		for _, b := range s.Inputs {
			value, err := api.NewBinaryValue(b.Value.Width, b.Value.Bits)
			if err != nil {
				return nil, err
			}
			steps[i].Inputs = append(steps[i].Inputs, api.Binding{Port: b.Port, Value: value})
		}
	}
	return steps, nil
}

func searchRunID(req api.Request) string {
	if req.RunID == "example_T2" || req.RunID == "example_T4" || req.RunID == "example_T2_reference_only" {
		return req.RunID + "_search"
	}
	return req.RunID + "_" + req.RequestID + "_search"
}

func replayInvocation(req api.Request, id wire.RequestIdentities, reference bool) (api.DiagnosticSideInvocation, error) {
	// Fixture observer identity is source-controlled; context and review
	// identity derive from the admitted request, not worker output.
	var refObserver, candObserver string
	switch req.RequestID {
	case "T2_request":
		refObserver = "838bf5a992080fa16f592595c63123c415e797b13ee4ec559acf587b03d44fb8"
		candObserver = "b19ed6fe3c90b43e98374d4996700dc9a5935539cb0258b88c95f6baa19bc145"
	case "T4_request":
		refObserver = "f413f80bf1359b36c9455a7919dc2197d120aa9265dd2bf5d98d10768d3cb095"
		candObserver = "c712753828637c312acfd7e50c28b4b027ea4aab09fd389c016f71444b1b80cc"
	default:
		return api.DiagnosticSideInvocation{}, errors.New("unavailable controlled fixture invocation")
	}
	prefix := req.RunID
	if req.RunID != "example_T2" && req.RunID != "example_T4" && req.RunID != "example_T2_reference_only" {
		prefix += "_" + req.RequestID
	}
	if reference {
		return api.DiagnosticSideInvocation{ContextHash: id.ReferenceContext, ReviewHash: id.ReferenceReview, ObserverHash: refObserver, InvocationID: prefix + "_reference", SimulatorBuild: FixtureSimulatorBuild}, nil
	}
	return api.DiagnosticSideInvocation{ContextHash: id.CandidateContext, ReviewHash: id.CandidateReview, ObserverHash: candObserver, InvocationID: prefix + "_candidate", SimulatorBuild: FixtureSimulatorBuild}, nil
}
func value(width int, bits string) map[string]any {
	return map[string]any{"width": width, "bits": bits}
}
func targetBody(t api.Target) map[string]any {
	return map[string]any{"step": t.Step, "event": t.Event, "output": t.Output, "bit": t.Bit}
}
func stepsBody(steps []api.Step) []map[string]any {
	out := make([]map[string]any, 0, len(steps))
	for _, s := range steps {
		bs := make([]map[string]any, 0, len(s.Inputs))
		for _, b := range s.Inputs {
			bs = append(bs, map[string]any{"port": b.Port, "value": value(b.Value.Width(), b.Value.Bits())})
		}
		out = append(out, map[string]any{"index": s.Index, "inputs": bs})
	}
	return out
}
func observedBody(bs []api.ObservedBinding) []map[string]any {
	out := make([]map[string]any, 0, len(bs))
	for _, b := range bs {
		out = append(out, map[string]any{"path": b.Path, "value": value(b.Value.Width(), b.Value.Bits())})
	}
	return out
}
func sideBody(s api.ObservationSide) map[string]any {
	samples := make([]map[string]any, 0, len(s.Samples))
	for _, sample := range s.Samples {
		samples = append(samples, map[string]any{"index": sample.Index, "event": sample.Event, "sim_ns": sample.SimNS, "inputs": observedBody(sample.Inputs), "outputs": observedBody(sample.Outputs), "signals": observedBody(sample.Signals)})
	}
	out := map[string]any{"context_hash": s.ContextHash, "review_hash": s.ReviewHash, "observer_hash": s.ObserverHash,
		"invocation_id": s.InvocationID, "simulator_build": s.SimulatorBuild, "completion": s.Completion, "samples": samples}
	if s.ExitCode != nil {
		out["exit_code"] = *s.ExitCode
	}
	return out
}
func observationBody(r api.ReplayObservation) map[string]any {
	return map[string]any{"kind": "replay_observation", "schema_version": 1, "run_id": r.RunID, "request_id": r.RequestID,
		"attempt_id": r.AttemptID, "comparison_hash": r.ComparisonHash, "capability_hash": r.CapabilityHash,
		"prefix_hash": r.PrefixHash, "target": targetBody(r.Target), "reference": sideBody(r.Reference), "candidate": sideBody(r.Candidate)}
}
func artifactFor(kind string, raw []byte) artifact {
	return artifact{Kind: kind, SHA256: fmt.Sprintf("%x", sha256.Sum256(raw)), Bytes: int64(len(raw))}
}
func doneBody(j jobMessage, seq uint64, outcome string) map[string]any {
	return map[string]any{"kind": "worker", "schema_version": 1, "protocol": api.WorkerProtocol, "worker_id": j.Worker, "seq": seq,
		"message": "done", "run_id": j.Run, "attempt_id": j.Attempt, "comparison_hash": j.Comparison, "job_id": j.Job, "action": j.Action, "outcome": outcome}
}
