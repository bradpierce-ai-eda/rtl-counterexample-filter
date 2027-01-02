package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func dir(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	if err := os.Chmod(d, 0700); err != nil {
		t.Fatal(err)
	}
	return d
}

func start(t *testing.T, d string) *Store {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s, err := Open(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("actual linked/settings: %+v", s.Settings())
	return s
}

func record(t *testing.T, s *Store, tag string) (Evidence, Intent) {
	t.Helper()
	ctx := context.Background()
	aid := digest("attempt" + tag)
	r := Run{ID: "run", Manifest: digest("manifest"), Profile: "diagnostic", BudgetUS: 100000}
	o := Offer{Run: r.ID, Request: "request" + tag, Candidate: "candidate" + tag, ReleaseUS: 0}
	a := Attempt{ID: aid, Run: r.ID, Request: o.Request, Candidate: o.Candidate, Comparison: digest("comparison" + tag)}
	if err := s.RegisterFixture(ctx, r, o, a); err != nil {
		t.Fatal(err)
	}
	e := Evidence{ID: digest("evidence" + tag), Attempt: a.ID, Comparison: a.Comparison, Capability: digest("capability"),
		Witness: Artifact{Digest: digest("fixture-witness" + tag), Bytes: 8},
		Replay:  Artifact{Digest: digest("fixture-replay" + tag), Bytes: 9}, ValidatedUS: 20}
	in := Intent{Attempt: a.ID, Body: "{\"fixture\":\"" + tag + "\"}", Status: "MISMATCH_CONFIRMED", EvidenceID: e.ID, CutoffUS: 1000}
	in.DecisionID = digest("rtlfilter.result/1\n" + in.Body)
	return e, in
}

func TestCommitRollbackRecovery(t *testing.T) {
	ctx := context.Background()
	d := dir(t)
	s := start(t, d)
	defer s.Close()
	e, in := record(t, s, "a")
	// Force SQL CHECK failure *after* the evidence and both artifact refs insert.
	bad := in
	bad.Reason = "not permitted for mismatch"
	if _, err := s.CommitValidatedDecision(ctx, &e, bad); err == nil {
		t.Fatal("bad commit succeeded")
	}
	var n int
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM artifacts").Scan(&n); err != nil || n != 0 {
		t.Fatalf("partial artifact rows=%d: %v", n, err)
	}
	r, err := s.Recover(ctx, in.Attempt)
	if err != nil || r.Evidence != nil || r.Intent != nil {
		t.Fatalf("partial decision: %+v %v", r, err)
	}
	ack, err := s.CommitValidatedDecision(ctx, &e, in)
	if err != nil || ack.Existing {
		t.Fatalf("fresh commit: %+v %v", ack, err)
	}
	ack, err = s.CommitValidatedDecision(ctx, &e, in)
	if err != nil || !ack.Existing {
		t.Fatalf("idempotent readback: %+v %v", ack, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = start(t, d)
	defer s.Close()
	r, err = s.Recover(ctx, in.Attempt)
	if err != nil || r.Evidence == nil || *r.Evidence != e || r.Intent == nil || *r.Intent != in || r.Delivery != "" {
		t.Fatalf("recovery: %+v / %v", r, err)
	}
	bad = in
	bad.Body = "{\"fixture\":\"other\"}"
	bad.DecisionID = digest("rtlfilter.result/1\n" + bad.Body)
	if _, err := s.CommitValidatedDecision(ctx, &e, bad); err == nil {
		t.Fatal("changed body accepted")
	}
	r, err = s.Recover(ctx, in.Attempt)
	if err != nil || r.Intent == nil || *r.Intent != in {
		t.Fatal("conflict mutated durable intent")
	}
	// Second worker offer and distinct attempt may share artifact bytes but not verdict.
	e2, in2 := record(t, s, "b")
	e2.Witness = e.Witness
	if _, err := s.CommitValidatedDecision(ctx, &e2, in2); err != nil {
		t.Fatal(err)
	}
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM terminal_intent").Scan(&n); err != nil || n != 2 {
		t.Fatalf("want 2 intents, got %d: %v", n, err)
	}
	// Cross-attempt comparison binding is enforced by compound FK.
	e3, in3 := record(t, s, "c")
	e3.Comparison = e.Comparison
	if _, err := s.CommitValidatedDecision(ctx, &e3, in3); err == nil {
		t.Fatal("wrong comparison accepted")
	}
}

func TestOwnershipVersionsAndMigrationFault(t *testing.T) {
	ctx := context.Background()
	d := dir(t)
	s := start(t, d)
	defer s.Close()
	if _, err := Open(ctx, d); err == nil {
		t.Fatal("second owner accepted")
	}
	if _, err := s.conn.ExecContext(ctx, "PRAGMA user_version=99"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(ctx, d); err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("future version result %v", err)
	}
	// Actual driver on an isolated fresh fixture: fail trailing SQL after
	// otherwise successful schema DDL, and verify rollback before normal bootstrap.
	d2 := dir(t)
	db, err := sql.Open("sqlite3", filepath.Join(d2, dbName))
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	probe := Store{conn: conn, db: db}
	if err := probe.migrate(ctx, migration+"\nTHIS IS INVALID SQL;"); err == nil {
		t.Fatal("migration fault ignored")
	}
	var tables, version int
	if err := conn.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'").Scan(&tables); err != nil || tables != 0 {
		t.Fatalf("partial migration tables %d %v", tables, err)
	}
	if err := conn.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != 0 {
		t.Fatalf("partial migration version %d %v", version, err)
	}
	if err := probe.Close(); err != nil {
		t.Fatal(err)
	}
	probe2 := start(t, d2)
	defer probe2.Close()
}

func TestPreparedGenerationAndLeases(t *testing.T) {
	ctx := context.Background()
	d := dir(t)
	s := start(t, d)
	defer s.Close()
	descriptor := "{\"fixture\":1}"
	key := digest("rtlfilter.prep/1\n" + descriptor)
	p, owner, err := s.Claim(ctx, key, descriptor)
	if err != nil || !owner || p.Generation != 1 {
		t.Fatalf("claim %+v %t %v", p, owner, err)
	}
	p2, owner, err := s.Claim(ctx, key, descriptor)
	if err != nil || owner || p2 != p {
		t.Fatalf("second claim %+v %t %v", p2, owner, err)
	}
	if _, _, err := s.Acquire(ctx, key); err == nil {
		t.Fatal("building entry read as ready")
	}
	if err := s.Revoke(ctx, p); err != nil {
		t.Fatal(err)
	}
	m := Artifact{Digest: digest("model"), Bytes: 5}
	a := Artifact{Digest: digest("mapping"), Bytes: 7}
	if err := s.PublishPrepared(ctx, p, m, a); err == nil {
		t.Fatal("revoked producer published")
	}
	p2, owner, err = s.Claim(ctx, key, descriptor)
	if err != nil || !owner || p2.Generation != 2 {
		t.Fatalf("replacement %+v %t %v", p2, owner, err)
	}
	if err := s.PublishPrepared(ctx, p, m, a); err == nil {
		t.Fatal("stale producer overwrote newer")
	}
	if err := s.PublishPrepared(ctx, p2, m, a); err != nil {
		t.Fatal(err)
	}
	ready, l1, err := s.Acquire(ctx, key)
	if err != nil || ready.Model != m || ready.Mapping != a {
		t.Fatalf("ready %+v %v", ready, err)
	}
	_, l2, err := s.Acquire(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.EvictMetadata(ctx, ready); err == nil {
		t.Fatal("evicted with readers")
	}
	copyLease := *l1
	if err := copyLease.Release(ctx); err == nil {
		t.Fatal("copied lease released")
	}
	if err := s.Close(); err == nil {
		t.Fatal("closed with active readers")
	}
	if err := l1.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EvictMetadata(ctx, ready); err == nil {
		t.Fatal("evicted with second reader")
	}
	if err := l2.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EvictMetadata(ctx, ready); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Acquire(ctx, key); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("eviction lookup %v", err)
	}
	s.Close()
	s = start(t, d)
	defer s.Close()
	p3, owner, err := s.Claim(ctx, key, descriptor)
	if err != nil || !owner || p3.Generation != 3 {
		t.Fatalf("generation reused on restart %+v %t %v", p3, owner, err)
	}
}

func TestCancelledAndCorrupt(t *testing.T) {
	d := dir(t)
	s := start(t, d)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := s.Claim(ctx, digest("rtlfilter.prep/1\n{}"), "{}"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled claim: %v", err)
	}
	s.Close()
	if err := os.WriteFile(filepath.Join(d, dbName), []byte("this is not sqlite"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(context.Background(), d); err == nil {
		t.Fatal("corrupt DB accepted")
	}
}

func TestRealBusyAndDeliveryState(t *testing.T) {
	ctx := context.Background()
	d := dir(t)
	s := start(t, d)
	defer s.Close()
	e1, in1 := record(t, s, "delivery")
	// Test-only external writer bypasses application ownership: impose an actual
	// SQLite writer lock, then require a bounded explicit failure.
	other, err := sql.Open("sqlite3", filepath.Join(d, dbName)+"?_txlock=immediate")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	tx, err := other.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	started := time.Now()
	short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	_, err = s.CommitValidatedDecision(short, &e1, in1)
	cancel()
	if err == nil || time.Since(started) > time.Second {
		t.Fatalf("busy result after %s: %v", time.Since(started), err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	state, err := s.Recover(ctx, in1.Attempt)
	if err != nil || state.Intent != nil || state.Evidence != nil {
		t.Fatalf("busy created rows: %+v %v", state, err)
	}
	if _, err := s.CommitValidatedDecision(ctx, &e1, in1); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordDelivery(ctx, in1.Attempt, in1.DecisionID, "unknown", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.Abandon(ctx, in1.Attempt, in1.DecisionID); err == nil {
		t.Fatal("unknown possible delivery abandoned")
	}
	if err := s.RecordDelivery(ctx, in1.Attempt, in1.DecisionID, "complete", digest("frame")); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordDelivery(ctx, in1.Attempt, in1.DecisionID, "failed", ""); err == nil {
		t.Fatal("known delivery changed")
	}
	state, err = s.Recover(ctx, in1.Attempt)
	if err != nil || state.Delivery != "complete" || state.Abandoned {
		t.Fatalf("unexpected delivery state %+v %v", state, err)
	}
	e2, in2 := record(t, s, "abandon")
	if _, err := s.CommitValidatedDecision(ctx, &e2, in2); err != nil {
		t.Fatal(err)
	}
	if err := s.Abandon(ctx, in2.Attempt, in2.DecisionID); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordDelivery(ctx, in2.Attempt, in2.DecisionID, "complete", digest("late")); err == nil {
		t.Fatal("abandoned intent delivered")
	}
	if _, err := s.CommitValidatedDecision(ctx, &e2, in2); err == nil {
		t.Fatal("abandoned intent reauthorized")
	}
	state, err = s.Recover(ctx, in2.Attempt)
	if err != nil || !state.Abandoned || state.Intent == nil || *state.Intent != in2 {
		t.Fatalf("abandoned identity changed %+v %v", state, err)
	}
}

func TestCatalogDriftRefused(t *testing.T) {
	ctx := context.Background()
	d := dir(t)
	s := start(t, d)
	if _, err := s.conn.ExecContext(ctx, "DROP INDEX prepared_state"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if reopened, err := Open(ctx, d); err == nil {
		reopened.Close()
		t.Fatal("schema drift accepted despite saved migration history")
	} else if !strings.Contains(err.Error(), "schema fingerprint") {
		t.Fatalf("unexpected error %v", err)
	}
}
