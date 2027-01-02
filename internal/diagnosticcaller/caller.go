// Package diagnosticcaller owns the independent, bounded S1 diagnostic
// invocation. Its observations are fixture evidence, not RTL verdicts.
package diagnosticcaller

import (
	"errors"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

const resultEnvPrefix = "RTLFILTER_DIAGNOSTIC_RESULT_"

var ErrUnavailable = errors.New("assembled diagnostic caller requires native Darwin/ARM64/CGO")

// Config comes from reviewed composition, never from an RTL request.
// Timeout bounds coordinator work; WaitTimeout includes independent cleanup.
// ManagedFixture exercises the owned mechanism without actual host pressure
// qualification and can never authorize safe fallback or physical fit.
type Config struct {
	Executable, ExecutableSHA256, Directory string
	Args, Environment                       []string
	StagedInputs                            []runner.StagedInput
	StagedDirectories                       []string
	Timeout, WaitTimeout                    time.Duration
	MaxRSSBytes                             uint64
	ManagedFixture                          bool
	CancelMarker                            string
	CancelAfterAccepted                     bool
	Expected                                []core.CallerBinding
}

// CallerOutcome records a genuinely received, independently bound fixture
// observation. No value is a production rejection authority.
type CallerOutcome struct {
	RequestID, Observation, ReceiveError, ExtraObservation string
	Decision                                               core.Decision
	AcceptedBeforeCleanup                                  bool
}

type Outcome struct {
	Report                                                runner.Report
	MarkerObserved, CancelRequested, ResourcesEstablished bool
	FallbackSafe, AdmissionRefused                        bool
	CallerDisposition                                     string
	Callers                                               []CallerOutcome
}
