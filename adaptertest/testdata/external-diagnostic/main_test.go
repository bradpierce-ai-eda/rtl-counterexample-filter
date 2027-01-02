package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/adaptertest"
)

func TestSeparateModuleSharedDiagnosticRegistration(t *testing.T) {
	directory := t.TempDir()
	allowed := filepath.Join(directory, "private-fixture-admitted")
	denied := filepath.Join(directory, "private-fixture-denied")
	if err := os.WriteFile(allowed, []byte(admitted), 0600); err != nil {
		t.Fatal("local controlled admitted fixture unavailable")
	}
	if err := os.WriteFile(denied, []byte("seat=denied\ntoken=local-only-synthetic-credential-C8\n"), 0600); err != nil {
		t.Fatal("local controlled denial fixture unavailable")
	}
	adaptertest.CheckDiagnosticRegistration(t, adaptertest.DiagnosticFixture{
		Expected: expectedDeclaration(), Allowed: privateDiagnostic(allowed), Denied: privateDiagnostic(denied),
	})
}
