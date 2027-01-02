package diagnosticfixture

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/publication"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

const examples = "../../docs/examples-v1.json"

func setup(t *testing.T, expectHeld ...bool) (*Suite, *Owner, context.Context, string) {
	t.Helper()
	s, e := Load(examples)
	if e != nil {
		t.Fatal(e)
	}
	root, e := filepath.EvalSymlinks(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	if e := os.Chmod(root, 0700); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	o, e := OpenPublication(ctx, root, publication.StartClock(), s)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		e := o.Close()
		if len(expectHeld) > 0 && expectHeld[0] {
			if !errors.Is(e, local.ErrCapacityHold) {
				t.Error("missing conservative storage hold", e)
				return
			}
			// This test has no worker/child or pending reader/writer, and
			// the actual competing transaction was rolled back and closed.
			// Retire the held owner; never continue admission on this owner.
			if e := o.Budget().RetireAfterQuiescence(); e != nil {
				t.Error(e)
			}
		} else if e != nil {
			t.Error(e)
		}
	})
	return s, o, ctx, root
}

func TestFixtureCurrentOffersAndBudgetedPreparedArtifacts(t *testing.T) {
	s, o, ctx, root := setup(t)
	declined, ok := s.Batch.Offer("diagnostic_declined")
	if !ok || declined.RequestSHA != digest(s.DeclinedRaw) || s.Case("diagnostic_declined") != nil {
		t.Fatal("declined offer no longer independent")
	}
	d, e := s.Validator.Validate("request", s.DeclinedRaw)
	if e != nil || d.Kind() != "request" {
		t.Fatal("declined bytes not structurally valid", e)
	}
	worker := filepath.Join(root, "search")
	if e := mkdir(ctx, o.Budget(), worker); e != nil {
		t.Fatal(e)
	}
	for _, c := range s.Cases {
		if _, deadline, e := s.Batch.CheckOfferedRequest(s.Validator, c.Raw, c.Binding); e != nil || int64(deadline) != BudgetUS {
			t.Fatal("offer identity/deadline", deadline, e)
		}
		if e := o.Start(ctx, c, 0); e != nil {
			t.Fatal(e)
		}
		if e := o.Start(ctx, c, 0); e == nil {
			t.Fatal("duplicate admission")
		}
		rec, lease, e := o.SearchTemplate(ctx, c, worker)
		if e != nil {
			t.Fatal(e)
		}
		if rec.Kind() != "worker" || lease == nil {
			t.Fatal("missing worker job template or lease")
		}
		for name, want := range map[string][]byte{"model": c.model, "mapping": c.mapping} {
			p := filepath.Join(worker, "prepared-"+c.prepKey, name)
			got, e := os.ReadFile(p)
			if e != nil || !bytes.Equal(got, want) {
				t.Fatal("changed prepared bytes", name, e)
			}
			fi, e := os.Stat(p)
			if e != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0277 != 0 {
				t.Fatal("prepared copy not read-only private", name, e)
			}
		}
		if e := lease.Release(ctx); e != nil {
			t.Fatal(e)
		}
	}
}

func pipe(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	r, w, e := os.Pipe()
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
	return r, w
}

func TestFixtureNegativeActualACK(t *testing.T) {
	s, o, ctx, _ := setup(t)
	c := s.Cases[0]
	if e := o.Start(ctx, c, 0); e != nil {
		t.Fatal(e)
	}
	r, w := pipe(t)
	writer := wire.NewDeadlineWriter(w)
	obs, e := o.PublishNegative(ctx, c, wire.BoundedNoBug, writer)
	if e != nil || !obs.ACKObserved || obs.Delivery != "complete" || obs.EvidenceID != "" {
		t.Fatal("negative current ACK", obs, e)
	}
	rec, e := wire.NewFrameReader(r).ReadRecord(s.Validator, "result")
	if e != nil {
		t.Fatal(e)
	}
	v, e := recordObj(rec)
	if e != nil || string(v["status"]) != `"NO_CONCLUSION"` {
		t.Fatal("negative result status", string(v["status"]), e)
	}
	if _, e := o.PublishNegative(ctx, c, wire.BoundedNoBug, writer); !errors.Is(e, publication.ErrClosed) {
		t.Fatal("duplicate current result", e)
	}
}

func TestFixtureObservedRejectsWrongActualArtifacts(t *testing.T) {
	s, o, ctx, root := setup(t)
	c := s.Cases[0]
	if e := o.Start(ctx, c, 0); e != nil {
		t.Fatal(e)
	}
	// Construct current wire records solely for the publication boundary test.
	// Actual worker execution is the separate assembled qualification.
	raw, e := os.ReadFile(examples)
	if e != nil {
		t.Fatal(e)
	}
	var cat struct {
		Accept []json.RawMessage `json:"structural_accept"`
	}
	if e := json.Unmarshal(raw, &cat); e != nil {
		t.Fatal(e)
	}
	worker1 := filepath.Join(root, "search")
	worker2 := filepath.Join(root, "replay")
	for _, d := range []string{worker1, worker2, filepath.Join(worker1, "j1"), filepath.Join(worker2, "j2")} {
		if e := mkdir(ctx, o.Budget(), d); e != nil {
			t.Fatal(e)
		}
	}
	set := func(m map[string]json.RawMessage, k string, v any) { m[k], _ = json.Marshal(v) }
	bind := func(m map[string]json.RawMessage, worker, job string) {
		set(m, "worker_id", worker)
		set(m, "job_id", job)
		set(m, "run_id", RunID)
		set(m, "attempt_id", c.Binding.Identity.AttemptID)
	}
	search, _ := obj(cat.Accept[16])
	bind(search, "w1", "j1")
	proposal, _ := obj(search["proposal"])
	set(proposal, "tool_run_id", c.ToolRunID)
	trace, e := json.Marshal(map[string]json.RawMessage{"fixture": json.RawMessage(`"controlled_typed_proposal"`), "steps": proposal["steps"], "target": proposal["target"], "comparison_hash": proposal["comparison_hash"], "search_build": proposal["search_build"], "tool_run_id": proposal["tool_run_id"]})
	if e != nil {
		t.Fatal(e)
	}
	set(proposal, "raw_trace", map[string]any{"kind": "raw_trace", "sha256": digest(trace), "bytes": len(trace)})
	set(search, "proposal", proposal)
	searchDone, e := encode(s.Validator, "worker", search)
	if e != nil {
		t.Fatal(e)
	}
	observation, _ := obj(cat.Accept[2])
	set(observation, "run_id", RunID)
	set(observation, "attempt_id", c.Binding.Identity.AttemptID)
	for _, side := range []string{"reference", "candidate"} {
		m, _ := obj(observation[side])
		set(m, "invocation_id", RunID+"_"+c.Binding.Identity.RequestID+"_"+side)
		set(observation, side, m)
	}
	ob, e := json.Marshal(observation)
	if e != nil {
		t.Fatal(e)
	}
	replay, _ := obj(cat.Accept[18])
	bind(replay, "w2", "j2")
	set(replay, "observation", map[string]any{"kind": "replay", "sha256": digest(ob), "bytes": len(ob)})
	replayDone, e := encode(s.Validator, "worker", replay)
	if e != nil {
		t.Fatal(e)
	}
	p, e := o.ReserveJob(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(worker1, "j1", "raw_trace.json"), trace, 0600); e != nil {
		t.Fatal(e)
	}
	obPath := filepath.Join(worker2, "j2", "observation.json")
	if e := os.WriteFile(obPath, []byte("{}"), 0600); e != nil {
		t.Fatal(e)
	}
	r, w := pipe(t)
	writer := wire.NewDeadlineWriter(w)
	publish := func(job string) (publication.Observation, error) {
		return o.PublishObserved(ctx, c, searchDone, replayDone, worker1, "w1", "j1", worker2, "w2", job, writer)
	}
	if out, e := publish("j3"); e == nil || out.ACKObserved {
		t.Fatal("wrong actual replay job accepted", out, e)
	}
	if out, e := publish("j2"); e == nil || out.ACKObserved {
		t.Fatal("changed actual observation accepted", out, e)
	}
	if e := os.WriteFile(obPath, ob, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := p.Finish(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e := c.ReplayTemplate(searchDone, "w1", "j1"); e != nil {
		t.Fatal(e)
	}
	out, e := publish("j2")
	if e != nil || !out.ACKObserved || out.EvidenceID == "" || out.Delivery != "complete" {
		t.Fatal("actual observed publication", out, e)
	}
	rec, e := wire.NewFrameReader(r).ReadRecord(s.Validator, "result")
	if e != nil {
		t.Fatal(e)
	}
	id, e := wire.DecisionIdentity(rec)
	if e != nil || id != out.DecisionID {
		t.Fatal("actual result decision provenance", id, e)
	}
	if _, e := publish("j2"); !errors.Is(e, publication.ErrClosed) {
		t.Fatal("duplicate positive publication", e)
	}
}

func TestFixtureActualSQLiteWriterBlocksCurrentHandoff(t *testing.T) {
	s, o, ctx, _ := setup(t, true)
	c := s.Cases[0]
	if e := o.Start(ctx, c, 0); e != nil {
		t.Fatal(e)
	}
	release, e := o.BlockWrites(ctx)
	if e != nil {
		t.Fatal(e)
	}
	r, w := pipe(t)
	writer := wire.NewDeadlineWriter(w)
	short, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	obs, e := o.PublishNegative(short, c, wire.StorageFailure, writer)
	cancel()
	releaseErr := release()
	if releaseErr != nil {
		t.Fatal(releaseErr)
	}
	if !errors.Is(e, publication.ErrUnacknowledged) || obs.ACKObserved || obs.Delivery != "" {
		t.Fatal("contended current publication handed off", obs, e)
	}
	if e := w.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e := wire.NewFrameReader(r).ReadRecord(s.Validator, "result"); e == nil {
		t.Fatal("contended current publication exposed result")
	}
	recovered, e := o.store.Recover(ctx, c.Binding.Identity.AttemptID)
	if e != nil || recovered.Intent != nil || recovered.Provenance != nil || recovered.Evidence != nil {
		t.Fatal("writer contention created current result", recovered, e)
	}
}
