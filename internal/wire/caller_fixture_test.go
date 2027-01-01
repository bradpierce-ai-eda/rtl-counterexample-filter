package wire

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestSyntheticResultChild is an isolated direct-child protocol fixture. It
// never starts descendants, runs an RTL tool, or produces real evidence.
func TestSyntheticResultChild(t *testing.T) {
	mode := os.Getenv("RTLFILTER_WIRE_TEST_CHILD")
	if mode == "" {
		return
	}
	raw, err := os.ReadFile(os.Getenv("RTLFILTER_WIRE_TEST_PAYLOAD"))
	if err != nil {
		os.Exit(11)
	}
	if mode == "complete_fail" || mode == "stale" {
		raw = append(raw, '\n')
	}
	if _, err := os.Stdout.Write(raw); err != nil {
		os.Exit(12)
	}
	barrier := os.NewFile(3, "written")
	if _, err := barrier.Write([]byte{'w'}); err != nil {
		os.Exit(13)
	}
	_ = barrier.Close()
	if mode == "partial_hang" {
		// Parent owns an open stdin write endpoint. No cooperation is needed
		// for its independent decision cutoff or direct-child reap.
		var b [1]byte
		_, _ = os.Stdin.Read(b[:])
		os.Exit(14)
	}
	os.Exit(7)
}

func TestActualSyntheticCallerChildFrames(t *testing.T) {
	_, examples, vectors := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	expect := ResultBinding{
		RunID: "example_T2", RequestID: "T2_request", CandidateID: "T2_candidate",
		AttemptID: stringVector(vectors, "attempt_id"), ComparisonHash: stringVector(vectors, "comparison_hash"),
		Authority: "exact_reference", CapabilityHash: stringVector(vectors, "capability_hash"), DeadlineUS: 30000000,
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"complete_fail", "partial_hang", "stale"} {
		t.Run(mode, func(t *testing.T) {
			raw := examples.Accept[6]
			if mode == "stale" {
				record := mutateRecord(t, v, "result", raw, func(root map[string]any) { root["run_id"] = "stale_run" })
				raw, err = record.JSON()
				if err != nil {
					t.Fatal(err)
				}
			}
			// Compact any original pretty-printed design fixture before writing.
			record := checkedRecord(t, v, "result", raw)
			payload, err := record.JSON()
			if err != nil {
				t.Fatal(err)
			}
			path := t.TempDir() + "/synthetic.json"
			if err := os.WriteFile(path, payload, 0600); err != nil {
				t.Fatal(err)
			}
			outputR, outputW := openTestPipe(t)
			inputR, inputW := openTestPipe(t)
			markerR, markerW := openTestPipe(t)
			// One independent monotonic caller origin before process creation.
			// The child cannot extend it, even after a complete JSON object
			// without an LF. Context owns only this direct harmless fixture.
			cutoff := time.Now().Add(1500 * time.Millisecond)
			ctx, cancel := context.WithDeadline(context.Background(), cutoff.Add(2*time.Second))
			defer cancel()
			cmd := exec.CommandContext(ctx, exe, "-test.run=^TestSyntheticResultChild$")
			cmd.Env = []string{"RTLFILTER_WIRE_TEST_CHILD=" + mode, "RTLFILTER_WIRE_TEST_PAYLOAD=" + path, "GORACE=atexit_sleep_ms=0"}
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
			var marker [1]byte
			if _, err := io.ReadFull(markerR, marker[:]); err != nil || marker[0] != 'w' {
				t.Fatalf("child write barrier absent: %v", err)
			}
			reader := NewFrameReader(outputR)
			frame, readErr := reader.ReadRecordBefore(v, "result", cutoff)
			switch mode {
			case "partial_hang":
				checkTimeoutBound(t, cutoff, readErr)
				if frame.Kind() != "" {
					t.Fatal("partial process output accepted")
				}
				if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
					t.Fatal(err)
				}
			case "complete_fail":
				if readErr != nil {
					t.Fatal(readErr)
				}
				observation, err := InspectResult(frame, expect)
				if err != nil || observation.Status != "MISMATCH_CONFIRMED" {
					t.Fatalf("current full fixture observation: %+v %v", observation, err)
				}
			case "stale":
				if readErr != nil {
					t.Fatal(readErr)
				}
				if _, err := InspectResult(frame, expect); !errors.Is(err, ErrResultBinding) {
					t.Fatal("stale current invocation accepted")
				}
			}
			waitErr := cmd.Wait()
			waited = true
			_ = inputW.Close()
			if waitErr == nil || cmd.ProcessState == nil {
				t.Fatal("expected observed nonzero/reaped fixture")
			}
			if mode != "partial_hang" && !strings.Contains(waitErr.Error(), "exit status 7") {
				t.Fatalf("unexpected direct fixture exit: %v", waitErr)
			}
		})
	}
}
