package sqlite

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	sqlite3 "github.com/mattn/go-sqlite3"
)

// The pinned actual driver must report SQLITE_FULL when its maximum page
// count prevents the new intent write. This is an engine disk-cap injection,
// not a claim about an actual exhausted host volume.
func TestSQLiteFullAndReadOnlyInjection(t *testing.T) {
	ctx := context.Background()
	s := start(t, dir(t))
	defer s.Close()
	e, in := record(t, s, "fault")
	in.Body = "{\"fixture\":\"" + strings.Repeat("a", 256<<10) + "\"}"
	in.DecisionID = digest("rtlfilter.result/1\n" + in.Body)

	var pages, oldMax int64
	if err := s.conn.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pages); err != nil {
		t.Fatal(err)
	}
	if err := s.conn.QueryRowContext(ctx, "PRAGMA max_page_count").Scan(&oldMax); err != nil {
		t.Fatal(err)
	}
	var actualMax int64
	if err := s.conn.QueryRowContext(ctx, fmt.Sprintf("PRAGMA max_page_count=%d", pages)).Scan(&actualMax); err != nil || actualMax != pages {
		t.Fatalf("page count cap not imposed: %d %v", actualMax, err)
	}
	_, err := s.CommitValidatedDecision(ctx, &e, in)
	var sqliteErr sqlite3.Error
	if !errors.As(err, &sqliteErr) || sqliteErr.Code != sqlite3.ErrFull {
		t.Fatalf("expected actual SQLITE_FULL, got %v", err)
	}
	t.Logf("actual SQLITE_FULL at page count=%d, %v", pages, err)
	if err := s.conn.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pages); err != nil {
		t.Fatal(err)
	}
	if err := s.conn.QueryRowContext(ctx, fmt.Sprintf("PRAGMA max_page_count=%d", oldMax)).Scan(&actualMax); err != nil || actualMax != oldMax {
		t.Fatalf("failed to restore engine cap %d %v", actualMax, err)
	}
	checkAbsent := func() {
		t.Helper()
		r, err := s.Recover(ctx, e.Attempt)
		if err != nil || r.Evidence != nil || r.Intent != nil {
			t.Fatalf("failed transaction persisted incomplete decision %+v %v", r, err)
		}
		var count int
		if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM artifacts").Scan(&count); err != nil || count != 0 {
			t.Fatalf("failed transaction has artifacts %d %v", count, err)
		}
	}
	checkAbsent()
	// Actual SQLite readonly response, controlled by query_only on the
	// private test-owned connection rather than machine-dependent file ACLs.
	if _, err := s.conn.ExecContext(ctx, "PRAGMA query_only=ON"); err != nil {
		t.Fatal(err)
	}
	_, err = s.CommitValidatedDecision(ctx, &e, in)
	if !errors.As(err, &sqliteErr) || sqliteErr.Code != sqlite3.ErrReadonly {
		t.Fatalf("expected actual SQLITE_READONLY, got %v", err)
	}
	t.Logf("actual SQLITE_READONLY: %v", err)
	if _, err := s.conn.ExecContext(ctx, "PRAGMA query_only=OFF"); err != nil {
		t.Fatal(err)
	}
	checkAbsent()
	if _, err := s.CommitValidatedDecision(ctx, &e, in); err != nil {
		t.Fatalf("valid retry after fault removal: %v", err)
	}
}
