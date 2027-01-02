package diagnosticworker

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

func open(ctx context.Context, factory app.DiagnosticOperationFactory) (*app.DiagnosticSession, api.Capability, error) {
	var observed api.Capability
	f := func(ctx context.Context) (app.DiagnosticOperations, error) {
		o, err := factory(ctx)
		if err != nil || o.Probe == nil {
			return app.DiagnosticOperations{}, app.ErrAdmission
		}
		probe := o.Probe
		o.Probe = func(ctx context.Context) (api.Capability, error) {
			c, err := probe(ctx)
			if err == nil {
				observed = c
			}
			return c, err
		}
		return o, nil
	}
	reg, err := app.NewDiagnosticOperationRegistry([]app.DiagnosticOperationRegistration{{Name: "controlled", Factory: f}})
	if err != nil {
		return nil, observed, err
	}
	s, err := reg.Open(ctx, app.DiagnosticSelection{API: app.DiagnosticOperationsAPI, Name: "controlled", Expected: app.DefaultDiagnosticCapability()})
	return s, observed, err
}

func operations(ctx context.Context, v *wire.Validator, c Config, j jobMessage, seq uint64,
	req *core.CheckedRequest, id wire.RequestIdentities, dir string, factory app.DiagnosticOperationFactory, mode string) (map[string]any, error) {
	if j.Action == "search" {
		if err := verifiedBundle(ctx, c.Directory, j.Bundle); err != nil {
			return doneBody(j, seq, "tool_failure"), nil
		}
	}
	if j.Action != "search" && j.Action != "replay" {
		return doneBody(j, seq, "unsupported"), nil
	}
	if err := nativeChild(ctx, c, dir, mode); err != nil {
		if errors.Is(err, errInjectedExit) || errors.Is(err, errCleanup) {
			return nil, err
		}
		if ctx.Err() != nil {
			return doneBody(j, seq, "budget_exhausted"), nil
		}
		return doneBody(j, seq, "tool_failure"), nil
	}
	if mode == "bounded_no_bug" && j.Action == "search" {
		return doneBody(j, seq, "bounded_no_bug"), nil
	}
	if mode == "failure" {
		return doneBody(j, seq, "tool_failure"), nil
	}
	s, _, err := open(ctx, factory)
	if err != nil {
		return doneBody(j, seq, "unsupported"), nil
	}
	r := req.OwnedRequest()
	in := api.DiagnosticOperationRequest{Request: r, AttemptID: j.Attempt, ComparisonHash: j.Comparison}
	switch j.Action {
	case "search":
		p, err := s.Search(api.DiagnosticSearchInput{DiagnosticOperationRequest: in, SearchBuild: SearchBuild, ToolRunID: searchRunID(r)})
		if err != nil {
			return doneBody(j, seq, "tool_failure"), nil
		}
		if p.RunID != r.RunID || p.RequestID != r.RequestID || p.AttemptID != j.Attempt || p.ComparisonHash != j.Comparison || p.SearchBuild != SearchBuild || p.ToolRunID != searchRunID(r) {
			return doneBody(j, seq, "invalid_witness"), nil
		}
		prefix, err := wire.PrefixIdentityForSteps(j.Comparison, p.Steps)
		if err != nil {
			return doneBody(j, seq, "invalid_witness"), nil
		}
		if _, err = req.CheckBoundPrefix(j.Run, j.Attempt, j.Comparison, p.Steps, p.Target, prefix); err != nil {
			return doneBody(j, seq, "invalid_witness"), nil
		}
		steps, target := stepsBody(p.Steps), targetBody(p.Target)
		raw, err := json.Marshal(map[string]any{"fixture": "controlled_typed_proposal", "steps": steps, "target": target, "comparison_hash": p.ComparisonHash,
			"search_build": p.SearchBuild, "tool_run_id": p.ToolRunID})
		if err != nil {
			return nil, err
		}
		if err = writeExclusive(filepath.Join(dir, "raw_trace.json"), raw); err != nil {
			return nil, err
		}
		d := doneBody(j, seq, "proposal")
		d["proposal"] = map[string]any{"comparison_hash": p.ComparisonHash, "search_build": p.SearchBuild, "tool_run_id": p.ToolRunID,
			"steps": steps, "target": target, "raw_trace": artifactFor("raw_trace", raw)}
		return d, nil
	case "replay":
		steps, err := j.typedSteps()
		if err != nil {
			return doneBody(j, seq, "invalid_witness"), nil
		}
		prefix, err := wire.PrefixIdentityForSteps(j.Comparison, steps)
		if err != nil || prefix != j.Prefix {
			return doneBody(j, seq, "invalid_witness"), nil
		}
		if _, err = req.CheckBoundPrefix(j.Run, j.Attempt, j.Comparison, steps, j.Target.typed(), prefix); err != nil {
			return doneBody(j, seq, "invalid_witness"), nil
		}
		ref, err := replayInvocation(r, id, true)
		if err != nil {
			return doneBody(j, seq, "unsupported"), nil
		}
		cand, err := replayInvocation(r, id, false)
		if err != nil {
			return doneBody(j, seq, "unsupported"), nil
		}
		obs, err := s.Replay(api.DiagnosticReplayInput{DiagnosticOperationRequest: in, PrefixHash: prefix, CapabilityHash: CapabilityHash,
			Steps: steps, Target: j.Target.typed(), Reference: ref, Candidate: cand})
		if err != nil {
			return doneBody(j, seq, "replay_failure"), nil
		}
		obsRec, err := record(v, "replay_observation", observationBody(obs))
		if err != nil {
			return doneBody(j, seq, "replay_failure"), nil
		}
		decoded, err := wire.TypedReplay(obsRec)
		if err != nil || !reflect.DeepEqual(decoded, obs) {
			return doneBody(j, seq, "replay_failure"), nil
		}
		raw, err := obsRec.JSON()
		if err != nil {
			return nil, err
		}
		if err = writeExclusive(filepath.Join(dir, "observation.json"), raw); err != nil {
			return nil, err
		}
		d := doneBody(j, seq, "observed")
		d["observation"] = artifactFor("replay", raw)
		return d, nil
	}
	return doneBody(j, seq, "unsupported"), nil
}
