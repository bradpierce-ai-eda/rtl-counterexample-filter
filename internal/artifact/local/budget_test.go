//go:build darwin || linux

package local

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func privateBudgetDir(t *testing.T) string {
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
func refForBytes(b []byte) Ref {
	return Ref{SHA256: fmt.Sprintf("%x", sha256.Sum256(b)), Bytes: int64(len(b))}
}

func TestActualAggregateBudgetPublicationCopyAndConcurrentClaims(t *testing.T) {
	ctx := context.Background()
	root := privateBudgetDir(t)
	art, copyDir := filepath.Join(root, "artifacts"), filepath.Join(root, "copies")
	for _, d := range []string{art, copyDir} {
		if err := os.Mkdir(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	b, err := NewBudget(root, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if second, err := NewBudget(root, 1<<20); !errors.Is(err, ErrCapacityHold) {
		if second != nil {
			_ = second.Close()
		}
		t.Fatal("second physical budget owner admitted", err)
	}
	p, err := OpenBudgeted(ctx, art, b)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	data := bytes.Repeat([]byte("A"), 128<<10)
	ref := refForBytes(data)
	if err := p.Publish(ctx, bytes.NewReader(data), ref); err != nil {
		t.Fatal(err)
	}
	before, err := b.Observe(ctx)
	if err != nil || before.Charged < ref.Bytes {
		t.Fatalf("actual inventory %+v %v", before, err)
	}
	// Already-reserved future allocations block a copy even before they are
	// physically present. Two simultaneous owned stage claims don't reset cap.
	ownerCopy := *b
	claim, err := ownerCopy.Reserve(ctx, Allocation{Files: []int64{640 << 10}})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Close(); !errors.Is(err, ErrCapacityHold) {
		t.Fatal("copied owner lost live reservation", err)
	}
	if _, err := p.PrivateCopy(ctx, ref, copyDir); !errors.Is(err, ErrCapacity) {
		t.Fatalf("expected pre-copy refusal: %v", err)
	}
	if es, err := os.ReadDir(copyDir); err != nil || len(es) != 0 {
		t.Fatalf("copy effect before admission %d %v", len(es), err)
	}
	// A copied permit must not be able to release a reservation twice.
	copied := *claim
	if _, err := claim.Finish(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := copied.Finish(ctx); !errors.Is(err, ErrCapacityHold) {
		t.Fatal("copied permit released twice", err)
	}
	if b.reserved != 0 || b.reservedObjects != 0 {
		t.Fatal("reservation accounting corrupted", b.reserved)
	}
	dest, err := p.PrivateCopy(ctx, ref, copyDir)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(actual, data) {
		t.Fatal("copy bytes", err)
	}
	after, err := b.Observe(ctx)
	if err != nil || after.Charged < before.Charged+ref.Bytes {
		t.Fatalf("private copy not charged %+v -> %+v: %v", before, after, err)
	}
	outside := privateBudgetDir(t)
	if _, err := p.PrivateCopy(ctx, ref, outside); !errors.Is(err, ErrCapacityHold) {
		t.Fatal("outside copy admitted", err)
	}
	// No effect for excess declared artifact, even before opening its reader.
	large := bytes.Repeat([]byte("B"), 900<<10)
	tooLarge := refForBytes(large)
	if err := p.Publish(ctx, bytes.NewReader(large), tooLarge); !errors.Is(err, ErrCapacity) {
		t.Fatal("over-cap publish", err)
	}
	if _, err := os.Stat(filepath.Join(art, refPath(tooLarge))); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("over-cap object published", err)
	}
	t.Logf("actual charge initial %d after copy %d (logical %d allocated %d)", before.Charged, after.Charged, after.Logical, after.Allocated)
}

func TestActualSQLiteJournalIsChargedAndScopedPageCap(t *testing.T) {
	ctx := context.Background()
	root := privateBudgetDir(t)
	b, err := NewBudget(root, 2<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	// This SQLite fixture explicitly reserves before opening writer and
	// applies an actual max_page_count. It does not alter production SQL.
	permit, err := b.Reserve(ctx, Allocation{Files: []int64{256 << 10, 256 << 10}})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", filepath.Join(root, "state.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, q := range []string{"PRAGMA page_size=4096", "PRAGMA journal_mode=DELETE", "PRAGMA synchronous=FULL", "CREATE TABLE t(x BLOB NOT NULL)", "INSERT INTO t VALUES(zeroblob(65536))"} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	var maxPages int
	if err := db.QueryRow("PRAGMA max_page_count=64").Scan(&maxPages); err != nil || maxPages != 64 {
		t.Fatalf("page bound %d %v", maxPages, err)
	}
	if _, err := permit.Finish(ctx); err != nil {
		t.Fatal(err)
	}
	before, err := b.Observe(ctx)
	if err != nil {
		t.Fatal(err)
	}
	txPermit, err := b.Reserve(ctx, Allocation{Files: []int64{256 << 10, 320 << 10}})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("UPDATE t SET x=?", bytes.Repeat([]byte{0xaa}, 65536)); err != nil {
		t.Fatal(err)
	}
	journal, err := os.Stat(filepath.Join(root, "state.sqlite-journal"))
	if err != nil || journal.Size() == 0 {
		t.Fatalf("actual journal absent %v", err)
	}
	during, err := b.Observe(ctx)
	if err != nil || during.Charged < before.Charged+journal.Size() {
		t.Fatalf("journal not charged %+v -> %+v %v", before, during, err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := txPermit.Finish(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "state.sqlite-journal")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("journal not reconciled", err)
	}
	// An oversized native SQL write is independently refused by SQLite,
	// not an inference from the inventory or a simulated write.
	tooBig, err := b.Reserve(ctx, Allocation{Files: []int64{256 << 10, 320 << 10}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO t VALUES(zeroblob(1048576))"); err == nil {
		t.Fatal("SQLite exceeded fixture page cap")
	}
	if _, err := tooBig.Finish(ctx); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM t").Scan(&count); err != nil || count != 1 {
		t.Fatalf("failed write altered table %d %v", count, err)
	}
	t.Logf("actual DB charge %d journal %d during %d", before.Charged, journal.Size(), during.Charged)
}

func TestInventoryAliasSparseAndUnresolvedHold(t *testing.T) {
	ctx := context.Background()
	t.Run("lock_preflight", func(t *testing.T) {
		root := privateBudgetDir(t)
		if _, err := NewBudget(root, 1); !errors.Is(err, ErrCapacity) {
			t.Fatal("insufficient lock metadata admitted", err)
		}
		if _, err := os.Stat(filepath.Join(root, "capacity.owner.lock")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("lock created before admission", err)
		}
	})
	t.Run("sparse", func(t *testing.T) {
		root := privateBudgetDir(t)
		f, err := os.Create(filepath.Join(root, "sparse"))
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Truncate(768 << 10); err != nil {
			t.Fatal(err)
		}
		f.Close()
		b, err := NewBudget(root, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		inv, err := b.Observe(ctx)
		if err != nil || inv.Charged < 768<<10 {
			t.Fatalf("sparse not charged %+v %v", inv, err)
		}
		if _, err := b.Reserve(ctx, Allocation{Files: []int64{256 << 10}}); !errors.Is(err, ErrCapacity) {
			t.Fatal("sparse bypass", err)
		}
	})
	for _, name := range []string{"symlink", "hardlink", "unresolved", "actual_breach"} {
		t.Run(name, func(t *testing.T) {
			root := privateBudgetDir(t)
			b, err := NewBudget(root, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			p, err := b.Reserve(ctx, Allocation{Files: []int64{64 << 10}})
			if err != nil {
				t.Fatal(err)
			}
			a := filepath.Join(root, "a")
			switch name {
			case "symlink":
				if err := os.Symlink("/dev/null", a); err != nil {
					t.Fatal(err)
				}
			case "hardlink":
				if err := os.WriteFile(a, []byte("x"), 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Link(a, filepath.Join(root, "b")); err != nil {
					t.Fatal(err)
				}
			case "actual_breach":
				if err := os.WriteFile(a, make([]byte, 2<<20), 0600); err != nil {
					t.Fatal(err)
				}
			case "unresolved":
				p.Hold()
			}
			if _, err := p.Finish(ctx); !errors.Is(err, ErrCapacityHold) {
				t.Fatal("expected unresolved", err)
			}
			if _, err := b.Reserve(ctx, Allocation{Files: []int64{0}}); !errors.Is(err, ErrCapacityHold) {
				t.Fatal("admission resumed", err)
			}
			if err := b.Close(); !errors.Is(err, ErrCapacityHold) {
				t.Fatal("held owner unlocked", err)
			}
			// This fixture has no asynchronous writers or children. Explicitly
			// retire after that independent positive quiescence, not Close.
			if err := b.RetireAfterQuiescence(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
