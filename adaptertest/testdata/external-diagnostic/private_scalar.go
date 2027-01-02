package main

import (
	"context"
	"fmt"
	"strconv"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
)

// Independently authored synthetic declaration, never actual tool identity.
func privateFixtureCapability() api.Capability {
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

// Independently implemented private synthetic fixture, not an alias of
// the in-tree adapter. Only frozen scalar T2/T4 semantics are supported.
func privateScalarFactory(context.Context) (app.DiagnosticOperations, error) {
	return app.DiagnosticOperations{
		Probe:  func(context.Context) (api.Capability, error) { return privateFixtureCapability(), nil },
		Search: privateSearch, Replay: privateReplay,
	}, nil
}
func privateBinding(name, bits string) api.Binding {
	value, err := api.NewBinaryValue(len(bits), bits)
	if err != nil {
		panic("invalid controlled fixture binary")
	}
	return api.Binding{Port: name, Value: value}
}
func privateObserved(name, bits string) api.ObservedBinding {
	value, err := api.NewObservedValue(len(bits), bits)
	if err != nil {
		panic("invalid controlled fixture observation")
	}
	return api.ObservedBinding{Path: name, Value: value}
}
func privateSearch(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
	if err := ctx.Err(); err != nil {
		return api.DiagnosticProposal{}, err
	}
	p := api.DiagnosticProposal{RunID: in.Request.RunID, RequestID: in.Request.RequestID, AttemptID: in.AttemptID,
		ComparisonHash: in.ComparisonHash, SearchBuild: in.SearchBuild, ToolRunID: in.ToolRunID}
	switch in.Request.RequestID {
	case "T2_request":
		p.Steps = []api.Step{{Index: 0, Inputs: []api.Binding{privateBinding("a", "1111")}}}
		p.Target = api.Target{Step: 0, Event: api.CombSettled, Output: "y", Bit: 0}
	case "T4_request":
		if in.Request.Budget.Depth < 2 {
			return api.DiagnosticProposal{}, fmt.Errorf("controlled fixture depth")
		}
		for n := 0; n < 2; n++ {
			p.Steps = append(p.Steps, api.Step{Index: n, Inputs: []api.Binding{
				privateBinding("clk", "1"), privateBinding("d", strconv.Itoa(n)), privateBinding("rst", strconv.Itoa(1-n)),
			}})
		}
		p.Target = api.Target{Step: 1, Event: api.PostRisingSettled, Output: "q", Bit: 0}
	default:
		return api.DiagnosticProposal{}, fmt.Errorf("controlled fixture not applicable")
	}
	return p, nil
}
func privateReplay(ctx context.Context, in api.DiagnosticReplayInput) (api.ReplayObservation, error) {
	if err := ctx.Err(); err != nil {
		return api.ReplayObservation{}, err
	}
	ref, cand := api.ObservationSide{}, api.ObservationSide{}
	for side, id := range map[*api.ObservationSide]api.DiagnosticSideInvocation{&ref: in.Reference, &cand: in.Candidate} {
		z := 0
		*side = api.ObservationSide{ContextHash: id.ContextHash, ReviewHash: id.ReviewHash, ObserverHash: id.ObserverHash, InvocationID: id.InvocationID,
			SimulatorBuild: id.SimulatorBuild, Completion: "complete", ExitCode: &z}
		q := "0"
		for _, step := range in.Steps {
			inputs := make(map[string]uint64)
			observed := []api.ObservedBinding{}
			for _, b := range step.Inputs {
				n, err := strconv.ParseUint(b.Value.Bits(), 2, 64)
				if err != nil {
					return api.ReplayObservation{}, err
				}
				inputs[b.Port] = n
				observed = append(observed, privateObserved(b.Port, b.Value.Bits()))
			}
			name, at := "y", 1
			switch in.Request.RequestID {
			case "T2_request":
				q = "0"
				if side == &ref && inputs["a"] == 15 {
					q = "1"
				}
			case "T4_request":
				name, at = "q", 3+10*step.Index
				if inputs["rst"] == 1 || side == &cand {
					q = "0"
				} else {
					q = strconv.FormatUint(inputs["d"], 2)
				}
			default:
				return api.ReplayObservation{}, fmt.Errorf("controlled fixture not applicable")
			}
			ob := privateObserved(name, q)
			side.Samples = append(side.Samples, api.Sample{Index: step.Index, Event: in.Target.Event, SimNS: at, Inputs: observed,
				Outputs: []api.ObservedBinding{ob}, Signals: []api.ObservedBinding{ob}})
		}
	}
	return api.ReplayObservation{RunID: in.Request.RunID, RequestID: in.Request.RequestID, AttemptID: in.AttemptID, ComparisonHash: in.ComparisonHash,
		CapabilityHash: in.CapabilityHash, PrefixHash: in.PrefixHash, Target: in.Target, Reference: ref, Candidate: cand}, nil
}

// The supplied factory has exactly the selected role; replay must come
// from the actual in-tree default, not from a private test alias.
func privateSearchComposition(ctx context.Context) (app.DiagnosticOperations, error) {
	f, err := app.ComposeDiagnosticFactory(app.DiagnosticSearchRole, func(ctx context.Context) (app.DiagnosticOperations, error) {
		ops, err := privateScalarFactory(ctx)
		ops.Replay = nil
		return ops, err
	})
	if err != nil {
		return app.DiagnosticOperations{}, err
	}
	return f(ctx)
}

func privateReplayComposition(ctx context.Context) (app.DiagnosticOperations, error) {
	f, err := app.ComposeDiagnosticFactory(app.DiagnosticReplayRole, func(ctx context.Context) (app.DiagnosticOperations, error) {
		ops, err := privateScalarFactory(ctx)
		ops.Search = nil
		return ops, err
	})
	if err != nil {
		return app.DiagnosticOperations{}, err
	}
	return f(ctx)
}
