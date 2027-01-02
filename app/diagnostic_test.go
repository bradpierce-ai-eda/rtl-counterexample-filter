package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/adaptertest"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
)

func TestDiagnosticRegistration(t *testing.T) {
	expected := adapterapi.Capability{
		Protocol: adapterapi.WorkerProtocol, Semantic: adapterapi.ComparisonContract,
		AdapterBuild: strings.Repeat("1", 64),
		ToolBuilds:   []adapterapi.ToolBuild{{Tool: "runtime", BuildHash: strings.Repeat("2", 64)}},
		HostProfile:  "diagnostic", Scope: "comb", PrepFormat: adapterapi.PreparationFormat,
		MaxDepth: 1, MaxWidth: 1, ConfigurationHash: strings.Repeat("3", 64),
		QualificationHash: strings.Repeat("4", 64), Features: []string{"comb"},
	}
	adaptertest.CheckDiagnosticRegistration(t, adaptertest.DiagnosticFixture{
		Expected: expected,
		Allowed: func(context.Context) (app.DiagnosticProbe, error) {
			return func(context.Context) (adapterapi.Capability, error) {
				return expected, nil
			}, nil
		},
		Denied: func(context.Context) (app.DiagnosticProbe, error) {
			return func(context.Context) (adapterapi.Capability, error) {
				return adapterapi.Capability{}, errors.New("private license seat unavailable")
			}, nil
		},
	})
}
