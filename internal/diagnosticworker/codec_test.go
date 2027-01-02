package diagnosticworker

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

func catalog(t *testing.T) []json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile("../../docs/examples-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Accept []json.RawMessage `json:"structural_accept"`
	}
	if err = json.Unmarshal(raw, &c); err != nil || len(c.Accept) != 21 {
		t.Fatal("frozen catalog layout", err)
	}
	return c.Accept
}
func TestActualWorkerHelloAndJobCodec(t *testing.T) {
	v, err := wire.NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	c := catalog(t)
	cap, h, err := ExpectedCapability("w1")
	if err != nil {
		t.Fatal(err)
	}
	frozenHello, err := v.Validate("worker", c[12])
	if err != nil {
		t.Fatal(err)
	}
	wantH, _ := frozenHello.JSON()
	gotH, _ := h.JSON()
	if string(wantH) != string(gotH) {
		t.Fatal("worker hello not frozen capability")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	s, observed, err := open(ctx, app.DefaultDiagnosticFactory)
	if err != nil || s == nil {
		t.Fatal(err)
	}
	actualHello, err := hello(v, "w1", observed)
	if err != nil {
		t.Fatal(err)
	}
	actualHash, err := wire.HelloCapabilityIdentity(actualHello)
	if err != nil || actualHash != cap.Hash {
		t.Fatal("actual registered declaration differs")
	}
	for _, idx := range []int{15, 17} {
		r, err := v.Validate("worker", c[idx])
		if err != nil {
			t.Fatal(err)
		}
		j, err := decodeJob(r)
		if err != nil {
			t.Fatal(err)
		}
		checkedReq, id, err := checked(v, j)
		if err != nil {
			t.Fatal(err)
		}
		if err = wire.CheckHelloCapability(h, checkedReq, cap, core.Operation(j.Action)); err != nil {
			t.Fatal(err)
		}
		bad := j
		bad.Attempt = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		if _, _, err = checked(v, bad); err == nil {
			t.Fatal("stale attempt accepted")
		}
		bad = j
		bad.Remaining = 30_000_001
		if _, _, err = checked(v, bad); err == nil {
			t.Fatal("renewed job budget accepted")
		}
		if j.Action == "replay" {
			steps, err := j.typedSteps()
			if err != nil {
				t.Fatal(err)
			}
			p, err := wire.PrefixIdentityForSteps(j.Comparison, steps)
			if err != nil || p != j.Prefix {
				t.Fatal("worker prefix roundtrip", err)
			}
			req := checkedReq.OwnedRequest()
			ref, err := replayInvocation(req, id, true)
			if err != nil {
				t.Fatal(err)
			}
			cand, err := replayInvocation(req, id, false)
			if err != nil {
				t.Fatal(err)
			}
			o, err := s.Replay(api.DiagnosticReplayInput{DiagnosticOperationRequest: api.DiagnosticOperationRequest{Request: req, AttemptID: j.Attempt, ComparisonHash: j.Comparison}, PrefixHash: p,
				CapabilityHash: cap.Hash, Steps: steps, Target: j.Target.typed(), Reference: ref, Candidate: cand})
			if err != nil {
				t.Fatal(err)
			}
			or, err := record(v, "replay_observation", observationBody(o))
			if err != nil {
				t.Fatal(err)
			}
			wr, err := v.Validate("replay_observation", c[2])
			if err != nil {
				t.Fatal(err)
			}
			b1, _ := or.JSON()
			b2, _ := wr.JSON()
			if string(b1) != string(b2) {
				t.Fatal("actual worker replay codec differs frozen expectation")
			}
		}
	}
}

func TestWorkerAdmissionRefusesWrongDeclaration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	f := func(ctx context.Context) (app.DiagnosticOperations, error) {
		o, err := app.DefaultDiagnosticFactory(ctx)
		if err != nil {
			return o, err
		}
		o.Probe = func(context.Context) (api.Capability, error) {
			c := app.DefaultDiagnosticCapability()
			c.ConfigurationHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
			return c, nil
		}
		return o, nil
	}
	if s, _, err := open(ctx, f); s != nil || err == nil {
		t.Fatal("wrong registered declaration admitted")
	}
}

func TestWorkerPreparedCustodyRefusal(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	dir := t.TempDir()
	physical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	b := bundle{Key: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Generation: 1, Model: artifactFor("model", []byte("controlled model")), Mapping: artifactFor("mapping", []byte("controlled mapping"))}
	p := filepath.Join(physical, "prepared-"+b.Key)
	if err = os.Mkdir(p, 0700); err != nil {
		t.Fatal(err)
	}
	if err = writeExclusive(filepath.Join(p, "model"), []byte("controlled model")); err != nil {
		t.Fatal(err)
	}
	if err = writeExclusive(filepath.Join(p, "mapping"), []byte("controlled mapping")); err != nil {
		t.Fatal(err)
	}
	if err = verifiedBundle(ctx, physical, b); err != nil {
		t.Fatal(err)
	}
	if err = writeExclusive(filepath.Join(p, "model"), []byte("replacement")); err == nil {
		t.Fatal("existing artifact replaced")
	}
	if err = os.WriteFile(filepath.Join(p, "mapping"), []byte("changed map"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = verifiedBundle(ctx, physical, b); err == nil {
		t.Fatal("changed mapping accepted")
	}
	if safeID("../outside") || safeID("a/b") || safeID(".") || safeID("..") {
		t.Fatal("unsafe worker job path accepted")
	}
}
