// Standalone controlled local fixture. Not a supported engine, qualification
// declaration, normal application, or licensed adapter.
package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app/diagnosticrun"
)

const admitted = "seat=granted\ntoken=local-only-synthetic-credential-C8\n"

func diagnosticDeclaration(configuration string) adapterapi.Capability {
	// Controlled fixture identity markers only, not actual binary/tool
	// qualification hashes. The actual external binary hash is recorded
	// separately by the build-and-run receipt.
	return adapterapi.Capability{
		Protocol: adapterapi.WorkerProtocol, Semantic: adapterapi.ComparisonContract,
		AdapterBuild: strings.Repeat("7", 64),
		ToolBuilds:   []adapterapi.ToolBuild{{Tool: "runtime", BuildHash: strings.Repeat("8", 64)}},
		HostProfile:  "composed-diagnostic", Scope: "comb", PrepFormat: adapterapi.PreparationFormat,
		MaxDepth: 1, MaxWidth: 1, ConfigurationHash: configuration,
		QualificationHash: strings.Repeat("9", 64), Features: []string{"comb"},
	}
}

func expectedDeclaration() adapterapi.Capability {
	// Independently computed known digest of the fixture admission bytes;
	// never take expected identity from current configuration/probe output.
	return diagnosticDeclaration("e142aa1546d73fae2c7b73af67779572c5269f8f9f600c80176b912b62b70ef7")
}

func privateDiagnostic(path string) app.DiagnosticFactory {
	return func(ctx context.Context) (app.DiagnosticProbe, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err // may include private path, app must redact
		}
		configuration := fmt.Sprintf("%x", sha256.Sum256(data))
		return func(context.Context) (adapterapi.Capability, error) {
			// Independent actual admission on local controlled fixture bytes.
			if !strings.HasPrefix(string(data), "seat=granted\n") {
				return adapterapi.Capability{}, fmt.Errorf("private admission for %s: %s", path, data)
			}
			return diagnosticDeclaration(configuration), nil
		}, nil
	}
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--verify-private-assembly-receipt" {
		if len(os.Args) != 5 {
			fmt.Fprintln(os.Stderr, "private assembly receipt check requires receipt, mode and binary identity")
			os.Exit(2)
		}
		if err := checkPrivateAssemblyReceipt(os.Args[2], os.Args[3], os.Args[4]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("private assembly selected callbacks matched both actual worker identities")
		return
	}
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "--diagnostic-") {
		err := runPrivateAssembly(os.Args[1:])
		if errors.Is(err, app.ErrAdmission) {
			fmt.Fprintln(os.Stderr, app.ErrAdmission)
			os.Exit(1)
		}
		os.Exit(diagnosticrun.WriteError(os.Stderr, err))
	}
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "controlled diagnostic requires local config")
		os.Exit(2)
	}
	registry, err := app.NewDiagnosticRegistry([]app.DiagnosticRegistration{
		{Name: "fixture", Factory: privateDiagnostic(os.Args[1])},
	})
	if err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		err = registry.CheckDiagnosticAdmission(ctx, app.DiagnosticSelection{
			API: app.DiagnosticAPI, Name: "fixture", Expected: expectedDeclaration(),
		})
		if err == nil {
			// Actual separate binary composes exactly one private search
			// operation with the remaining in-tree diagnostic default.
			// No operation/job is dispatched by this admission executable.
			operations, registrationErr := app.NewDiagnosticOperationRegistry([]app.DiagnosticOperationRegistration{
				{Name: "fixture", Factory: privateSearchComposition},
			})
			if registrationErr != nil {
				err = registrationErr
			} else {
				_, err = operations.Open(ctx, app.DiagnosticSelection{
					API: app.DiagnosticOperationsAPI, Name: "fixture", Expected: app.DefaultDiagnosticCapability(),
				})
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("controlled diagnostic admission and mixed factory matched; no runtime qualification")
}
