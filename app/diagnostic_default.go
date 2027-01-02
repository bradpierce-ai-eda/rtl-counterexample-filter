package app

import (
	"context"
	"errors"
	"fmt"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

// DefaultDiagnosticCapability is a synthetic fixture declaration, not a claim of
// installed Yosys/ABC/other tools. The consumer compares this separately
// authored declaration against the immutable D0 hello record.
func DefaultDiagnosticCapability() api.Capability {
	return api.Capability{
		Protocol: api.WorkerProtocol, Semantic: api.ComparisonContract,
		AdapterBuild: "85ed1cb6bbf8117f55d4115fd6780904ba706f52d5abfe839b0586317fa01877",
		ToolBuilds: []api.ToolBuild{
			{Tool: "yosys", BuildHash: "f191c6da2e2d983ad000ff9fc42aaabf7d4cd77082fb43a1d51f6118239ab60b"},
			{Tool: "abc", BuildHash: "9191d1ae344b9eb3b1d0efdd3da223d4a00066c1f5d000d2bb08152db8f8861d"},
			{Tool: "sby", BuildHash: "d71bef2495a2a06ffa584af9ac489d9429674aeab7b4d8703d82a4b8a3c76aa4"},
			{Tool: "iverilog", BuildHash: "7f8027c30d1a1b80e34f18fcfbd3f24593dee3f24f64dd450d074038b8c74ca6"},
			{Tool: "vvp", BuildHash: "8cb4644a8f40925ee3eab83c7adb9764f33e62613a0a0a8b89f6a080f3f6454a"},
		},
		HostProfile: "synthetic_only", Scope: "comb_seq", PrepFormat: api.PreparationFormat, MaxDepth: 256, MaxWidth: 4096,
		ConfigurationHash: "36c7ffa6cb3157b8a4f03008333b57fb868f9d4d880526a27c47f927bfe9ba04",
		QualificationHash: "c4fa8268c04803c65ed219832794432f94d12977c3b03e7dd683859f65d660a3",
		Features:          []string{"prep", "search", "replay", "inspected_binary", "separate_contexts", "comb", "seq_sync_reset", "current_exogenous", "full_prefix", "trusted_observer", "bounded_cleanup"},
	}
}

// DefaultDiagnosticFactory is the explicitly selected S1 synthetic T2/T4 default.
// It never reads or executes RTL, creates a subprocess, or authorizes a native job.
// Admission is limited to controlled fixture identity; it is not native qualification.
func DefaultDiagnosticFactory(context.Context) (DiagnosticOperations, error) {
	return DiagnosticOperations{
		Probe:  func(context.Context) (api.Capability, error) { return DefaultDiagnosticCapability(), nil },
		Search: scalarSearch, Replay: scalarReplay,
	}, nil
}

func fixtureBinding(port, bits string) api.Binding {
	v, err := api.NewBinaryValue(len(bits), bits)
	if err != nil {
		panic("invalid source-controlled scalar fixture")
	}
	return api.Binding{Port: port, Value: v}
}

func fixtureObserved(port, bits string) api.ObservedBinding {
	v, err := api.NewObservedValue(len(bits), bits)
	if err != nil {
		panic("invalid source-controlled scalar fixture")
	}
	return api.ObservedBinding{Path: port, Value: v}
}

// This is a fixture routing refusal, not source-custody or semantic
// validation. The consuming core still owns checked requests and identities.
// Require the controlled source/review markers rather than dispatching on an
// arbitrary caller-chosen request ID that happens to say T2 or T4.
func controlledFixture(r api.Request) bool {
	c := r.Comparison
	ref, cand := c.Reference, c.Candidate
	if c.Contract != api.ComparisonContract ||
		len(ref.Files) != 1 || len(cand.Files) != 1 ||
		ref.Files[0].Path != "dut.sv" || cand.Files[0].Path != "dut.sv" {
		return false
	}
	switch r.RequestID {
	case "T2_request":
		return r.CandidateID == "T2_candidate" && c.Mode == api.Combinational &&
			(((r.RunID == "example_T2" || r.RunID == "s1_assembled_diagnostic") && c.Authority == api.ExactReference) ||
				(r.RunID == "example_T2_reference_only" && c.Authority == api.ReferenceOnly)) &&
			ref.Files[0].SHA256 == "114445e6e754adeedd20e16e0ee342cc06365273d7ea37004fba924a700e1c14" &&
			cand.Files[0].SHA256 == "d7d74aad6b7260552bee8a7e48418d61cc317283ea41ad44986657a602d20f8d" &&
			r.ReferenceReview.ContextHash == "d5d02d68f386c3ab230c844f74964cc20dc528af1ff7fe6751d5c517cd768006" &&
			r.CandidateReview.ContextHash == "47698520e3ff225e64af90a7426ce57e9a1d26ec2d27c6e5f1cdc90a00f9e284"
	case "T4_request":
		return (r.RunID == "example_T4" || r.RunID == "s1_assembled_diagnostic") && r.CandidateID == "T4_candidate" &&
			c.Mode == api.Sequential && c.Authority == api.ExactReference &&
			ref.Files[0].SHA256 == "982bb6bfa8619689d8d60062fad4630170b6ad883723846d610fc7b9444dd23a" &&
			cand.Files[0].SHA256 == "16dd40e4e238dcaccfbd1c65f09cf72f008e62c41a3d9d24e295e27dcc12c057" &&
			r.ReferenceReview.ContextHash == "96e102e25435843e45bec0a09aa805da7badc709d77eb7854bb49826983d4412" &&
			r.CandidateReview.ContextHash == "3af843f7895dda910850a76a33955b125173770f9f1593a3ec4fd6444e5131d5"
	default:
		return false
	}
}

func scalarSearch(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
	if !controlledFixture(in.Request) {
		return api.DiagnosticProposal{}, errors.New("controlled fixture not applicable")
	}
	p := api.DiagnosticProposal{RunID: in.Request.RunID, RequestID: in.Request.RequestID, AttemptID: in.AttemptID,
		ComparisonHash: in.ComparisonHash, SearchBuild: in.SearchBuild, ToolRunID: in.ToolRunID}
	switch in.Request.RequestID {
	case "T2_request":
		for n := 0; n < 16; n++ {
			if ctx.Err() != nil {
				return api.DiagnosticProposal{}, ctx.Err()
			}
			if n == 15 {
				p.Steps = []api.Step{{Index: 0, Inputs: []api.Binding{fixtureBinding("a", fmt.Sprintf("%04b", n))}}}
				p.Target = api.Target{Step: 0, Event: api.CombSettled, Output: "y", Bit: 0}
				return p, nil
			}
		}
	case "T4_request":
		if in.Request.Budget.Depth >= 2 {
			p.Steps = []api.Step{
				{Index: 0, Inputs: []api.Binding{fixtureBinding("clk", "1"), fixtureBinding("d", "0"), fixtureBinding("rst", "1")}},
				{Index: 1, Inputs: []api.Binding{fixtureBinding("clk", "1"), fixtureBinding("d", "1"), fixtureBinding("rst", "0")}},
			}
			p.Target = api.Target{Step: 1, Event: api.PostRisingSettled, Output: "q", Bit: 0}
			return p, nil
		}
	}
	return api.DiagnosticProposal{}, errors.New("controlled fixture not applicable")
}

func scalarSide(in api.DiagnosticReplayInput, id api.DiagnosticSideInvocation, reference bool) api.ObservationSide {
	zero := 0
	s := api.ObservationSide{ContextHash: id.ContextHash, ReviewHash: id.ReviewHash, ObserverHash: id.ObserverHash,
		InvocationID: id.InvocationID, SimulatorBuild: id.SimulatorBuild, Completion: "complete", ExitCode: &zero}
	for _, step := range in.Steps {
		values := make(map[string]string)
		sample := api.Sample{Index: step.Index, Event: in.Target.Event}
		for _, b := range step.Inputs {
			values[b.Port] = b.Value.Bits()
			sample.Inputs = append(sample.Inputs, fixtureObserved(b.Port, b.Value.Bits()))
		}
		value := "0"
		name := "y"
		sample.SimNS = 1
		if in.Request.RequestID == "T4_request" {
			name = "q"
			sample.SimNS = 10*step.Index + 3
			if reference && values["rst"] == "0" && values["d"] == "1" {
				value = "1"
			}
		} else if reference && values["a"] == "1111" {
			value = "1"
		}
		sample.Outputs = []api.ObservedBinding{fixtureObserved(name, value)}
		sample.Signals = []api.ObservedBinding{fixtureObserved(name, value)}
		s.Samples = append(s.Samples, sample)
	}
	return s
}

func scalarReplay(ctx context.Context, in api.DiagnosticReplayInput) (api.ReplayObservation, error) {
	if err := ctx.Err(); err != nil {
		return api.ReplayObservation{}, err
	}
	if !controlledFixture(in.Request) {
		return api.ReplayObservation{}, errors.New("controlled fixture not applicable")
	}
	return api.ReplayObservation{RunID: in.Request.RunID, RequestID: in.Request.RequestID, AttemptID: in.AttemptID,
		ComparisonHash: in.ComparisonHash, CapabilityHash: in.CapabilityHash, PrefixHash: in.PrefixHash, Target: in.Target,
		Reference: scalarSide(in, in.Reference, true), Candidate: scalarSide(in, in.Candidate, false)}, nil
}
