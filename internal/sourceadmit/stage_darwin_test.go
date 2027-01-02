//go:build darwin && arm64 && cgo

package sourceadmit

import (
	"context"
	"errors"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	"os"
	"path/filepath"
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/platform/darwin"
)

func TestActualStageApprovedClosureObserver(t *testing.T) {
	r, a, ref, cand := approvedFixture(t)
	b, err := Bind(r, a)
	if err != nil {
		t.Fatal(err)
	}
	physical := func() string {
		p, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, 0700); err != nil {
			t.Fatal(err)
		}
		return p
	}
	request, private := physical(), physical()
	for _, s := range []struct {
		side string
		data map[string]string
	}{{"reference", ref}, {"candidate", cand}} {
		for name, data := range s.data {
			p := filepath.Join(request, s.side, name)
			if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	ctx := context.Background()
	budget, err := local.NewBudget(private, 2<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer budget.Close()
	hold, err := budget.Reserve(ctx, local.Allocation{Files: []int64{1800 << 10}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.StageBudgeted(ctx, request, private, darwin.ReferenceSource, budget); !errors.Is(err, local.ErrCapacity) {
		t.Fatal("stage bypassed shared cap", err)
	}
	if entries, err := os.ReadDir(private); err != nil || len(entries) != 1 || entries[0].Name() != "capacity.owner.lock" {
		t.Fatalf("partial stage before capacity admission %d %v", len(entries), err)
	}
	if _, err := hold.Finish(ctx); err != nil {
		t.Fatal(err)
	}
	x, err := b.StageBudgeted(ctx, request, private, darwin.ReferenceSource, budget)
	if err != nil {
		t.Fatal(err)
	}
	y, err := b.StageBudgeted(ctx, request, private, darwin.CandidateSource, budget)
	if err != nil {
		t.Fatal(err)
	}
	if x.Directory == y.Directory || x.ContextHash == y.ContextHash || x.ObserverHash == y.ObserverHash {
		t.Fatal("side alias")
	}
	for _, s := range []struct {
		stage    Staged
		d        map[string]string
		observer []byte
	}{{x, ref, a.Reference.Bytes}, {y, cand, a.Candidate.Bytes}} {
		for name, content := range s.d {
			actual, err := os.ReadFile(filepath.Join(s.stage.Directory, name))
			if err != nil || string(actual) != content {
				t.Fatalf("source bytes %q %v", actual, err)
			}
		}
		actual, err := os.ReadFile(filepath.Join(s.stage.Directory, observerName))
		if err != nil || string(actual) != string(s.observer) {
			t.Fatalf("observer bytes %q %v", actual, err)
		}
	}
	// Actual original edit after review cannot reach a new approved stage.
	if err := os.WriteFile(filepath.Join(request, "reference", "inc/defs.vh"), []byte(cand["inc/defs.vh"]), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := b.StageBudgeted(ctx, request, private, darwin.ReferenceSource, budget); err == nil {
		t.Fatal("stale original admitted")
	}
	entries, err := os.ReadDir(private)
	if err != nil || len(entries) != 3 {
		t.Fatalf("failed stage leaked: %d %v", len(entries), err)
	}
}
