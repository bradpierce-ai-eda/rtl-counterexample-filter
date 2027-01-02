package diagnosticfixture

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/publication"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/sqlite"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
	"github.com/gowebpki/jcs"
)

// Owner is the single coordinator owner for actual state, fixture producer,
// evidence, and publication. Each case has exactly one current session;
// recovery is never live authority to resend.
type Owner struct {
	root     string
	clock    publication.Clock
	suite    *Suite
	store    *sqlite.Store
	files    *local.Publisher
	budget   *local.Budget
	shared   *sqlite.SharedBuilds
	sessions map[string]*publication.Session
}

func cleanupContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 500*time.Millisecond)
}
func finish(p *local.Permit) error {
	ctx, cancel := cleanupContext()
	defer cancel()
	_, e := p.Finish(ctx)
	return e
}
func mkdir(ctx context.Context, b *local.Budget, path string) error {
	p, e := b.Reserve(ctx, local.Allocation{Directories: 1})
	if e != nil {
		return e
	}
	e = os.Mkdir(path, 0700)
	return errors.Join(e, finish(p))
}

func OpenPublication(ctx context.Context, root string, clock publication.Clock, s *Suite) (o *Owner, err error) {
	if s == nil {
		return nil, errors.New("missing fixture catalog")
	}
	b, e := local.NewBudget(root, 32<<20)
	if e != nil {
		return nil, e
	}
	o = &Owner{root: root, clock: clock, suite: s, budget: b, sessions: map[string]*publication.Session{}}
	// Keep a local owner reference for deferred fail-closed resource cleanup.
	owner := o
	defer func() {
		if err != nil {
			err = errors.Join(err, owner.Close())
		}
	}()
	stateDir := filepath.Join(root, "state")
	if err = mkdir(ctx, b, stateDir); err != nil {
		return nil, err
	}
	if owner.store, err = sqlite.OpenBudgeted(ctx, stateDir, b, 1<<20); err != nil {
		return nil, err
	}
	artifactDir := filepath.Join(stateDir, "artifacts")
	if err = mkdir(ctx, b, artifactDir); err != nil {
		return nil, err
	}
	if owner.files, err = local.OpenBudgeted(ctx, artifactDir, b); err != nil {
		return nil, err
	}
	if owner.shared, err = sqlite.NewSharedBuilds(ctx, owner.store, owner.files); err != nil {
		return nil, err
	}
	return owner, nil
}

func (o *Owner) Budget() *local.Budget { return o.budget }
func (o *Owner) ReserveJob(ctx context.Context) (*local.Permit, error) {
	return o.budget.Reserve(ctx, local.Allocation{Directories: 1, Files: []int64{1 << 20, 1 << 20, 4096, 4096, 4096, 4096}})
}
func (o *Owner) Close() error {
	var es []error
	if o.files != nil {
		es = append(es, o.files.Close())
	}
	if o.store != nil {
		es = append(es, o.store.Close())
	}
	if o.budget != nil {
		es = append(es, o.budget.Close())
	}
	return errors.Join(es...)
}
func (o *Owner) owns(c *Case) bool {
	return c != nil && o.suite.Case(c.Binding.Identity.RequestID) == c
}
func (o *Owner) Start(ctx context.Context, c *Case, releaseUS int64) error {
	if !o.owns(c) || releaseUS != 0 {
		return errors.New("unapproved fixture admission or release")
	}
	id := c.Binding.Identity
	if o.sessions[id.RequestID] != nil {
		return errors.New("repeated current session")
	}
	r := sqlite.Run{ID: RunID, Manifest: o.suite.ManifestSHA, Profile: "S1 assembled synthetic-only", BudgetUS: BudgetUS}
	offer := sqlite.Offer{Run: id.RunID, Request: id.RequestID, Candidate: id.CandidateID, ReleaseUS: releaseUS}
	session, e := publication.New(ctx, o.store, o.files, o.suite.Validator, o.clock, r, offer, c.Request, c.Binding)
	if e == nil {
		o.sessions[id.RequestID] = session
	}
	return e
}
func (o *Owner) session(c *Case) (*publication.Session, error) {
	if !o.owns(c) {
		return nil, errors.New("unapproved fixture")
	}
	session := o.sessions[c.Binding.Identity.RequestID]
	if session == nil {
		return nil, errors.New("missing current case session")
	}
	return session, nil
}
func makeRef(p []byte) local.Ref { return local.Ref{SHA256: digest(p), Bytes: int64(len(p))} }
func metadata(ref local.Ref) sqlite.Artifact {
	return sqlite.Artifact{Digest: ref.SHA256, Bytes: ref.Bytes}
}

// SearchTemplate uses the qualified fixture producer/cache mechanism and a
// generation lease. It consumes actual artifact bytes, not a nominal bundle.
// The synchronous fixture producer is known stopped before PublishStopped;
// no tool is launched or claimed prepared in this synthetic S1 scope.
func (o *Owner) SearchTemplate(ctx context.Context, c *Case, workerDir string) (rec wire.Record, lease *sqlite.Lease, err error) {
	if _, err = o.session(c); err != nil {
		return
	}
	if !o.budget.Covered(workerDir) {
		err = errors.New("worker storage outside shared root")
		return
	}
	cutoff, ok := ctx.Deadline()
	if !ok {
		err = errors.New("original deadline required")
		return
	}
	waiter, producer, e := o.shared.Join(ctx, c.prepKey, c.descriptor, cutoff)
	if e != nil {
		err = e
		return
	}
	taken := false
	defer func() {
		if err != nil && !taken {
			cc, done := cleanupContext()
			defer done()
			err = errors.Join(err, o.shared.Cancel(cc, waiter))
			if producer != nil {
				err = errors.Join(err, o.shared.ProducerStopped(cc, producer))
			}
		}
	}()
	model, mapping := makeRef(c.model), makeRef(c.mapping)
	if producer != nil {
		if err = o.files.Publish(producer.Context(), bytes.NewReader(c.model), model); err != nil {
			return
		}
		if err = o.files.Publish(producer.Context(), bytes.NewReader(c.mapping), mapping); err != nil {
			return
		}
		if err = o.shared.PublishStopped(ctx, producer, metadata(model), metadata(mapping)); err != nil {
			return
		}
	}
	select {
	case <-waiter.Done():
	case <-ctx.Done():
		err = ctx.Err()
		return
	}
	var p sqlite.Prepared
	p, lease, err = o.shared.Take(ctx, waiter)
	if err != nil {
		return
	}
	taken = true
	defer func() {
		if err != nil && lease != nil {
			cc, done := cleanupContext()
			defer done()
			err = errors.Join(err, lease.Release(cc))
			lease = nil
		}
	}()
	if p.Model != metadata(model) || p.Mapping != metadata(mapping) {
		err = errors.New("prepared fixture changed")
		return
	}
	dir := filepath.Join(workerDir, "prepared-"+p.Key)
	if err = mkdir(ctx, o.budget, dir); err != nil {
		return
	}
	for _, a := range []struct {
		name string
		ref  local.Ref
	}{{"model", model}, {"mapping", mapping}} {
		var path string
		path, err = o.files.PrivateCopy(ctx, a.ref, dir)
		if err != nil {
			return
		}
		// This is a newly created, exclusively owned private directory.
		dest := filepath.Join(dir, a.name)
		if _, e = os.Lstat(dest); !errors.Is(e, os.ErrNotExist) {
			err = errors.New("unexpected existing private artifact")
			return
		}
		if err = os.Rename(path, dest); err != nil {
			return
		}
	}
	artifact := func(role string, ref local.Ref) map[string]any {
		return map[string]any{"kind": role, "sha256": ref.SHA256, "bytes": ref.Bytes}
	}
	rec, err = c.template("search", map[string]any{"bundle": map[string]any{"prep_key": p.Key, "generation": p.Generation, "model": artifact("model", model), "mapping": artifact("mapping", mapping)}})
	return
}

// readArtifact only trusts a physically contained private regular file
// from an independently known completed stage. Digest and byte count are
// checked against the actual current done, not against a returned path.
func (o *Owner) readArtifact(ctx context.Context, workerDir, job, name string, ref jsonRef) ([]byte, error) {
	if ref.Bytes < 1 || ref.Bytes > wire.MaxRecordBytes || len(ref.SHA) != 64 {
		return nil, errors.New("artifact bounds")
	}
	if !strings.HasPrefix(job, "j") || len(job) < 2 || len(job) > 12 {
		return nil, errors.New("invalid job path")
	}
	for _, r := range job[1:] {
		if r < '0' || r > '9' {
			return nil, errors.New("invalid job path")
		}
	}
	dir := filepath.Join(workerDir, job)
	if !o.budget.Covered(workerDir) || !o.budget.Covered(dir) {
		return nil, errors.New("artifact outside shared private budget root")
	}
	path := filepath.Join(dir, name)
	fd, e := syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if e != nil {
		return nil, e
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	before, e := f.Stat()
	if e != nil || !before.Mode().IsRegular() || before.Size() != ref.Bytes || before.Mode().Perm()&0077 != 0 {
		return nil, errors.New("artifact not private bounded regular")
	}
	if e = ctx.Err(); e != nil {
		return nil, e
	}
	data, e := io.ReadAll(io.LimitReader(f, ref.Bytes+1))
	if e != nil || int64(len(data)) != ref.Bytes || digest(data) != ref.SHA {
		return nil, errors.New("artifact readback differs from done reference")
	}
	after, e := f.Stat()
	named, ne := os.Lstat(path)
	if e != nil || ne != nil || !os.SameFile(before, after) || !os.SameFile(after, named) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) || before.Mode() != after.Mode() {
		return nil, errors.New("artifact changed during verification")
	}
	if e = ctx.Err(); e != nil {
		return nil, e
	}
	return data, nil
}

type jsonRef struct {
	Kind  string `json:"kind"`
	SHA   string `json:"sha256"`
	Bytes int64  `json:"bytes"`
}

func (o *Owner) PublishObserved(ctx context.Context, c *Case, searchDone, replayDone wire.Record, searchDir, searchWorker, searchJob, replayDir, replayWorker, replayJob string, writer *wire.DeadlineWriter) (publication.Observation, error) {
	var zero publication.Observation
	session, e := o.session(c)
	if e != nil {
		return zero, e
	}
	p, e := c.checkedProposal(searchDone, searchWorker, searchJob)
	if e != nil {
		return zero, e
	}
	search, e := recordObj(searchDone)
	if e != nil {
		return zero, e
	}
	props, e := obj(search["proposal"])
	if e != nil {
		return zero, e
	}
	var trace jsonRef
	if json.Unmarshal(props["raw_trace"], &trace) != nil || trace.Kind != "raw_trace" {
		return zero, errors.New("search trace reference missing")
	}
	rawTrace, e := o.readArtifact(ctx, searchDir, searchJob, "raw_trace.json", trace)
	if e != nil {
		return zero, e
	}
	expectedTrace := map[string]json.RawMessage{
		"fixture": json.RawMessage(`"controlled_typed_proposal"`),
	}
	for _, key := range []string{"steps", "target", "comparison_hash", "search_build", "tool_run_id"} {
		expectedTrace[key] = props[key]
	}
	expectedRaw, e := json.Marshal(expectedTrace)
	if e != nil {
		return zero, e
	}
	canonicalExpected, e := jcs.Transform(expectedRaw)
	if e != nil {
		return zero, e
	}
	canonicalObserved, e := jcs.Transform(rawTrace)
	if e != nil || !bytes.Equal(canonicalExpected, canonicalObserved) {
		return zero, errors.New("actual fixture trace does not match current proposal")
	}
	if replayDone.Kind() != "worker" {
		return zero, wire.ErrCurrentBinding
	}
	done, e := recordObj(replayDone)
	if e != nil {
		return zero, e
	}
	expected := map[string]string{"message": "done", "action": "replay", "outcome": "observed", "worker_id": replayWorker, "job_id": replayJob,
		"run_id": c.Binding.Identity.RunID, "attempt_id": c.Binding.Identity.AttemptID, "comparison_hash": c.Binding.Identity.ComparisonHash}
	for k, want := range expected {
		var val string
		if json.Unmarshal(done[k], &val) != nil || want == "" || val != want {
			return zero, wire.ErrCurrentBinding
		}
	}
	var ref jsonRef
	if json.Unmarshal(done["observation"], &ref) != nil || ref.Kind != "replay" {
		return zero, errors.New("replay observation reference missing")
	}
	data, e := o.readArtifact(ctx, replayDir, replayJob, "observation.json", ref)
	if e != nil {
		return zero, e
	}
	record, e := o.suite.Validator.Validate("replay_observation", data)
	if e != nil {
		return zero, e
	}
	replay := c.ReplayIdentity()
	difference, e := wire.CheckReplayObservation(record, p, replay)
	if e != nil {
		return zero, e
	}
	typed, e := wire.TypedReplay(record)
	if e != nil || difference.Target != c.Expected.Target || difference.Reference != '1' || difference.Candidate != '0' || !reflect.DeepEqual(typed, c.Expected) {
		return zero, errors.New("observed replay disagrees with independent frozen oracle")
	}
	return session.PublishObserved(ctx, searchDone, c.SearchBinding(searchWorker, searchJob), record, replay, writer)
}

func (o *Owner) PublishNegative(ctx context.Context, c *Case, reason wire.NoConclusionReason, writer *wire.DeadlineWriter) (publication.Observation, error) {
	session, e := o.session(c)
	if e != nil {
		return publication.Observation{}, e
	}
	return session.PublishNoConclusion(ctx, reason, writer)
}

// BlockWrites is a deliberately competing actual SQLite transaction for
// qualification only. It is not a legitimate second state owner. The
// returned cleanup must be called before Close and is explicitly observed.
func (o *Owner) BlockWrites(ctx context.Context) (func() error, error) {
	dsn := url.URL{Scheme: "file", Path: filepath.Join(o.root, "state", "state.sqlite"), RawQuery: "mode=rw&_busy_timeout=100"}
	db, e := sql.Open("sqlite3", dsn.String())
	if e != nil {
		return nil, e
	}
	conn, e := db.Conn(ctx)
	if e != nil {
		_ = db.Close()
		return nil, e
	}
	if _, e = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); e != nil {
		_ = conn.Close()
		_ = db.Close()
		return nil, e
	}
	return func() error {
		cc, cancel := cleanupContext()
		defer cancel()
		_, e := conn.ExecContext(cc, "ROLLBACK")
		return errors.Join(e, conn.Close(), db.Close())
	}, nil
}
