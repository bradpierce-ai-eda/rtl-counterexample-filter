//go:build darwin && arm64 && cgo

package diagnosticcaller

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/platform/darwin"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

const testModeEnv = "RTLFILTER_DIAGNOSTIC_CALLER_FIXTURE"

func TestIndependentCallerChild(t *testing.T) {
	mode := os.Getenv(testModeEnv)
	if mode == "" {
		return
	}
	send := func(index, fixture int, complete bool, repetitions int) {
		raw, err := os.ReadFile(fmt.Sprintf("fixture-%d.json", fixture))
		if err != nil {
			t.Fatal(err)
		}
		f, err := OpenResultWriter(index)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err = f.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		if complete {
			raw = append(raw, '\n')
		}
		for range repetitions {
			if n, err := f.Write(raw); err != nil || n != len(raw) {
				t.Fatalf("actual fixture output: %d %v", n, err)
			}
		}
	}
	mark := func() {
		if err := os.WriteFile("coordinator-ready", []byte("ready\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	switch mode {
	case "reverse":
		send(1, 1, true, 1)
		time.Sleep(50 * time.Millisecond)
		send(0, 0, true, 1)
		time.Sleep(100 * time.Millisecond)
	case "duplicate-hang":
		send(0, 0, true, 2)
		mark()
		time.Sleep(3 * time.Second)
	case "stale-hang":
		send(0, 1, true, 1)
		mark()
		time.Sleep(3 * time.Second)
	case "partial-hang":
		send(0, 0, false, 1)
		mark()
		time.Sleep(3 * time.Second)
	case "late":
		time.Sleep(500 * time.Millisecond)
		send(0, 0, true, 1)
		mark()
		time.Sleep(100 * time.Millisecond)
	default:
		t.Fatal("unknown controlled mode")
	}
	os.Exit(0)
}

func frozenResults(t *testing.T) [][]byte {
	t.Helper()
	raw, err := os.ReadFile("../../docs/examples-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var cat struct {
		Accept []json.RawMessage `json:"structural_accept"`
	}
	if err = json.Unmarshal(raw, &cat); err != nil {
		t.Fatal(err)
	}
	var results [][]byte
	for _, item := range cat.Accept {
		var h struct{ Kind, Status string }
		if err = json.Unmarshal(item, &h); err != nil {
			t.Fatal(err)
		}
		if h.Kind == "result" && h.Status == "MISMATCH_CONFIRMED" {
			var v any
			if err = json.Unmarshal(item, &v); err != nil {
				t.Fatal(err)
			}
			compact, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			results = append(results, compact)
		}
	}
	if len(results) != 2 {
		t.Fatalf("frozen results: %d", len(results))
	}
	return results
}

func fixtureBindings() []core.CallerBinding {
	// Independent frozen oracle; do not derive caller expectation from
	// the frame just received.
	capability := "ac16c3e7e68d3aa90f586a9b82dca1dbeda7cb6e1a8d43f1dd8c69a75d6df7c4"
	return []core.CallerBinding{
		{RequestIdentity: core.RequestIdentity{RunID: "example_T2", RequestID: "T2_request", CandidateID: "T2_candidate",
			AttemptID:      "82d0b3c5ab20a0317cc1dcaa71619a78643c886ecc05d175d256b5914a7dea64",
			ComparisonHash: "b2c5ebb94ea8d7a0d9f68ef56a531aef15da1fe0c7460a3c2f4eea4f2e451d1a"},
			Authority: api.ExactReference, CapabilityHash: capability, ProducerDeadline: 30000000, CallerCutoff: 3500000},
		{RequestIdentity: core.RequestIdentity{RunID: "example_T4", RequestID: "T4_request", CandidateID: "T4_candidate",
			AttemptID:      "166124d8c47b9fe27b1e6c43e38b07bb45a6a1a5e12b20e3b578a30c35fac716",
			ComparisonHash: "a1f52bba4aa93289b6436bdece52c7279d2773072f4826016c227a7d5517e55d"},
			Authority: api.ExactReference, CapabilityHash: capability, ProducerDeadline: 30000000, CallerCutoff: 3500000},
	}
}

func nativeFixtureConfig(t *testing.T, mode string) Config {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Hosted Darwin may report an executable through a symlinked temporary
	// path. Review the physical executable before hashing and admission.
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	c := Config{Executable: exe, ExecutableSHA256: fmt.Sprintf("%x", sha256.Sum256(raw)), Directory: dir,
		Args: []string{"-test.run=^TestIndependentCallerChild$"}, Environment: []string{testModeEnv + "=" + mode, "GORACE=atexit_sleep_ms=0", "GOMAXPROCS=2"},
		Timeout: 2 * time.Second, WaitTimeout: 4 * time.Second, MaxRSSBytes: 1 << 30, ManagedFixture: true, Expected: fixtureBindings()}
	for i, b := range frozenResults(t) {
		name := fmt.Sprintf("fixture-%d.json", i)
		if err = os.WriteFile(filepath.Join(dir, name), b, 0400); err != nil {
			t.Fatal(err)
		}
		c.StagedInputs = append(c.StagedInputs, runner.StagedInput{Name: name, Bytes: int64(len(b)), SHA256: fmt.Sprintf("%x", sha256.Sum256(b))})
	}
	return c
}

func TestActualIndependentPipeCaller(t *testing.T) {
	for _, mode := range []string{"reverse", "duplicate-hang", "stale-hang", "partial-hang", "late"} {
		t.Run(mode, func(t *testing.T) {
			c := nativeFixtureConfig(t, mode)
			if mode != "reverse" {
				c.Expected = c.Expected[:1]
			}
			switch mode {
			case "duplicate-hang":
				c.CancelMarker = "coordinator-ready"
				c.CancelAfterAccepted = true
			case "stale-hang", "partial-hang":
				c.CancelMarker = "coordinator-ready"
			case "late":
				c.Expected[0].CallerCutoff = 200000
			}
			out, err := Run(context.Background(), c)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("mode=%s root=%d cleanup=%s reason=%s reaped=%t monitoringKnown=%t peakRSS=%d marker=%t cancel=%t callers=%+v",
				mode, out.Report.RootPID, out.Report.Cleanup, out.Report.Reason, out.Report.Reaped, out.Report.Monitoring.Known, out.Report.Monitoring.PeakRSSBytes, out.MarkerObserved, out.CancelRequested, out.Callers)
			if !out.Report.Done || !out.Report.Reaped || out.Report.Cleanup != runner.Complete {
				t.Fatalf("independent group not cleaned: %+v", out)
			}
			if out.ResourcesEstablished || out.FallbackSafe {
				t.Fatal("managed fixture cannot establish normal physical readiness/fallback")
			}
			switch mode {
			case "reverse":
				if out.CallerDisposition != string(core.DecisionReject) || len(out.Callers) != 2 ||
					out.Callers[0].RequestID != "T2_request" || out.Callers[1].RequestID != "T4_request" {
					t.Fatalf("wrong independent decisions: %+v", out)
				}
			case "duplicate-hang":
				o := out.Callers[0]
				if !out.MarkerObserved || !out.CancelRequested || o.Decision != core.DecisionReject ||
					!o.AcceptedBeforeCleanup || o.ExtraObservation != "additional_frame_closed" {
					t.Fatalf("closed decision/duplicate invariant: %+v", out)
				}
			case "stale-hang":
				if !out.CancelRequested || out.Callers[0].Decision != core.DecisionIncomplete || out.Callers[0].Observation != "invalid" {
					t.Fatalf("stale result not refused: %+v", out)
				}
			case "partial-hang":
				if !out.CancelRequested || out.Callers[0].Decision != core.DecisionIncomplete || out.Callers[0].ReceiveError == "" {
					t.Fatalf("partial result not refused: %+v", out)
				}
			case "late":
				if out.Callers[0].Decision != core.DecisionIncomplete || out.Callers[0].ReceiveError == "" {
					t.Fatalf("late result not refused: %+v", out)
				}
			}
		})
	}
}

func TestCallerRefusesInvalidMarkerAndBindings(t *testing.T) {
	c := nativeFixtureConfig(t, "reverse")
	c.CancelMarker = "../other"
	if _, err := Run(context.Background(), c); err == nil {
		t.Fatal("accepted external marker")
	}
	c.CancelMarker = ""
	c.Expected[1] = c.Expected[0]
	if _, err := Run(context.Background(), c); err == nil {
		t.Fatal("accepted duplicate caller binding")
	}
	c.Expected = c.Expected[:1]
	c.Environment = append(c.Environment, resultEnvPrefix+"0=/unowned")
	if _, err := Run(context.Background(), c); err == nil {
		t.Fatal("accepted externally configured result pipe")
	}
}

func TestRootRefusesUnsafeResultPipeTransfer(t *testing.T) {
	c := nativeFixtureConfig(t, "reverse")
	p := runner.Profile{Executable: c.Executable, ExecutableSHA256: c.ExecutableSHA256, Directory: c.Directory,
		Args: c.Args, Environment: c.Environment, StagedInputs: c.StagedInputs, CaptureBytes: 4096,
		MonitorInterval: 20 * time.Millisecond, MaxRSSBytes: c.MaxRSSBytes}
	root, err := darwin.NewRoot(map[string]runner.Profile{"fixture": p})
	if err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	r2, w2, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	defer w2.Close()
	regular, err := os.CreateTemp(t.TempDir(), "not-a-pipe.")
	if err != nil {
		t.Fatal(err)
	}
	defer regular.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	for _, spec := range []struct {
		name  string
		files []*os.File
	}{
		{"too_many", []*os.File{w, w2, w}},
		{"nil", []*os.File{nil}},
		{"read_end", []*os.File{r}},
		{"duplicate", []*os.File{w, w}},
		{"regular", []*os.File{regular}},
	} {
		h, err := root.StartWithResultPipes(ctx, "fixture", spec.files)
		if err == nil || h != nil {
			t.Fatalf("%s transfer not refused prelaunch", spec.name)
		}
		t.Logf("%s: refused %v", spec.name, err)
	}
}
