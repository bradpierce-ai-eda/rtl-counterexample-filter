package adaptertest

import (
	"context"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
)

// ControlledCapability is a synthetic fixture declaration, not a claim of
// installed Yosys/ABC/other tools. The consumer compares this separately
// authored declaration against the immutable D0 hello record.
func ControlledCapability() api.Capability {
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

// ScalarDiagnosticFactory retains the original shared fixture API and now
// exercises the explicitly selected in-tree diagnostic default.
func ScalarDiagnosticFactory(ctx context.Context) (app.DiagnosticOperations, error) {
	return app.DefaultDiagnosticFactory(ctx)
}
