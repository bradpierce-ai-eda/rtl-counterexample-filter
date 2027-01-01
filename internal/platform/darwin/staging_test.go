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

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

func TestExactStagedContextAndPreLaunchRefusals(t *testing.T) {
	data := []byte("reviewed fixture bytes, not RTL")
	input := runner.StagedInput{Name: "reviewed-input", Bytes: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
	newProfile := func() runner.Profile {
		p := fixtureProfile(t, "staged")
		p.StagedInputs = []runner.StagedInput{input}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := StageInput(ctx, p.Directory, input, data); err != nil {
			t.Fatal(err)
		}
		return p
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	p := newProfile()
	if err := StageInput(ctx, p.Directory, input, data); err == nil {
		t.Fatal("existing stage clobbered")
	}
	info, err := os.Stat(filepath.Join(p.Directory, input.Name))
	if err != nil || info.Mode().Perm() != 0400 {
		t.Fatal("staged source not read-only")
	}
	r, err := NewRoot(map[string]runner.Profile{"fixture": p})
	if err != nil {
		t.Fatal(err)
	}
	h, err := r.Start(ctx, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	report := await(t, h)
	requireComplete(t, report)
	if report.ExitCode != 0 || !bytes.Contains(report.Stdout.Prefix, data) {
		t.Fatalf("staged fixture not consumed: %+v", report)
	}
	for _, tc := range []struct {
		name   string
		change func(*runner.Profile)
	}{
		{"wrong-executable", func(p *runner.Profile) { p.ExecutableSHA256 = strings.Repeat("0", 64) }},
		{"symlink-executable", func(p *runner.Profile) {
			target := filepath.Join(t.TempDir(), "aliased-tool")
			if err := os.Symlink(p.Executable, target); err != nil {
				t.Fatal(err)
			}
			p.Executable = target
		}},
		{"missing", func(p *runner.Profile) {
			if err := os.Remove(filepath.Join(p.Directory, input.Name)); err != nil {
				t.Fatal(err)
			}
		}},
		{"unreviewed", func(p *runner.Profile) {
			if err := os.WriteFile(filepath.Join(p.Directory, "injected"), data, 0400); err != nil {
				t.Fatal(err)
			}
		}},
		{"writable", func(p *runner.Profile) {
			if err := os.Chmod(filepath.Join(p.Directory, input.Name), 0600); err != nil {
				t.Fatal(err)
			}
		}},
		{"tampered", func(p *runner.Profile) {
			file := filepath.Join(p.Directory, input.Name)
			if err := os.Chmod(file, 0600); err != nil {
				t.Fatal(err)
			}
			bad := append([]byte(nil), data...)
			bad[0] ^= 1
			if err := os.WriteFile(file, bad, 0400); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(file, 0400); err != nil {
				t.Fatal(err)
			}
		}},
		{"symlink-input", func(p *runner.Profile) {
			file := filepath.Join(p.Directory, input.Name)
			external := filepath.Join(t.TempDir(), "external")
			if err := os.WriteFile(external, data, 0400); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(file); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(external, file); err != nil {
				t.Fatal(err)
			}
		}},
		{"public-directory", func(p *runner.Profile) {
			if err := os.Chmod(p.Directory, 0755); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newProfile()
			tc.change(&p)
			r, err := NewRoot(map[string]runner.Profile{"fixture": p})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			h, err := r.Start(ctx, "fixture")
			if err == nil || h != nil {
				t.Fatalf("unsafe context launched: %v %v", h, err)
			}
			t.Logf("refusal before native launch: %v", err)
		})
	}
	empty := fixtureProfile(t, "staged")
	bad := input
	bad.SHA256 = strings.Repeat("0", 64)
	if err := StageInput(ctx, empty.Directory, bad, data); err == nil {
		t.Fatal("unreviewed bytes staged")
	}
	entries, err := os.ReadDir(empty.Directory)
	if err != nil || len(entries) != 0 {
		t.Fatal("partial stage remained")
	}
	bad = input
	bad.Name = "../escape"
	if err := StageInput(ctx, empty.Directory, bad, data); err == nil {
		t.Fatal("traversal accepted")
	}
	cutoff, done := context.WithCancel(context.Background())
	done()
	if err := StageInput(cutoff, empty.Directory, input, data); err == nil {
		t.Fatal("cancelled prelaunch stage accepted")
	}
	p = newProfile()
	rChild, err := NewChild(map[string]runner.Profile{"fixture": p})
	if err != nil {
		t.Fatal(err)
	}
	if h, err := rChild.Start(cutoff, "fixture"); err == nil || h != nil {
		t.Fatal("expired context launched scoped child")
	}
}
