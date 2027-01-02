// Package app exposes the prerelease Go composition seam. The diagnostic
// registration here is intentionally not a coordinator, worker entry point,
// operational adapter factory or permission to dispatch any job.
package app

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

// DiagnosticAPI is a prerelease Go API identifier, not a wire protocol or
// capability semantic version.
const DiagnosticAPI = "rtlfilter.diagnostic/pre1"

var (
	ErrRegistration = errors.New("diagnostic registration refused")
	ErrSelection    = errors.New("diagnostic selection refused")
	ErrAdmission    = errors.New("diagnostic admission refused")
	ErrIdentity     = errors.New("diagnostic declaration does not match expected identity")
	ErrContext      = errors.New("diagnostic preflight requires a current bounded context")
)

// DiagnosticProbe checks local admission (including any configured
// dependencies/licenses) and returns the effective capability declaration.
// Neither the declaration nor a successful probe establishes qualification.
// Construction and admission callbacks are trusted Go code and must promptly
// respect ctx, create no workers, and not retain resources at this seam.
type DiagnosticProbe func(context.Context) (adapterapi.Capability, error)

type DiagnosticFactory func(context.Context) (DiagnosticProbe, error)

type DiagnosticRegistration struct {
	Name    string
	Factory DiagnosticFactory
}

// DiagnosticSelection is provisioned from independent startup configuration,
// not from comparison data or a declaration supplied by the selected factory.
// Expected must be the currently qualified declaration at the actual startup
// boundary; this local exact-match check does not establish its provenance.
type DiagnosticSelection struct {
	API, Name string
	Expected  adapterapi.Capability
}

// DiagnosticRegistry owns an immutable, explicit compile-time factory selection.
// No default or arbitrary path is inferred from names.
type DiagnosticRegistry struct {
	factories map[string]DiagnosticFactory
}

func NewDiagnosticRegistry(registrations []DiagnosticRegistration) (*DiagnosticRegistry, error) {
	if len(registrations) == 0 {
		return nil, ErrRegistration
	}
	factories := make(map[string]DiagnosticFactory, len(registrations))
	for _, registration := range registrations {
		if !validName(registration.Name) || registration.Factory == nil || factories[registration.Name] != nil {
			return nil, ErrRegistration
		}
		factories[registration.Name] = registration.Factory
	}
	return &DiagnosticRegistry{factories: factories}, nil
}

// CheckDiagnosticAdmission does only a controlled startup admission and exact
// declaration comparison. It is not a worker executable/role identity check,
// does not compute a capability's canonical wire hash, and does not replace
// independent qualification or the core's semantic/job-specific checks.
// No fallback, goroutine or attempt at interrupting arbitrary private code.
func (r *DiagnosticRegistry) CheckDiagnosticAdmission(ctx context.Context, selection DiagnosticSelection) error {
	if !currentContext(ctx) {
		return ErrContext
	}
	if r == nil || selection.API != DiagnosticAPI || !validName(selection.Name) {
		return ErrSelection
	}
	factory, ok := r.factories[selection.Name]
	if !ok {
		return ErrSelection
	}
	expected := selection.Expected
	// Own the declaration before either trusted callback. Shared slices
	// must not permit modification of the expected identity during admission.
	expected.ToolBuilds = slices.Clone(expected.ToolBuilds)
	expected.Features = slices.Clone(expected.Features)
	if !boundIdentity(expected) {
		return ErrIdentity
	}
	probe, err := factory(ctx)
	if err != nil || probe == nil {
		// Never wrap private configuration, path, license or backend errors.
		return ErrAdmission
	}
	if !currentContext(ctx) {
		return ErrContext
	}
	observed, err := probe(ctx)
	if !currentContext(ctx) {
		return ErrContext
	}
	if err != nil {
		return ErrAdmission
	}
	// Compare the exact typed declaration. Do not accept a hash claimed by
	// the factory; canonical hashes and supported semantics are separate
	// consuming checks of the wire/core.
	if !reflect.DeepEqual(expected, observed) {
		return ErrIdentity
	}
	return nil
}

func currentContext(ctx context.Context) bool {
	if ctx == nil || ctx.Err() != nil {
		return false
	}
	deadline, bounded := ctx.Deadline()
	return bounded && time.Until(deadline) > 0
}

func validName(name string) bool {
	if len(name) < 1 || len(name) > 64 {
		return false
	}
	for i := range len(name) {
		b := name[i]
		alphaNumeric := b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'
		if !alphaNumeric && !(i > 0 && (b == '-' || b == '_' || b == '.')) {
			return false
		}
	}
	return true
}

func sha256Identity(hash string) bool {
	if len(hash) != 64 {
		return false
	}
	for i := range len(hash) {
		b := hash[i]
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f') {
			return false
		}
	}
	return true
}

func boundIdentity(c adapterapi.Capability) bool {
	if c.Protocol != adapterapi.WorkerProtocol || c.Semantic != adapterapi.ComparisonContract ||
		!sha256Identity(c.AdapterBuild) || !sha256Identity(c.ConfigurationHash) ||
		!sha256Identity(c.QualificationHash) || len(c.ToolBuilds) == 0 {
		return false
	}
	for _, tool := range c.ToolBuilds {
		if tool.Tool == "" || !sha256Identity(tool.BuildHash) {
			return false
		}
	}
	return true
}
