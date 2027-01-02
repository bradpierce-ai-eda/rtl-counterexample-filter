package main

import (
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app/diagnosticrun"
	"os"
)

func main() {
	os.Exit(diagnosticrun.WriteError(os.Stderr, diagnosticrun.Main(os.Args[1:], app.DefaultDiagnosticFactory)))
}
