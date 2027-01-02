// Package sqlite implements the coordinator-owned local operational record leaf.
// It records supplied evidence and intent, not verdict authority or legal replay.
package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	_ "github.com/mattn/go-sqlite3"
)

//go:embed v1.sql
var migration string

const dbName = "state.sqlite"

// Catalog fingerprint of v1.sql applied with pinned bundled SQLite 3.50.4.
const expectedSchemaFingerprint = "8d15efe7ee918bce1f5969137ecdcbaaa1f6d54eaeb0c7eb03ff09499240a47d"
const linkedVersion = "3.50.4"
const linkedSource = "2025-07-30 19:33:53 4d8adfb30e03f9cf27f800a2c1ba3c48fb4ca1b08b0f5ed59a4d5ecbf45e20a3"

type Settings struct {
	Version, SourceID, Journal                            string
	ForeignKeys, Synchronous, BusyMS, CacheSize, FullSync int
}

// Store owns one native lock and one configured connection until Close.
// SQL, SQLite version and driver-specific settings never escape as control policy.
type Store struct {
	directory      string
	db             *sql.DB
	conn           *sql.Conn
	lock           *os.File
	gate           chan struct{}
	settings       Settings
	leases         map[leaseKey]int
	activeLeases   map[*Lease]struct{}
	sharedAttached bool // one in-flight scheduler per exclusive state owner
	// Production caps; isolated tests may exercise the same transaction
	// boundary with a smaller fixture cap without allocating hundreds of MiB.
	preparedEntries int
	preparedBytes   int64
	budget          *local.Budget // explicit shared physical owner in bounded composition
	maxDBBytes      int64
}

func Open(ctx context.Context, dir string) (*Store, error) {
	return open(ctx, dir, false)
}

func open(ctx context.Context, dir string, existingOnly bool) (*Store, error) {
	return openWithLimit(ctx, dir, existingOnly, 0)
}

// OpenBudgeted adds real SQLite page admission to the shared physical storage
// owner. The cap is an explicit trusted configuration, not a request field.
// The retained Open entry is for the isolated earlier fixture boundaries.
func OpenBudgeted(ctx context.Context, dir string, budget *local.Budget, maxDBBytes int64) (*Store, error) {
	if budget == nil || !budget.Covered(dir) || maxDBBytes < 64<<10 || maxDBBytes > local.TotalSoftLimit/4 {
		return nil, local.ErrCapacityHold
	}
	permit, err := budget.Reserve(ctx, databaseAllocation(maxDBBytes))
	if err != nil {
		return nil, err
	}
	s, err := openWithLimit(ctx, dir, false, maxDBBytes)
	if err != nil {
		// Open may have reached SQLite or native cleanup before denial; do
		// not automatically grant another writer after unresolved failure.
		permit.Hold()
		return nil, err
	}
	if err := finishStoragePermit(permit); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	s.budget = budget
	return s, nil
}

func databaseAllocation(maxBytes int64) local.Allocation {
	// Conservative full growth + oversized rollback-journal envelope and
	// lock/auxiliary object allowances. Actual physical bytes are observed
	// after each operation; this is not a kernel-enforced filesystem quota.
	return local.Allocation{Files: []int64{maxBytes, 2 * maxBytes, 0}}
}

func finishStoragePermit(p *local.Permit) error {
	c, done := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer done()
	_, err := p.Finish(c)
	return err
}

func openWithLimit(ctx context.Context, dir string, existingOnly bool, maxDBBytes int64) (*Store, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("state directory must be private")
	}
	lock, err := os.OpenFile(filepath.Join(dir, "owner.lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	if info, err := lock.Stat(); err != nil || !info.Mode().IsRegular() {
		_ = lock.Close()
		return nil, errors.New("invalid state lock")
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = lock.Close()
		return nil, fmt.Errorf("state owner lock: %w", err)
	}
	absoluteDir, err := filepath.Abs(dir)
	if err != nil {
		_ = lock.Close()
		return nil, err
	}
	s := &Store{directory: absoluteDir, lock: lock, gate: make(chan struct{}, 1), leases: make(map[leaseKey]int), activeLeases: make(map[*Lease]struct{}),
		preparedEntries: preparedMaxEntries, preparedBytes: preparedMaxBytes}
	ok := false
	defer func() {
		if !ok {
			_ = s.Close()
		}
	}()
	path := filepath.Join(dir, dbName)
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() || (existingOnly && info.Size() == 0) {
			return nil, errors.New("invalid database file")
		}
	} else if existingOnly || !os.IsNotExist(err) {
		return nil, err
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := url.URL{Scheme: "file", Path: absolute, RawQuery: "_foreign_keys=on&_synchronous=FULL&_busy_timeout=100&_cache_size=-8192&_txlock=immediate"}
	s.db, err = sql.Open("sqlite3", dsn.String())
	if err != nil {
		return nil, err
	}
	s.db.SetMaxOpenConns(1)
	s.db.SetMaxIdleConns(1)
	s.conn, err = s.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	if maxDBBytes != 0 {
		var pageSize, actual, used, temp int64
		if err = s.conn.QueryRowContext(ctx, "PRAGMA page_size").Scan(&pageSize); err != nil || pageSize < 512 || pageSize > 65536 {
			return nil, errors.Join(err, local.ErrCapacityHold)
		}
		maxPages := maxDBBytes / pageSize
		if err = s.conn.QueryRowContext(ctx, fmt.Sprintf("PRAGMA max_page_count=%d", maxPages)).Scan(&actual); err != nil || actual != maxPages {
			return nil, errors.Join(err, local.ErrCapacityHold)
		}
		if err = s.conn.QueryRowContext(ctx, "PRAGMA page_count").Scan(&used); err != nil || used > maxPages {
			return nil, errors.Join(err, local.ErrCapacityHold)
		}
		if _, err = s.conn.ExecContext(ctx, "PRAGMA temp_store=MEMORY"); err != nil {
			return nil, err
		}
		if err = s.conn.QueryRowContext(ctx, "PRAGMA temp_store").Scan(&temp); err != nil || temp != 2 {
			return nil, errors.Join(err, local.ErrCapacityHold)
		}
		s.maxDBBytes = maxPages * pageSize
	}
	if err = s.setup(ctx, existingOnly); err != nil {
		return nil, err
	}
	// Sync the trusted state directory after database/bootstrap creation.
	d, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := errors.Join(d.Sync(), d.Close()); err != nil {
		return nil, err
	}
	ok = true
	return s, nil
}

// Close is called after all operations quiesce, never concurrently with them.
func (s *Store) Close() error {
	if len(s.activeLeases) != 0 {
		return errors.New("state owner still has reader leases")
	}
	var errs []error
	if s.conn != nil {
		errs = append(errs, s.conn.Close())
		s.conn = nil
	}
	if s.db != nil {
		errs = append(errs, s.db.Close())
		s.db = nil
	}
	if s.lock != nil {
		errs = append(errs, syscall.Flock(int(s.lock.Fd()), syscall.LOCK_UN), s.lock.Close())
		s.lock = nil
	}
	return errors.Join(errs...)
}

func (s *Store) Settings() Settings { return s.settings }

func (s *Store) enter(ctx context.Context) (func(), error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case s.gate <- struct{}{}:
		if s.conn == nil {
			<-s.gate
			return nil, errors.New("store is closed")
		}
		if err := ctx.Err(); err != nil {
			<-s.gate
			return nil, err
		}
		ms := 100
		if deadline, ok := ctx.Deadline(); ok {
			remaining := int(time.Until(deadline) / time.Millisecond)
			if remaining < 0 {
				remaining = 0
			}
			if remaining < ms {
				ms = remaining
			}
		}
		if _, err := s.conn.ExecContext(ctx, fmt.Sprintf("PRAGMA busy_timeout=%d", ms)); err != nil {
			<-s.gate
			return nil, err
		}
		return func() { <-s.gate }, nil
	}
}

func digest(b string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(b))) }

func (s *Store) setup(ctx context.Context, existingOnly bool) error {
	var version, tables int
	if err := s.conn.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	switch version {
	case 0:
		if existingOnly {
			return errors.New("snapshot has no supported schema")
		}
		if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'").Scan(&tables); err != nil {
			return err
		}
		if tables != 0 {
			return errors.New("nonempty unversioned schema")
		}
	case 1:
		if err := s.verifyHistory(ctx); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported schema version %d", version)
	}
	st := &s.settings
	if err := s.conn.QueryRowContext(ctx, "SELECT sqlite_version(), sqlite_source_id()").Scan(&st.Version, &st.SourceID); err != nil {
		return err
	}
	if st.Version != linkedVersion || st.SourceID != linkedSource {
		return fmt.Errorf("unexpected linked SQLite version/source: %s %s", st.Version, st.SourceID)
	}
	if err := s.conn.QueryRowContext(ctx, "PRAGMA journal_mode=DELETE").Scan(&st.Journal); err != nil {
		return err
	}
	if runtime.GOOS == "darwin" {
		if _, err := s.conn.ExecContext(ctx, "PRAGMA fullfsync=ON"); err != nil {
			return err
		}
	}
	for _, check := range []struct {
		sql string
		dst *int
	}{
		{"PRAGMA foreign_keys", &st.ForeignKeys}, {"PRAGMA synchronous", &st.Synchronous},
		{"PRAGMA busy_timeout", &st.BusyMS}, {"PRAGMA cache_size", &st.CacheSize},
		{"PRAGMA fullfsync", &st.FullSync},
	} {
		if err := s.conn.QueryRowContext(ctx, check.sql).Scan(check.dst); err != nil {
			return err
		}
	}
	if strings.ToLower(st.Journal) != "delete" || st.ForeignKeys != 1 || st.Synchronous != 2 ||
		st.BusyMS != 100 || st.CacheSize != -8192 || (runtime.GOOS == "darwin" && st.FullSync != 1) {
		return fmt.Errorf("unexpected SQLite settings %+v", *st)
	}
	if version == 0 {
		if err := s.migrate(ctx, migration); err != nil {
			return err
		}
		if err := s.verifyHistory(ctx); err != nil {
			return err
		}
	}
	if err := s.checkIntegrity(ctx); err != nil {
		return err
	}
	if err := s.checkCurrentHistory(ctx); err != nil {
		return err
	}
	return checkPreparedBound(ctx, s.conn, s.preparedEntries, s.preparedBytes)
}

func (s *Store) verifyHistory(ctx context.Context) error {
	var version, count int
	var got string
	if err := s.conn.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version != 1 {
		return errors.New("migration version mismatch")
	}
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*), coalesce(max(digest),'') FROM schema_history").Scan(&count, &got); err != nil {
		return err
	}
	if count != 1 || got != digest(migration) {
		return errors.New("migration history mismatch")
	}
	fp, err := s.schemaFingerprint(ctx)
	if err != nil {
		return err
	}
	if fp != expectedSchemaFingerprint {
		return fmt.Errorf("unrecognized schema fingerprint %s", fp)
	}
	return nil
}

// Fingerprint the actual SQLite catalog, independently of its history row.
// A partial/altered schema must not be accepted just because the digest row survived.
func (s *Store) schemaFingerprint(ctx context.Context) (string, error) {
	rows, err := s.conn.QueryContext(ctx, "SELECT type,name,tbl_name,coalesce(sql,'') FROM sqlite_schema ORDER BY type,name")
	if err != nil {
		return "", err
	}
	defer rows.Close()
	h := sha256.New()
	for rows.Next() {
		var fields [4]string
		if err := rows.Scan(&fields[0], &fields[1], &fields[2], &fields[3]); err != nil {
			return "", err
		}
		for _, f := range fields {
			fmt.Fprintf(h, "%d:%s", len(f), f)
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func (s *Store) tx(ctx context.Context, fn func(*sql.Tx) error) (err error) {
	settled := false
	if s.budget != nil {
		permit, e := s.budget.Reserve(ctx, databaseAllocation(s.maxDBBytes))
		if e != nil {
			return e
		}
		defer func() {
			if !settled {
				permit.Hold()
				return
			}
			err = errors.Join(err, finishStoragePermit(permit))
		}()
	}
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		rollbackErr := tx.Rollback()
		// ErrTxDone is not positive driver-rollback completion: context
		// auto-rollback may mark the Tx done before driver cleanup finishes.
		// Only an actual nil rollback acknowledgment permits reconciliation.
		settled = rollbackErr == nil
		if settled {
			return err
		}
		return errors.Join(err, rollbackErr)
	}
	// A Commit error does not establish rollback or delivery state.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit not acknowledged; reconcile: %w", err)
	}
	settled = true
	return nil
}

// writeExec subjects single-statement prepared mutations to the same guarded
// transaction. No raw auto-commit bypass from an operational store.
func (s *Store) writeExec(ctx context.Context, q string, args ...any) (res sql.Result, err error) {
	err = s.tx(ctx, func(tx *sql.Tx) error {
		var e error
		res, e = tx.ExecContext(ctx, q, args...)
		return e
	})
	return res, err
}

func (s *Store) migrate(ctx context.Context, body string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		return applyMigration(ctx, tx, body)
	})
}

func applyMigration(ctx context.Context, tx *sql.Tx, body string) error {
	if _, err := tx.ExecContext(ctx, body); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO schema_history VALUES(1,?)", digest(body)); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "PRAGMA user_version=1")
	return err
}

func (s *Store) checkIntegrity(ctx context.Context) error {
	rows, err := s.conn.QueryContext(ctx, "PRAGMA integrity_check")
	if err != nil {
		return err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var msg string
		if err := rows.Scan(&msg); err != nil {
			return err
		}
		if msg != "ok" {
			return fmt.Errorf("integrity check: %s", msg)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if count != 1 {
		return errors.New("missing integrity result")
	}
	if err := rows.Close(); err != nil {
		return err
	}
	fk, err := s.conn.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	defer fk.Close()
	if fk.Next() {
		return errors.New("foreign key integrity violation")
	}
	return fk.Err()
}

type Run struct {
	ID, Manifest, Profile string
	BudgetUS              int64
}
type Offer struct {
	Run, Request, Candidate string
	ReleaseUS               int64
}
type Attempt struct{ ID, Run, Request, Candidate, Comparison string }

// RegisterFixture writes known parent identities, not a result. One attempt per offered slot.
func (s *Store) RegisterFixture(ctx context.Context, r Run, o Offer, a Attempt) error {
	return s.register(ctx, r, o, a, nil)
}

func (s *Store) register(ctx context.Context, r Run, o Offer, a Attempt, current *CurrentAttempt) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	if r.ID != o.Run || o.Run != a.Run || o.Request != a.Request || o.Candidate != a.Candidate || o.ReleaseUS >= r.BudgetUS {
		return errors.New("fixture identity or release mismatch")
	}
	return s.tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO runs VALUES(?,?,?,?) ON CONFLICT(run_id) DO NOTHING", r.ID, r.Manifest, r.Profile, r.BudgetUS); err != nil {
			return err
		}
		var saved Run
		if err := tx.QueryRowContext(ctx, "SELECT run_id,manifest_digest,profile,budget_us FROM runs WHERE run_id=?", r.ID).Scan(&saved.ID, &saved.Manifest, &saved.Profile, &saved.BudgetUS); err != nil {
			return err
		}
		if saved != r {
			return errors.New("conflicting run identity")
		}
		callerCutoff, err := registerOfferedAttempt(ctx, tx, r, o, a, current)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO attempts VALUES(?,?,?,?,1,?)", a.ID, a.Run, a.Request, a.Candidate, a.Comparison); err != nil {
			return err
		}
		if current != nil {
			if err := insertCurrent(ctx, tx, *current); err != nil {
				return err
			}
			if callerCutoff > 0 {
				_, err := tx.ExecContext(ctx, "INSERT INTO caller_binding VALUES(?,?)", current.ID, callerCutoff)
				return err
			}
		}
		return nil
	})
}

type Artifact struct {
	Digest string
	Bytes  int64
}
type Evidence struct {
	ID, Attempt, Comparison, Capability string
	Witness, Replay                     Artifact
	ValidatedUS                         int64
}
type Intent struct {
	Attempt, DecisionID, Body, Status, Reason, EvidenceID string
	CutoffUS                                              int64
}
type Ack struct {
	// Existing is an idempotent readback, never a fresh publication authorization.
	Existing bool
}
type Recovery struct {
	Evidence            *Evidence
	Intent              *Intent
	Abandoned           bool
	Delivery            string
	Current             *CurrentAttempt
	Provenance          *CurrentProvenance
	DeliveryFrameDigest string
}

func insertArtifact(ctx context.Context, tx *sql.Tx, a Artifact, max int64) error {
	if a.Bytes < 0 || a.Bytes > max {
		return errors.New("artifact role size exceeds bound")
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO artifacts VALUES(?,?) ON CONFLICT(digest) DO NOTHING", a.Digest, a.Bytes); err != nil {
		return err
	}
	var size int64
	if err := tx.QueryRowContext(ctx, "SELECT bytes FROM artifacts WHERE digest=?", a.Digest).Scan(&size); err != nil {
		return err
	}
	if size != a.Bytes {
		return errors.New("artifact length conflicts with existing digest")
	}
	return nil
}

func nullText(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func readState(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, attempt string) (Recovery, error) {
	var r Recovery
	var ev Evidence
	err := q.QueryRowContext(ctx, `SELECT e.evidence_id,e.attempt_id,e.comparison_hash,e.capability_hash,e.witness_digest,w.bytes,e.replay_digest,p.bytes,e.validated_us
FROM evidence e JOIN artifacts w ON w.digest=e.witness_digest JOIN artifacts p ON p.digest=e.replay_digest WHERE e.attempt_id=?`, attempt).
		Scan(&ev.ID, &ev.Attempt, &ev.Comparison, &ev.Capability, &ev.Witness.Digest, &ev.Witness.Bytes, &ev.Replay.Digest, &ev.Replay.Bytes, &ev.ValidatedUS)
	if err == nil {
		r.Evidence = &ev
	} else if !errors.Is(err, sql.ErrNoRows) {
		return r, err
	}
	var intent Intent
	err = q.QueryRowContext(ctx, `SELECT attempt_id,decision_id,body,status,coalesce(reason,''),coalesce(evidence_id,''),cutoff_us,abandoned FROM terminal_intent WHERE attempt_id=?`, attempt).
		Scan(&intent.Attempt, &intent.DecisionID, &intent.Body, &intent.Status, &intent.Reason, &intent.EvidenceID, &intent.CutoffUS, &r.Abandoned)
	if err == nil {
		r.Intent = &intent
	} else if !errors.Is(err, sql.ErrNoRows) {
		return r, err
	}
	err = q.QueryRowContext(ctx, "SELECT observation,coalesce(frame_digest,'') FROM delivery WHERE attempt_id=?", attempt).Scan(&r.Delivery, &r.DeliveryFrameDigest)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return r, err
	}
	r.Current, err = readCurrent(ctx, q, attempt)
	if err != nil {
		return r, err
	}
	r.Provenance, err = readProvenance(ctx, q, attempt)
	if err != nil {
		return r, err
	}
	if r.Current != nil && ((r.Provenance == nil) != (r.Evidence == nil) || (r.Intent != nil && r.Intent.Status == "MISMATCH_CONFIRMED" && r.Provenance == nil)) {
		return r, errors.New("inconsistent current evidence/provenance history")
	}

	return r, nil
}

func (s *Store) Recover(ctx context.Context, attempt string) (Recovery, error) {
	unlock, err := s.enter(ctx)
	if err != nil {
		return Recovery{}, err
	}
	defer unlock()
	// A recovered row is only an observation; no eligibility or resend instruction.
	return readState(ctx, s.conn, attempt)
}

// CommitValidatedDecision is the retained fixture/older diagnostic path. It
// refuses attempts registered by RegisterCurrent. Production current attempts
// require CommitCurrentDecision and the live publication consumer. No commit
// result alone authorizes output.
func (s *Store) CommitValidatedDecision(ctx context.Context, evidence *Evidence, intent Intent) (Ack, error) {
	return s.commitDecision(ctx, evidence, intent, nil, nil)
}

func (s *Store) commitDecision(ctx context.Context, evidence *Evidence, intent Intent, current *CurrentAttempt, provenance *CurrentProvenance) (Ack, error) {
	unlock, err := s.enter(ctx)
	if err != nil {
		return Ack{}, err
	}
	defer unlock()
	if len(intent.Body) > 1<<20 || intent.DecisionID != digest("rtlfilter.result/1\n"+intent.Body) {
		return Ack{}, errors.New("invalid canonical decision body identity")
	}
	var evidenceValue Evidence
	if evidence != nil {
		evidenceValue = *evidence
		evidence = &evidenceValue
		if evidence.Attempt != intent.Attempt || evidence.ID != intent.EvidenceID ||
			intent.Status != "MISMATCH_CONFIRMED" || evidence.ValidatedUS >= intent.CutoffUS {
			return Ack{}, errors.New("inconsistent validated decision")
		}
	} else if intent.Status != "NO_CONCLUSION" || intent.EvidenceID != "" {
		return Ack{}, errors.New("missing validated evidence")
	}
	var ack Ack
	err = s.tx(ctx, func(tx *sql.Tx) error {
		existing, err := readState(ctx, tx, intent.Attempt)
		if err != nil {
			return err
		}
		if !equalPtr(existing.Current, current) {
			return errors.New("missing or conflicting exact current attempt")
		}
		if existing.Intent != nil {
			incompatible := !equalPtr(existing.Provenance, provenance) || (existing.Evidence == nil) != (evidence == nil)
			if existing.Evidence != nil && evidence != nil && *existing.Evidence != *evidence {
				incompatible = true
			}
			if *existing.Intent != intent || incompatible || existing.Abandoned {
				return errors.New("conflicting or abandoned existing decision")
			}
			ack.Existing = true
			return nil
		}
		if existing.Evidence != nil || existing.Provenance != nil {
			return errors.New("evidence-only history requires explicit consumer reconciliation")
		}
		if evidence != nil {
			if err := insertArtifact(ctx, tx, evidence.Witness, 1<<20); err != nil {
				return err
			}
			if err := insertArtifact(ctx, tx, evidence.Replay, 1<<20); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO evidence VALUES(?,?,?,?,?,?,?)", evidence.ID, evidence.Attempt, evidence.Comparison, evidence.Capability, evidence.Witness.Digest, evidence.Replay.Digest, evidence.ValidatedUS); err != nil {
				return err
			}
		}
		if provenance != nil {
			if err := insertProvenance(ctx, tx, *provenance); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO terminal_intent(attempt_id,decision_id,body,status,reason,evidence_id,cutoff_us) VALUES(?,?,?,?,?,?,?)",
			intent.Attempt, intent.DecisionID, intent.Body, intent.Status, nullText(intent.Reason), nullText(intent.EvidenceID), intent.CutoffUS)
		return err
	})
	if err != nil {
		return Ack{}, err
	}
	return ack, nil
}

// Abandon records a live consumer's proven-no-output decision. It cannot infer
// that fact from persisted records after a crash and never deletes/replaces intent.
func (s *Store) Abandon(ctx context.Context, attempt, decision string) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return s.tx(ctx, func(tx *sql.Tx) error {
		state, err := readState(ctx, tx, attempt)
		if err != nil {
			return err
		}
		if state.Intent == nil || state.Intent.DecisionID != decision || state.Delivery != "" {
			return errors.New("no current never-delivered intent to abandon")
		}
		if state.Abandoned {
			return nil
		}
		var independentlyObserved int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM caller_observation WHERE attempt_id=? AND observation IN ('accepted_authorized','accepted_reference_only','no_conclusion')", attempt).Scan(&independentlyObserved); err != nil {
			return err
		}
		if independentlyObserved != 0 {
			return errors.New("independent caller already observed this result")
		}
		_, err = tx.ExecContext(ctx, "UPDATE terminal_intent SET abandoned=1 WHERE attempt_id=?", attempt)
		return err
	})
}

// RecordDelivery retains observations separately from intent. An unknown
// observation may be refined by verified new evidence; known observations may
// not be rewritten. Complete delivery is not caller acceptance.
func (s *Store) RecordDelivery(ctx context.Context, attempt, decision, observation, frameDigest string) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return s.tx(ctx, func(tx *sql.Tx) error {
		state, err := readState(ctx, tx, attempt)
		if err != nil {
			return err
		}
		if state.Intent == nil || state.Intent.DecisionID != decision || state.Abandoned {
			return errors.New("no current intent for delivery")
		}
		var existing, frame string
		err = tx.QueryRowContext(ctx, "SELECT observation,coalesce(frame_digest,'') FROM delivery WHERE attempt_id=?", attempt).Scan(&existing, &frame)
		if err == nil {
			if existing == observation && frame == frameDigest {
				return nil
			}
			if existing != "unknown" || observation == "unknown" {
				return errors.New("conflicting delivery observation")
			}
			_, err = tx.ExecContext(ctx, "UPDATE delivery SET observation=?,frame_digest=? WHERE attempt_id=?", observation, nullText(frameDigest), attempt)
			return err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO delivery VALUES(?,?,?)", attempt, observation, nullText(frameDigest))
		return err
	})
}
