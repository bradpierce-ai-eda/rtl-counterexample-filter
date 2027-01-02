package adaptertest

import (
	"context"
	"errors"
	"testing"
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
)

// CheckDiagnosticComposition qualifies the S1-specific default/substitution
// boundary without weakening the existing frozen-catalog consumer oracle.
func CheckDiagnosticComposition(t *testing.T, catalogPath string) {
	t.Helper()
	s, err := loadCatalog(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	c := s.cases[0]
	if f, err := app.ComposeDiagnosticFactory("unknown", app.DefaultDiagnosticFactory); f != nil || err != app.ErrRegistration {
		t.Fatal("unknown substitution role accepted")
	}
	if f, err := app.ComposeDiagnosticFactory(app.DiagnosticSearchRole, nil); f != nil || err != app.ErrRegistration {
		t.Fatal("nil substitution accepted")
	}
	compose := func(t *testing.T, role app.DiagnosticRole, replacement app.DiagnosticOperationFactory) app.DiagnosticOperationFactory {
		t.Helper()
		f, err := app.ComposeDiagnosticFactory(role, replacement)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	for _, role := range []app.DiagnosticRole{app.DiagnosticSearchRole, app.DiagnosticReplayRole} {
		t.Run(string(role)+"_exact_substitution_and_default_retained", func(t *testing.T) {
			called := 0
			f := compose(t, role, func(ctx context.Context) (app.DiagnosticOperations, error) {
				ops, err := app.DefaultDiagnosticFactory(ctx)
				if role == app.DiagnosticSearchRole {
					search := ops.Search
					ops.Search = func(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
						called++
						return search(ctx, in)
					}
					ops.Replay = nil
				} else {
					replay := ops.Replay
					ops.Replay = func(ctx context.Context, in api.DiagnosticReplayInput) (api.ReplayObservation, error) {
						called++
						return replay(ctx, in)
					}
					ops.Search = nil
				}
				return ops, err
			})
			checkCase(t, s, c, f, nil)
			if called != 1 {
				t.Fatalf("selected replacement used %d times", called)
			}
		})
		t.Run(string(role)+"_selected_failure_never_falls_back", func(t *testing.T) {
			called := 0
			f := compose(t, role, wrapOperations(app.DefaultDiagnosticFactory, func(ops *app.DiagnosticOperations) {
				if role == app.DiagnosticSearchRole {
					ops.Search = func(context.Context, api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
						called++
						return api.DiagnosticProposal{}, errors.New("private fixture sentinel")
					}
				} else {
					ops.Replay = func(context.Context, api.DiagnosticReplayInput) (api.ReplayObservation, error) {
						called++
						return api.ReplayObservation{}, errors.New("private fixture sentinel")
					}
				}
			}))
			checkCase(t, s, c, f, app.ErrOperation)
			if called != 1 {
				t.Fatal("selected operation not called")
			}
		})
		t.Run(string(role)+"_missing_selected_callback", func(t *testing.T) {
			f := compose(t, role, wrapOperations(app.DefaultDiagnosticFactory, func(ops *app.DiagnosticOperations) {
				if role == app.DiagnosticSearchRole {
					ops.Search = nil
				} else {
					ops.Replay = nil
				}
			}))
			checkCase(t, s, c, f, app.ErrAdmission)
		})
	}
	for _, mode := range []string{"constructor_denied", "probe_denied", "nil_probe", "stale_config", "wrong_host", "stale_build"} {
		t.Run(mode+"_no_dispatch", func(t *testing.T) {
			called := false
			f := compose(t, app.DiagnosticSearchRole, func(ctx context.Context) (app.DiagnosticOperations, error) {
				if mode == "constructor_denied" {
					return app.DiagnosticOperations{}, errors.New("private fixture constructor sentinel")
				}
				ops, err := app.DefaultDiagnosticFactory(ctx)
				ops.Search = func(context.Context, api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
					called = true
					return api.DiagnosticProposal{}, nil
				}
				ops.Probe = func(context.Context) (api.Capability, error) {
					capability := ControlledCapability()
					switch mode {
					case "probe_denied":
						return api.Capability{}, errors.New("private fixture probe sentinel")
					case "stale_config":
						capability.ConfigurationHash = capability.AdapterBuild
					case "wrong_host":
						capability.HostProfile = "not-synthetic"
					case "stale_build":
						capability.AdapterBuild = capability.ConfigurationHash
					}
					return capability, nil
				}
				if mode == "nil_probe" {
					ops.Probe = nil
				}
				return ops, err
			})
			checkCase(t, s, c, f, app.ErrAdmission)
			if called {
				t.Fatal("unadmitted replacement called")
			}
		})
	}
	t.Run("late_private_probe_no_dispatch", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		entered := false
		f := compose(t, app.DiagnosticSearchRole, wrapOperations(app.DefaultDiagnosticFactory, func(ops *app.DiagnosticOperations) {
			ops.Probe = func(context.Context) (api.Capability, error) {
				entered = true
				cancel()
				return ControlledCapability(), nil
			}
			ops.Search = func(context.Context, api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
				t.Fatal("late replacement called")
				return api.DiagnosticProposal{}, nil
			}
		}))
		if err := runDiagnosticCase(ctx, s, c, f); err != app.ErrContext || !entered {
			t.Fatalf("late private probe produced %v", err)
		}
	})
	t.Run("off_fixture_request_refused_default_and_composition", func(t *testing.T) {
		for _, role := range []app.DiagnosticRole{app.DiagnosticSearchRole, app.DiagnosticReplayRole} {
			called := false
			f := compose(t, role, wrapOperations(app.DefaultDiagnosticFactory, func(ops *app.DiagnosticOperations) {
				ops.Search = func(context.Context, api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
					called = true
					return api.DiagnosticProposal{}, nil
				}
				ops.Replay = func(context.Context, api.DiagnosticReplayInput) (api.ReplayObservation, error) {
					called = true
					return api.ReplayObservation{}, nil
				}
			}))
			for _, factory := range []app.DiagnosticOperationFactory{app.DefaultDiagnosticFactory, f} {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				session, err := openDiagnostic(ctx, s, factory)
				if err != nil {
					cancel()
					t.Fatal(err)
				}
				in := searchInput(c)
				// Same fixture request ID, wrong source identity.
				in.Request.Comparison.Reference.Files[0].SHA256 = in.Request.Comparison.Candidate.Files[0].SHA256
				_, searchErr := session.Search(in)
				_, replayErr := session.Replay(api.DiagnosticReplayInput{DiagnosticOperationRequest: in.DiagnosticOperationRequest})
				cancel()
				if searchErr != app.ErrOperation || replayErr != app.ErrOperation || called {
					t.Fatal("off-fixture input reached an operation")
				}
			}
		}
	})
}
