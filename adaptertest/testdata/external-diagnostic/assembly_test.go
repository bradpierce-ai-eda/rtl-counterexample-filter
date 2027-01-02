package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
)

// Explicitly scoped to local private-config/factory admission. The opt-in
// separate-module harness, not this test, executes the actual worker pair.
func TestPrivateAssemblyConfigRefusesWithoutFallback(t *testing.T) {
	root, e := filepath.EvalSymlinks(t.TempDir())
	if e != nil {
		t.Fatal("test root unavailable")
	}
	yes := filepath.Join(root, "yes")
	if e := os.WriteFile(yes, []byte(admitted), 0600); e != nil {
		t.Fatal("fixture unavailable")
	}
	denied := filepath.Join(root, "denied")
	if e := os.WriteFile(denied, []byte("seat=denied\ntoken=local-only-synthetic-credential-C8\n"), 0600); e != nil {
		t.Fatal("fixture unavailable")
	}
	stale := filepath.Join(root, "stale")
	if e := os.WriteFile(stale, []byte("seat=granted\ntoken=other-local-only-synthetic-credential\n"), 0600); e != nil {
		t.Fatal("fixture unavailable")
	}
	alias := filepath.Join(root, "alias")
	if e := os.Symlink(yes, alias); e != nil {
		t.Fatal("fixture alias unavailable")
	}
	exposed := filepath.Join(root, "exposed")
	if e := os.WriteFile(exposed, []byte(admitted), 0600); e != nil {
		t.Fatal("fixture unavailable")
	}
	if e := os.Chmod(exposed, 0644); e != nil {
		t.Fatal("fixture exposed mode unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	t.Setenv(assemblyConfigEnv, yes)
	if e := checkAssemblyPrivateConfig(ctx); e != nil {
		t.Fatal(e)
	}
	if ops, e := privateAssemblyFactory(ctx); e != nil || ops.Search == nil || ops.Replay == nil {
		t.Fatal("valid selected composition refused", e)
	}
	for _, path := range []string{"", denied, stale, alias, exposed, "relative-config", filepath.Join(root, "missing")} {
		t.Setenv(assemblyConfigEnv, path)
		if ops, e := privateAssemblyFactory(ctx); !errors.Is(e, app.ErrAdmission) || e.Error() != "diagnostic admission refused" || ops.Search != nil || ops.Replay != nil || ops.Probe != nil {
			t.Fatal("invalid private assembly configuration admitted, fallback occurred, or diagnostic changed")
		}
	}
}
