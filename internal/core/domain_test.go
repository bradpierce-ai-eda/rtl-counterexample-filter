package core

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

// Decode only the frozen, trusted non-executable fixture catalog in tests.
// These explicit field projections are not a runtime decoder and deliberately
// do not use the implementation of the independent wire normalization seam.
type obj = map[string]any

func fixtures(t *testing.T) ([]any, map[string]obj) {
	t.Helper()
	f, err := os.Open("../../docs/examples-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.UseNumber()
	var catalog obj
	if err := d.Decode(&catalog); err != nil {
		t.Fatal(err)
	}
	neg := map[string]obj{}
	for _, row := range catalog["domain_or_caller_reject"].([]any) {
		r := row.(obj)
		neg[str(r, "case")] = r["value"].(obj)
	}
	return catalog["structural_accept"].([]any), neg
}

func str(v obj, key string) string { return v[key].(string) }
func num(v obj, key string) int {
	n, err := v[key].(json.Number).Int64()
	if err != nil {
		panic(err) // fixture author error, not runtime behavior
	}
	return int(n)
}
func mapList[T any](v obj, key string, fn func(obj) T) []T {
	rows := v[key].([]any)
	out := make([]T, 0, len(rows))
	for _, r := range rows {
		out = append(out, fn(r.(obj)))
	}
	return out
}
func stringsList(v obj, key string) []string {
	rows := v[key].([]any)
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.(string))
	}
	return out
}
func binary(v obj) api.BinaryValue {
	b, err := api.NewBinaryValue(num(v, "width"), str(v, "bits"))
	if err != nil {
		panic(err)
	}
	return b
}
func bits(s string) api.BinaryValue {
	b, err := api.NewBinaryValue(len(s), s)
	if err != nil {
		panic(err)
	}
	return b
}
func observedBits(s string) api.ObservedValue {
	b, err := api.NewObservedValue(len(s), s)
	if err != nil {
		panic(err)
	}
	return b
}
func packed(v obj) api.PackedRange {
	r, err := api.NewPackedRange(num(v, "left"), num(v, "right"), v["signed"].(bool))
	if err != nil {
		panic(err)
	}
	return r
}
func contextFromFixture(v obj) api.Context {
	return api.Context{
		Top: str(v, "top"), Language: str(v, "language"), Files: mapList(v, "files", func(x obj) api.Source {
			return api.Source{Path: str(x, "path"), SHA256: str(x, "sha256"), Bytes: uint64(num(x, "bytes"))}
		}), Units: stringsList(v, "units"), IncludeDirs: stringsList(v, "include_dirs"),
		Defines: mapList(v, "defines", func(x obj) api.Define { return api.Define{Name: str(x, "name"), Value: str(x, "value")} }),
		Parameters: mapList(v, "parameters", func(x obj) api.Parameter {
			return api.Parameter{Name: str(x, "name"), Signed: x["signed"].(bool), Value: binary(x["value"].(obj))}
		}), Includes: mapList(v, "includes", func(x obj) api.IncludeResolution {
			return api.IncludeResolution{From: str(x, "from"), Literal: str(x, "literal"), Resolved: str(x, "resolved")}
		}),
	}
}
func requestFromFixture(v obj) api.Request {
	c, b := v["comparison"].(obj), v["budget"].(obj)
	cmp := api.Comparison{Contract: str(c, "contract"), Authority: api.Authority(str(c, "authority")), Mode: api.Mode(str(c, "mode")),
		Trust: str(c, "trust"), ValidityScope: str(c, "validity_scope"), Latency: num(c, "latency"), Reference: contextFromFixture(c["reference"].(obj)), Candidate: contextFromFixture(c["candidate"].(obj))}
	cmp.Ports = mapList(c, "ports", func(x obj) api.Port {
		p := api.Port{Name: str(x, "name"), ReferenceName: str(x, "ref_name"), CandidateName: str(x, "candidate_name"), Direction: api.Direction(str(x, "direction")), Width: num(x, "width"), ReferenceRange: packed(x["ref_range"].(obj)), CandidateRange: packed(x["candidate_range"].(obj))}
		if value, present := x["required_mask"]; present {
			p.RequiredMask = binary(value.(obj))
		}
		return p
	})
	if cmp.Mode == api.Sequential {
		cmp.Schedule = &api.ResetSchedule{Clock: str(c, "clock"), Reset: str(c, "reset"), ResetCycles: num(c, "reset_cycles"), FirstCheck: num(c, "first_check")}
	}
	predicate := func(x obj) api.Predicate {
		return api.Predicate{Source: str(x, "source"), Sample: str(x, "sample"), Port: str(x, "port"), Equals: binary(x["equals"].(obj))}
	}
	cmp.Legal, cmp.Valid = mapList(c, "legal", predicate), mapList(c, "valid", predicate)
	return api.Request{RunID: str(v, "run_id"), RequestID: str(v, "request_id"), CandidateID: str(v, "candidate_id"), Comparison: cmp,
		ReferenceReview: reviewFromFixture(v["reference_review"].(obj)), CandidateReview: reviewFromFixture(v["candidate_review"].(obj)), Budget: api.Budget{DeadlineMS: uint64(num(b, "deadline_ms")), Depth: num(b, "depth"), Seed: uint64(num(b, "seed"))}}
}
func reviewFromFixture(v obj) api.Inspection {
	return api.Inspection{Profile: str(v, "profile"), Inspector: str(v, "inspector"), Rights: str(v, "rights"), ContextHash: str(v, "context_hash"), Mode: api.Mode(str(v, "mode")),
		Signals: mapList(v, "signals", func(x obj) api.Signal {
			s := api.Signal{Path: str(x, "path"), Role: api.SignalRole(str(x, "role")), Width: num(x, "width"), Range: packed(x["range"].(obj)), Driver: str(x, "driver"), Deps: stringsList(x, "deps")}
			if reset, present := x["reset"]; present {
				s.Reset = binary(reset.(obj))
			}
			return s
		}),
	}
}
func requestIdentityFromFixture(w obj) RequestIdentity {
	r := w["replay"].(obj)
	return RequestIdentity{RunID: str(w, "run_id"), RequestID: str(w, "request_id"), CandidateID: str(w, "candidate_id"), AttemptID: str(w, "attempt_id"), ComparisonHash: str(w, "comparison_hash"), ReferenceHash: str(w, "reference_hash"), CandidateHash: str(w, "candidate_hash"), ReferenceReviewHash: str(r, "reference_review_hash"), CandidateReviewHash: str(r, "candidate_review_hash")}
}
func targetFromFixture(v obj) api.Target {
	return api.Target{Step: num(v, "step"), Event: api.Event(str(v, "event")), Output: str(v, "output"), Bit: num(v, "bit")}
}
func prefixFromFixture(w obj) ([]api.Step, api.Target, string) {
	return mapList(w, "steps", func(x obj) api.Step {
		return api.Step{Index: num(x, "index"), Inputs: mapList(x, "inputs", func(i obj) api.Binding { return api.Binding{Port: str(i, "port"), Value: binary(i["value"].(obj))} })}
	}), targetFromFixture(w["check"].(obj)), str(w["replay"].(obj), "prefix_hash")
}
func sideIdentityFromFixture(v obj) SideExecutionIdentity {
	return SideExecutionIdentity{ObserverHash: str(v, "observer_hash"), InvocationID: str(v, "invocation_id"), SimulatorBuild: str(v, "simulator_build")}
}
func replayIdentityFromFixture(obs obj) ReplayIdentity {
	return ReplayIdentity{CapabilityHash: str(obs, "capability_hash"), Reference: sideIdentityFromFixture(obs["reference"].(obj)), Candidate: sideIdentityFromFixture(obs["candidate"].(obj))}
}
func sideFromFixture(v obj) api.ObservationSide {
	s := api.ObservationSide{ContextHash: str(v, "context_hash"), ReviewHash: str(v, "review_hash"), ObserverHash: str(v, "observer_hash"), InvocationID: str(v, "invocation_id"), SimulatorBuild: str(v, "simulator_build"), Completion: str(v, "completion")}
	if _, present := v["exit_code"]; present {
		n := num(v, "exit_code")
		s.ExitCode = &n
	}
	binding := func(x obj) api.ObservedBinding {
		r := x["value"].(obj)
		value, err := api.NewObservedValue(num(r, "width"), str(r, "bits"))
		if err != nil {
			panic(err)
		}
		return api.ObservedBinding{Path: str(x, "path"), Value: value}
	}
	s.Samples = mapList(v, "samples", func(x obj) api.Sample {
		return api.Sample{Index: num(x, "index"), Event: api.Event(str(x, "event")), SimNS: num(x, "sim_ns"), Inputs: mapList(x, "inputs", binding), Outputs: mapList(x, "outputs", binding), Signals: mapList(x, "signals", binding)}
	})
	return s
}
func observationFromFixture(v obj) api.ReplayObservation {
	return api.ReplayObservation{RunID: str(v, "run_id"), RequestID: str(v, "request_id"), AttemptID: str(v, "attempt_id"), ComparisonHash: str(v, "comparison_hash"), CapabilityHash: str(v, "capability_hash"), PrefixHash: str(v, "prefix_hash"), Target: targetFromFixture(v["target"].(obj)), Reference: sideFromFixture(v["reference"].(obj)), Candidate: sideFromFixture(v["candidate"].(obj))}
}
func capabilityFromFixture(v obj) api.Capability {
	return api.Capability{Protocol: str(v, "protocol"), Semantic: str(v, "semantic"), AdapterBuild: str(v, "adapter_build"), ToolBuilds: mapList(v, "tool_builds", func(x obj) api.ToolBuild { return api.ToolBuild{Tool: str(x, "tool"), BuildHash: str(x, "build_hash")} }), HostProfile: str(v, "host_profile"), Scope: str(v, "scope"), PrepFormat: str(v, "prep_format"), MaxDepth: num(v, "max_depth"), MaxWidth: num(v, "max_width"), ConfigurationHash: str(v, "configuration_hash"), QualificationHash: str(v, "qualification_hash"), Features: stringsList(v, "features")}
}
func checkedFixture(t *testing.T, catalog []any, seq bool) (*CheckedRequest, *CheckedPrefix) {
	t.Helper()
	i := 0
	if seq {
		i = 1
	}
	request := requestFromFixture(catalog[i].(obj))
	witness := catalog[i+4].(obj)
	r, err := CheckRequest(request, requestIdentityFromFixture(witness))
	if err != nil {
		t.Fatalf("positive typed request: %v", err)
	}
	steps, target, hash := prefixFromFixture(witness)
	prefix, err := r.CheckPrefix(steps, target, hash)
	if err != nil {
		t.Fatalf("positive typed prefix: %v", err)
	}
	return r, prefix
}

// These are the original hand-derived T2 and T4 literal sample expectations,
// not native traces or an adapter's assertion that replay succeeded.
func TestRetainedTypedPositiveObservations(t *testing.T) {
	catalog, _ := fixtures(t)
	for i, name := range []string{"T2_comb", "T4_seq"} {
		t.Run(name, func(t *testing.T) {
			_, prefix := checkedFixture(t, catalog, i == 1)
			v := catalog[i+2].(obj)
			obs := observationFromFixture(v)
			got, err := prefix.CheckReplay(obs, replayIdentityFromFixture(v))
			if err != nil {
				t.Fatal(err)
			}
			want := api.Target{Step: 0, Event: api.CombSettled, Output: "y", Bit: 0}
			if i == 1 {
				want = api.Target{Step: 1, Event: api.PostRisingSettled, Output: "q", Bit: 0}
			}
			if got.Target != want || got.Reference != '1' || got.Candidate != '0' {
				t.Fatalf("typed difference %+v, want %+v 1/0", got, want)
			}
		})
	}
}

func TestRetainedTypedDomainNegatives(t *testing.T) {
	catalog, negatives := fixtures(t)
	for _, name := range []string{"forged_review", "staged_path_escape", "comb_feedback_declared"} {
		t.Run(name, func(t *testing.T) {
			_, err := CheckRequest(requestFromFixture(negatives[name]), requestIdentityFromFixture(catalog[4].(obj)))
			if err == nil || !strings.HasPrefix(err.Error(), "unsupported:") {
				t.Fatalf("want unsupported, got %v", err)
			}
		})
	}
	width := negatives["width_length_mismatch"]["steps"].([]any)[0].(obj)["inputs"].([]any)[0].(obj)["value"].(obj)
	if _, err := api.NewBinaryValue(num(width, "width"), str(width, "bits")); err == nil {
		t.Fatal("retained width_length_mismatch admitted by typed binary value")
	}
	seq, _ := checkedFixture(t, catalog, true)
	for _, name := range []string{"seq_missing_reset_prefix", "seq_reset_wrong", "seq_wrong_event"} {
		t.Run(name, func(t *testing.T) {
			steps, target, _ := prefixFromFixture(negatives[name])
			_, err := seq.CheckPrefix(steps, target, str(catalog[5].(obj)["replay"].(obj), "prefix_hash"))
			if err == nil || !strings.HasPrefix(err.Error(), "invalid_witness:") {
				t.Fatalf("want invalid_witness, got %v", err)
			}
		})
	}
	for i, name := range []string{"wrong_observation_context", "post_reset_unknown_dependency"} {
		t.Run(name, func(t *testing.T) {
			_, prefix := checkedFixture(t, catalog, i == 1)
			_, err := prefix.CheckReplay(observationFromFixture(negatives[name]), replayIdentityFromFixture(catalog[i+2].(obj)))
			if err == nil || !strings.HasPrefix(err.Error(), "replay_failure:") {
				t.Fatalf("want replay_failure, got %v", err)
			}
		})
	}
}

func TestTypedRequestFaults(t *testing.T) {
	catalog, _ := fixtures(t)
	cases := []struct {
		name string
		edit func(*api.Request)
	}{
		{"duplicate source", func(r *api.Request) {
			r.Comparison.Reference.Files = append(r.Comparison.Reference.Files, r.Comparison.Reference.Files[0])
		}},
		{"absolute path", func(r *api.Request) { r.Comparison.Reference.Files[0].Path = "/dut.sv" }},
		{"dot alias", func(r *api.Request) { r.Comparison.Reference.Files[0].Path = "x/../dut.sv" }},
		{"missing unit", func(r *api.Request) { r.Comparison.Candidate.Units[0] = "absent.sv" }},
		{"unresolved include", func(r *api.Request) {
			r.Comparison.Reference.Includes = []api.IncludeResolution{{From: "dut.sv", Literal: "defs.svh", Resolved: "absent.svh"}}
		}},
		{"duplicate defines", func(r *api.Request) {
			r.Comparison.Reference.Defines = []api.Define{{Name: "X", Value: "1"}, {Name: "X", Value: "0"}}
		}},
		{"untyped parameter", func(r *api.Request) { r.Comparison.Candidate.Parameters = []api.Parameter{{Name: "W"}} }},
		{"range mismatch", func(r *api.Request) { r.Comparison.Ports[0].Width = 3 }},
		{"signed mismatch", func(r *api.Request) { r.Comparison.Ports[0].CandidateRange, _ = api.NewPackedRange(0, 3, true) }},
		{"port aliases", func(r *api.Request) { r.Comparison.Ports[0].CandidateName = r.Comparison.Ports[1].CandidateName }},
		{"input mask", func(r *api.Request) { r.Comparison.Ports[0].RequiredMask = bits("1111") }},
		{"no required bit", func(r *api.Request) { r.Comparison.Ports[1].RequiredMask = bits("0") }},
		{"clock on comb", func(r *api.Request) { r.Comparison.Schedule = &api.ResetSchedule{} }},
		{"output dependent legal predicate", func(r *api.Request) {
			r.Comparison.Legal = []api.Predicate{{Source: "exogenous_input", Sample: "current", Port: "y", Equals: bits("1")}}
		}},
		{"prior step", func(r *api.Request) {
			r.Comparison.Legal = []api.Predicate{{Source: "exogenous_input", Sample: "previous", Port: "a", Equals: bits("1111")}}
		}},
		{"conditional under unconditional", func(r *api.Request) {
			r.Comparison.Valid = []api.Predicate{{Source: "exogenous_input", Sample: "current", Port: "a", Equals: bits("1111")}}
		}},
		{"unknown dependency", func(r *api.Request) { r.ReferenceReview.Signals[0].Deps = []string{"missing"} }},
		{"duplicate dependency", func(r *api.Request) { r.ReferenceReview.Signals[0].Deps = []string{"a", "a"} }},
		{"duplicate writer path", func(r *api.Request) {
			r.ReferenceReview.Signals = append(r.ReferenceReview.Signals, r.ReferenceReview.Signals[0])
		}},
		{"state in comb", func(r *api.Request) {
			r.ReferenceReview.Signals[0].Role = api.StateSignal
			r.ReferenceReview.Signals[0].Reset = bits("0")
		}},
		{"wrong inventory alias", func(r *api.Request) { r.ReferenceReview.Signals[0].Range, _ = api.NewPackedRange(1, 1, false) }},
		{"reserved observer name", func(r *api.Request) { r.Comparison.Ports[1].CandidateName = "__rtlf_fake" }},
	}
	// Fixture edits above change typed shape only. Identity hashes are the
	// original independently specified baseline claims; core is not testing
	// hash recomputation in this file.
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := requestFromFixture(catalog[0].(obj))
			tc.edit(&r)
			if got, err := CheckRequest(r, requestIdentityFromFixture(catalog[4].(obj))); err == nil || got != nil {
				t.Fatalf("invalid domain admitted: %v", err)
			}
		})
	}
}

func TestCausalPrefixAndOwnership(t *testing.T) {
	catalog, _ := fixtures(t)
	// Legal drives must hold throughout the complete prefix. In T4 d=0 at
	// reset and d=1 at the checked edge, so d=1 as a legal condition rejects
	// the earlier reset even though the final event satisfies the predicate.
	for _, tc := range []struct {
		name   string
		change func(*api.Request)
		wantOK bool
	}{
		{"legal-through-reset", func(r *api.Request) {
			r.Comparison.Legal = []api.Predicate{{Source: "exogenous_input", Sample: "current", Port: "d", Equals: bits("1")}}
		}, false},
		{"valid-only-final", func(r *api.Request) {
			r.Comparison.ValidityScope = "data_only"
			r.Comparison.Valid = []api.Predicate{{Source: "exogenous_input", Sample: "current", Port: "d", Equals: bits("1")}}
		}, true},
		{"invalid-final", func(r *api.Request) {
			r.Comparison.ValidityScope = "data_only"
			r.Comparison.Valid = []api.Predicate{{Source: "exogenous_input", Sample: "current", Port: "d", Equals: bits("0")}}
		}, false},
		{"reset-legal-conflict", func(r *api.Request) {
			r.Comparison.Legal = []api.Predicate{{Source: "exogenous_input", Sample: "current", Port: "rst", Equals: bits("0")}}
		}, false},
		{"clock-predicate", func(r *api.Request) {
			r.Comparison.Legal = []api.Predicate{{Source: "exogenous_input", Sample: "current", Port: "clk", Equals: bits("1")}}
		}, false},
		{"old-state-dependency", func(r *api.Request) { r.ReferenceReview.Signals[0].Deps = []string{"q", "d", "rst"} }, true},
		{"clock-as-data", func(r *api.Request) { r.ReferenceReview.Signals[0].Deps = []string{"clk"} }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := requestFromFixture(catalog[1].(obj))
			tc.change(&raw)
			r, err := CheckRequest(raw, requestIdentityFromFixture(catalog[5].(obj)))
			if err == nil {
				steps, target, hash := prefixFromFixture(catalog[5].(obj))
				_, err = r.CheckPrefix(steps, target, hash)
			}
			if (err == nil) != tc.wantOK {
				t.Fatalf("want ok=%v, got %v", tc.wantOK, err)
			}
		})
	}
	for _, tc := range []struct {
		name   string
		change func(*[]api.Step, *api.Target)
	}{
		{"missing input", func(s *[]api.Step, _ *api.Target) { (*s)[0].Inputs = (*s)[0].Inputs[:2] }},
		{"duplicate logical input", func(s *[]api.Step, _ *api.Target) { (*s)[0].Inputs[1] = (*s)[0].Inputs[0] }},
		{"wrong width", func(s *[]api.Step, _ *api.Target) { (*s)[1].Inputs[1].Value = bits("10") }},
		{"reordered samples", func(s *[]api.Step, _ *api.Target) { (*s)[0], (*s)[1] = (*s)[1], (*s)[0] }},
		{"clock low", func(s *[]api.Step, _ *api.Target) { (*s)[0].Inputs[0].Value = bits("0") }},
		{"target not final", func(_ *[]api.Step, target *api.Target) { target.Step = 0 }},
		{"target input", func(_ *[]api.Step, target *api.Target) { target.Output = "d" }},
		{"target out of range", func(_ *[]api.Step, target *api.Target) { target.Bit = 1 }},
		{"extra sample", func(s *[]api.Step, _ *api.Target) { *s = append(*s, (*s)[1]) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, _ := checkedFixture(t, catalog, true)
			steps, target, hash := prefixFromFixture(catalog[5].(obj))
			tc.change(&steps, &target)
			if _, err := r.CheckPrefix(steps, target, hash); err == nil {
				t.Fatal("invalid prefix admitted")
			}
		})
	}
	// The constructor retains its own comparison/inspection/schedule and
	// input maps. Mutating a former caller-owned slice after admission must
	// not change what the request or replay evaluator sees.
	raw := requestFromFixture(catalog[1].(obj))
	r, err := CheckRequest(raw, requestIdentityFromFixture(catalog[5].(obj)))
	if err != nil {
		t.Fatal(err)
	}
	raw.Comparison.Schedule.FirstCheck = 255
	raw.Comparison.Ports[2].RequiredMask = bits("0")
	raw.Comparison.Reference.Files[0].Path = "../tampered"
	raw.ReferenceReview.Signals[0].Deps[0] = "injected"
	raw.ReferenceReview.Signals[0].Reset = bits("1")
	if r.request.Comparison.Reference.Files[0].Path != "dut.sv" || r.request.ReferenceReview.Signals[0].Deps[0] == "injected" {
		t.Fatal("bound request borrowed mutable structures")
	}
	steps, target, hash := prefixFromFixture(catalog[5].(obj))
	prefix, err := r.CheckPrefix(steps, target, hash)
	if err != nil {
		t.Fatal(err)
	}
	steps[1].Inputs[1].Value = bits("0")
	obs := catalog[3].(obj)
	if _, err := prefix.CheckReplay(observationFromFixture(obs), replayIdentityFromFixture(obs)); err != nil {
		t.Fatalf("bound prefix changed: %v", err)
	}
}

func TestReplayAdversarialTypedEvidence(t *testing.T) {
	catalog, _ := fixtures(t)
	_, prefix := checkedFixture(t, catalog, true)
	v := catalog[3].(obj)
	expected := replayIdentityFromFixture(v)
	for _, tc := range []struct {
		name   string
		change func(*api.ReplayObservation)
	}{
		{"wrong run", func(o *api.ReplayObservation) { o.RunID = "wrong" }},
		{"wrong request", func(o *api.ReplayObservation) { o.RequestID = "other" }},
		{"wrong attempt", func(o *api.ReplayObservation) { o.AttemptID = strings.Repeat("0", 64) }},
		{"wrong comparison", func(o *api.ReplayObservation) { o.ComparisonHash = strings.Repeat("0", 64) }},
		{"wrong capability", func(o *api.ReplayObservation) { o.CapabilityHash = strings.Repeat("0", 64) }},
		{"wrong prefix", func(o *api.ReplayObservation) { o.PrefixHash = strings.Repeat("0", 64) }},
		{"wrong target", func(o *api.ReplayObservation) { o.Target.Bit = 1 }},
		{"wrong review", func(o *api.ReplayObservation) { o.Reference.ReviewHash = o.Candidate.ReviewHash }},
		{"wrong trusted observer", func(o *api.ReplayObservation) { o.Reference.ObserverHash = strings.Repeat("0", 64) }},
		{"one invocation presented twice", func(o *api.ReplayObservation) { o.Candidate.InvocationID = o.Reference.InvocationID }},
		{"wrong simulator", func(o *api.ReplayObservation) { o.Reference.SimulatorBuild = strings.Repeat("0", 64) }},
		{"partial completion", func(o *api.ReplayObservation) { o.Reference.Completion = "truncated" }},
		{"missing exit", func(o *api.ReplayObservation) { o.Reference.ExitCode = nil }},
		{"failed exit", func(o *api.ReplayObservation) { n := 4; o.Reference.ExitCode = &n }},
		{"missing reset sample", func(o *api.ReplayObservation) { o.Reference.Samples = o.Reference.Samples[1:] }},
		{"wrong schedule", func(o *api.ReplayObservation) { o.Reference.Samples[0].SimNS = 2 }},
		{"input mismatch", func(o *api.ReplayObservation) { o.Reference.Samples[1].Inputs[1].Value = observedBits("0") }},
		{"missing dependency", func(o *api.ReplayObservation) { o.Reference.Samples[0].Signals = nil }},
		{"unknown dependency", func(o *api.ReplayObservation) { o.Reference.Samples[0].Signals[0].Value = observedBits("x") }},
		{"unknown output", func(o *api.ReplayObservation) { o.Reference.Samples[1].Outputs[0].Value = observedBits("z") }},
		{"reset contradiction", func(o *api.ReplayObservation) {
			o.Reference.Samples[0].Signals[0].Value = observedBits("1")
			o.Reference.Samples[0].Outputs[0].Value = observedBits("1")
		}},
		{"output alias contradiction", func(o *api.ReplayObservation) { o.Reference.Samples[1].Signals[0].Value = observedBits("0") }},
		{"equal checked output", func(o *api.ReplayObservation) {
			o.Reference.Samples[1].Signals[0].Value = observedBits("0")
			o.Reference.Samples[1].Outputs[0].Value = observedBits("0")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			obs := observationFromFixture(v)
			tc.change(&obs)
			if got, err := prefix.CheckReplay(obs, expected); err == nil || got != (ObservedDifference{}) {
				t.Fatalf("forged evidence admitted: %+v", got)
			}
		})
	}
	obs := observationFromFixture(v)
	forgedExpected := expected
	forgedExpected.Candidate.InvocationID = forgedExpected.Reference.InvocationID
	obs.Candidate.InvocationID = obs.Reference.InvocationID
	if _, err := prefix.CheckReplay(obs, forgedExpected); err == nil {
		t.Fatal("same invocation accepted even with matching claimed expectation")
	}
}

func TestTypedCapabilityQualificationRefusals(t *testing.T) {
	catalog, _ := fixtures(t)
	request, _ := checkedFixture(t, catalog, true)
	capFixture := catalog[12].(obj)["capability"].(obj)
	capHash := str(catalog[3].(obj), "capability_hash")
	approved := QualifiedCapability{Declaration: capabilityFromFixture(capFixture), Hash: capHash}
	for _, op := range []Operation{Prepare, Search, Replay} {
		if err := request.CheckCapability(capabilityFromFixture(capFixture), capHash, approved, op); err != nil {
			t.Fatalf("matching synthetic declaration %s: %v", op, err)
		}
	}
	if err := request.CheckCapability(capabilityFromFixture(capFixture), capHash, QualifiedCapability{}, Search); err == nil {
		t.Fatal("worker self-certified")
	}
	for _, tc := range []struct {
		name   string
		change func(*api.Capability)
	}{
		{"wrong semantic", func(c *api.Capability) { c.Semantic = "other" }},
		{"wrong protocol", func(c *api.Capability) { c.Protocol = "other" }},
		{"changed adapter build", func(c *api.Capability) { c.AdapterBuild = strings.Repeat("0", 64) }},
		{"changed host", func(c *api.Capability) { c.HostProfile = "another" }},
		{"changed configuration", func(c *api.Capability) { c.ConfigurationHash = strings.Repeat("0", 64) }},
		{"changed tool", func(c *api.Capability) { c.ToolBuilds[0].BuildHash = strings.Repeat("0", 64) }},
		{"changed qualification", func(c *api.Capability) { c.QualificationHash = strings.Repeat("0", 64) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := capabilityFromFixture(capFixture)
			tc.change(&c)
			if err := request.CheckCapability(c, capHash, approved, Search); err == nil {
				t.Fatal("stale identity accepted")
			}
		})
	}
	for _, tc := range []struct {
		name   string
		change func(*api.Capability)
	}{
		{"comb-only", func(c *api.Capability) { c.Scope = "comb" }},
		{"max depth", func(c *api.Capability) { c.MaxDepth = 1 }},
		{"unknown tool", func(c *api.Capability) { c.ToolBuilds[0].Tool = "unknown" }},
		{"duplicate tool", func(c *api.Capability) { c.ToolBuilds = append(c.ToolBuilds, c.ToolBuilds[0]) }},
		{"missing full prefix", func(c *api.Capability) {
			c.Features = slices.DeleteFunc(c.Features, func(s string) bool { return s == "full_prefix" })
		}},
		{"no observer", func(c *api.Capability) {
			c.Features = slices.DeleteFunc(c.Features, func(s string) bool { return s == "trusted_observer" })
		}},
		{"unknown feature", func(c *api.Capability) { c.Features = append(c.Features, "future") }},
		{"duplicate feature", func(c *api.Capability) { c.Features = append(c.Features, c.Features[0]) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := capabilityFromFixture(capFixture)
			tc.change(&c)
			if err := request.CheckCapability(c, capHash, QualifiedCapability{Declaration: c, Hash: capHash}, Replay); err == nil {
				t.Fatal("unsupported requirement accepted even with matching declaration")
			}
		})
	}
	comb, _ := checkedFixture(t, catalog, false)
	c := capabilityFromFixture(capFixture)
	c.MaxWidth = 1
	if err := comb.CheckCapability(c, capHash, QualifiedCapability{Declaration: c, Hash: capHash}, Search); err == nil {
		t.Fatal("width capability ignored")
	}
}
