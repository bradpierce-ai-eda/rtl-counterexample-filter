package adaptertest

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

const childModeKey = "RTLFILTER_TYPED_DIAGNOSTIC_CHILD"
const childIdentityKey = "RTLFILTER_TYPED_DIAGNOSTIC_EXEC_SHA"
const maxFixtureExecutableBytes = 128 << 20

func executableIdentity(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxFixtureExecutableBytes {
		return "", errors.New("invalid controlled fixture executable")
	}
	digest := sha256.New()
	n, err := io.Copy(digest, io.LimitReader(f, maxFixtureExecutableBytes+1))
	if err != nil || n != info.Size() {
		return "", errors.New("controlled fixture executable identity unavailable")
	}
	return fmt.Sprintf("%x", digest.Sum(nil)), nil
}

func staleResult(s diagnosticSuite, c diagnosticCase) ([]byte, error) {
	var record map[string]json.RawMessage
	if err := json.Unmarshal(c.result, &record); err != nil {
		return nil, err
	}
	// A structurally current-looking record with a different run, even
	// after its own canonical decision identity is recomputed, is stale.
	record["run_id"] = json.RawMessage(`"stale_fixture_run"`)
	raw, err := json.Marshal(record)
	if err != nil {
		return nil, err
	}
	checked, err := s.v.Validate("result", raw)
	if err != nil {
		return nil, err
	}
	digest, err := wire.DecisionIdentity(checked)
	if err != nil {
		return nil, err
	}
	record["result_id"], err = json.Marshal(digest)
	if err != nil {
		return nil, err
	}
	return json.Marshal(record)
}

// RunDiagnosticCallerChild runs only when an explicitly selected test is
// re-executed. It checks actual private typed callbacks against frozen T2/T4
// expectations first, then emits a synthetic frozen envelope (not real
// publication, evidence, or tool work). Only the fixture process exits here.
func RunDiagnosticCallerChild(catalogPath string, f app.DiagnosticOperationFactory) bool {
	mode := os.Getenv(childModeKey)
	if mode == "" {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		os.Exit(11)
	}
	digest, err := executableIdentity(exe)
	if err != nil || digest != os.Getenv(childIdentityKey) {
		os.Exit(11)
	}
	s, err := loadCatalog(catalogPath)
	if err != nil {
		os.Exit(12)
	}
	fixtureIndex := 0
	switch mode {
	case "complete_T4":
		fixtureIndex = 1
	case "complete_T2", "stale", "partial":
	default:
		os.Exit(13)
	}
	c := s.cases[fixtureIndex]
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	err = runDiagnosticCase(ctx, s, c, f)
	cancel()
	if err != nil {
		os.Exit(14)
	}
	payload := c.result
	if mode == "stale" {
		payload, err = staleResult(s, c)
		if err != nil {
			os.Exit(15)
		}
	}
	if mode != "partial" {
		payload = append(payload, '\n')
	}
	if n, err := os.Stdout.Write(payload); err != nil || n != len(payload) {
		os.Exit(16)
	}
	marker := os.NewFile(3, "fixture-write")
	if n, err := marker.Write([]byte{'w'}); err != nil || n != 1 {
		os.Exit(17)
	}
	_ = marker.Close()
	if mode == "partial" {
		var b [1]byte
		_, _ = os.Stdin.Read(b[:])
		os.Exit(18)
	}
	os.Exit(7)
	return true
}

func fixturePipe(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
	return r, w
}

// CheckDiagnosticCaller is a bounded actual same-binary direct-child caller
// qualification. The caller owns the clock, the expected binding and the
// decision, and observes its own direct child reap. No descendant containment,
// native pressure, or actual store/worker publication is claimed.
func CheckDiagnosticCaller(t *testing.T, catalogPath, testName string) {
	t.Helper()
	s, err := loadCatalog(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	digest, err := executableIdentity(exe)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"complete_T2", "complete_T4", "stale", "partial", "wrong_executable_identity"} {
		t.Run(mode, func(t *testing.T) {
			outputR, outputW := fixturePipe(t)
			inputR, inputW := fixturePipe(t)
			markerR, markerW := fixturePipe(t)
			c := s.cases[0]
			if mode == "complete_T4" {
				c = s.cases[1]
			}
			clock := wire.StartCallerClock()
			cutoff := time.Now().Add(3 * time.Second)
			cleanupDeadline := cutoff.Add(2 * time.Second)
			caller, err := wire.NewCaller(clock, core.CallerBinding{RequestIdentity: c.identity, Authority: api.ExactReference,
				CapabilityHash: capabilitySHA, ProducerDeadline: 30000000, CallerCutoff: 3000000})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithDeadline(context.Background(), cleanupDeadline)
			defer cancel()
			cmd := exec.CommandContext(ctx, exe, "-test.run=^"+testName+"$")
			childMode, childExpected := mode, digest
			if mode == "wrong_executable_identity" {
				childMode, childExpected = "complete_T2", "wrong"
			}
			cmd.Env = []string{childModeKey + "=" + childMode, childIdentityKey + "=" + childExpected, "RTLFILTER_FROZEN_CATALOG=" + catalogPath, "GORACE=atexit_sleep_ms=0", "GOMAXPROCS=2"}
			cmd.Stdin, cmd.Stdout, cmd.ExtraFiles = inputR, outputW, []*os.File{markerW}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			waited := false
			defer func() {
				if !waited {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
			_ = inputR.Close()
			_ = outputW.Close()
			_ = markerW.Close()
			if err := markerR.SetReadDeadline(cutoff); err != nil {
				t.Fatal(err)
			}
			var mark [1]byte
			n, markerErr := io.ReadFull(markerR, mark[:])
			if mode == "wrong_executable_identity" {
				if n != 0 || !errors.Is(markerErr, io.EOF) {
					t.Fatal("unbound executable emitted marker")
				}
			} else if markerErr != nil || mark[0] != 'w' {
				t.Fatalf("controlled callback and write barrier absent: %v", markerErr)
			}
			received, readErr := caller.Receive(wire.NewFrameReader(outputR), s.v)
			switch mode {
			case "complete_T2", "complete_T4":
				if readErr != nil || received != "accepted_authorized" || caller.Decision() != core.DecisionReject {
					t.Fatalf("complete bound fixture not accepted: %q %v %s", received, readErr, caller.Decision())
				}
			case "stale":
				if readErr != nil || received != "invalid" || caller.Decision() != core.DecisionPending {
					t.Fatalf("stale fixture wrong disposition: %q %v %s", received, readErr, caller.Decision())
				}
			case "partial":
				if !errors.Is(readErr, wire.ErrFrameTimeout) || caller.Decision() != core.DecisionPending {
					t.Fatalf("partial fixture wrong disposition: %v %s", readErr, caller.Decision())
				}
				if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
					t.Fatal(err)
				}
			case "wrong_executable_identity":
				if !errors.Is(readErr, io.EOF) || caller.Decision() != core.DecisionPending {
					t.Fatalf("unbound fixture wrong disposition: %v %s", readErr, caller.Decision())
				}
			}
			waitErr := cmd.Wait()
			waited = true
			_ = inputW.Close()
			var exitErr *exec.ExitError
			if !errors.As(waitErr, &exitErr) || cmd.ProcessState == nil || !time.Now().Before(cleanupDeadline) {
				t.Fatalf("direct fixture not independently reaped before allowance: %v", waitErr)
			}
			wantExit := 7
			if mode == "wrong_executable_identity" {
				wantExit = 11
			}
			if mode == "partial" {
				wantExit = -1
			}
			if cmd.ProcessState.ExitCode() != wantExit {
				t.Fatalf("unexpected fixture exit %d", cmd.ProcessState.ExitCode())
			}
			if mode == "complete_T2" || mode == "complete_T4" {
				if caller.Finish(false, false) != core.DecisionReject {
					t.Fatal("accepted complete frame reversed by process failure")
				}
			} else {
				if caller.Finish(true, time.Now().Before(cleanupDeadline)) != core.DecisionFallback {
					t.Fatal("cleanup/time did not allow fallback")
				}
			}
			t.Logf("owned executable SHA-256=%s; marker bytes=%d; received=%q; reaped status=%d; decision=%s", digest, n, received, wantExit, caller.Decision())
		})
	}
}
