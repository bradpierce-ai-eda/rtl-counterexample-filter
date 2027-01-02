package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

func currentT2Binding() wire.RequestBinding {
	return wire.RequestBinding{
		Identity: core.RequestIdentity{
			RunID: "example_T2", RequestID: "T2_request", CandidateID: "T2_candidate",
			AttemptID:           "82d0b3c5ab20a0317cc1dcaa71619a78643c886ecc05d175d256b5914a7dea64",
			ComparisonHash:      "b2c5ebb94ea8d7a0d9f68ef56a531aef15da1fe0c7460a3c2f4eea4f2e451d1a",
			ReferenceHash:       "d5d02d68f386c3ab230c844f74964cc20dc528af1ff7fe6751d5c517cd768006",
			CandidateHash:       "47698520e3ff225e64af90a7426ce57e9a1d26ec2d27c6e5f1cdc90a00f9e284",
			ReferenceReviewHash: "67b2baa3bfd2be527202fb2eea41c01daefa4d2800443bd03efe937c91826029",
			CandidateReviewHash: "1d3540d418a29710641d0cd3aca9b556b6d316d91f8a90d8eacba5eb42730eee",
		},
		Authority: api.ExactReference, Budget: api.Budget{DeadlineMS: 30000, Depth: 1, Seed: 0},
	}
}

func currentReplayBinding() core.ReplayIdentity {
	const sim = "769cf0d02488f80a765e5f54d28fb61e0c0bc688d65db5a107439bc0db598eec"
	return core.ReplayIdentity{
		CapabilityHash: currentFixtureCapabilityHash,
		Reference:      core.SideExecutionIdentity{ObserverHash: "838bf5a992080fa16f592595c63123c415e797b13ee4ec559acf587b03d44fb8", InvocationID: "example_T2_reference", SimulatorBuild: sim},
		Candidate:      core.SideExecutionIdentity{ObserverHash: "b19ed6fe3c90b43e98374d4996700dc9a5935539cb0258b88c95f6baa19bc145", InvocationID: "example_T2_candidate", SimulatorBuild: sim},
	}
}

const currentFixtureCapabilityHash = "ac16c3e7e68d3aa90f586a9b82dca1dbeda7cb6e1a8d43f1dd8c69a75d6df7c4"

type sqlSynthetic struct {
	v                              *wire.Validator
	request, proposal, observation wire.Record
	binding                        wire.RequestBinding
	search                         wire.ProposalBinding
	replay                         core.ReplayIdentity
}

// All source/observation facts in this fixture are synthetic frozen D0 values.
// Only file/SQLite/ACK/pipe behavior here is actually observed natively.
func loadCurrentSQLSynthetic(t *testing.T) sqlSynthetic {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/examples-v1.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "275ce837193fcee83d9b51c48ddc3f8c6c4f49260cf85e5ffbfb59165a4262f5" {
		t.Fatalf("bad frozen fixture: %v", err)
	}
	v, err := wire.NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	var cat struct {
		Accept []json.RawMessage `json:"structural_accept"`
	}
	if err = json.Unmarshal(raw, &cat); err != nil {
		t.Fatal(err)
	}
	read := func(kind string, n int) wire.Record {
		rec, err := v.Validate(kind, cat.Accept[n])
		if err != nil {
			t.Fatal(err)
		}
		return rec
	}
	b := currentT2Binding()
	return sqlSynthetic{v: v, request: read("request", 0), proposal: read("worker", 16), observation: read("replay_observation", 2), binding: b, replay: currentReplayBinding(),
		search: wire.ProposalBinding{WorkerID: "w1", JobID: "search1", RunID: b.Identity.RunID, AttemptID: b.Identity.AttemptID, ComparisonHash: b.Identity.ComparisonHash,
			SearchBuild: "f191c6da2e2d983ad000ff9fc42aaabf7d4cd77082fb43a1d51f6118239ab60b", ToolRunID: "example_T2_search"}}
}

func registerSQLCurrent(t *testing.T, s *Store) (CurrentAttempt, *wire.PublicationDraft) {
	t.Helper()
	f := loadCurrentSQLSynthetic(t)
	r := Run{ID: f.binding.Identity.RunID, Manifest: digest("diagnostic fixture"), Profile: "diagnostic only", BudgetUS: 1000000}
	o := Offer{Run: r.ID, Request: f.binding.Identity.RequestID, Candidate: f.binding.Identity.CandidateID, ReleaseUS: 10}
	c := NewCurrentAttempt(f.binding, r.BudgetUS-o.ReleaseUS)
	if err := s.RegisterCurrent(context.Background(), r, o, c); err != nil {
		t.Fatal(err)
	}
	// Fixture-domain timing only; actual consumer clock is separately tested.
	draft, err := wire.DraftObservedMismatch(f.v, f.request, f.binding, f.proposal, f.search, f.observation, f.replay, 20, uint64(c.CutoffUS))
	if err != nil {
		t.Fatal(err)
	}
	return c, draft
}

func TestCurrentAtomicRowsAndConflictingBinding(t *testing.T) {
	ctx := context.Background()
	s := start(t, dir(t))
	defer s.Close()
	c, d := registerSQLCurrent(t, s)
	for _, changed := range []func(*CurrentAttempt){
		func(x *CurrentAttempt) { x.ReferenceReview = digest("other review") },
		func(x *CurrentAttempt) { x.Comparison = digest("other comparison") },
		func(x *CurrentAttempt) { x.CutoffUS++ },
	} {
		bad := c
		changed(&bad)
		if _, err := s.CommitCurrentDecision(ctx, bad, d, 30); err == nil {
			t.Fatal("conflicting current provenance accepted")
		}
	}
	if _, err := s.CommitCurrentDecision(ctx, c, d, 19); err == nil {
		t.Fatal("validation before replay accepted")
	}
	if _, err := s.conn.ExecContext(ctx, `CREATE TEMP TRIGGER current_fail BEFORE INSERT ON terminal_intent BEGIN SELECT RAISE(ABORT, 'fixture failure after current evidence provenance'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CommitCurrentDecision(ctx, c, d, 30); err == nil {
		t.Fatal("current SQL commit failure missing")
	}
	for _, table := range []string{"evidence", "current_evidence", "artifacts", "terminal_intent"} {
		var count int
		if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("partial %s=%d err=%v", table, count, err)
		}
	}
	state, err := s.Recover(ctx, c.ID)
	if err != nil || state.Current == nil || *state.Current != c || state.Provenance != nil || state.Evidence != nil || state.Intent != nil {
		t.Fatalf("unexpected rollback state %+v %v", state, err)
	}
	if _, err := s.conn.ExecContext(ctx, "DROP TRIGGER current_fail"); err != nil {
		t.Fatal(err)
	}
	ack, err := s.CommitCurrentDecision(ctx, c, d, 30)
	if err != nil || ack.Existing {
		t.Fatalf("fresh real commit %v %v", ack, err)
	}
	ack, err = s.CommitCurrentDecision(ctx, c, d, 30)
	if err != nil || !ack.Existing {
		t.Fatalf("expected exact existing ACK %v %v", ack, err)
	}
	// No old abandoned or competing identity can rewrite provenance.
	if _, err := s.CommitCurrentDecision(ctx, c, d, 31); err == nil {
		t.Fatal("current validation history changed")
	}
	// Reverse provenance integrity cannot be manufactured by referencing a
	// different attempt, even with a valid existing evidence ID.
	if _, err := s.conn.ExecContext(ctx, "UPDATE current_evidence SET attempt_id=? WHERE attempt_id=?", digest("other attempt"), c.ID); err == nil {
		t.Fatal("foreign attempt provenance accepted")
	}
	t.Log("actual SQLite injected terminal insert failure after current evidence/provenance rolled back all four tables; exact reread Existing, wrong provenance and cross-FK rejected")
}

func TestCurrentCrashInsideAtomicTransaction(t *testing.T) {
	d := dir(t)
	_, dur := killAtBarrier(t, d, "current-at-terminal", true)
	s := start(t, d)
	defer s.Close()
	f := loadCurrentSQLSynthetic(t)
	st, err := s.Recover(context.Background(), f.binding.Identity.AttemptID)
	if err != nil || st.Current == nil || st.Evidence != nil || st.Provenance != nil || st.Intent != nil {
		t.Fatalf("actual rollback after process crash %+v %v", st, err)
	}
	var n int
	if err := s.conn.QueryRowContext(context.Background(), "SELECT count(*) FROM artifacts").Scan(&n); err != nil || n != 0 {
		t.Fatalf("partial artifact rows=%d %v", n, err)
	}
	t.Logf("actual SIGKILL in SQLite BEFORE terminal intent INSERT (after current evidence+provenance), reopened state rolled back all partial rows in %s", dur)
}

func TestPriorUnacceptedDraftV1Refused(t *testing.T) {
	ctx := context.Background()
	d := dir(t)
	// Only for this negative test: reconstruct the exact preserved S1c
	// pre-acceptance DDL by removing the two additive current tables.
	// Independent archived-byte and actual catalog fingerprints pin it.
	old := strings.SplitN(migration, "-- S1e additive draft operational population, caller and phase records.", 2)[0]
	for _, names := range [][2]string{{"CREATE TABLE current_attempt (", "CREATE TABLE artifacts ("}, {"CREATE TABLE current_evidence (", "CREATE TABLE terminal_intent ("}} {
		a, b := strings.Index(old, names[0]), strings.Index(old, names[1])
		if a < 0 || b <= a {
			t.Fatal("cannot reconstruct old diagnostic v1")
		}
		old = old[:a] + old[b:]
	}
	old = strings.Replace(old, "-- Unaccepted draft local operational leaf; no saved validation confers eligibility.", "-- Initial local operational leaf: fixture-scoped rows; no saved validation confers eligibility.", 1)
	const oldHash = "0069a8ad20fac2b052f1e130c32a04758b2286e831a2ca062f629c1bccc4352e"
	if digest(old) != oldHash {
		t.Fatal("not the exact archived pre-acceptance schema")
	}
	db, err := sql.Open("sqlite3", filepath.Join(d, dbName)+"?_foreign_keys=on")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	probe := Store{conn: conn, db: db}
	if err = probe.migrate(ctx, old); err != nil {
		t.Fatal(err)
	}
	fp, err := probe.schemaFingerprint(ctx)
	if err != nil || fp != "82b8fc4e47e8e764ee227f47c17f2377e17782df81726d6b04f4a0369c9dd835" {
		t.Fatalf("unexpected actual old catalog %s %v", fp, err)
	}
	if err = probe.Close(); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(ctx, d); err == nil || !strings.Contains(err.Error(), "migration history mismatch") {
		if s != nil {
			_ = s.Close()
		}
		t.Fatalf("old pre-acceptance schema opened/upgraded: %v", err)
	}
	db, err = sql.Open("sqlite3", filepath.Join(d, dbName))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var hash string
	var n int
	if err = db.QueryRowContext(ctx, "SELECT digest FROM schema_history").Scan(&hash); err != nil || hash != oldHash {
		t.Fatalf("changed history %s %v", hash, err)
	}
	if err = db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name IN ('current_attempt','current_evidence')").Scan(&n); err != nil || n != 0 {
		t.Fatalf("old schema silently changed %d %v", n, err)
	}
	t.Log("actual exact archived S1c pre-acceptance v1 hash/catalog rejected; no schema-table/history change")
}
