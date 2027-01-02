package main

import (
	"os"
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/adaptertest"
)

func TestTypedExternalContracts(t *testing.T) {
	path := os.Getenv("RTLFILTER_FROZEN_CATALOG")
	t.Run("complete_private", func(t *testing.T) {
		adaptertest.CheckDiagnosticOperations(t, path, privateScalarFactory)
	})
	t.Run("private_search_default_replay", func(t *testing.T) {
		adaptertest.CheckDiagnosticOperations(t, path, privateSearchComposition)
	})
	t.Run("default_search_private_replay", func(t *testing.T) {
		adaptertest.CheckDiagnosticOperations(t, path, privateReplayComposition)
	})
}
func TestTypedExternalCaller(t *testing.T) {
	path := os.Getenv("RTLFILTER_FROZEN_CATALOG")
	if adaptertest.RunDiagnosticCallerChild(path, privateScalarFactory) {
		return
	}
	adaptertest.CheckDiagnosticCaller(t, path, "TestTypedExternalCaller")
}

func TestTypedExternalPublicationCaller(t *testing.T) {
	path := os.Getenv("RTLFILTER_FROZEN_CATALOG")
	if adaptertest.RunDiagnosticPublicationChild(path, privateScalarFactory) {
		return
	}
	adaptertest.CheckDiagnosticPublicationCaller(t, path, "TestTypedExternalPublicationCaller")
}

func TestMixedExternalCaller(t *testing.T) {
	path := os.Getenv("RTLFILTER_FROZEN_CATALOG")
	if adaptertest.RunDiagnosticCallerChild(path, privateSearchComposition) {
		return
	}
	adaptertest.CheckDiagnosticCaller(t, path, "TestMixedExternalCaller")
}

func TestMixedExternalPublicationCaller(t *testing.T) {
	path := os.Getenv("RTLFILTER_FROZEN_CATALOG")
	if adaptertest.RunDiagnosticPublicationChild(path, privateReplayComposition) {
		return
	}
	adaptertest.CheckDiagnosticPublicationCaller(t, path, "TestMixedExternalPublicationCaller")
}
