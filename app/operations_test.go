package app_test

import (
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/adaptertest"
)

func TestTypedDiagnosticContracts(t *testing.T) {
	adaptertest.CheckDiagnosticOperations(t, "../docs/examples-v1.json", adaptertest.ScalarDiagnosticFactory)
}

func TestTypedPublicCaller(t *testing.T) {
	path := "../docs/examples-v1.json"
	if adaptertest.RunDiagnosticCallerChild(path, adaptertest.ScalarDiagnosticFactory) {
		return
	}
	adaptertest.CheckDiagnosticCaller(t, path, "TestTypedPublicCaller")
}

func TestTypedPublicPublicationCaller(t *testing.T) {
	path := "../docs/examples-v1.json"
	if adaptertest.RunDiagnosticPublicationChild(path, adaptertest.ScalarDiagnosticFactory) {
		return
	}
	adaptertest.CheckDiagnosticPublicationCaller(t, path, "TestTypedPublicPublicationCaller")
}

func TestDiagnosticComposition(t *testing.T) {
	adaptertest.CheckDiagnosticComposition(t, "../docs/examples-v1.json")
}
