//go:build darwin && arm64 && cgo

package darwin

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// Fixtures are the already-inspected test executable, not arbitrary commands.
// All potential survivors exit on their own even if native cleanup fails.
const helper = "RTLFILTER_RUNNER_FIXTURE"

func TestNativeFixture(t *testing.T) {
	mode := os.Getenv(helper)
	if mode == "" {
		return
	}
	switch mode {
	case "normal":
		fmt.Fprint(os.Stdout, "fixture-out")
		fmt.Fprint(os.Stderr, "fixture-err")
		time.Sleep(100 * time.Millisecond)
	case "flood":
		payload := bytes.Repeat([]byte("x"), 16<<10)
		for range 64 {
			_, _ = os.Stdout.Write(payload)
			_, _ = os.Stderr.Write(payload)
		}
	case "stubborn":
		signal.Ignore(syscall.SIGTERM)
		writeFixture(t, "ready", strconv.Itoa(os.Getpid()))
		time.Sleep(3 * time.Second)
	case "gap-grandchild":
		signal.Ignore(syscall.SIGTERM)
		writeFixture(t, "grandchild-created", strconv.Itoa(os.Getpid()))
		time.Sleep(3 * time.Second)
	case "gap-child":
		signal.Ignore(syscall.SIGTERM)
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(exe, "-test.run=^TestNativeFixture$")
		cmd.Env = []string{helper + "=gap-grandchild", "GORACE=atexit_sleep_ms=0"}
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		if _, err := readUntil("grandchild-created", time.Second); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, "child-created", strconv.Itoa(os.Getpid()))
		time.Sleep(3 * time.Second)
		_ = cmd.Wait()
	case "gap-parent":
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(exe, "-test.run=^TestNativeFixture$")
		cmd.Env = []string{helper + "=gap-child", "GORACE=atexit_sleep_ms=0"}
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// Deliberately die after native descendant creation and before
		// registration of the descendant with any outer controller.
		if _, err := readUntil("child-created", time.Second); err != nil {
			t.Fatal(err)
		}
		os.Exit(3)
	case "rss-child-a", "rss-child-b":
		// Bounded deterministic resident allocation, no arbitrary command or
		// resource stress. Each fixture holds 40 MiB, independently alive.
		signal.Ignore(syscall.SIGTERM)
		// Native anonymous mapping keeps the fixture allocation distinct
		// from variable Go heap/GC and race-runtime overhead. The amount
		// and touched pages are unchanged; the cap is still independently
		// calibrated and frozen before the other group's launch.
		memory, err := syscall.Mmap(-1, 0, 40<<20, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := syscall.Munmap(memory); err != nil {
				t.Error(err)
			}
		}()
		for i := 0; i < len(memory); i += 4096 {
			memory[i] = byte(i/4096%251 + 1)
		}
		writeFixture(t, mode+"-ready", strconv.Itoa(os.Getpid()))
		for n := range 60 {
			writeFixture(t, mode+"-heartbeat", strconv.Itoa(n))
			if _, err := os.Stat("rss-release"); err == nil {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		runtime.KeepAlive(memory)
	case "rss-parent":
		signal.Ignore(syscall.SIGTERM)
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		var children []*exec.Cmd
		// These are harmless, inherited-group fixture processes, not normal
		// workers or nested process groups.
		for _, mode := range []string{"rss-child-a", "rss-child-b"} {
			cmd := exec.Command(exe, "-test.run=^TestNativeFixture$")
			cmd.Env = []string{helper + "=" + mode, "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			children = append(children, cmd)
			defer func() {
				if cmd.ProcessState == nil {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
		}
		for _, mode := range []string{"rss-child-a", "rss-child-b"} {
			if _, err := readUntil(mode+"-ready", 1500*time.Millisecond); err != nil {
				t.Fatal(err)
			}
		}
		writeFixture(t, "aggregate-ready", "yes")
		for _, cmd := range children {
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
		}
	case "term-heartbeat":
		signal.Ignore(syscall.SIGTERM)
		for n := range 60 {
			writeFixture(t, "heartbeat", strconv.Itoa(n))
			time.Sleep(50 * time.Millisecond)
		}
	case "staged":
		data, err := os.ReadFile("reviewed-input")
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprint(os.Stdout, string(data))
		time.Sleep(100 * time.Millisecond)
	case "nested-staged":
		// Distinct original hierarchies are staged by the independent owner.
		// This fixture only reads known text bytes, not intended RTL or scripts.
		writeFixture(t, "launched", "yes")
		for _, path := range []string{"src/top.txt", "headers/dep.txt", "observer.txt"} {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(os.Stdout, "%s=%s\n", path, data)
		}
		if entries, err := os.ReadDir("empty"); err != nil || len(entries) != 0 {
			t.Fatalf("empty include directory: %v %v", entries, err)
		}
		time.Sleep(100 * time.Millisecond)
	case "inner-gap-parent":
		dir, err := os.MkdirTemp(".", "child-")
		if err != nil {
			t.Fatal(err)
		}
		dir, err = filepath.Abs(dir)
		if err != nil {
			t.Fatal(err)
		}
		childProfile := fixtureProfileDir(t, "gap-grandchild", dir)
		r, err := NewChild(map[string]runner.Profile{"fixture": childProfile})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		h, err := r.Start(ctx, "fixture")
		if err != nil {
			t.Fatal(err)
		}
		created, err := readUntil(filepath.Join(dir, "grandchild-created"), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		// The native child is born and the worker-side direct owner
		// exists, but no higher-level registration was sent to caller.
		if string(created) != strconv.Itoa(h.pid) {
			t.Fatal("fixture marker mismatch")
		}
		writeFixture(t, "scoped-child-created", string(created))
		os.Exit(4)
	case "unrelated":
		for n := range 60 {
			writeFixture(t, "heartbeat", strconv.Itoa(n))
			time.Sleep(50 * time.Millisecond)
		}
	default:
		t.Fatalf("unknown fixture %q", mode)
	}
}

func writeFixture(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func readUntil(path string, timeout time.Duration) ([]byte, error) {
	cutoff := time.Now().Add(timeout)
	for time.Now().Before(cutoff) {
		data, err := os.ReadFile(path)
		if err == nil && len(data) > 0 {
			return data, nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return nil, fmt.Errorf("fixture marker not observed")
}

func fixtureProfile(t *testing.T, mode string) runner.Profile {
	t.Helper()
	return fixtureProfileDir(t, mode, t.TempDir())
}
func fixtureProfileDir(t *testing.T, mode, dir string) runner.Profile {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Independent test oracle: exact fixture executable bytes hashed by
	// the test harness, not the implementation under test.
	file, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return runner.Profile{
		Executable:       exe,
		ExecutableSHA256: hex.EncodeToString(hash.Sum(nil)),
		Args:             []string{"-test.run=^TestNativeFixture$"},
		Environment:      []string{helper + "=" + mode, "GORACE=atexit_sleep_ms=0"},
		Directory:        dir,
		CaptureBytes:     4096,
		MonitorInterval:  25 * time.Millisecond,
		MaxRSSBytes:      1 << 30,
	}
}

func startFixture(t *testing.T, mode string) (*RootRunner, runner.Handle, runner.Profile) {
	t.Helper()
	profile := fixtureProfile(t, mode)
	r, err := NewRoot(map[string]runner.Profile{"fixture": profile})
	if err != nil {
		t.Fatalf("native qualification blocked: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	t.Cleanup(cancel)
	h, err := r.Start(ctx, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		h.Cancel(ctx)
	})
	return r, h, profile
}

func await(t *testing.T, h runner.Handle) runner.Report {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return h.Wait(ctx)
}

func requireComplete(t *testing.T, report runner.Report) {
	t.Helper()
	t.Logf("root=%d cleanup=%s reason=%s exit=%d reaped=%t elapsed=%v samples=%d unknown=%d peakRSS=%d peakMembers=%v maxInterval=%v samplingWall=%v out=%d err=%d",
		report.RootPID, report.Cleanup, report.Reason, report.ExitCode, report.Reaped, report.Elapsed,
		report.Monitoring.Samples, report.Monitoring.UnknownSamples, report.Monitoring.PeakRSSBytes,
		report.Monitoring.PeakMemberIDs, report.Monitoring.MaxInterval, report.Monitoring.SamplingWall,
		report.Stdout.Bytes, report.Stderr.Bytes)
	if !report.Done || report.Cleanup != runner.Complete || !report.Reaped ||
		!report.Stdout.EOF || !report.Stderr.EOF {
		t.Fatalf("incomplete cleanup: %s; last observation: %s", report.Reason, report.Monitoring.LastError)
	}
}

func TestNativeObservationPreflight(t *testing.T) {
	if err := probe(); err != nil {
		t.Fatalf("native observation qualification blocked: %v", err)
	}
}

func TestRootExitAndBoundedObservation(t *testing.T) {
	r, h, _ := startFixture(t, "normal")
	report := await(t, h)
	requireComplete(t, report)
	if report.ExitCode != 0 || report.Reason != "exited" ||
		!report.Monitoring.Known || report.Monitoring.PeakRSSBytes == 0 ||
		report.Monitoring.PeakMembers != 1 ||
		!bytes.Contains(report.Stdout.Prefix, []byte("fixture-out")) ||
		!bytes.Contains(report.Stderr.Prefix, []byte("fixture-err")) {
		t.Fatalf("unexpected normal-exit observations: %+v", report)
	}
	report.Stdout.Prefix[0] ^= 255
	if bytes.Equal(report.Stdout.Prefix, await(t, h).Stdout.Prefix) {
		t.Fatal("returned observation exposed mutable capture")
	}
	report.Monitoring.PeakRSSMemberIDs[0] = -1
	if again := await(t, h); again.Monitoring.PeakRSSMemberIDs[0] != again.RootPID {
		t.Fatal("returned peak aggregate membership exposed mutable observation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := r.Start(ctx, "arbitrary"); err == nil {
		t.Fatal("unknown profile admitted")
	}
}

func TestRootOutputFlood(t *testing.T) {
	_, h, profile := startFixture(t, "flood")
	report := await(t, h)
	requireComplete(t, report)
	if report.Reason != "output_bound" || (!report.Stdout.Overflow && !report.Stderr.Overflow) ||
		len(report.Stdout.Prefix) > profile.CaptureBytes || len(report.Stderr.Prefix) > profile.CaptureBytes {
		t.Fatalf("flood not bounded: %+v", report)
	}
}

func TestIndependentCancelTermResistance(t *testing.T) {
	r, h, p := startFixture(t, "stubborn")
	if _, err := readUntil(filepath.Join(p.Directory, "ready"), time.Second); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := r.Start(ctx, "fixture"); err == nil {
		t.Fatal("second outer group admitted during active work")
	}
	cutoff, closeWait := context.WithCancel(context.Background())
	closeWait()
	early := h.Wait(cutoff)
	if early.Cleanup != runner.Unknown || early.Done {
		t.Fatal("cutoff manufactured cleanup")
	}
	start := time.Now()
	report := h.Cancel(ctx)
	requireComplete(t, report)
	if report.ExitCode == 0 || time.Since(start) > 750*time.Millisecond {
		t.Fatalf("TERM-resistant cleanup observation unexpected: %+v", report)
	}
}

func TestLaunchBeforeRegistrationGap(t *testing.T) {
	// An independently owned fixture outside the runner's group must continue
	// executing; actual heartbeat progress is stronger than signal(0) alone.
	unrelated := fixtureProfile(t, "unrelated")
	cmd := exec.Command(unrelated.Executable, unrelated.Args...)
	cmd.Dir, cmd.Env = unrelated.Directory, unrelated.Environment
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	heartbeat := filepath.Join(unrelated.Directory, "heartbeat")
	before, err := readUntil(heartbeat, time.Second)
	if err != nil {
		t.Fatal(err)
	}

	_, h, profile := startFixture(t, "gap-parent")
	created, err := readUntil(filepath.Join(profile.Directory, "child-created"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	child, err := strconv.Atoi(strings.TrimSpace(string(created)))
	if err != nil {
		t.Fatal(err)
	}
	createdGrandchild, err := readUntil(filepath.Join(profile.Directory, "grandchild-created"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	grandchild, err := strconv.Atoi(strings.TrimSpace(string(createdGrandchild)))
	if err != nil {
		t.Fatal(err)
	}
	report := await(t, h)
	requireComplete(t, report)
	if report.Reason != "descendant_after_root_exit" &&
		!(report.Reason == "native_observation_unavailable" && report.Monitoring.UnknownSamples > 0) {
		t.Fatalf("lost launch gap was not detected: %+v", report)
	}
	foundChild, foundGrandchild := false, false
	for _, pid := range report.Monitoring.PeakMemberIDs {
		foundChild = foundChild || pid == child
		foundGrandchild = foundGrandchild || pid == grandchild
	}
	if !foundChild || !foundGrandchild || child == grandchild ||
		child == report.RootPID || grandchild == report.RootPID ||
		child == cmd.Process.Pid || grandchild == cmd.Process.Pid {
		t.Fatalf("independent descendant observations missing: child=%d grandchild=%d", child, grandchild)
	}
	after, err := readUntil(heartbeat, time.Second)
	if err != nil || bytes.Equal(before, after) {
		t.Fatalf("unrelated heartbeat did not progress: before=%q after=%q err=%v", before, after, err)
	}
}
