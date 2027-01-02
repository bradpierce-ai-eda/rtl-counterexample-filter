package sqlite

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
)

func populateBackup(t *testing.T, s *Store) (Evidence, Intent, Prepared, local.Ref) {
	t.Helper()
	ctx := context.Background()
	filesDir := filepath.Join(s.directory, "artifacts")
	if err := os.Mkdir(filesDir, 0700); err != nil {
		t.Fatal(err)
	}
	var files *local.Publisher
	var err error
	if s.budget != nil {
		files, err = local.OpenBudgeted(ctx, filesDir, s.budget)
	} else {
		files, err = local.Open(filesDir)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer files.Close()
	for _, data := range []string{witnessBytes, replayBytes, "fixture model", "fixture mapping", "orphan"} {
		if err := files.Publish(ctx, bytes.NewBufferString(data), fixtureRef(data)); err != nil {
			t.Fatal(err)
		}
	}
	e, in := record(t, s, "backup")
	e.Witness = storeRef(fixtureRef(witnessBytes))
	e.Replay = storeRef(fixtureRef(replayBytes))
	if _, err := s.CommitValidatedDecision(ctx, &e, in); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordDelivery(ctx, in.Attempt, in.DecisionID, "unknown", ""); err != nil {
		t.Fatal(err)
	}
	p, owner, err := s.Claim(ctx, digest("rtlfilter.prep/1\n{}"), "{}")
	if err != nil || !owner {
		t.Fatalf("claim %v %v", owner, err)
	}
	if err := s.PublishPrepared(ctx, p, storeRef(fixtureRef("fixture model")), storeRef(fixtureRef("fixture mapping"))); err != nil {
		t.Fatal(err)
	}
	p, err = readPrepared(ctx, s.conn, p.Key)
	if err != nil {
		t.Fatal(err)
	}
	return e, in, p, fixtureRef("orphan")
}

func checkSnapshot(t *testing.T, d string, e Evidence, in Intent, p Prepared, orphan local.Ref) {
	t.Helper()
	ctx := context.Background()
	s, err := open(ctx, d, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	state, err := s.Recover(ctx, in.Attempt)
	if err != nil || state.Intent == nil || *state.Intent != in || state.Evidence == nil || *state.Evidence != e ||
		state.Delivery != "unknown" || state.Abandoned {
		t.Fatalf("snapshot identity/delivery mismatch: %+v %v", state, err)
	}
	got, lease, err := s.Acquire(ctx, p.Key)
	if err != nil || got != p {
		t.Fatalf("snapshot generation mismatch: %+v %v", got, err)
	}
	defer lease.Release(ctx)
	f, err := local.OpenExisting(filepath.Join(d, "artifacts"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, a := range []Artifact{e.Witness, e.Replay, p.Model, p.Mapping} {
		if err := f.Verify(ctx, local.Ref{SHA256: a.Digest, Bytes: a.Bytes}); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Verify(ctx, orphan); err == nil {
		t.Fatal("unreferenced file unexpectedly copied")
	}
}

func TestSnapshotBackupRestore(t *testing.T) {
	ctx := context.Background()
	root := dir(t)
	src := filepath.Join(root, "source")
	if err := os.Mkdir(src, 0700); err != nil {
		t.Fatal(err)
	}
	s := start(t, src)
	defer s.Close()
	e, in, p, orphan := populateBackup(t, s)
	backup := filepath.Join(root, "backup")
	_, lease, err := s.Acquire(ctx, p.Key)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Backup(ctx, backup); err == nil {
		t.Fatal("backup admitted with a live lease")
	}
	if err := lease.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Backup(ctx, backup); err != nil {
		t.Fatal(err)
	}
	checkSnapshot(t, backup, e, in, p, orphan)
	if err := s.Backup(ctx, backup); err == nil {
		t.Fatal("backup overwrote existing destination")
	}
	if err := s.Backup(ctx, filepath.Join(src, "nested")); err == nil {
		t.Fatal("nested backup accepted")
	}
	restore := filepath.Join(root, "restore")
	if err := Restore(ctx, backup, restore); err != nil {
		t.Fatal(err)
	}
	checkSnapshot(t, restore, e, in, p, orphan)
	if err := Restore(ctx, backup, restore); err == nil {
		t.Fatal("restore overwrote existing destination")
	}
	// Source backup and restored bytes independently verified. Inode mutation
	// in another directory must not affect backup (separate installed copies).
	ePath := filepath.Join(restore, "artifacts", "sha256", e.Witness.Digest[:2], e.Witness.Digest)
	if err := os.Chmod(ePath, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ePath, bytes.Repeat([]byte{'!'}, int(e.Witness.Bytes)), 0400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ePath, 0400); err != nil {
		t.Fatal(err)
	}
	checkSnapshot(t, backup, e, in, p, orphan)
	bad := filepath.Join(root, "restore-corrupt")
	if err := Restore(ctx, restore, bad); err == nil {
		t.Fatal("corrupt referenced artifact restored")
	}
	if _, err := os.Lstat(bad); !os.IsNotExist(err) {
		t.Fatalf("unverified destination exposed: %v", err)
	}
	// Missing essential bytes are also refused, before exposing destination.
	if err := os.Remove(ePath); err != nil {
		t.Fatal(err)
	}
	if err := Restore(ctx, restore, bad); err == nil {
		t.Fatal("absent referenced artifact restored")
	}
	if _, err := os.Lstat(bad); !os.IsNotExist(err) {
		t.Fatalf("unverified destination exposed: %v", err)
	}
	empty := filepath.Join(root, "empty")
	if err := os.Mkdir(empty, 0700); err != nil {
		t.Fatal(err)
	}
	if err := Restore(ctx, empty, bad); err == nil {
		t.Fatal("absent database bootstrapped as restore")
	}
	if _, err := os.Lstat(filepath.Join(empty, dbName)); !os.IsNotExist(err) {
		t.Fatalf("restore modified missing source database: %v", err)
	}
}

func TestSnapshotNoReplaceAtPublish(t *testing.T) {
	ctx := context.Background()
	root := dir(t)
	s := start(t, dir(t))
	defer s.Close()
	dest := filepath.Join(root, "replacement")
	marker := filepath.Join(dest, "owner-sentinel")
	var barrierErr error
	err := s.backup(ctx, dest, func() {
		// Race after all validation and original absence check, before actual
		// no-replace kernel publication. Preserve competing owner contents.
		if err := os.Mkdir(dest, 0700); err != nil {
			barrierErr = err
			return
		}
		barrierErr = os.WriteFile(marker, []byte("existing"), 0600)
	})
	if barrierErr != nil || err == nil || !strings.Contains(err.Error(), "no replace") {
		t.Fatalf("expected late occupancy refusal %v (barrier=%v)", err, barrierErr)
	}
	got, err := os.ReadFile(marker)
	if err != nil || string(got) != "existing" {
		t.Fatalf("existing destination changed: %q %v", got, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 || entries[0].Name() != "replacement" {
		t.Fatalf("ordinary failure did not clean stage %+v %v", entries, err)
	}
}

func TestSnapshotRealKillBeforePublish(t *testing.T) {
	ctx := context.Background()
	root := dir(t)
	src := filepath.Join(root, "source")
	if err := os.Mkdir(src, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(src, "artifacts"), 0700); err != nil {
		t.Fatal(err)
	}
	_, elapsed := killAtBarrier(t, src, "backup-before-publish", true)
	dest := filepath.Join(root, "backup-crash")
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		t.Fatalf("interrupted backup exposed destination: %v", err)
	}
	stages, err := filepath.Glob(filepath.Join(root, ".snapshot-*"))
	if err != nil || len(stages) != 1 {
		t.Fatalf("expected one owned unpublished orphan stage %v %v", stages, err)
	}
	// Actual source is safe after process kill; retry verified snapshot, not
	// rename a previously unknown orphan stage as though it were published.
	s := start(t, src)
	defer s.Close()
	if err := s.Backup(ctx, dest); err != nil {
		t.Fatal(err)
	}
	snapshot, err := open(ctx, dest, true)
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	state, err := snapshot.Recover(ctx, digest("attemptcrash"))
	if err != nil || state.Evidence == nil || state.Intent == nil || state.Delivery != "" {
		t.Fatalf("retry lost source records: %+v %v", state, err)
	}
	t.Logf("direct child reaped after %s; unpublished orphan remained; fresh bounded retry verified", elapsed)
}
