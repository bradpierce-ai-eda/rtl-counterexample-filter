package app

import (
	"context"
	"errors"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

// DiagnosticOperationsAPI versions the new typed, controlled operation
// surface independently of the existing preflight and frozen wire protocol.
const DiagnosticOperationsAPI = "rtlfilter.diagnostic-operations/pre1"

var ErrOperation = errors.New("diagnostic operation refused")

type DiagnosticOperations struct {
	Probe  DiagnosticProbe
	Search adapterapi.DiagnosticSearch
	Replay adapterapi.DiagnosticReplay
}

type DiagnosticOperationFactory func(context.Context) (DiagnosticOperations, error)

type DiagnosticOperationRegistration struct {
	Name    string
	Factory DiagnosticOperationFactory
}

type DiagnosticOperationRegistry struct {
	factories map[string]DiagnosticOperationFactory
}

func NewDiagnosticOperationRegistry(registrations []DiagnosticOperationRegistration) (*DiagnosticOperationRegistry, error) {
	if len(registrations) == 0 {
		return nil, ErrRegistration
	}
	factories := make(map[string]DiagnosticOperationFactory, len(registrations))
	for _, registration := range registrations {
		if !validName(registration.Name) || registration.Factory == nil || factories[registration.Name] != nil {
			return nil, ErrRegistration
		}
		factories[registration.Name] = registration.Factory
	}
	return &DiagnosticOperationRegistry{factories: factories}, nil
}

// DiagnosticSession owns the original controlled-operation deadline and
// selected callbacks. No callback receives access to coordinator state.
// This is not a worker or authorization to launch native tools; use only
// one owner, with trusted synchronous fixture code.
type DiagnosticSession struct {
	ctx    context.Context
	search adapterapi.DiagnosticSearch
	replay adapterapi.DiagnosticReplay
}

// Open checks the same independent declaration, selection, and context
// boundary as preflight, once for this operation session. Selection is
// independent of any proposed witness, returned observation, or input text.
func (r *DiagnosticOperationRegistry) Open(ctx context.Context, selected DiagnosticSelection) (*DiagnosticSession, error) {
	if !currentContext(ctx) {
		return nil, ErrContext
	}
	if r == nil || selected.API != DiagnosticOperationsAPI || !validName(selected.Name) {
		return nil, ErrSelection
	}
	factory, ok := r.factories[selected.Name]
	if !ok {
		return nil, ErrSelection
	}
	// Reuse the original, checked preflight for this single selected
	// factory. Exact admission before making either callback available.
	var operations DiagnosticOperations
	probeRegistry, err := NewDiagnosticRegistry([]DiagnosticRegistration{{
		Name: selected.Name,
		Factory: func(ctx context.Context) (DiagnosticProbe, error) {
			ops, err := factory(ctx)
			if err != nil || ops.Probe == nil || ops.Search == nil || ops.Replay == nil {
				return nil, ErrAdmission
			}
			operations = ops
			return ops.Probe, nil
		},
	}})
	if err != nil {
		return nil, err
	}
	selected.API = DiagnosticAPI
	if err := probeRegistry.CheckDiagnosticAdmission(ctx, selected); err != nil {
		return nil, err
	}
	return &DiagnosticSession{ctx: ctx, search: operations.Search, replay: operations.Replay}, nil
}

func (s *DiagnosticSession) Search(in adapterapi.DiagnosticSearchInput) (adapterapi.DiagnosticProposal, error) {
	if s == nil || !currentContext(s.ctx) {
		return adapterapi.DiagnosticProposal{}, ErrContext
	}
	proposal, err := s.search(s.ctx, in)
	if !currentContext(s.ctx) {
		return adapterapi.DiagnosticProposal{}, ErrContext
	}
	if err != nil {
		return adapterapi.DiagnosticProposal{}, ErrOperation
	}
	return proposal, nil
}

func (s *DiagnosticSession) Replay(in adapterapi.DiagnosticReplayInput) (adapterapi.ReplayObservation, error) {
	if s == nil || !currentContext(s.ctx) {
		return adapterapi.ReplayObservation{}, ErrContext
	}
	observation, err := s.replay(s.ctx, in)
	if !currentContext(s.ctx) {
		return adapterapi.ReplayObservation{}, ErrContext
	}
	if err != nil {
		return adapterapi.ReplayObservation{}, ErrOperation
	}
	return observation, nil
}
