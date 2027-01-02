package app

import (
	"context"
	"reflect"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

// DiagnosticRole selects exactly one controlled operation for substitution.
// It is not a worker role or configuration-driven plugin loader.
type DiagnosticRole string

const (
	DiagnosticSearchRole DiagnosticRole = "search"
	DiagnosticReplayRole DiagnosticRole = "replay"
)

// ComposeDiagnosticFactory substitutes exactly one trusted compile-time
// factory's operation while retaining the other explicitly selected S1
// diagnostic default. Both declarations must independently admit the fixed
// synthetic fixture identity. No constructor, probe or selected operation may
// fall back to a default when the replacement fails. Nothing here runs RTL
// or configures an ordinary runtime worker.
func ComposeDiagnosticFactory(role DiagnosticRole, replacement DiagnosticOperationFactory) (DiagnosticOperationFactory, error) {
	if (role != DiagnosticSearchRole && role != DiagnosticReplayRole) || replacement == nil {
		return nil, ErrRegistration
	}
	return func(ctx context.Context) (DiagnosticOperations, error) {
		if !currentContext(ctx) {
			return DiagnosticOperations{}, ErrContext
		}
		defaults, err := DefaultDiagnosticFactory(ctx)
		if err != nil || defaults.Probe == nil || defaults.Search == nil || defaults.Replay == nil {
			return DiagnosticOperations{}, ErrAdmission
		}
		if !currentContext(ctx) {
			return DiagnosticOperations{}, ErrContext
		}
		custom, err := replacement(ctx)
		if err != nil || custom.Probe == nil ||
			(role == DiagnosticSearchRole && custom.Search == nil) ||
			(role == DiagnosticReplayRole && custom.Replay == nil) {
			return DiagnosticOperations{}, ErrAdmission
		}
		if !currentContext(ctx) {
			return DiagnosticOperations{}, ErrContext
		}
		ops := DiagnosticOperations{
			Search: defaults.Search, Replay: defaults.Replay,
			Probe: func(ctx context.Context) (api.Capability, error) {
				if !currentContext(ctx) {
					return api.Capability{}, ErrContext
				}
				// A factory cannot substitute its own expectation for the
				// separately fixed fixture identity. The outer registry also
				// checks the independently provisioned caller declaration.
				expected := DefaultDiagnosticCapability()
				for _, probe := range []DiagnosticProbe{defaults.Probe, custom.Probe} {
					observed, err := probe(ctx)
					if !currentContext(ctx) {
						return api.Capability{}, ErrContext
					}
					if err != nil || !reflect.DeepEqual(expected, observed) {
						// Retain app's redaction boundary for private errors.
						return api.Capability{}, ErrAdmission
					}
				}
				return expected, nil
			},
		}
		if role == DiagnosticSearchRole {
			ops.Search = func(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
				if !controlledFixture(in.Request) {
					return api.DiagnosticProposal{}, ErrOperation
				}
				return custom.Search(ctx, in)
			}
		} else {
			ops.Replay = func(ctx context.Context, in api.DiagnosticReplayInput) (api.ReplayObservation, error) {
				if !controlledFixture(in.Request) {
					return api.ReplayObservation{}, ErrOperation
				}
				return custom.Replay(ctx, in)
			}
		}
		return ops, nil
	}, nil
}
