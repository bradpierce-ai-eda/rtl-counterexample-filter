//go:build darwin && arm64 && cgo

package darwin

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

func preparedNestedProfile(t *testing.T, f closureFixture, side SourceSide, c api.Context) runner.Profile {
	t.Helper()
	base := filepath.Join(f.request, string(side))
	mustSource(t, os.Mkdir(filepath.Join(base, "empty"), 0700))
	c.IncludeDirs = append(append([]string(nil), c.IncludeDirs...), "empty")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	stage, err := StageSourceClosure(ctx, f.request, f.private, side, c)
	if err != nil {
		t.Fatal(err)
	}
	p := fixtureProfileDir(t, "nested-staged", stage)
	p.StagedDirectories = append([]string(nil), c.IncludeDirs...)
	for _, src := range c.Files {
		p.StagedInputs = append(p.StagedInputs, runner.StagedInput{Name: src.Path, Bytes: int64(src.Bytes), SHA256: src.SHA256})
	}
	observer := []byte("trusted observer fixture bytes")
	input := runner.StagedInput{Name: "observer.txt", Bytes: int64(len(observer)), SHA256: fmt.Sprintf("%x", sha256.Sum256(observer))}
	if err := StageInput(ctx, stage, input, observer); err != nil {
		t.Fatal(err)
	}
	p.StagedInputs = append(p.StagedInputs, input)
	return p
}

func TestNativeNestedStageConsumedByActualChild(t *testing.T) {
	f := closureCase(t)
	ref := preparedNestedProfile(t, f, ReferenceSource, f.context)
	c := f.context
	c.Files = []api.Source{sourceRecord("src/top.txt", "candidate input"), sourceRecord("headers/dep.txt", "candidate header")}
	cand := preparedNestedProfile(t, f, CandidateSource, c)
	// Both originals have the same basename, but only their respective
	// privately staged bytes can be seen by the actual child.
	fixtureWrite(t, filepath.Join(f.request, "reference/src/top.txt"), "modified original")
	fixtureWrite(t, filepath.Join(f.request, "candidate/headers/dep.txt"), "modified original")
	for _, caseOf := range []struct {
		p        runner.Profile
		top, dep string
	}{
		{ref, "reference input", "reference header"},
		{cand, "candidate input", "candidate header"},
	} {
		r, err := NewRoot(map[string]runner.Profile{"fixture": caseOf.p})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		h, err := r.Start(ctx, "fixture")
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		report := await(t, h)
		cancel()
		requireComplete(t, report)
		want := fmt.Sprintf("src/top.txt=%s\nheaders/dep.txt=%s\nobserver.txt=trusted observer fixture bytes\n", caseOf.top, caseOf.dep)
		if report.ExitCode != 0 || !bytes.Contains(report.Stdout.Prefix, []byte(want)) {
			t.Fatalf("private staged child output mismatch: %q", report.Stdout.Prefix)
		}
	}
}

func TestNativeNestedStagePrelaunchRefusal(t *testing.T) {
	for _, tc := range []struct {
		name  string
		alter func(*testing.T, runner.Profile)
		want  string
	}{
		{"extra-empty-dir", func(t *testing.T, p runner.Profile) {
			mustSource(t, os.Mkdir(filepath.Join(p.Directory, "extra"), 0700))
		}, "unlisted staged"},
		{"extra-file", func(t *testing.T, p runner.Profile) {
			mustSource(t, os.WriteFile(filepath.Join(p.Directory, "src/injected.txt"), []byte("extra"), 0400))
		}, "unlisted staged"},
		{"missing-empty-dir", func(t *testing.T, p runner.Profile) { mustSource(t, os.Remove(filepath.Join(p.Directory, "empty"))) }, "missing staged"},
		{"missing-file", func(t *testing.T, p runner.Profile) {
			mustSource(t, os.Remove(filepath.Join(p.Directory, "headers/dep.txt")))
		}, "missing staged"},
		{"same-size-wrong-bytes", func(t *testing.T, p runner.Profile) {
			name := filepath.Join(p.Directory, "src/top.txt")
			mustSource(t, os.Chmod(name, 0600))
			mustSource(t, os.WriteFile(name, []byte("candidate input"), 0600))
			mustSource(t, os.Chmod(name, 0400))
		}, "staged input identity mismatch"},
		{"writable-file", func(t *testing.T, p runner.Profile) {
			mustSource(t, os.Chmod(filepath.Join(p.Directory, "src/top.txt"), 0600))
		}, "mode, size or owner"},
		{"public-dir", func(t *testing.T, p runner.Profile) {
			mustSource(t, os.Chmod(filepath.Join(p.Directory, "headers"), 0755))
		}, "directory mode or owner"},
		{"directory-link", func(t *testing.T, p runner.Profile) {
			name := filepath.Join(p.Directory, "headers")
			mustSource(t, os.Rename(name, filepath.Join(t.TempDir(), "external")))
			mustSource(t, os.Symlink(filepath.Join(p.Directory, "src"), name))
		}, "descriptor-relative open"},
		{"file-hardlink", func(t *testing.T, p runner.Profile) {
			mustSource(t, os.Link(filepath.Join(p.Directory, "src/top.txt"), filepath.Join(t.TempDir(), "alias")))
		}, "descriptor-relative open"},
		{"file-case-alias", func(t *testing.T, p runner.Profile) {
			name := filepath.Join(p.Directory, "src/top.txt")
			temp := filepath.Join(p.Directory, "src/temporary")
			mustSource(t, os.Rename(name, temp))
			mustSource(t, os.Rename(temp, filepath.Join(p.Directory, "src/TOP.txt")))
		}, "unlisted staged"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := closureCase(t)
			p := preparedNestedProfile(t, f, ReferenceSource, f.context)
			tc.alter(t, p)
			r, err := NewRoot(map[string]runner.Profile{"fixture": p})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			handle, err := r.Start(ctx, "fixture")
			if err == nil || handle != nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("wrong prelaunch result: %v %v", handle, err)
			}
			if _, err := os.Stat(filepath.Join(p.Directory, "launched")); !os.IsNotExist(err) {
				t.Fatal("unqualified child launched")
			}
		})
	}
}

func TestNativeAdmittedRootControlledPressure(t *testing.T) {
	// These real processes use deliberately controlled pressure values. They
	// qualify the stop path, not the actual host sensor's availability.
	t.Run("changed_before_spawn", func(t *testing.T) {
		p := fixtureProfile(t, "stubborn")
		calls := 0
		r, err := newRoot(map[string]runner.Profile{"fixture": p}, InitialTreeRSSLimit, func() HostPressure {
			calls++
			if calls == 1 {
				return classifyPressure(1)
			}
			return classifyPressure(2)
		})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		h, err := r.Start(ctx, "fixture")
		if err == nil || h != nil || calls != 2 || !strings.Contains(err.Error(), "host pressure not qualified") {
			t.Fatalf("pre-spawn pressure did not refuse: %v %v calls=%d", h, err, calls)
		}
		if _, err := os.Stat(filepath.Join(p.Directory, "ready")); !os.IsNotExist(err) {
			t.Fatal("unqualified child launched")
		}
	})
	for _, tc := range []struct {
		name   string
		raw    int
		reason string
	}{
		{"unknown_during_real_child", 0, "host_pressure_unknown"},
		{"abnormal_during_real_child", 2, "host_pressure_abnormal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := fixtureProfile(t, "stubborn")
			r, err := newRoot(map[string]runner.Profile{"fixture": p}, InitialTreeRSSLimit, func() HostPressure {
				if _, err := os.Stat(filepath.Join(p.Directory, "ready")); err == nil {
					return classifyPressure(tc.raw)
				}
				return classifyPressure(1)
			})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			h, err := r.Start(ctx, "fixture")
			if err != nil {
				t.Fatal(err)
			}
			report := await(t, h)
			requireComplete(t, report)
			if report.Reason != tc.reason || !report.Pressure.Required || report.Pressure.AllNormal ||
				report.Pressure.Samples == 0 || report.Pressure.UnknownSamples+report.Pressure.NonNormalSamples == 0 {
				t.Fatalf("pressure stop not reported: %+v %s", report.Pressure, report.Reason)
			}
			// Even positive group cleanup cannot recover this owner after
			// a required telemetry/admission loss merely by deleting a marker.
			mustSource(t, os.Remove(filepath.Join(p.Directory, "ready")))
			if h, err := r.Start(ctx, "fixture"); err == nil || h != nil || !strings.Contains(err.Error(), "prior group active or cleanup unresolved") {
				t.Fatalf("unsafe reuse: %v %v", h, err)
			}
		})
	}
	t.Run("all_normal", func(t *testing.T) {
		p := fixtureProfile(t, "normal")
		r, err := newRoot(map[string]runner.Profile{"fixture": p}, InitialTreeRSSLimit, func() HostPressure { return classifyPressure(1) })
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		h, err := r.Start(ctx, "fixture")
		if err != nil {
			t.Fatal(err)
		}
		report := await(t, h)
		requireComplete(t, report)
		if report.ExitCode != 0 || report.Reason != "exited" || !report.Monitoring.Known ||
			report.Monitoring.UnknownSamples != 0 || report.Monitoring.MaxInterval > runner.MaxMonitorInterval ||
			report.Monitoring.PeakRSSBytes > p.MaxRSSBytes || !report.Pressure.Required ||
			!report.Pressure.AllNormal || report.Pressure.Samples == 0 {
			t.Fatalf("normal pressure fixture: %+v", report)
		}
	})
	t.Run("slow_essential_observation_holds_owner", func(t *testing.T) {
		p := fixtureProfile(t, "stubborn")
		calls := 0
		r, err := newRoot(map[string]runner.Profile{"fixture": p}, InitialTreeRSSLimit, func() HostPressure {
			calls++
			if calls == 3 {
				time.Sleep(runner.MaxMonitorInterval + 50*time.Millisecond)
			}
			return classifyPressure(1)
		})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		h, err := r.Start(ctx, "fixture")
		if err != nil {
			t.Fatal(err)
		}
		report := await(t, h)
		requireComplete(t, report)
		if report.Reason != "monitor_sample_late" || report.Monitoring.Known ||
			report.Monitoring.UnknownSamples == 0 || report.Monitoring.MaxInterval <= runner.MaxMonitorInterval ||
			report.Pressure.AllNormal || report.Pressure.UnknownSamples == 0 {
			t.Fatalf("late native monitoring coverage admitted: %+v %+v reason=%s", report.Monitoring, report.Pressure, report.Reason)
		}
		if h, err := r.Start(ctx, "fixture"); err == nil || h != nil || !strings.Contains(err.Error(), "prior group active or cleanup unresolved") {
			t.Fatalf("unsafe reuse: %v %v", h, err)
		}
	})
	t.Run("rss_profile_exceeds_tree_bound", func(t *testing.T) {
		p := fixtureProfile(t, "normal")
		if r, err := NewAdmittedRoot(map[string]runner.Profile{"fixture": p}, p.MaxRSSBytes-1); err == nil || r != nil {
			t.Fatal("profile exceeding aggregate threshold admitted")
		}
	})
}

func TestNativeAdmittedRootActualPressureAvailability(t *testing.T) {
	p := fixtureProfile(t, "normal")
	r, err := NewAdmittedRoot(map[string]runner.Profile{"fixture": p}, InitialTreeRSSLimit)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	h, err := r.Start(ctx, "fixture")
	if err != nil {
		if !strings.Contains(err.Error(), "host pressure not qualified") {
			t.Fatal(err)
		}
		t.Logf("HOLD actual host admitted launch: %v", err)
		if h != nil {
			t.Fatal("denied admission returned handle")
		}
		return
	}
	report := await(t, h)
	requireComplete(t, report)
	t.Logf("actual native admitted fixture pressure: %+v, reason=%s", report.Pressure, report.Reason)
	if !report.Pressure.Required || report.Pressure.Samples == 0 {
		t.Fatal("missing required actual pressure report")
	}
	if !report.Pressure.AllNormal || !report.Monitoring.Known ||
		report.Monitoring.UnknownSamples != 0 || report.Monitoring.MaxInterval > runner.MaxMonitorInterval ||
		report.Monitoring.PeakRSSBytes > p.MaxRSSBytes {
		t.Logf("HOLD actual pressure/resource coverage changed; no positive readiness: %+v %+v", report.Pressure, report.Monitoring)
		return
	}
	if report.ExitCode != 0 || report.Reason != "exited" ||
		!bytes.Contains(report.Stdout.Prefix, []byte("fixture-out")) || !bytes.Contains(report.Stderr.Prefix, []byte("fixture-err")) {
		t.Fatalf("actual normal admitted fixture not positively completed: %+v", report)
	}
	t.Log("PASS actual admitted isolated fixture; not aggregate two-worker fit")
}
