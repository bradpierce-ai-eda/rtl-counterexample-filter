package adaptertest

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

// The unchanged D0 catalog is the normative fixture input and independent
// expectation. This development-only driver must refuse any substituted bytes.
const fixtureSHA = "275ce837193fcee83d9b51c48ddc3f8c6c4f49260cf85e5ffbfb59165a4262f5"
const capabilitySHA = "ac16c3e7e68d3aa90f586a9b82dca1dbeda7cb6e1a8d43f1dd8c69a75d6df7c4"

type diagnosticCase struct {
	name             string
	request          *core.CheckedRequest
	requestRecord    wire.Record
	binding          wire.RequestBinding
	identity         core.RequestIdentity
	expected         api.ReplayObservation
	searchBuild, run string
	result           []byte
}

type diagnosticSuite struct {
	cap      core.QualifiedCapability
	hello    wire.Record
	v        *wire.Validator
	cases    []diagnosticCase
	rawHello []byte
}

func loadCatalog(path string) (diagnosticSuite, error) {
	var s diagnosticSuite
	f, err := os.Open(path)
	if err != nil {
		return s, errors.New("frozen diagnostic fixture inaccessible")
	}
	raw, err := io.ReadAll(io.LimitReader(f, 1<<20))
	closeErr := f.Close()
	if err != nil || closeErr != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != fixtureSHA {
		return s, errors.New("frozen diagnostic fixture identity mismatch")
	}
	var catalog struct {
		Accept []json.RawMessage `json:"structural_accept"`
	}
	if json.Unmarshal(raw, &catalog) != nil || len(catalog.Accept) != 21 {
		return s, errors.New("frozen diagnostic fixture layout")
	}
	s.v, err = wire.NewBundledValidator()
	if err != nil {
		return s, err
	}
	s.hello, err = s.v.Validate("worker", catalog.Accept[12])
	if err != nil {
		return s, err
	}
	s.rawHello = catalog.Accept[12]
	hash, err := wire.HelloCapabilityIdentity(s.hello)
	if err != nil || hash != capabilitySHA {
		return s, errors.New("frozen capability identity mismatch")
	}
	declaration, err := wire.TypedHelloCapability(s.hello)
	if err != nil {
		return s, err
	}
	s.cap = core.QualifiedCapability{Declaration: declaration, Hash: hash}
	for i, name := range []string{"T2", "T4"} {
		rec, err := s.v.Validate("request", catalog.Accept[i])
		if err != nil {
			return s, err
		}
		obs, err := s.v.Validate("replay_observation", catalog.Accept[i+2])
		if err != nil {
			return s, err
		}
		expected, err := wire.TypedReplay(obs)
		if err != nil {
			return s, err
		}
		witness, err := s.v.Validate("witness", catalog.Accept[i+4])
		if err != nil {
			return s, err
		}
		prefix, err := wire.WitnessPrefixIdentity(witness)
		if err != nil || prefix != expected.PrefixHash || expected.CapabilityHash != hash {
			return s, errors.New("frozen diagnostic prefix/capability binding")
		}
		var search struct {
			SearchBuild string `json:"search_build"`
			ToolRunID   string `json:"tool_run_id"`
		}
		if json.Unmarshal(catalog.Accept[i+4], &search) != nil {
			return s, errors.New("frozen witness binding")
		}
		// Independently fixed fixture identity from the normative observation
		// and the specified D0 candidate and budget, never returned adapter data.
		identity := core.RequestIdentity{
			RunID: "example_" + name, RequestID: name + "_request", CandidateID: name + "_candidate",
			AttemptID: expected.AttemptID, ComparisonHash: expected.ComparisonHash,
			ReferenceHash: expected.Reference.ContextHash, CandidateHash: expected.Candidate.ContextHash,
			ReferenceReviewHash: expected.Reference.ReviewHash, CandidateReviewHash: expected.Candidate.ReviewHash,
		}
		depth := 1
		if name == "T4" {
			depth = 8
		}
		binding := wire.RequestBinding{Identity: identity, Authority: api.ExactReference,
			Budget: api.Budget{DeadlineMS: 30000, Depth: depth}}
		request, err := wire.CheckCurrentRequest(rec, binding)
		if err != nil {
			return s, err
		}
		// Independent oracle target and genuine frozen result bytes.
		result, err := s.v.Validate("result", catalog.Accept[i+6])
		if err != nil {
			return s, err
		}
		payload, err := result.JSON()
		if err != nil {
			return s, err
		}
		s.cases = append(s.cases, diagnosticCase{name: name, request: request, requestRecord: rec, binding: binding, identity: identity, expected: expected,
			searchBuild: search.SearchBuild, run: search.ToolRunID, result: payload})
	}
	return s, nil
}

func diagnosticSelection(s diagnosticSuite) app.DiagnosticSelection {
	return app.DiagnosticSelection{API: app.DiagnosticOperationsAPI, Name: "controlled", Expected: s.cap.Declaration}
}

func openDiagnostic(ctx context.Context, s diagnosticSuite, f app.DiagnosticOperationFactory) (*app.DiagnosticSession, error) {
	reg, err := app.NewDiagnosticOperationRegistry([]app.DiagnosticOperationRegistration{{Name: "controlled", Factory: f}})
	if err != nil {
		return nil, err
	}
	return reg.Open(ctx, diagnosticSelection(s))
}

func invocation(side api.ObservationSide) api.DiagnosticSideInvocation {
	return api.DiagnosticSideInvocation{
		ContextHash: side.ContextHash, ReviewHash: side.ReviewHash, ObserverHash: side.ObserverHash,
		InvocationID: side.InvocationID, SimulatorBuild: side.SimulatorBuild,
	}
}

func sideIdentity(side api.ObservationSide) core.SideExecutionIdentity {
	return core.SideExecutionIdentity{ObserverHash: side.ObserverHash, InvocationID: side.InvocationID, SimulatorBuild: side.SimulatorBuild}
}

func cloneSteps(steps []api.Step) []api.Step {
	out := slices.Clone(steps)
	for i := range out {
		out[i].Inputs = slices.Clone(out[i].Inputs)
	}
	return out
}

func searchInput(c diagnosticCase) api.DiagnosticSearchInput {
	return api.DiagnosticSearchInput{
		DiagnosticOperationRequest: operationRequest(c), SearchBuild: c.searchBuild, ToolRunID: c.run,
	}
}

func operationRequest(c diagnosticCase) api.DiagnosticOperationRequest {
	return api.DiagnosticOperationRequest{Request: c.request.OwnedRequest(), AttemptID: c.identity.AttemptID,
		ComparisonHash: c.identity.ComparisonHash}
}

var (
	errProposalBinding = errors.New("diagnostic proposal invocation mismatch")
	errPrefix          = errors.New("diagnostic prefix refused")
	errReplay          = errors.New("diagnostic observation refused")
	errExpectation     = errors.New("diagnostic frozen expectation mismatch")
)

type diagnosticObserved struct {
	proposal api.DiagnosticProposal
	replay   api.ReplayObservation
}

func runDiagnosticCase(ctx context.Context, s diagnosticSuite, c diagnosticCase, f app.DiagnosticOperationFactory) error {
	_, err := observeDiagnosticCase(ctx, s, c, f)
	return err
}

// observeDiagnosticCase preserves the same independent oracle while returning
// the actual typed values, never substituted frozen result/observation bytes.
func observeDiagnosticCase(ctx context.Context, s diagnosticSuite, c diagnosticCase, f app.DiagnosticOperationFactory) (diagnosticObserved, error) {
	var out diagnosticObserved
	// The fixture hello must satisfy actual semantic/capability checks for
	// both operations before callbacks become visible.
	for _, op := range []core.Operation{core.Search, core.Replay} {
		if err := wire.CheckHelloCapability(s.hello, c.request, s.cap, op); err != nil {
			return out, err
		}
	}
	session, err := openDiagnostic(ctx, s, f)
	if err != nil {
		return out, err
	}
	proposal, err := session.Search(searchInput(c))
	if err != nil {
		return out, err
	}
	if proposal.RunID != c.identity.RunID || proposal.RequestID != c.identity.RequestID ||
		proposal.AttemptID != c.identity.AttemptID || proposal.ComparisonHash != c.identity.ComparisonHash ||
		proposal.SearchBuild != c.searchBuild || proposal.ToolRunID != c.run {
		return out, errProposalBinding
	}
	digest, err := wire.PrefixIdentityForSteps(c.identity.ComparisonHash, proposal.Steps)
	if err != nil {
		return out, errPrefix
	}
	checked, err := c.request.CheckBoundPrefix(proposal.RunID, proposal.AttemptID, proposal.ComparisonHash, proposal.Steps, proposal.Target, digest)
	if err != nil {
		return out, errPrefix
	}
	// At this point the proposal is legal, not confirmed. The same
	// frozen case expects this exact prefix and target.
	if digest != c.expected.PrefixHash || proposal.Target != c.expected.Target {
		return out, errExpectation
	}
	input := api.DiagnosticReplayInput{
		DiagnosticOperationRequest: operationRequest(c),
		PrefixHash:                 digest, CapabilityHash: s.cap.Hash, Steps: cloneSteps(proposal.Steps), Target: proposal.Target,
		Reference: invocation(c.expected.Reference), Candidate: invocation(c.expected.Candidate),
	}
	observation, err := session.Replay(input)
	if err != nil {
		return out, err
	}
	identity := core.ReplayIdentity{CapabilityHash: s.cap.Hash,
		Reference: sideIdentity(c.expected.Reference), Candidate: sideIdentity(c.expected.Candidate)}
	difference, err := checked.CheckReplay(observation, identity)
	if err != nil {
		return out, errReplay
	}
	// Independent D0 T2 and T4 scalar expectation; full observation
	// equality also checks every scheduled sample including reset step 0.
	if difference.Target != c.expected.Target || difference.Reference != '1' || difference.Candidate != '0' ||
		!reflect.DeepEqual(observation, c.expected) {
		return out, errExpectation
	}
	return diagnosticObserved{proposal: proposal, replay: observation}, nil
}

func wrapOperations(f app.DiagnosticOperationFactory, change func(*app.DiagnosticOperations)) app.DiagnosticOperationFactory {
	return func(ctx context.Context) (app.DiagnosticOperations, error) {
		ops, err := f(ctx)
		if err == nil {
			change(&ops)
		}
		return ops, err
	}
}

func checkCase(t *testing.T, s diagnosticSuite, c diagnosticCase, factory app.DiagnosticOperationFactory, want error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := runDiagnosticCase(ctx, s, c, factory); err != want {
		t.Fatalf("unexpected typed diagnostic outcome: %v, want %v", err, want)
	}
}

// CheckDiagnosticOperations is the shared, unchanged SHA-bound T2/T4
// diagnostic consumer fixture. Both public and separate module code
// supply their controlled factory; it is not full native L3/L4.
func CheckDiagnosticOperations(t *testing.T, catalogPath string, factory app.DiagnosticOperationFactory) {
	t.Helper()
	s, err := loadCatalog(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("catalog_byte_identity", func(t *testing.T) {
		raw, err := os.ReadFile(catalogPath)
		if err != nil {
			t.Fatal(err)
		}
		// Same structural JSON, different frozen identity. Never run a
		// callback against an unadmitted expectation catalog.
		changed := filepath.Join(t.TempDir(), "changed-catalog.json")
		if err := os.WriteFile(changed, append(raw, ' '), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadCatalog(changed); err == nil || err.Error() != "frozen diagnostic fixture identity mismatch" {
			t.Fatalf("byte-distinct catalog not refused: %v", err)
		}
	})
	t.Run("frozen_T2", func(t *testing.T) { checkCase(t, s, s.cases[0], factory, nil) })
	t.Run("frozen_T4", func(t *testing.T) { checkCase(t, s, s.cases[1], factory, nil) })
	t.Run("malformed_required_target", func(t *testing.T) {
		f := wrapOperations(factory, func(o *app.DiagnosticOperations) {
			search := o.Search
			o.Search = func(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
				p, e := search(ctx, in)
				p.Target.Bit = 1
				return p, e
			}
		})
		checkCase(t, s, s.cases[0], f, errPrefix)
	})
	t.Run("invalid_reset_prefix", func(t *testing.T) {
		f := wrapOperations(factory, func(o *app.DiagnosticOperations) {
			search := o.Search
			o.Search = func(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
				p, e := search(ctx, in)
				if e == nil {
					p.Steps = cloneSteps(p.Steps)
					for i, b := range p.Steps[0].Inputs {
						if b.Port == "rst" {
							p.Steps[0].Inputs[i].Value, _ = api.NewBinaryValue(1, "0")
						}
					}
				}
				return p, e
			}
		})
		checkCase(t, s, s.cases[1], f, errPrefix)
	})
	t.Run("stale_search_job", func(t *testing.T) {
		f := wrapOperations(factory, func(o *app.DiagnosticOperations) {
			search := o.Search
			o.Search = func(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
				p, e := search(ctx, in)
				p.ToolRunID = "other_tool_run"
				return p, e
			}
		})
		checkCase(t, s, s.cases[0], f, errProposalBinding)
	})
	t.Run("unknown_observation", func(t *testing.T) {
		f := wrapOperations(factory, func(o *app.DiagnosticOperations) {
			replay := o.Replay
			o.Replay = func(ctx context.Context, in api.DiagnosticReplayInput) (api.ReplayObservation, error) {
				obs, e := replay(ctx, in)
				if e == nil {
					obs.Candidate.Samples[0].Outputs[0].Value, _ = api.NewObservedValue(1, "x")
				}
				return obs, e
			}
		})
		checkCase(t, s, s.cases[0], f, errReplay)
	})
	t.Run("stale_observation", func(t *testing.T) {
		f := wrapOperations(factory, func(o *app.DiagnosticOperations) {
			replay := o.Replay
			o.Replay = func(ctx context.Context, in api.DiagnosticReplayInput) (api.ReplayObservation, error) {
				obs, e := replay(ctx, in)
				obs.Candidate.InvocationID = "other_invocation"
				return obs, e
			}
		})
		checkCase(t, s, s.cases[0], f, errReplay)
	})
	t.Run("detached_request", func(t *testing.T) {
		f := wrapOperations(factory, func(o *app.DiagnosticOperations) {
			search := o.Search
			o.Search = func(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
				p, e := search(ctx, in)
				in.Request.Comparison.Ports[0].Name = "changed"
				return p, e
			}
		})
		checkCase(t, s, s.cases[0], f, nil)
	})
	t.Run("capability_mismatch_before_dispatch", func(t *testing.T) {
		called := false
		f := wrapOperations(factory, func(o *app.DiagnosticOperations) {
			probe := o.Probe
			o.Probe = func(ctx context.Context) (api.Capability, error) {
				cap, e := probe(ctx)
				cap.MaxWidth--
				return cap, e
			}
			o.Search = func(context.Context, api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
				called = true
				return api.DiagnosticProposal{}, nil
			}
		})
		checkCase(t, s, s.cases[0], f, app.ErrIdentity)
		if called {
			t.Fatal("unadmitted operation invoked")
		}
	})
	t.Run("unsupported_qualified_declaration", func(t *testing.T) {
		// Construct a structurally valid different declaration from the
		// frozen record by removing precisely the demanded sequential feature;
		// recompute its canonical hash rather than simulating a stale hash.
		var m map[string]json.RawMessage
		if json.Unmarshal(s.rawHello, &m) != nil {
			t.Fatal("fixture")
		}
		var capFields map[string]json.RawMessage
		if json.Unmarshal(m["capability"], &capFields) != nil {
			t.Fatal("fixture")
		}
		features := slices.DeleteFunc(slices.Clone(s.cap.Declaration.Features), func(v string) bool { return v == "seq_sync_reset" })
		capFields["features"], _ = json.Marshal(features)
		m["capability"], _ = json.Marshal(capFields)
		raw, _ := json.Marshal(m)
		rec, e := s.v.Validate("worker", raw)
		if e != nil {
			t.Fatal(e)
		}
		cap, e := wire.TypedHelloCapability(rec)
		if e != nil {
			t.Fatal(e)
		}
		hash, e := wire.HelloCapabilityIdentity(rec)
		if e != nil {
			t.Fatal(e)
		}
		if wire.CheckHelloCapability(rec, s.cases[1].request, core.QualifiedCapability{Declaration: cap, Hash: hash}, core.Search) == nil {
			t.Fatal("unsupported sequential capability accepted")
		}
	})
	t.Run("late_callback_original_deadline", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		entered := false
		f := wrapOperations(factory, func(o *app.DiagnosticOperations) {
			search := o.Search
			o.Search = func(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
				entered = true
				p, e := search(ctx, in)
				<-ctx.Done()
				return p, e
			}
		})
		if e := runDiagnosticCase(ctx, s, s.cases[0], f); e != app.ErrContext || !entered {
			t.Fatalf("late callback not refused after entry: %v", e)
		}
	})
	t.Run("controlled_private_error_redacted", func(t *testing.T) {
		f := wrapOperations(factory, func(o *app.DiagnosticOperations) {
			o.Search = func(context.Context, api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
				return api.DiagnosticProposal{}, errors.New("private synthetic configuration")
			}
		})
		checkCase(t, s, s.cases[0], f, app.ErrOperation)
	})
}
