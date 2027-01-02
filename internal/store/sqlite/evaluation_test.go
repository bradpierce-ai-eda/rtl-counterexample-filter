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

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

func ptr[T any](x T) *T { return &x }

func replaceRecord(t *testing.T, v *wire.Validator, record wire.Record, fields map[string]any) wire.Record {
	t.Helper()
	b, err := record.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(b, &root); err != nil {
		t.Fatal(err)
	}
	for k, value := range fields {
		raw, e := json.Marshal(value)
		if e != nil {
			t.Fatal(e)
		}
		root[k] = raw
	}
	b, err = json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	r, err := v.Validate(record.Kind(), b)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func rebindSQLFixture(t *testing.T, f sqlSynthetic, run, request, candidate string) sqlSynthetic {
	t.Helper()
	f.request = replaceRecord(t, f.v, f.request, map[string]any{"run_id": run, "request_id": request, "candidate_id": candidate})
	ids, err := wire.RequestIdentity(f.request)
	if err != nil {
		t.Fatal(err)
	}
	id := f.binding.Identity
	id.RunID = run
	id.RequestID = request
	id.CandidateID = candidate
	id.AttemptID = ids.Attempt
	f.binding.Identity = id
	f.search.RunID = run
	f.search.AttemptID = ids.Attempt
	f.proposal = replaceRecord(t, f.v, f.proposal, map[string]any{"run_id": run, "attempt_id": ids.Attempt})
	f.observation = replaceRecord(t, f.v, f.observation, map[string]any{"run_id": run, "request_id": request, "attempt_id": ids.Attempt})
	return f
}
func negativeRecord(t *testing.T, f sqlSynthetic, cutoff int64, reason wire.NoConclusionReason) wire.Record {
	t.Helper()
	b, err := wire.BindPublicationRequest(f.request, f.binding)
	if err != nil {
		t.Fatal(err)
	}
	r, err := b.NoConclusion(f.v, reason, uint64(cutoff))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCurrentNoConclusionAndCallerBinding(t *testing.T) {
	ctx := context.Background()
	d := dir(t)
	s := start(t, d)
	f := loadCurrentSQLSynthetic(t)
	c, _ := registerSQLCurrent(t, s)
	if err := s.BindCaller(ctx, c, 1000); err != nil {
		t.Fatal(err)
	}
	n := negativeRecord(t, f, c.CutoffUS, "bounded_no_bug")
	wrong := negativeRecord(t, f, c.CutoffUS-1, "bounded_no_bug")
	if _, err := s.CommitCurrentNoConclusion(ctx, c, wrong); err == nil {
		t.Fatal("changed original cutoff")
	}
	if _, err := s.CommitCurrentNoConclusion(ctx, c, replaceRecord(t, f.v, n, map[string]any{"replay_us": 1})); err == nil {
		t.Fatal("spurious replay timing")
	}
	if _, err := s.CommitCurrentNoConclusion(ctx, c, n); err != nil {
		t.Fatal(err)
	}
	if ack, err := s.CommitCurrentNoConclusion(ctx, c, n); err != nil || !ack.Existing {
		t.Fatalf("exact idempotent readback %v %v", ack, err)
	}
	if _, err := s.CommitCurrentNoConclusion(ctx, c, negativeRecord(t, f, c.CutoffUS, "tool_failure")); err == nil {
		t.Fatal("conflicting negative result")
	}
	if err := s.RecordCallerObservation(ctx, c, n, CallerReceipt{"no_conclusion", "complete", "ran", ptr(int64(1000))}); err == nil {
		t.Fatal("accepted at strict cutoff")
	}
	if err := s.RecordCallerObservation(ctx, c, n, CallerReceipt{"no_conclusion", "unresolved", "ran", ptr(int64(999))}); err == nil {
		t.Fatal("unsafe fallback")
	}
	if err := s.RecordCallerObservation(ctx, c, n, CallerReceipt{"no_conclusion", "complete", "ran", ptr(int64(999))}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordCallerObservation(ctx, c, n, CallerReceipt{"no_conclusion", "complete", "ran", ptr(int64(999))}); err == nil {
		t.Fatal("rewrote caller observation")
	}
	id, err := wire.DecisionIdentity(n)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Abandon(ctx, c.ID, id); err == nil {
		t.Fatal("abandoned current result already observed by independent caller")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = start(t, d)
	defer s.Close()
	state, err := s.Recover(ctx, c.ID)
	if err != nil || state.Current == nil || state.Intent == nil || state.Intent.Status != "NO_CONCLUSION" || state.Intent.Reason != "bounded_no_bug" || state.Evidence != nil || state.Provenance != nil || state.Delivery != "" {
		t.Fatalf("recovery %+v %v", state, err)
	}
	var caller string
	var elapsed int64
	if err := s.conn.QueryRowContext(ctx, "SELECT observation,caller_elapsed_us FROM caller_observation WHERE attempt_id=?", c.ID).Scan(&caller, &elapsed); err != nil || caller != "no_conclusion" || elapsed != 999 {
		t.Fatalf("caller receipt %s %d %v", caller, elapsed, err)
	}
}

type fixtureExport struct {
	RunID         string `json:"run_id"`
	Arm           string `json:"arm"`
	SamplingRule  string `json:"sampling_rule"`
	SampleHash    string `json:"sample_hash"`
	OffersHash    string `json:"offers_hash"`
	TestbenchHash string `json:"testbench_hash"`
	BankMode      string `json:"bank_mode"`
	BankHash      string `json:"bank_snapshot"`
	CacheMode     string `json:"cache_mode"`
	Profile       string `json:"profile"`
	Comparator    string `json:"comparator_availability"`
	RunCap        int64  `json:"run_cap_us"`
	CaseCap       int64  `json:"case_cap_us"`
	Rows          []struct {
		SampleCase
		Request    string `json:"request_id"`
		Screen     string `json:"screen"`
		Reason     string `json:"screen_reason"`
		Inspection int64  `json:"inspection_us"`
		Release    int64  `json:"release_us"`
		Cutoff     int64  `json:"caller_cutoff_us"`
	} `json:"rows"`
}

func frozenEval(t *testing.T) (Evaluation, []ScreenedCase, string) {
	t.Helper()
	b, err := os.ReadFile("../../../docs/examples-v1.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != "275ce837193fcee83d9b51c48ddc3f8c6c4f49260cf85e5ffbfb59165a4262f5" {
		t.Fatalf("frozen examples %v", err)
	}
	var cat struct {
		Accept []json.RawMessage `json:"structural_accept"`
	}
	if err := json.Unmarshal(b, &cat); err != nil {
		t.Fatal(err)
	}
	var ex fixtureExport
	for _, raw := range cat.Accept {
		var kind struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(raw, &kind); err != nil {
			t.Fatal(err)
		}
		if kind.Kind != "export" {
			continue
		}
		if err := json.Unmarshal(raw, &ex); err != nil {
			t.Fatal(err)
		}
	}
	if len(ex.Rows) != 100 {
		t.Fatal("missing 100-row fixture")
	}
	e := Evaluation{Run: Run{ex.RunID, digest("synthetic predeclared experiment"), ex.Profile, ex.RunCap}, Arm: ex.Arm, SamplingRule: ex.SamplingRule, SampleHash: ex.SampleHash, TestbenchHash: ex.TestbenchHash, BankHash: ex.BankHash, BankMode: ex.BankMode, CacheMode: ex.CacheMode, Comparator: ex.Comparator, CaseCapUS: ex.CaseCap}
	var screens []ScreenedCase
	for _, row := range ex.Rows {
		e.Sample = append(e.Sample, row.SampleCase)
		s := ScreenedCase{Candidate: row.Candidate, Screen: row.Screen, Reason: row.Reason, InspectionUS: row.Inspection}
		if row.Screen == "eligible" {
			// Only sample/offer projections from the frozen oracle here. All
			// controlled execution bindings use detached T2 diagnostic data,
			// not the export's synthetic opaque result IDs or inconsistent
			// sample elapsed clock values.
			s.Request = row.Request
			s.ReleaseUS = row.Release
			s.CallerCutoffUS = row.Cutoff
			s.BudgetUS = ex.CaseCap
			s.Comparison = currentT2Binding().Identity.ComparisonHash
			s.Authority = "exact_reference"
		}
		screens = append(screens, s)
	}
	return e, screens, ex.OffersHash
}

func TestEvaluationSampleOfferPhaseCallerActualSQLite(t *testing.T) {
	ctx := context.Background()
	d := dir(t)
	s := start(t, d)
	e, screens, expectedOffers := frozenEval(t)
	if e.SampleHash != "1aa45680ab56b4734a0ad51c38714dff3005026937abec067cdb5f5a0509e566" || expectedOffers != "06c62d22ad45640dfc3a185164af2c57fff6f190d111b455a2002836b8954999" {
		t.Fatal("wrong independent oracle")
	}
	if err := s.FreezeEvaluation(ctx, e); err != nil {
		t.Fatal(err)
	}
	if p, err := s.Population(ctx, e.Run.ID); err != nil || p.Sampled != 100 || p.Unscreened != 100 || p.WallUS != nil {
		t.Fatalf("premature screening %+v %v", p, err)
	}
	bad := append([]ScreenedCase(nil), screens...)
	bad[len(bad)-1].Screen = "invalid disposition"
	if err := s.CompleteScreening(ctx, e.Run.ID, expectedOffers, bad); err == nil {
		t.Fatal("bad last screen accepted")
	}
	if p, err := s.Population(ctx, e.Run.ID); err != nil || p.Unscreened != 100 || p.Offered != 0 {
		t.Fatalf("partial screen rollback %+v %v", p, err)
	}
	if err := s.CompleteScreening(ctx, e.Run.ID, expectedOffers, screens[:99]); err == nil {
		t.Fatal("incomplete sample screened")
	}
	if err := s.CompleteScreening(ctx, e.Run.ID, expectedOffers, screens); err != nil {
		t.Fatal(err)
	}
	if err := s.CompleteScreening(ctx, e.Run.ID, expectedOffers, screens); err == nil {
		t.Fatal("rescreened population")
	}
	if p, err := s.Population(ctx, e.Run.ID); err != nil || p.Sampled != 100 || p.Eligible != 20 || p.Unsupported != 30 || p.Unknown != 25 || p.RightsMissing != 15 || p.Unreviewed != 10 || p.InspectionUS != 14950 || p.Offered != 20 || p.Pending != 20 {
		t.Fatalf("wrong exact oracle %+v %v", p, err)
	}
	ad := filepath.Join(d, "artifacts")
	if err := os.Mkdir(ad, 0700); err != nil {
		t.Fatal(err)
	}
	files, err := local.Open(ad)
	if err != nil {
		t.Fatal(err)
	}
	fixture := loadCurrentSQLSynthetic(t)
	var results []EvaluationResult
	for i, row := range screens[:20] {
		f := rebindSQLFixture(t, fixture, e.Run.ID, row.Request, row.Candidate)
		o := Offer{e.Run.ID, row.Request, row.Candidate, row.ReleaseUS}
		c := NewCurrentAttempt(f.binding, min(row.BudgetUS, e.Run.BudgetUS-row.ReleaseUS))
		if i == 0 {
			changed := o
			changed.ReleaseUS++
			if err := s.RegisterCurrent(ctx, e.Run, changed, c); err == nil {
				t.Fatal("changed release accepted")
			}
		}
		if err := s.RegisterCurrent(ctx, e.Run, o, c); err != nil {
			t.Fatal(err)
		}
		r := EvaluationResult{OfferObservation: core.OfferObservation{RequestID: row.Request, CandidateID: row.Candidate, Disposition: core.NotStarted, Admitted: ptr(core.Micros(row.ReleaseUS + 100)), JobDeadline: ptr(core.Micros(c.CutoffUS)), ProducerStatus: "none", Handoff: "none"}}
		if i >= 18 {
			results = append(results, r)
			continue
		}
		r.Disposition = core.Terminal
		r.Started = ptr(core.Micros(row.ReleaseUS + 200))
		r.Handoff = "complete"
		var frame wire.Record
		var receipt CallerReceipt
		if i < 8 {
			draft, err := wire.DraftObservedMismatch(f.v, f.request, f.binding, f.proposal, f.search, f.observation, f.replay, 1800, uint64(c.CutoffUS))
			if err != nil {
				t.Fatal(err)
			}
			for _, a := range []wire.OwnedArtifact{draft.Witness(), draft.Observation()} {
				ref := local.Ref{SHA256: a.SHA256(), Bytes: a.Bytes()}
				if err := files.Publish(ctx, a.Reader(), ref); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.CommitCurrentDecision(ctx, c, draft, 2000); err != nil {
				t.Fatal(err)
			}
			frame, err = draft.ResultRecord(f.v, 3000)
			if err != nil {
				t.Fatal(err)
			}
			r.ProducerStatus = "MISMATCH_CONFIRMED"
			r.Ready = ptr(core.Micros(3000))
			r.DecisionID = draft.DecisionID()
			receipt = CallerReceipt{"accepted_authorized", "complete", "not_run", ptr(row.ReleaseUS + 3200)}
			if i == 0 {
				wrong := receipt
				wrong.ElapsedUS = ptr(row.CallerCutoffUS)
				if err := s.RecordCallerObservation(ctx, c, frame, wrong); err == nil {
					t.Fatal("accepted at caller cutoff")
				}
				if err := s.RecordCallerObservation(ctx, c, wire.Record{}, receipt); err == nil {
					t.Fatal("intent alone accepted")
				}
			}
		} else {
			frame = negativeRecord(t, f, c.CutoffUS, "bounded_no_bug")
			if _, err := s.CommitCurrentNoConclusion(ctx, c, frame); err != nil {
				t.Fatal(err)
			}
			r.ProducerStatus = "NO_CONCLUSION"
			r.DecisionID, err = wire.DecisionIdentity(frame)
			if err != nil {
				t.Fatal(err)
			}
			receipt = CallerReceipt{"no_conclusion", "complete", "ran", ptr(row.ReleaseUS + 3200)}
		}
		raw, err := frame.JSON()
		if err != nil {
			t.Fatal(err)
		}
		if err := s.RecordDelivery(ctx, c.ID, r.DecisionID, "complete", fmt.Sprintf("%x", sha256.Sum256(append(raw, '\n')))); err != nil {
			t.Fatal(err)
		}
		if err := s.RecordCallerObservation(ctx, c, frame, receipt); err != nil {
			t.Fatal(err)
		}
		results = append(results, r)
	}
	// Multiple phases per sample case, nullable timings, independent physical
	// build count across cases, rollback if second charged build is attempted.
	phase := Phase{Stage: "prepare", Profile: "synthetic", Clock: "producer_job", Outcome: "completed", StartUS: ptr(int64(50)), EndUS: ptr(int64(100)), SharedBuild: "build1", ChargedPhysical: ptr(true)}
	if err := s.RecordPhases(ctx, e.Run.ID, screens[0].Candidate, []Phase{phase, {Stage: "cleanup", Profile: "synthetic", Clock: "caller_run", Outcome: "unknown"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordPhases(ctx, e.Run.ID, screens[1].Candidate, []Phase{{Stage: "cache_wait", Profile: "synthetic", Clock: "producer_job", Outcome: "completed"}, phase}); err == nil {
		t.Fatal("duplicate physical charge")
	}
	var n int
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM phase_observation").Scan(&n); err != nil || n != 2 {
		t.Fatalf("phase batch rollback %d %v", n, err)
	}
	if err := s.FinalizeEvaluation(ctx, e.Run.ID, 37000, results[:19]); err == nil {
		t.Fatal("incomplete population finalized")
	}
	if err := s.FinalizeEvaluation(ctx, e.Run.ID, 37000, results); err != nil {
		t.Fatal(err)
	}
	if err := files.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = start(t, d)
	defer s.Close()
	p, err := s.Population(ctx, e.Run.ID)
	if err != nil || p.Sampled != 100 || p.Eligible != 20 || p.InspectionUS != 14950 || p.Pending != 0 || p.Terminal != 18 || p.NotStarted != 2 || p.ProducerConfirmed != 8 || p.ProducerNoConclusion != 10 || p.AcceptedAuthorized != 8 || p.WallUS == nil || *p.WallUS != 37000 {
		t.Fatalf("wrong persisted independent 100/20/18/8 population %+v %v", p, err)
	}
	if cleanup, err := s.ReconcileOwnedArtifacts(ctx); err != nil || cleanup.Removed != 0 {
		t.Fatalf("required artifact startup inventory %+v %v", cleanup, err)
	}
	t.Logf("actual SQLite persisted and reopened exact fixture counts: %+v; actual required files verified; caller receipts controlled independently of DB", p)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", filepath.Join(d, dbName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE offer_observation SET disposition='terminal' WHERE request_id='r018'"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if reopened, err := Open(ctx, d); err == nil || !strings.Contains(err.Error(), "startup finalized offers") {
		if reopened != nil {
			_ = reopened.Close()
		}
		t.Fatalf("mutated terminal disposition not refused on reopen: %v", err)
	}
}

func TestEvaluationFrozenBankAndStartupRefusals(t *testing.T) {
	ctx := context.Background()
	d := dir(t)
	s := start(t, d)
	e, screens, offers := frozenEval(t)
	member := BankMember{digest("sequence"), digest("input"), "local_prior", "heldout"}
	e.Bank = []BankMember{member}
	e.BankHash, _ = bankHash(e.BankMode, e.Bank)
	if err := s.FreezeEvaluation(ctx, e); err == nil {
		t.Fatal("held-out bank entry accepted")
	}
	member.Partition = "tuning"
	e.Bank = []BankMember{member}
	if err := s.FreezeEvaluation(ctx, e); err != nil {
		t.Fatal(err)
	}
	got, err := s.BankMembers(ctx, e.Run.ID)
	if err != nil || len(got) != 1 || got[0] != member {
		t.Fatalf("bank %+v %v", got, err)
	}
	h, err := bankHash("disabled", nil)
	if err != nil || h == e.BankHash {
		t.Fatal("disabled and frozen bank conflated")
	}
	if err := s.CompleteScreening(ctx, e.Run.ID, offers, screens); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", filepath.Join(d, dbName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE sample_case SET family='substituted' WHERE candidate_id='c000'"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if reopened, err := Open(ctx, d); err == nil || !strings.Contains(err.Error(), "sample hash discrepancy") {
		if reopened != nil {
			_ = reopened.Close()
		}
		t.Fatalf("altered sample manifest not refused: %v", err)
	}
}

func TestS1dUnacceptedDraftRefused(t *testing.T) {
	ctx := context.Background()
	d := dir(t)
	old := strings.SplitN(migration, "-- S1e additive draft operational population, caller and phase records.", 2)[0]
	if digest(old) != "1584e35080ccbc285c92f968be17bb2debd2c74878ba4e8abda6d8119d4342f5" {
		t.Fatal("not exact S1d archived DDL")
	}
	db, err := sql.Open("sqlite3", filepath.Join(d, dbName))
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	probe := Store{conn: conn, db: db}
	if err := probe.migrate(ctx, old); err != nil {
		t.Fatal(err)
	}
	if fp, err := probe.schemaFingerprint(ctx); err != nil || fp != "9635fc705db75241491fe2fedd32b95ba6c1a245446279874a5e81175fdec5b7" {
		t.Fatalf("old actual catalog %s %v", fp, err)
	}
	if err := probe.Close(); err != nil {
		t.Fatal(err)
	}
	if reopened, err := Open(ctx, d); err == nil || !strings.Contains(err.Error(), "migration history mismatch") {
		if reopened != nil {
			_ = reopened.Close()
		}
		t.Fatalf("S1d draft opened: %v", err)
	}
	db, err = sql.Open("sqlite3", filepath.Join(d, dbName))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var saved string
	if err := db.QueryRow("SELECT digest FROM schema_history").Scan(&saved); err != nil || saved != digest(old) {
		t.Fatalf("old schema history mutated %s %v", saved, err)
	}
}
