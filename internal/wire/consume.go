package wire

import (
	"errors"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
)

var ErrCurrentBinding = errors.New("validated record not bound to independently established current invocation")
var ErrConversion = errors.New("validated record cannot be converted to admitted typed values")

// RequestBinding is fixed from the independently admitted invocation, including
// the authority and budget chosen before dispatch. A received request's hashes
// cannot by themselves establish this binding or qualify source custody.
type RequestBinding struct {
	Identity  core.RequestIdentity
	Authority api.Authority
	Budget    api.Budget
}

func CheckCurrentRequest(record Record, expected RequestBinding) (*core.CheckedRequest, error) {
	ids, err := RequestIdentity(record)
	if err != nil {
		return nil, err
	}
	id := expected.Identity
	if ids.ReferenceContext != id.ReferenceHash || ids.CandidateContext != id.CandidateHash ||
		ids.ReferenceReview != id.ReferenceReviewHash || ids.CandidateReview != id.CandidateReviewHash ||
		ids.Comparison != id.ComparisonHash || ids.Attempt != id.AttemptID {
		return nil, ErrCurrentBinding
	}
	req, err := TypedRequest(record)
	if err != nil {
		return nil, err
	}
	if req.Comparison.Authority != expected.Authority || req.Budget != expected.Budget {
		return nil, ErrCurrentBinding
	}
	return core.CheckRequest(req, id)
}

// TypedRequest converts an owned structurally validated request; it does
// not establish current identity, source trust or dispatch eligibility.
func TypedRequest(record Record) (api.Request, error) {
	root, err := object(record, "request")
	if err != nil {
		return api.Request{}, err
	}
	d := decoder{}
	req := d.request(root)
	if d.err != nil {
		return api.Request{}, d.err
	}
	return req, nil
}

// Conversion operates only on the private validated structural representation.
// Exact schema bounds establish the safety of narrowing metadata to int. The
// domain constructors still check range/width/bit semantics. On the first
// conversion failure, retain the error and discard all partially typed values.
type decoder struct{ err error }

func obj(m map[string]any, name string) map[string]any {
	return m[name].(map[string]any)
}

func str(m map[string]any, name string) string {
	return m[name].(string)
}

func num(m map[string]any, name string) uint64 {
	return m[name].(uint64)
}

func integer(m map[string]any, name string) int {
	return int(num(m, name))
}

func boolean(m map[string]any, name string) bool {
	return m[name].(bool)
}

func objects[T any](m map[string]any, name string, convert func(map[string]any) T) []T {
	a := m[name].([]any)
	out := make([]T, len(a))
	for i, value := range a {
		out[i] = convert(value.(map[string]any))
	}
	return out
}

func stringsField(m map[string]any, name string) []string {
	a := m[name].([]any)
	out := make([]string, len(a))
	for i, value := range a {
		out[i] = value.(string)
	}
	return out
}

func (d *decoder) rangeValue(m map[string]any) api.PackedRange {
	r, err := api.NewPackedRange(integer(m, "left"), integer(m, "right"), boolean(m, "signed"))
	if err != nil {
		d.err = ErrConversion
	}
	return r
}

func (d *decoder) binary(m map[string]any) api.BinaryValue {
	v, err := api.NewBinaryValue(integer(m, "width"), str(m, "bits"))
	if err != nil {
		d.err = ErrConversion
	}
	return v
}

func (d *decoder) context(m map[string]any) api.Context {
	return api.Context{
		Top: str(m, "top"), Language: str(m, "language"),
		Units: stringsField(m, "units"), IncludeDirs: stringsField(m, "include_dirs"),
		Files: objects(m, "files", func(f map[string]any) api.Source {
			return api.Source{Path: str(f, "path"), SHA256: str(f, "sha256"), Bytes: num(f, "bytes")}
		}),
		Defines: objects(m, "defines", func(f map[string]any) api.Define {
			return api.Define{Name: str(f, "name"), Value: str(f, "value")}
		}),
		Parameters: objects(m, "parameters", func(f map[string]any) api.Parameter {
			return api.Parameter{Name: str(f, "name"), Signed: boolean(f, "signed"), Value: d.binary(obj(f, "value"))}
		}),
		Includes: objects(m, "includes", func(f map[string]any) api.IncludeResolution {
			return api.IncludeResolution{From: str(f, "from"), Literal: str(f, "literal"), Resolved: str(f, "resolved")}
		}),
	}
}

func (d *decoder) port(m map[string]any) api.Port {
	out := api.Port{
		Name: str(m, "name"), ReferenceName: str(m, "ref_name"), CandidateName: str(m, "candidate_name"),
		Direction: api.Direction(str(m, "direction")), Width: integer(m, "width"),
		ReferenceRange: d.rangeValue(obj(m, "ref_range")), CandidateRange: d.rangeValue(obj(m, "candidate_range")),
	}
	if m["required_mask"] != nil {
		out.RequiredMask = d.binary(obj(m, "required_mask"))
	}
	return out
}

func (d *decoder) predicate(m map[string]any) api.Predicate {
	return api.Predicate{Source: str(m, "source"), Sample: str(m, "sample"), Port: str(m, "port"), Equals: d.binary(obj(m, "equals"))}
}

func (d *decoder) comparison(m map[string]any) api.Comparison {
	out := api.Comparison{
		Contract: str(m, "contract"), Authority: api.Authority(str(m, "authority")),
		Reference: d.context(obj(m, "reference")), Candidate: d.context(obj(m, "candidate")),
		Ports: objects(m, "ports", d.port), Mode: api.Mode(str(m, "mode")), Latency: integer(m, "latency"),
		Legal: objects(m, "legal", d.predicate), Valid: objects(m, "valid", d.predicate),
		Trust: str(m, "trust"), ValidityScope: str(m, "validity_scope"),
	}
	if out.Mode == api.Sequential {
		out.Schedule = &api.ResetSchedule{
			Clock: str(m, "clock"), Reset: str(m, "reset"), ResetCycles: integer(m, "reset_cycles"), FirstCheck: integer(m, "first_check"),
		}
	}
	return out
}

func (d *decoder) inspection(m map[string]any) api.Inspection {
	return api.Inspection{
		Profile: str(m, "profile"), Inspector: str(m, "inspector"), Rights: str(m, "rights"),
		ContextHash: str(m, "context_hash"), Mode: api.Mode(str(m, "mode")),
		Signals: objects(m, "signals", func(s map[string]any) api.Signal {
			out := api.Signal{Path: str(s, "path"), Role: api.SignalRole(str(s, "role")), Width: integer(s, "width"),
				Range: d.rangeValue(obj(s, "range")), Driver: str(s, "driver"), Deps: stringsField(s, "deps")}
			if s["reset"] != nil {
				out.Reset = d.binary(obj(s, "reset"))
			}
			return out
		}),
	}
}

func (d *decoder) request(m map[string]any) api.Request {
	b := obj(m, "budget")
	return api.Request{
		RunID: str(m, "run_id"), RequestID: str(m, "request_id"), CandidateID: str(m, "candidate_id"),
		Comparison: d.comparison(obj(m, "comparison")), ReferenceReview: d.inspection(obj(m, "reference_review")),
		CandidateReview: d.inspection(obj(m, "candidate_review")),
		Budget:          api.Budget{DeadlineMS: num(b, "deadline_ms"), Depth: integer(b, "depth"), Seed: num(b, "seed")},
	}
}

// CheckHelloCapability consumes the announced capability but requires a
// separately qualified declaration. The typed core owns required features.
func CheckHelloCapability(record Record, req *core.CheckedRequest, expected core.QualifiedCapability, op core.Operation) error {
	hash, err := HelloCapabilityIdentity(record)
	if err != nil {
		return err
	}
	capability, err := TypedHelloCapability(record)
	if err != nil {
		return err
	}
	return req.CheckCapability(capability, hash, expected, op)
}

// TypedHelloCapability converts a schema-validated hello declaration. It
// is not a separately qualified declaration or dispatch authority.
func TypedHelloCapability(record Record) (api.Capability, error) {
	root, err := object(record, "worker")
	if err != nil {
		return api.Capability{}, err
	}
	if root["message"] != "hello" {
		return api.Capability{}, ErrCurrentBinding
	}
	c := obj(root, "capability")
	capability := api.Capability{
		Protocol: str(c, "protocol"), Semantic: str(c, "semantic"), AdapterBuild: str(c, "adapter_build"),
		ToolBuilds: objects(c, "tool_builds", func(t map[string]any) api.ToolBuild {
			return api.ToolBuild{Tool: str(t, "tool"), BuildHash: str(t, "build_hash")}
		}),
		HostProfile: str(c, "host_profile"), Scope: str(c, "scope"), PrepFormat: str(c, "prep_format"),
		MaxDepth: integer(c, "max_depth"), MaxWidth: integer(c, "max_width"),
		ConfigurationHash: str(c, "configuration_hash"), QualificationHash: str(c, "qualification_hash"),
		Features: stringsField(c, "features"),
	}
	return capability, nil
}

// ProposalBinding is the independent session/job and tool-invocation
// provenance issued before the proposal. Native trace artifact custody
// remains separate.
type ProposalBinding struct {
	WorkerID, JobID, RunID, AttemptID, ComparisonHash string
	SearchBuild, ToolRunID                            string
}

// CheckProposalPrefix uses the proposal's complete steps and target against
// the independently issued current job. Recompute the prefix hash rather than
// trusting a reported digest. No worker proposal is confirmation.
func CheckProposalPrefix(record Record, req *core.CheckedRequest, expected ProposalBinding) (*core.CheckedPrefix, error) {
	root, err := object(record, "worker")
	if err != nil {
		return nil, err
	}
	if root["message"] != "done" || root["action"] != "search" || root["outcome"] != "proposal" ||
		!validSHA(expected.ComparisonHash) || root["comparison_hash"] != expected.ComparisonHash ||
		!validSHA(expected.AttemptID) || root["attempt_id"] != expected.AttemptID ||
		expected.WorkerID == "" || root["worker_id"] != expected.WorkerID ||
		expected.JobID == "" || root["job_id"] != expected.JobID ||
		expected.RunID == "" || root["run_id"] != expected.RunID {
		return nil, ErrCurrentBinding
	}
	proposal := obj(root, "proposal")
	if proposal["comparison_hash"] != expected.ComparisonHash ||
		!validSHA(expected.SearchBuild) || proposal["search_build"] != expected.SearchBuild ||
		expected.ToolRunID == "" || proposal["tool_run_id"] != expected.ToolRunID {
		return nil, ErrCurrentBinding
	}
	typed, t, hash, err := TypedProposal(record)
	if err != nil {
		return nil, err
	}
	return req.CheckBoundPrefix(str(root, "run_id"), str(root, "attempt_id"), expected.ComparisonHash, typed, t, hash)
}

// TypedProposal returns typed structurally validated search proposal data
// and its canonical prefix identity, not current authority or legality.
func TypedProposal(record Record) ([]api.Step, api.Target, string, error) {
	root, err := object(record, "worker")
	if err != nil {
		return nil, api.Target{}, "", err
	}
	if root["message"] != "done" || root["action"] != "search" || root["outcome"] != "proposal" {
		return nil, api.Target{}, "", ErrCurrentBinding
	}
	proposal := obj(root, "proposal")
	steps, err := normalizedSteps(proposal["steps"])
	if err != nil {
		return nil, api.Target{}, "", err
	}
	hash, err := hashObject("rtlfilter.prefix/1", map[string]any{"comparison_hash": proposal["comparison_hash"], "steps": steps})
	if err != nil {
		return nil, api.Target{}, "", err
	}
	d := decoder{}
	typed := objects(proposal, "steps", d.step)
	if d.err != nil {
		return nil, api.Target{}, "", d.err
	}
	return typed, target(obj(proposal, "target")), hash, nil
}

// PrefixIdentityForSteps projects typed input values through the same
// canonical normalized prefix hash. The checked core, not this projection,
// establishes comparison-bound prefix legality.
func PrefixIdentityForSteps(comparisonHash string, steps []api.Step) (string, error) {
	if !validSHA(comparisonHash) || len(steps) == 0 || len(steps) > 256 {
		return "", ErrIdentity
	}
	raw := make([]any, len(steps))
	var payloadBytes int
	for i, step := range steps {
		if step.Index < 0 || step.Index > 255 || len(step.Inputs) == 0 || len(step.Inputs) > 128 {
			return "", ErrIdentity
		}
		bindings := make([]any, len(step.Inputs))
		for j, binding := range step.Inputs {
			if len(binding.Port) == 0 || len(binding.Port) > 128 || binding.Value.Width() == 0 || binding.Value.Width() > 4096 {
				return "", ErrIdentity
			}
			payloadBytes += len(binding.Port) + binding.Value.Width()
			if payloadBytes > MaxRecordBytes {
				return "", ErrLimit
			}
			bindings[j] = map[string]any{"port": binding.Port, "value": map[string]any{
				"width": uint64(binding.Value.Width()), "bits": binding.Value.Bits()}}
		}
		raw[i] = map[string]any{"index": uint64(step.Index), "inputs": bindings}
	}
	normalized, err := normalizedSteps(raw)
	if err != nil {
		return "", err
	}
	return hashObject("rtlfilter.prefix/1", map[string]any{"comparison_hash": comparisonHash, "steps": normalized})
}

func (d *decoder) step(m map[string]any) api.Step {
	return api.Step{Index: integer(m, "index"), Inputs: objects(m, "inputs", func(b map[string]any) api.Binding {
		return api.Binding{Port: str(b, "port"), Value: d.binary(obj(b, "value"))}
	})}
}

func target(m map[string]any) api.Target {
	return api.Target{Step: integer(m, "step"), Event: api.Event(str(m, "event")), Output: str(m, "output"), Bit: integer(m, "bit")}
}

// CheckReplayObservation consumes a structurally valid observation in the
// already checked prefix and independent replay identity binding. It is not
// a trusted native source, a published artifact or an acknowledged SQL commit.
func CheckReplayObservation(record Record, prefix *core.CheckedPrefix, expected core.ReplayIdentity) (core.ObservedDifference, error) {
	observation, err := TypedReplay(record)
	if err != nil {
		return core.ObservedDifference{}, err
	}
	return prefix.CheckReplay(observation, expected)
}

// TypedReplay converts a structural observation without establishing trusted
// observation provenance or checking independent replay/prefix bindings.
func TypedReplay(record Record) (api.ReplayObservation, error) {
	m, err := object(record, "replay_observation")
	if err != nil {
		return api.ReplayObservation{}, err
	}
	d := decoder{}
	observation := api.ReplayObservation{
		RunID: str(m, "run_id"), RequestID: str(m, "request_id"), AttemptID: str(m, "attempt_id"),
		ComparisonHash: str(m, "comparison_hash"), CapabilityHash: str(m, "capability_hash"), PrefixHash: str(m, "prefix_hash"),
		Target: target(obj(m, "target")), Reference: d.side(obj(m, "reference")), Candidate: d.side(obj(m, "candidate")),
	}
	if d.err != nil {
		return api.ReplayObservation{}, d.err
	}
	return observation, nil
}

func (d *decoder) observedBinding(b map[string]any) api.ObservedBinding {
	m := obj(b, "value")
	v, err := api.NewObservedValue(integer(m, "width"), str(m, "bits"))
	if err != nil {
		d.err = ErrConversion
	}
	return api.ObservedBinding{Path: str(b, "path"), Value: v}
}

func (d *decoder) side(m map[string]any) api.ObservationSide {
	out := api.ObservationSide{
		ContextHash: str(m, "context_hash"), ReviewHash: str(m, "review_hash"), ObserverHash: str(m, "observer_hash"),
		InvocationID: str(m, "invocation_id"), SimulatorBuild: str(m, "simulator_build"), Completion: str(m, "completion"),
		Samples: objects(m, "samples", func(s map[string]any) api.Sample {
			return api.Sample{Index: integer(s, "index"), Event: api.Event(str(s, "event")), SimNS: integer(s, "sim_ns"),
				Inputs: objects(s, "inputs", d.observedBinding), Outputs: objects(s, "outputs", d.observedBinding),
				Signals: objects(s, "signals", d.observedBinding)}
		}),
	}
	if m["exit_code"] != nil {
		code := integer(m, "exit_code")
		out.ExitCode = &code
	}
	return out
}
