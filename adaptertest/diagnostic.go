// Package adaptertest exposes development-only reusable adapter test helpers.
// This registration suite does not yet constitute the required retained L3/L4
// operational contract and external caller tests.
package adaptertest

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
)

// DiagnosticFixture supplies independently chosen expectations and local
// controlled factories. Denied must model configuration/admission refusal, not
// merely a different expected value. Private contents remain in the fixture.
type DiagnosticFixture struct {
	Expected adapterapi.Capability
	Allowed  app.DiagnosticFactory
	Denied   app.DiagnosticFactory
}

func CheckDiagnosticRegistration(t *testing.T, f DiagnosticFixture) {
	t.Helper()
	const name = "diagnostic"
	const sentinel = "private-config-do-not-export"
	if f.Allowed == nil || f.Denied == nil {
		t.Fatal("missing fixture factory")
	}
	valid := app.DiagnosticSelection{API: app.DiagnosticAPI, Name: name, Expected: f.Expected}

	newContext := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(context.Background(), time.Second)
	}
	registry := func(t *testing.T, factory app.DiagnosticFactory) *app.DiagnosticRegistry {
		t.Helper()
		r, err := app.NewDiagnosticRegistry([]app.DiagnosticRegistration{
			{Name: name, Factory: factory},
		})
		if err != nil {
			t.Fatal("controlled registration refused")
		}
		return r
	}
	check := func(t *testing.T, r *app.DiagnosticRegistry, selected app.DiagnosticSelection, expected error) {
		t.Helper()
		ctx, cancel := newContext()
		defer cancel()
		err := r.CheckDiagnosticAdmission(ctx, selected)
		// Do not echo actual private messages or values, even on failure.
		if err != expected {
			t.Fatal("unexpected admission result")
		}
	}

	t.Run("actual_factory_and_private_denial", func(t *testing.T) {
		check(t, registry(t, f.Allowed), valid, nil)
		check(t, registry(t, f.Denied), valid, app.ErrAdmission)
	})
	t.Run("invalid_registration", func(t *testing.T) {
		for _, entries := range [][]app.DiagnosticRegistration{
			nil,
			{{Name: name, Factory: nil}},
			{{Name: "../private-tool", Factory: f.Allowed}},
			{{Name: name, Factory: f.Allowed}, {Name: name, Factory: f.Allowed}},
		} {
			if r, err := app.NewDiagnosticRegistry(entries); r != nil || err != app.ErrRegistration {
				t.Fatal("invalid registration accepted")
			}
		}
	})
	t.Run("selection_and_no_fallback", func(t *testing.T) {
		called := 0
		wrap := func(ctx context.Context) (app.DiagnosticProbe, error) {
			called++
			return f.Allowed(ctx)
		}
		r := registry(t, wrap)
		for _, selected := range []app.DiagnosticSelection{
			{API: app.DiagnosticAPI, Name: "unregistered", Expected: f.Expected},
			{API: "stale", Name: name, Expected: f.Expected},
			{API: app.DiagnosticAPI, Name: "../private", Expected: f.Expected},
			{API: app.DiagnosticAPI, Name: name},
		} {
			expect := app.ErrSelection
			if selected.Name == name && selected.API == app.DiagnosticAPI {
				expect = app.ErrIdentity
			}
			check(t, r, selected, expect)
		}
		if called != 0 {
			t.Fatal("invalid selection invoked a registered factory")
		}
		r, err := app.NewDiagnosticRegistry([]app.DiagnosticRegistration{
			{Name: name, Factory: f.Denied},
			{Name: "fallback", Factory: wrap},
		})
		if err != nil {
			t.Fatal("controlled registration refused")
		}
		check(t, r, valid, app.ErrAdmission)
		if called != 0 {
			t.Fatal("refusal caused a fallback")
		}
	})
	t.Run("changed_identity", func(t *testing.T) {
		flipHash := func(hash string) string {
			if hash[0] == '0' {
				return "1" + hash[1:]
			}
			return "0" + hash[1:]
		}
		for _, change := range []func(*adapterapi.Capability){
			func(c *adapterapi.Capability) { c.AdapterBuild = flipHash(c.AdapterBuild) },
			func(c *adapterapi.Capability) { c.ConfigurationHash = flipHash(c.ConfigurationHash) },
			func(c *adapterapi.Capability) { c.QualificationHash = flipHash(c.QualificationHash) },
			func(c *adapterapi.Capability) { c.MaxDepth++ },
			func(c *adapterapi.Capability) { c.ToolBuilds[0].BuildHash = flipHash(c.ToolBuilds[0].BuildHash) },
			func(c *adapterapi.Capability) { c.Features = append(c.Features, "changed") },
		} {
			selected := valid
			selected.Expected.ToolBuilds = slices.Clone(valid.Expected.ToolBuilds)
			selected.Expected.Features = slices.Clone(valid.Expected.Features)
			change(&selected.Expected)
			check(t, registry(t, f.Allowed), selected, app.ErrIdentity)
		}
	})
	t.Run("copied_expected_declaration", func(t *testing.T) {
		selected := valid
		selected.Expected.Features = slices.Clone(valid.Expected.Features)
		if len(selected.Expected.Features) == 0 {
			t.Fatal("fixture must identify a nonempty feature set")
		}
		factory := func(context.Context) (app.DiagnosticProbe, error) {
			// Mutate the borrowed slice after the selection has entered the
			// boundary: exact-match of aliases would falsely succeed.
			selected.Expected.Features[0] = "changed"
			return func(context.Context) (adapterapi.Capability, error) {
				return selected.Expected, nil
			}, nil
		}
		check(t, registry(t, factory), selected, app.ErrIdentity)
	})
	t.Run("construction_probe_and_error_redaction", func(t *testing.T) {
		for _, factory := range []app.DiagnosticFactory{
			func(context.Context) (app.DiagnosticProbe, error) { return nil, errors.New(sentinel) },
			func(context.Context) (app.DiagnosticProbe, error) { return nil, nil },
			func(context.Context) (app.DiagnosticProbe, error) {
				return func(context.Context) (adapterapi.Capability, error) {
					return adapterapi.Capability{}, errors.New(sentinel)
				}, nil
			},
		} {
			check(t, registry(t, factory), valid, app.ErrAdmission)
		}
	})
	t.Run("bounded_context", func(t *testing.T) {
		r := registry(t, f.Allowed)
		ctx, cancel := newContext()
		cancel()
		for _, bad := range []context.Context{nil, context.Background(), ctx} {
			if err := r.CheckDiagnosticAdmission(bad, valid); err != app.ErrContext {
				t.Fatal("missing or closed context accepted")
			}
		}
		ctx, cancel = newContext()
		defer cancel()
		factory := func(context.Context) (app.DiagnosticProbe, error) {
			cancel()
			return func(context.Context) (adapterapi.Capability, error) {
				t.Fatal("probe entered after cancellation")
				return adapterapi.Capability{}, nil
			}, nil
		}
		if err := registry(t, factory).CheckDiagnosticAdmission(ctx, valid); err != app.ErrContext {
			t.Fatal("cancelled construction accepted")
		}
		ctx, cancel = newContext()
		defer cancel()
		factory = func(context.Context) (app.DiagnosticProbe, error) {
			return func(context.Context) (adapterapi.Capability, error) {
				cancel()
				return valid.Expected, nil
			}, nil
		}
		if err := registry(t, factory).CheckDiagnosticAdmission(ctx, valid); err != app.ErrContext {
			t.Fatal("cancelled probe accepted")
		}
	})
}
