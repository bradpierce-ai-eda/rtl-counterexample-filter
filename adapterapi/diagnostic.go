package adapterapi

import "context"

// DiagnosticOperationRequest carries a checked, detached request and a
// separately issued invocation identity. It is for the prerelease controlled
// diagnostic seam, not a claim of native source custody or dispatch permission.
type DiagnosticOperationRequest struct {
	Request                   Request
	AttemptID, ComparisonHash string
}

type DiagnosticSearchInput struct {
	DiagnosticOperationRequest
	SearchBuild, ToolRunID string
}

// DiagnosticProposal is a proposal only. It cannot carry a verdict,
// preparation authorization, or a claim of publication. The consuming core
// establishes legality, the normalized prefix identity, and replay eligibility.
type DiagnosticProposal struct {
	RunID, RequestID, AttemptID, ComparisonHash string
	SearchBuild, ToolRunID                      string
	Steps                                       []Step
	Target                                      Target
}

// DiagnosticSideInvocation is provisioned independently by the receiver;
// a returned observation must bind to these exact original-context fields.
type DiagnosticSideInvocation struct {
	ContextHash, ReviewHash, ObserverHash string
	InvocationID, SimulatorBuild          string
}

type DiagnosticReplayInput struct {
	DiagnosticOperationRequest
	PrefixHash, CapabilityHash string
	Steps                      []Step
	Target                     Target
	Reference, Candidate       DiagnosticSideInvocation
}

// These narrow callback contracts are exercised only with controlled local
// diagnostic fixtures. They must cooperate with the supplied context and
// return detached, stable values. Native operation, process/cleanup and full
// consumer qualification are separate obligations.
type DiagnosticSearch func(context.Context, DiagnosticSearchInput) (DiagnosticProposal, error)
type DiagnosticReplay func(context.Context, DiagnosticReplayInput) (ReplayObservation, error)
