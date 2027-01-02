package publication

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/sqlite"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

func TestCurrentNoConclusionActualDurabilityAndCaller(t *testing.T) {
	f := loadSynthetic(t)
	d := t.TempDir()
	s, files := openFixture(t, d)
	callerClock := wire.StartCallerClock()
	se, _, run, offer := admit(t, f, s, files, 2000000)
	caller, err := wire.NewCaller(callerClock, core.CallerBinding{RequestIdentity: f.binding.Identity, Authority: f.binding.Authority, CapabilityHash: f.replay.CapabilityHash,
		ProducerDeadline: core.Micros(run.BudgetUS - offer.ReleaseUS), CallerCutoff: 2000000})
	if err != nil {
		t.Fatal(err)
	}
	pr, pw := pipe(t)
	out, err := se.PublishNoConclusion(context.Background(), wire.BoundedNoBug, wire.NewDeadlineWriter(pw))
	if err != nil || !out.ACKObserved || out.Delivery != "complete" || out.EvidenceID != "" || out.ReadyUS != 0 {
		t.Fatalf("negative result %+v %v", out, err)
	}
	observed, err := caller.Receive(wire.NewFrameReader(pr), f.v)
	if err != nil || observed != "no_conclusion" || caller.Decision() == core.DecisionReject {
		t.Fatalf("negative result authorized rejection: %s %s %v", observed, caller.Decision(), err)
	}
	if got := caller.Finish(true, true); got != core.DecisionFallback {
		t.Fatal(got)
	}
	state := recoverState(t, s, se.current.ID)
	if state.Intent == nil || state.Intent.Status != "NO_CONCLUSION" || state.Intent.Reason != string(wire.BoundedNoBug) || state.Intent.DecisionID != out.DecisionID ||
		state.Current == nil || state.Evidence != nil || state.Provenance != nil || state.Delivery != "complete" || state.Abandoned {
		t.Fatalf("incorrect negative history %+v", state)
	}
	entries, err := os.ReadDir(filepath.Join(d, "artifacts", "sha256"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("unexpected artifact: %d %v", len(entries), err)
	}
	if _, err := publish(se, f, wire.NewDeadlineWriter(pw)); !errors.Is(err, ErrClosed) {
		t.Fatal("conflicting result", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	saved := recoverState(t, reopened, se.current.ID)
	if saved.Intent == nil || *saved.Intent != *state.Intent || saved.Evidence != nil || saved.Delivery != state.Delivery {
		t.Fatalf("recovery changed %+v", saved)
	}
}

func (a ackControl) CommitCurrentNoConclusion(ctx context.Context, c sqlite.CurrentAttempt, r wire.Record) (sqlite.Ack, error) {
	ack, err := a.Store.CommitCurrentNoConclusion(ctx, c, r)
	if err != nil {
		return ack, err
	}
	switch a.mode {
	case "late":
		<-ctx.Done()
		return ack, nil
	case "lost":
		return sqlite.Ack{}, errors.New("controlled ACK loss after actual SQL commit")
	case "duplicate":
		return a.Store.CommitCurrentNoConclusion(ctx, c, r)
	}
	return ack, err
}

func TestCurrentNoConclusionACKControls(t *testing.T) {
	for _, mode := range []string{"late", "lost", "duplicate", "unknown_reason"} {
		t.Run(mode, func(t *testing.T) {
			f := loadSynthetic(t)
			s, files := openFixture(t, t.TempDir())
			se, _, _, _ := admit(t, f, ackControl{s, mode}, files, 1000000)
			pr, pw := pipe(t)
			reason := wire.BoundedNoBug
			if mode == "unknown_reason" {
				reason = "proved_equivalent"
			}
			out, err := se.PublishNoConclusion(context.Background(), reason, wire.NewDeadlineWriter(pw))
			if err == nil || out.Delivery != "" || out.ACKObserved != (mode == "late") {
				t.Fatalf("unsafe negative ACK: %+v %v", out, err)
			}
			st := recoverState(t, s, se.current.ID)
			if (st.Intent == nil) != (mode == "unknown_reason") || st.Evidence != nil || st.Provenance != nil || st.Abandoned != (mode == "late") || st.Delivery != "" {
				t.Fatalf("negative state %+v", st)
			}
			if _, err := se.PublishNoConclusion(context.Background(), wire.BoundedNoBug, wire.NewDeadlineWriter(pw)); !errors.Is(err, ErrClosed) {
				t.Fatal("retry", err)
			}
			readEOFWithoutResult(t, pr, pw)
		})
	}
}

func TestBudgetedPublicationActualCurrentACK(t *testing.T) {
	for _, negative := range []bool{false, true} {
		t.Run(fmt.Sprint(negative), func(t *testing.T) {
			ctx := context.Background()
			f := loadSynthetic(t)
			d, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(d, 0700); err != nil {
				t.Fatal(err)
			}
			art := filepath.Join(d, "artifacts")
			if err := os.Mkdir(art, 0700); err != nil {
				t.Fatal(err)
			}
			b, err := local.NewBudget(d, 16<<20)
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			s, err := sqlite.OpenBudgeted(ctx, d, b, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			files, err := local.OpenBudgeted(ctx, art, b)
			if err != nil {
				t.Fatal(err)
			}
			defer files.Close()
			se, _, _, _ := admit(t, f, s, files, 2000000)
			pr, pw := pipe(t)
			var out Observation
			if negative {
				out, err = se.PublishNoConclusion(ctx, wire.BoundedNoBug, wire.NewDeadlineWriter(pw))
			} else {
				out, err = publish(se, f, wire.NewDeadlineWriter(pw))
			}
			if err != nil || !out.ACKObserved || out.Delivery != "complete" {
				t.Fatalf("budgeted actual result %+v %v", out, err)
			}
			rec, err := wire.NewFrameReader(pr).ReadRecord(f.v, "result")
			if err != nil {
				t.Fatal(err)
			}
			id, err := wire.DecisionIdentity(rec)
			if err != nil || id != out.DecisionID {
				t.Fatal("frame identity", err)
			}
			st := recoverState(t, s, se.current.ID)
			if st.Intent == nil || st.Delivery != "complete" || (st.Evidence == nil) != negative {
				t.Fatalf("current state %+v", st)
			}
			inv, err := b.Observe(ctx)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("actual aggregate result charge %d allocated %d", inv.Charged, inv.Allocated)
		})
	}
}
