package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
)

func TestBudgetedStoreTransactionsAndSnapshot(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(dir(t))
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "state")
	if err := os.Mkdir(src, 0700); err != nil {
		t.Fatal(err)
	}
	b, err := local.NewBudget(root, 16<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	s, err := OpenBudgeted(ctx, src, b, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var page, cap, temporary int64
	if err := s.conn.QueryRowContext(ctx, "PRAGMA page_size").Scan(&page); err != nil {
		t.Fatal(err)
	}
	if err := s.conn.QueryRowContext(ctx, "PRAGMA max_page_count").Scan(&cap); err != nil || cap*page != s.maxDBBytes || s.maxDBBytes > 1<<20 {
		t.Fatalf("actual page cap %d * %d: %v", cap, page, err)
	}
	if err := s.conn.QueryRowContext(ctx, "PRAGMA temp_store").Scan(&temporary); err != nil || temporary != 2 {
		t.Fatalf("temp store %d %v", temporary, err)
	}
	e, in, p, orphan := populateBackup(t, s)
	// Existing durable state remains intact under pre-SQL aggregate refusal.
	claim, err := b.Reserve(ctx, local.Allocation{Files: []int64{13 << 20}})
	if err != nil {
		t.Fatal(err)
	}
	old, err := s.Recover(ctx, in.Attempt)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Revoke(ctx, p); !errors.Is(err, local.ErrCapacity) {
		t.Fatal("unbudgeted prepared write", err)
	}
	backup := filepath.Join(root, "backup")
	if err := s.Backup(ctx, backup); !errors.Is(err, local.ErrCapacity) {
		t.Fatal("unbudgeted snapshot", err)
	}
	if _, err := os.Lstat(backup); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("pre-admission snapshot effect", err)
	}
	saved, err := s.Recover(ctx, in.Attempt)
	if err != nil || saved.Intent == nil || old.Intent == nil || *saved.Intent != *old.Intent {
		t.Fatal("changed intent", err)
	}
	if _, err := claim.Finish(ctx); err != nil {
		t.Fatal(err)
	}
	// Actual real store write and verified snapshot under the same guard.
	before, err := b.Observe(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Backup(ctx, backup); err != nil {
		t.Fatal(err)
	}
	checkSnapshot(t, backup, e, in, p, orphan)
	after, err := b.Observe(ctx)
	if err != nil || after.Charged <= before.Charged {
		t.Fatalf("copy uncharged %+v -> %+v %v", before, after, err)
	}
	if err := s.Backup(ctx, filepath.Join(dir(t), "outside")); !errors.Is(err, local.ErrCapacityHold) {
		t.Fatal("outside snapshot", err)
	}
	// Native SQL page cap must refuse actual excess allocation. Test inside
	// rolled-back transaction so no unapproved schema is committed.
	err = s.tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "CREATE TABLE cap_probe(x BLOB)")
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO cap_probe VALUES(zeroblob(2097152))")
		return err
	})
	if err == nil {
		t.Fatal("native page bound bypass")
	}
	var count int
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name='cap_probe'").Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed transaction leaked %d %v", count, err)
	}
	// The pinned driver may return an error to the explicit rollback
	// after SQLITE_FULL auto-rolls back. Never infer a reusable writer
	// from the clean SELECT; hold it if rollback observation was uncertain.
	_, observedErr := b.Observe(ctx)
	if observedErr != nil && !errors.Is(observedErr, local.ErrCapacityHold) {
		t.Fatal(observedErr)
	}
	if observedErr != nil {
		if _, e := b.Reserve(ctx, local.Allocation{Files: []int64{0}}); !errors.Is(e, local.ErrCapacityHold) {
			t.Fatal("unsafe reuse", e)
		}
		t.Log("failed native SQL write retained unresolved capacity owner")
	}
	t.Logf("budgeted SQLite page cap %d bytes; actual physical charge %d before and %d after snapshot", s.maxDBBytes, before.Charged, after.Charged)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, e := os.Stat(filepath.Join(src, "state.sqlite-journal")); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("journal still present after exclusive close", e)
	}
	// This fixture alone owned the closed connection and no child/writer
	// survives. Independent fresh observation under new exclusive store
	// lock, never resetting a held budget or using a stale reservation.
	if observedErr != nil {
		if err := b.RetireAfterQuiescence(); err != nil {
			t.Fatal(err)
		}
	} else if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	newBudget, newErr := local.NewBudget(root, 16<<20)
	if newErr != nil {
		t.Fatal(newErr)
	}
	defer newBudget.Close()
	newStore, err := OpenBudgeted(ctx, src, newBudget, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if err := newStore.Close(); err != nil {
		t.Fatal(err)
	}
}
