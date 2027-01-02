//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

type closureFixture struct {
	request, private string
	context          api.Context
}

func physicalTemp(t *testing.T) string {
	t.Helper()
	p, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, 0700); err != nil {
		t.Fatal(err)
	}
	return p
}

func fixtureWrite(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func sourceRecord(name, contents string) api.Source {
	return api.Source{Path: name, Bytes: uint64(len(contents)), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(contents)))}
}

func closureCase(t *testing.T) closureFixture {
	t.Helper()
	f := closureFixture{request: physicalTemp(t), private: physicalTemp(t)}
	f.context = api.Context{
		Files: []api.Source{sourceRecord("src/top.txt", "reference input"), sourceRecord("headers/dep.txt", "reference header")},
		Units: []string{"src/top.txt"}, IncludeDirs: []string{"headers"},
		Includes: []api.IncludeResolution{{From: "src/top.txt", Literal: "dep.txt", Resolved: "headers/dep.txt"}},
	}
	for _, source := range []struct{ side, top, dep string }{
		{"reference", "reference input", "reference header"},
		{"candidate", "candidate input", "candidate header"},
	} {
		base := filepath.Join(f.request, source.side)
		fixtureWrite(t, filepath.Join(base, "src/top.txt"), source.top)
		fixtureWrite(t, filepath.Join(base, "headers/dep.txt"), source.dep)
		fixtureWrite(t, filepath.Join(base, "extra.txt"), "not in reviewed closure")
	}
	return f
}

func TestNativeSeparateSourceClosure(t *testing.T) {
	f := closureCase(t)
	ctx := context.Background()
	ref, err := StageSourceClosure(ctx, f.request, f.private, ReferenceSource, f.context)
	if err != nil {
		t.Fatal(err)
	}
	c := f.context
	c.Files = []api.Source{sourceRecord("src/top.txt", "candidate input"), sourceRecord("headers/dep.txt", "candidate header")}
	cand, err := StageSourceClosure(ctx, f.request, f.private, CandidateSource, c)
	if err != nil {
		t.Fatal(err)
	}
	if ref == cand {
		t.Fatal("shared closure directory")
	}
	// Modify the original after staging: staged bytes and independently
	// selected source context must remain unchanged.
	fixtureWrite(t, filepath.Join(f.request, "reference/src/top.txt"), "discarded")
	for _, check := range []struct{ stage, top, hdr string }{
		{ref, "reference input", "reference header"},
		{cand, "candidate input", "candidate header"},
	} {
		for name, expected := range map[string]string{"src/top.txt": check.top, "headers/dep.txt": check.hdr} {
			p := filepath.Join(check.stage, name)
			data, err := os.ReadFile(p)
			info, statErr := os.Lstat(p)
			if err != nil || statErr != nil || string(data) != expected || info.Mode().Perm() != 0400 {
				t.Fatalf("private bytes/mode mismatch: %v %v", err, statErr)
			}
		}
		if _, err := os.Stat(filepath.Join(check.stage, "extra.txt")); !os.IsNotExist(err) {
			t.Fatal("unlisted file reached staged closure")
		}
	}
}

func TestNativeSourceClosureRefusals(t *testing.T) {
	t.Run("reference_root_symlink", func(t *testing.T) {
		f := closureCase(t)
		r := filepath.Join(f.request, "reference")
		if err := os.Rename(r, r+"-actual"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(r+"-actual", r); err != nil {
			t.Fatal(err)
		}
		assertClosureRefused(t, f, context.Background(), "descriptor-relative open of \"reference\"")
	})
	t.Run("request_root_symlink", func(t *testing.T) {
		f := closureCase(t)
		alias := filepath.Join(physicalTemp(t), "alias")
		mustSource(t, os.Symlink(f.request, alias))
		f.request = alias
		assertClosureRefused(t, f, context.Background(), "descriptor-relative open of \"alias\"")
	})
	tests := []struct {
		name   string
		want   []string
		mutate func(*testing.T, *closureFixture)
	}{
		{"stale_bytes", []string{"actual source identity mismatch"}, func(t *testing.T, f *closureFixture) {
			fixtureWrite(t, filepath.Join(f.request, "reference/src/top.txt"), "candidate input")
		}},
		{"missing_file", []string{"descriptor-relative open of \"top.txt\""}, func(t *testing.T, f *closureFixture) {
			mustSource(t, os.Remove(filepath.Join(f.request, "reference/src/top.txt")))
		}},
		{"source_symlink", []string{"descriptor-relative open of \"top.txt\""}, func(t *testing.T, f *closureFixture) {
			p := filepath.Join(f.request, "reference/src/top.txt")
			mustSource(t, os.Remove(p))
			mustSource(t, os.Symlink(filepath.Join(f.request, "candidate/src/top.txt"), p))
		}},
		{"parent_symlink", []string{"descriptor-relative open of \"src\""}, func(t *testing.T, f *closureFixture) {
			p := filepath.Join(f.request, "reference/src")
			mustSource(t, os.Rename(p, p+"-actual"))
			mustSource(t, os.Symlink(p+"-actual", p))
		}},
		{"hardlink", []string{"descriptor-relative open of \"top.txt\""}, func(t *testing.T, f *closureFixture) {
			p := filepath.Join(f.request, "reference/src/top.txt")
			mustSource(t, os.Link(p, p+"-alias"))
		}},
		{"fifo", []string{"descriptor-relative open of \"top.txt\""}, func(t *testing.T, f *closureFixture) {
			p := filepath.Join(f.request, "reference/src/top.txt")
			mustSource(t, os.Remove(p))
			mustSource(t, syscall.Mkfifo(p, 0600))
		}},
		{"path_escape", []string{"invalid or repeated file identity"}, func(t *testing.T, f *closureFixture) { f.context.Files[0].Path = "../candidate/src/top.txt" }},
		{"unlisted_alt_include", []string{"ambiguous literal include"}, func(t *testing.T, f *closureFixture) {
			fixtureWrite(t, filepath.Join(f.request, "reference/src/dep.txt"), "shadow")
		}},
		{"wrong_resolution", []string{"declared include resolution mismatch"}, func(t *testing.T, f *closureFixture) { f.context.Includes[0].Resolved = "src/top.txt" }},
		{"include_missing", []string{"declared include resolution mismatch"}, func(t *testing.T, f *closureFixture) {
			mustSource(t, os.Remove(filepath.Join(f.request, "reference/headers/dep.txt")))
		}},
		{"include_symlink", []string{"descriptor-relative open of \"dep.txt\""}, func(t *testing.T, f *closureFixture) {
			p := filepath.Join(f.request, "reference/headers/dep.txt")
			mustSource(t, os.Remove(p))
			mustSource(t, os.Symlink(filepath.Join(f.request, "candidate/headers/dep.txt"), p))
		}},
		{"case_alias", []string{"physical path alias", "descriptor-relative open of \"TOP.txt\""}, func(t *testing.T, f *closureFixture) {
			f.context.Files[0].Path = "src/TOP.txt"
			f.context.Units[0] = "src/TOP.txt"
			f.context.Includes[0].From = "src/TOP.txt"
		}},
		{"duplicate_file", []string{"invalid or repeated file identity"}, func(t *testing.T, f *closureFixture) { f.context.Files = append(f.context.Files, f.context.Files[0]) }},
		{"late_file_fail_removes_partial_stage", []string{"actual source identity mismatch"}, func(t *testing.T, f *closureFixture) { f.context.Files[1].SHA256 = f.context.Files[0].SHA256 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			f := closureCase(t)
			test.mutate(t, &f)
			assertClosureRefused(t, f, context.Background(), test.want...)
		})
	}
	t.Run("cancel", func(t *testing.T) {
		f := closureCase(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		assertClosureRefused(t, f, ctx, "context canceled")
	})
}

func mustSource(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func assertClosureRefused(t *testing.T, f closureFixture, ctx context.Context, want ...string) {
	t.Helper()
	stage, err := StageSourceClosure(ctx, f.request, f.private, ReferenceSource, f.context)
	if err == nil || stage != "" {
		t.Fatalf("unsafe closure admitted: %s %v", stage, err)
	}
	matched := false
	for _, reason := range want {
		if strings.Contains(err.Error(), reason) {
			matched = true
		}
	}
	if !matched {
		t.Fatalf("wrong refusal: %v, want %v", err, want)
	}
	t.Logf("expected refusal: %v", err)
	entries, err := os.ReadDir(f.private)
	if err != nil || len(entries) != 0 {
		t.Fatalf("unresolved private stage: %v %v", entries, err)
	}
}

// observedContext gives a deterministic test barrier on existing context
// checkpoints (no timing-only race and no production test hook).
type observedContext struct {
	context.Context
	observe func()
}

func (c observedContext) Err() error {
	c.observe()
	return c.Context.Err()
}

func stagedPath(t *testing.T, f closureFixture, name string) (os.FileInfo, bool) {
	t.Helper()
	entries, err := os.ReadDir(f.private)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		return nil, false
	}
	if len(entries) != 1 {
		t.Fatal("unexpected additional stage")
	}
	info, err := os.Stat(filepath.Join(f.private, entries[0].Name(), name))
	if os.IsNotExist(err) {
		return nil, false
	}
	if err != nil {
		t.Fatal(err)
	}
	return info, true
}

func TestNativeStagedIncludeRecheckAndCancellation(t *testing.T) {
	t.Run("listed_shadow_appears_after_preflight", func(t *testing.T) {
		f := closureCase(t)
		f.context.Files = append(f.context.Files, sourceRecord("src/dep.txt", "shadow"))
		created := false
		ctx := observedContext{Context: context.Background(), observe: func() {
			if _, present := stagedPath(t, f, "src/top.txt"); present && !created {
				created = true
				fixtureWrite(t, filepath.Join(f.request, "reference/src/dep.txt"), "shadow")
			}
		}}
		assertClosureRefused(t, f, ctx, "ambiguous literal include")
		if !created {
			t.Fatal("copy barrier not reached")
		}
	})
	t.Run("cancellation_after_first_staged_file", func(t *testing.T) {
		f := closureCase(t)
		base, cancel := context.WithCancel(context.Background())
		defer cancel()
		cancelledDuringStage := false
		ctx := observedContext{Context: base, observe: func() {
			if info, present := stagedPath(t, f, "src/top.txt"); present && info.Mode().Perm() == 0400 {
				cancelledDuringStage = true
				cancel()
			}
		}}
		assertClosureRefused(t, f, ctx, "context canceled")
		if !cancelledDuringStage {
			t.Fatal("copy barrier not reached")
		}
	})
	t.Run("empty_include_directory_retained", func(t *testing.T) {
		f := closureCase(t)
		mustSource(t, os.Mkdir(filepath.Join(f.request, "reference/empty"), 0700))
		f.context.IncludeDirs = append(f.context.IncludeDirs, "empty")
		stage, err := StageSourceClosure(context.Background(), f.request, f.private, ReferenceSource, f.context)
		if err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(filepath.Join(stage, "empty"))
		if err != nil || len(entries) != 0 {
			t.Fatalf("staged empty include directory: %v %v", entries, err)
		}
	})
	t.Run("filesystem_root_refused", func(t *testing.T) {
		f := closureCase(t)
		f.request = "/"
		assertClosureRefused(t, f, context.Background(), "stage must be outside request root")
	})
	t.Run("private_parent_alias_refused", func(t *testing.T) {
		f := closureCase(t)
		parent := filepath.Join(f.private, "stage-parent")
		mustSource(t, os.Mkdir(parent, 0700))
		alias := filepath.Join(f.private, "STAGE-PARENT")
		stage, err := StageSourceClosure(context.Background(), f.request, alias, ReferenceSource, f.context)
		if err == nil || stage != "" {
			t.Fatal("aliased private parent admitted")
		}
		if !strings.Contains(err.Error(), "physical path alias") && !strings.Contains(err.Error(), "private directory requires physical path") && !os.IsNotExist(err) {
			t.Fatalf("wrong private parent refusal: %v", err)
		}
		entries, err := os.ReadDir(parent)
		if err != nil || len(entries) != 0 {
			t.Fatalf("alias stage written: %v %v", entries, err)
		}
	})
}
