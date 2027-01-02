package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	sqlite3 "github.com/mattn/go-sqlite3"
)

// These are leaf fixture diagnostics, not a result frame or caller authority.
const fixtureFrame = "diagnostic-only\n"
const witnessBytes = "crash witness fixture"
const replayBytes = "crash replay fixture"

func fixtureRef(data string) local.Ref {
	return local.Ref{SHA256: digest(data), Bytes: int64(len(data))}
}

func storeRef(ref local.Ref) Artifact {
	return Artifact{Digest: ref.SHA256, Bytes: ref.Bytes}
}

// Child sends a barrier over a separate owned FD, then waits for parent kill.
// The timeout prevents an accidentally unattended helper.
func crashBarrier(t *testing.T) {
	t.Helper()
	notifyBarrier(t, 1)
}

func notifyBarrier(t *testing.T, marker byte) {
	t.Helper()
	f := os.NewFile(3, "fault-barrier")
	if f == nil {
		t.Fatal("missing fault barrier")
	}
	if _, err := f.Write([]byte{marker}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(30 * time.Second)
	t.Fatal("parent did not kill at designated barrier")
}

type pauseReader struct{ pause func() }

func (r pauseReader) Read([]byte) (int, error) {
	r.pause()
	return 0, io.ErrUnexpectedEOF
}

// Temp trigger is connection-local and doesn't alter the durable catalog.
// Its blocking callback runs at the real SQL insert within the production
// transaction. The normal Store.CommitValidatedDecision path is unmodified.
func pauseAtInsert(t *testing.T, s *Store, trigger string) {
	t.Helper()
	if err := s.conn.Raw(func(c any) error {
		return c.(*sqlite3.SQLiteConn).RegisterFunc("fixture_pause", func() int {
			crashBarrier(t)
			return 0
		}, false)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.conn.ExecContext(context.Background(), "CREATE TEMP TRIGGER fixture_stop "+trigger+" BEGIN SELECT fixture_pause(); END"); err != nil {
		t.Fatal(err)
	}
}

func TestDurabilityChild(t *testing.T) {
	stage := os.Getenv("RTL_FIXTURE_CRASH_STAGE")
	if stage == "" {
		t.Skip("self-exec fixture only")
	}
	d := os.Getenv("RTL_FIXTURE_CRASH_DIR")
	ctx := context.Background()
	if stage == "migration-uncommitted" {
		// Interrupt the reviewed embedded DDL/history/user_version transaction
		// after all statements and before COMMIT. Use the same transaction
		// helper with exactly the same SQL and history digest as migrate.
		db, err := sql.Open("sqlite3", filepath.Join(d, dbName)+"?_journal_mode=DELETE&_synchronous=FULL")
		if err != nil {
			t.Fatal(err)
		}
		conn, err := db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		s := Store{db: db, conn: conn}
		err = s.tx(ctx, func(tx *sql.Tx) error {
			if err := applyMigration(ctx, tx, migration); err != nil {
				return err
			}
			crashBarrier(t)
			return nil
		})
		t.Fatalf("migration barrier returned: %v", err)
	}
	s, err := Open(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if stage == "migration-committed" {
		crashBarrier(t)
	}
	if stage == "current-at-terminal" {
		current, draft := registerSQLCurrent(t, s)
		pauseAtInsert(t, s, "BEFORE INSERT ON terminal_intent")
		_, err := s.CommitCurrentDecision(ctx, current, draft, 30)
		t.Fatalf("expected current terminal insert pause: %v", err)
	}
	e, in := record(t, s, "crash")
	e.Witness = storeRef(fixtureRef(witnessBytes))
	e.Replay = storeRef(fixtureRef(replayBytes))
	files, err := local.Open(filepath.Join(d, "artifacts"))
	if err != nil {
		t.Fatal(err)
	}
	defer files.Close()
	if stage == "cache-file-before-metadata" || stage == "cache-metadata-before-notify" {
		p, owner, err := s.Claim(ctx, digest("rtlfilter.prep/1\n{}"), "{}")
		if err != nil || !owner {
			t.Fatalf("fixture claim %v %v", owner, err)
		}
		for _, data := range []string{"model fixture", "mapping fixture"} {
			if err := files.Publish(ctx, bytes.NewBufferString(data), fixtureRef(data)); err != nil {
				t.Fatal(err)
			}
		}
		if stage == "cache-metadata-before-notify" {
			if err := s.PublishPrepared(ctx, p, storeRef(fixtureRef("model fixture")), storeRef(fixtureRef("mapping fixture"))); err != nil {
				t.Fatal(err)
			}
		}
		crashBarrier(t)
	}
	if stage == "during-file-stage" {
		err := files.Publish(ctx, pauseReader{func() { crashBarrier(t) }}, fixtureRef(witnessBytes))
		t.Fatalf("file stage barrier returned: %v", err)
	}
	for _, data := range []string{witnessBytes, replayBytes} {
		if err := files.Publish(ctx, bytes.NewBufferString(data), fixtureRef(data)); err != nil {
			t.Fatal(err)
		}
	}
	switch stage {
	case "file-final":
		crashBarrier(t)
	case "before-evidence":
		pauseAtInsert(t, s, "BEFORE INSERT ON evidence")
	case "between-inserts":
		pauseAtInsert(t, s, "BEFORE INSERT ON terminal_intent")
	case "before-commit":
		pauseAtInsert(t, s, "AFTER INSERT ON terminal_intent")
	}
	ack, err := s.CommitValidatedDecision(ctx, &e, in)
	if err != nil || ack.Existing {
		t.Fatalf("fresh commit %v %v", ack, err)
	}
	switch stage {
	case "backup-before-publish":
		dest := filepath.Join(filepath.Dir(d), "backup-crash")
		err := s.backup(ctx, dest, func() { crashBarrier(t) })
		t.Fatalf("snapshot barrier returned: %v", err)
	case "commit-before-external-ack":
		// No actual external ACK goes to the independent fixture receiver.
		crashBarrier(t)
	case "ack-before-output":
		// Independent fixture receives a separate success marker after the
		// actual fresh ACK return, but before output. Not caller eligibility.
		notifyBarrier(t, 2)
	case "partial":
		if _, err := os.Stdout.WriteString(fixtureFrame[:1]); err != nil {
			t.Fatal(err)
		}
	case "complete-before-record", "complete-recorded":
		if _, err := os.Stdout.WriteString(fixtureFrame); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatal("unknown or prematurely returned barrier")
	}
	if stage == "complete-recorded" {
		if err := s.RecordDelivery(ctx, in.Attempt, in.DecisionID, "complete", digest(fixtureFrame)); err != nil {
			t.Fatal(err)
		}
	}
	crashBarrier(t)
}

func killAtBarrier(t *testing.T, d, stage string, owner bool) (string, time.Duration) {
	t.Helper()
	rd, wr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer rd.Close()
	defer wr.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDurabilityChild$")
	cmd.Env = append(os.Environ(), "RTL_FIXTURE_CRASH_STAGE="+stage, "RTL_FIXTURE_CRASH_DIR="+d)
	cmd.ExtraFiles = []*os.File{wr}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	started := time.Now()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	wr.Close()
	waited := false
	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	hit := make(chan error, 1)
	go func() {
		var b [1]byte
		_, err := io.ReadFull(rd, b[:])
		want := byte(1)
		if stage == "ack-before-output" {
			want = 2
		}
		if err == nil && b[0] != want {
			err = fmt.Errorf("unexpected barrier byte %d; want %d", b[0], want)
		}
		hit <- err
	}()
	select {
	case err := <-hit:
		if err != nil {
			_ = cmd.Wait()
			waited = true
			t.Fatalf("no barrier: %v; stderr=%q stdout=%q", err, stderr.String(), stdout.String())
		}
	case <-ctx.Done():
		t.Fatal("fixture barrier timeout")
	}
	if owner {
		if other, err := Open(ctx, d); err == nil {
			other.Close()
			t.Fatal("second coordinator opened while child owned state")
		}
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	err = cmd.Wait()
	waited = true
	status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus)
	if err == nil || ctx.Err() != nil || !ok || !status.Signaled() || status.Signal() != syscall.SIGKILL {
		t.Fatalf("expected direct owned-process SIGKILL/reap, got %v status=%v context=%v", err, status, ctx.Err())
	}
	return stdout.String(), time.Since(started)
}

func TestRealCrashDecisionBoundaries(t *testing.T) {
	ctx := context.Background()
	// Independent oracle: explicit expected files/records/bytes, not derived
	// from Store.CommitValidatedDecision or the observed successful branch.
	cases := []struct {
		stage       string
		files, rows bool
		output      string
		delivery    string
	}{
		{"during-file-stage", false, false, "", ""},
		{"file-final", true, false, "", ""},
		{"before-evidence", true, false, "", ""},
		{"between-inserts", true, false, "", ""},
		{"before-commit", true, false, "", ""},
		{"commit-before-external-ack", true, true, "", ""},
		{"ack-before-output", true, true, "", ""},
		{"partial", true, true, "d", ""},
		{"complete-before-record", true, true, fixtureFrame, ""},
		{"complete-recorded", true, true, fixtureFrame, "complete"},
	}
	for _, tc := range cases {
		t.Run(tc.stage, func(t *testing.T) {
			d := dir(t)
			ad := filepath.Join(d, "artifacts")
			if err := os.Mkdir(ad, 0700); err != nil {
				t.Fatal(err)
			}
			output, elapsed := killAtBarrier(t, d, tc.stage, true)
			if output != tc.output {
				t.Fatalf("observed fixture handoff %q, want %q", output, tc.output)
			}
			s := start(t, d)
			defer s.Close()
			state, err := s.Recover(ctx, digest("attemptcrash"))
			if err != nil {
				t.Fatal(err)
			}
			if (state.Evidence != nil) != tc.rows || (state.Intent != nil) != tc.rows || state.Delivery != tc.delivery || state.Abandoned {
				t.Fatalf("actual recovery %+v, expected rows=%t delivery=%q", state, tc.rows, tc.delivery)
			}
			var count int
			if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM artifacts").Scan(&count); err != nil {
				t.Fatal(err)
			}
			expected := 0
			if tc.rows {
				expected = 2
				if state.Evidence.ID != digest("evidencecrash") || state.Evidence.Witness != storeRef(fixtureRef(witnessBytes)) ||
					state.Evidence.Replay != storeRef(fixtureRef(replayBytes)) || state.Intent.DecisionID != digest("rtlfilter.result/1\n{\"fixture\":\"crash\"}") ||
					state.Intent.CutoffUS != 1000 || state.Evidence.ValidatedUS != 20 {
					t.Fatalf("recovered identity/timing changed: %+v %+v", *state.Evidence, *state.Intent)
				}
				ack, err := s.CommitValidatedDecision(ctx, state.Evidence, *state.Intent)
				if err != nil || !ack.Existing {
					t.Fatalf("recovery must observe existing decision, not fresh ACK: %v %v", ack, err)
				}
				bad := *state.Intent
				bad.Body = "{}"
				bad.DecisionID = digest("rtlfilter.result/1\n{}")
				if _, err := s.CommitValidatedDecision(ctx, state.Evidence, bad); err == nil {
					t.Fatal("conflicting decision allowed after interruption")
				}
			}
			if count != expected {
				t.Fatalf("artifact metadata count %d want %d", count, expected)
			}
			f, err := local.Open(ad)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			for _, data := range []string{witnessBytes, replayBytes} {
				err := f.Verify(ctx, fixtureRef(data))
				if (err == nil) != tc.files {
					t.Fatalf("verified file observation %v want present=%t", err, tc.files)
				}
			}
			t.Logf("direct child reaped after %s, durable rows=%t, verified files=%t, fixture handoff bytes=%d, delivery=%q", elapsed, tc.rows, tc.files, len(output), tc.delivery)
		})
	}
}

func TestRealCrashMigrationBoundaries(t *testing.T) {
	ctx := context.Background()
	for _, stage := range []string{"migration-uncommitted", "migration-committed"} {
		t.Run(stage, func(t *testing.T) {
			d := dir(t)
			_, elapsed := killAtBarrier(t, d, stage, stage == "migration-committed")
			db, err := sql.Open("sqlite3", filepath.Join(d, dbName))
			if err != nil {
				t.Fatal(err)
			}
			var version, tables int
			if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'").Scan(&tables); err != nil {
				t.Fatal(err)
			}
			expect := 0
			if stage == "migration-committed" {
				expect = 1
			}
			if version != expect || (tables > 0) != (expect == 1) {
				t.Fatalf("version=%d tables=%d, want coherent version %d", version, tables, expect)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			s := start(t, d)
			defer s.Close()
			if err := s.verifyHistory(ctx); err != nil {
				t.Fatal(err)
			}
			t.Logf("direct child reaped after %s, before restart version=%d tables=%d; exact v1 after restart", elapsed, version, tables)
		})
	}
}

func TestEvidenceOnlyHistoryRefusesNewTerminal(t *testing.T) {
	ctx := context.Background()
	s := start(t, dir(t))
	defer s.Close()
	e, in := record(t, s, "legacy")
	// Retained evidence-only old-history oracle; current fused transaction
	// cannot produce this state normally.
	if err := s.tx(ctx, func(tx *sql.Tx) error {
		if err := insertArtifact(ctx, tx, e.Witness, 1<<20); err != nil {
			return err
		}
		if err := insertArtifact(ctx, tx, e.Replay, 1<<20); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO evidence VALUES(?,?,?,?,?,?,?)", e.ID, e.Attempt, e.Comparison, e.Capability, e.Witness.Digest, e.Replay.Digest, e.ValidatedUS)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	state, err := s.Recover(ctx, e.Attempt)
	if err != nil || state.Evidence == nil || *state.Evidence != e || state.Intent != nil {
		t.Fatalf("legacy evidence-only recovery %+v %v", state, err)
	}
	if _, err := s.CommitValidatedDecision(ctx, &e, in); err == nil {
		t.Fatal("legacy evidence-only history interpreted as current publishable ACK")
	}
	state, err = s.Recover(ctx, e.Attempt)
	if err != nil || state.Evidence == nil || *state.Evidence != e || state.Intent != nil {
		t.Fatal("legacy evidence-only state overwritten")
	}
}
