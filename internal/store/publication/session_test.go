package publication

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/sqlite"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

func frozenT2Binding() wire.RequestBinding {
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

func frozenReplayBinding() core.ReplayIdentity {
	const sim = "769cf0d02488f80a765e5f54d28fb61e0c0bc688d65db5a107439bc0db598eec"
	return core.ReplayIdentity{
		CapabilityHash: fixtureCapabilityHash,
		Reference:      core.SideExecutionIdentity{ObserverHash: "838bf5a992080fa16f592595c63123c415e797b13ee4ec559acf587b03d44fb8", InvocationID: "example_T2_reference", SimulatorBuild: sim},
		Candidate:      core.SideExecutionIdentity{ObserverHash: "b19ed6fe3c90b43e98374d4996700dc9a5935539cb0258b88c95f6baa19bc145", InvocationID: "example_T2_candidate", SimulatorBuild: sim},
	}
}

const fixtureCapabilityHash = "ac16c3e7e68d3aa90f586a9b82dca1dbeda7cb6e1a8d43f1dd8c69a75d6df7c4"

type synthetic struct {
	v                              *wire.Validator
	request, proposal, observation wire.Record
	binding                        wire.RequestBinding
	search                         wire.ProposalBinding
	replay                         core.ReplayIdentity
}

// All source/observation facts in this fixture are synthetic frozen D0 values.
// Only file/SQLite/ACK/pipe behavior here is actually observed natively.
func loadSynthetic(t *testing.T) synthetic {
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
	b := frozenT2Binding()
	return synthetic{v: v, request: read("request", 0), proposal: read("worker", 16), observation: read("replay_observation", 2), binding: b, replay: frozenReplayBinding(),
		search: wire.ProposalBinding{WorkerID: "w1", JobID: "search1", RunID: b.Identity.RunID, AttemptID: b.Identity.AttemptID, ComparisonHash: b.Identity.ComparisonHash,
			SearchBuild: "f191c6da2e2d983ad000ff9fc42aaabf7d4cd77082fb43a1d51f6118239ab60b", ToolRunID: "example_T2_search"}}
}

func openFixture(t *testing.T, d string) (*sqlite.Store, *local.Publisher) {
	t.Helper()
	if err := os.Chmod(d, 0700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(d, "artifacts")
	if err := os.Mkdir(p, 0700); err != nil && !os.IsExist(err) {
		t.Fatal(err)
	}
	s, err := sqlite.Open(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	files, err := local.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = files.Close() })
	return s, files
}

func fixtureOffer(b wire.RequestBinding, c Clock, budgetUS int64) (sqlite.Run, sqlite.Offer) {
	id := b.Identity
	return sqlite.Run{ID: id.RunID, Manifest: fmt.Sprintf("%x", sha256.Sum256([]byte("synthetic offered manifest"))), Profile: "synthetic diagnostic only", BudgetUS: budgetUS},
		sqlite.Offer{Run: id.RunID, Request: id.RequestID, Candidate: id.CandidateID, ReleaseUS: c.ReleaseUS()}
}

func admit(t *testing.T, f synthetic, s store, files *local.Publisher, budgetUS int64) (*Session, Clock, sqlite.Run, sqlite.Offer) {
	t.Helper()
	c := StartClock()
	r, o := fixtureOffer(f.binding, c, budgetUS)
	sess, err := newSession(context.Background(), s, files, f.v, c, r, o, f.request, f.binding)
	if err != nil {
		t.Fatal(err)
	}
	return sess, c, r, o
}

func publish(se *Session, f synthetic, w *wire.DeadlineWriter) (Observation, error) {
	return se.PublishObserved(context.Background(), f.proposal, f.search, f.observation, f.replay, w)
}

func pipe(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close(); _ = w.Close() })
	return r, w
}

func readEOFWithoutResult(t *testing.T, r, w *os.File) {
	t.Helper()
	_ = w.Close()
	b, err := io.ReadAll(r)
	if err != nil || len(b) != 0 {
		t.Fatalf("unexpected terminal bytes %d %v", len(b), err)
	}
}

func recoverState(t *testing.T, s *sqlite.Store, id string) sqlite.Recovery {
	t.Helper()
	st, err := s.Recover(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

type capturedPipe struct {
	*os.File
	observed bytes.Buffer
}

func (r *capturedPipe) Read(p []byte) (int, error) {
	n, err := r.File.Read(p)
	_, _ = r.observed.Write(p[:n])
	return n, err
}

func TestCurrentPublicationActualFileSQLAndCaller(t *testing.T) {
	f := loadSynthetic(t)
	d := t.TempDir()
	s, files := openFixture(t, d)
	// Caller origin is separately captured before the producer's offer.
	callerClock := wire.StartCallerClock()
	se, c, run, offer := admit(t, f, s, files, 2000000)
	caller, err := wire.NewCaller(callerClock, core.CallerBinding{RequestIdentity: f.binding.Identity, Authority: f.binding.Authority, CapabilityHash: f.replay.CapabilityHash,
		ProducerDeadline: core.Micros(run.BudgetUS - offer.ReleaseUS), CallerCutoff: 2000000})
	if err != nil {
		t.Fatal(err)
	}
	pr, pw := pipe(t)
	out, err := publish(se, f, wire.NewDeadlineWriter(pw))
	if err != nil || !out.ACKObserved || out.Delivery != "complete" || out.ReadyUS < out.ValidatedUS || out.ValidatedUS < out.ReplayUS {
		t.Fatalf("current publish %+v %v", out, err)
	}
	reader := &capturedPipe{File: pr}
	observed, err := caller.Receive(wire.NewFrameReader(reader), f.v)
	if err != nil || observed != "accepted_authorized" || caller.Decision() != core.DecisionReject {
		t.Fatalf("independent caller %s %s %v", observed, caller.Decision(), err)
	}
	state := recoverState(t, s, f.binding.Identity.AttemptID)
	if state.Evidence == nil || state.Intent == nil || state.Provenance == nil || state.Current == nil ||
		*state.Current != se.current || state.Intent.DecisionID != out.DecisionID || state.Evidence.ID != out.EvidenceID || state.Delivery != "complete" || state.Abandoned ||
		state.DeliveryFrameDigest != fmt.Sprintf("%x", sha256.Sum256(reader.observed.Bytes())) || state.Provenance.RefInvocation != f.replay.Reference.InvocationID || state.Provenance.CandInvocation != f.replay.Candidate.InvocationID || state.Provenance.SearchJob != f.search.JobID {
		t.Fatalf("durable current state %+v", state)
	}
	for _, entry := range []struct {
		art  sqlite.Artifact
		kind string
	}{{state.Evidence.Witness, "witness"}, {state.Evidence.Replay, "replay_observation"}} {
		art := entry.art
		path := filepath.Join(d, "artifacts", "sha256", art.Digest[:2], art.Digest)
		b, err := os.ReadFile(path)
		if err != nil || int64(len(b)) != art.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != art.Digest {
			t.Fatalf("actual bytes %s %v", entry.kind, err)
		}
		record, err := f.v.Validate(entry.kind, b)
		if err != nil {
			t.Fatal(err)
		}
		if entry.kind == "witness" {
			prefix, err := wire.WitnessPrefixIdentity(record)
			if err != nil || prefix != state.Provenance.PrefixHash {
				t.Fatalf("witness exact prefix %s %v", prefix, err)
			}
			var witness struct {
				Check  struct{ Reference, Candidate string }
				Replay struct {
					ReplayArtifact struct {
						SHA256 string
						Bytes  int64
					} `json:"replay_artifact"`
				}
			}
			if err := json.Unmarshal(b, &witness); err != nil || witness.Check.Reference != "1" || witness.Check.Candidate != "0" ||
				witness.Replay.ReplayArtifact.SHA256 != state.Evidence.Replay.Digest || witness.Replay.ReplayArtifact.Bytes != state.Evidence.Replay.Bytes {
				t.Fatalf("witness mismatch %+v %v", witness, err)
			}
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	saved := recoverState(t, reopened, f.binding.Identity.AttemptID)
	if saved.Intent == nil || *saved.Intent != *state.Intent || saved.Provenance == nil || *saved.Provenance != *state.Provenance {
		t.Fatalf("changed recovery %+v", saved)
	}
	if _, err := New(context.Background(), reopened, files, f.v, c, run, offer, f.request, f.binding); err == nil {
		t.Fatal("recovery reopened a live attempt")
	}
	// A recovered state or a second call cannot manufacture new delivery.
	if _, err := publish(se, f, wire.NewDeadlineWriter(pw)); !errors.Is(err, ErrClosed) {
		t.Fatal("duplicate publication not closed", err)
	}
	t.Logf("observed actual ACK/use/file+SQL recovery and separately accepted pipe frame replay=%d validated=%d ready=%d deadline=%d", out.ReplayUS, out.ValidatedUS, out.ReadyUS, se.current.CutoffUS)
}

func TestNoCurrentBindingOrExpiredNoBytes(t *testing.T) {
	for _, mode := range []string{"wrong replay", "wrong search", "wrong review", "old cutoff", "cancelled", "fixture bypass"} {
		t.Run(mode, func(t *testing.T) {
			f := loadSynthetic(t)
			d := t.TempDir()
			s, files := openFixture(t, d)
			if mode == "wrong review" {
				c := StartClock()
				r, o := fixtureOffer(f.binding, c, 1000000)
				bad := f.binding
				bad.Identity.CandidateReviewHash = fmt.Sprintf("%064d", 0)
				if _, err := New(context.Background(), s, files, f.v, c, r, o, f.request, bad); err == nil {
					t.Fatal("incorrect independent review admitted")
				}
				st := recoverState(t, s, f.binding.Identity.AttemptID)
				if st.Current != nil || st.Intent != nil {
					t.Fatal("wrong request created durable current history")
				}
				return
			}
			se, _, _, _ := admit(t, f, s, files, 1000000)
			pr, pw := pipe(t)
			ctx := context.Background()
			switch mode {
			case "wrong replay":
				f.replay.Candidate.InvocationID = "another_invocation"
			case "wrong search":
				f.search.SearchBuild = fmt.Sprintf("%064d", 0)
			case "old cutoff":
				time.Sleep(time.Until(se.cutoff) + time.Millisecond)
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "fixture bypass":
				body := "{}"
				in := sqlite.Intent{Attempt: se.current.ID, Body: body, DecisionID: fmt.Sprintf("%x", sha256.Sum256([]byte("rtlfilter.result/1\n"+body))),
					Status: "NO_CONCLUSION", Reason: "cancelled", CutoffUS: se.current.CutoffUS}
				if _, err := s.CommitValidatedDecision(ctx, nil, in); err == nil {
					t.Fatal("fixture API bypassed typed binding")
				}
				readEOFWithoutResult(t, pr, pw)
				return
			}
			if out, err := se.PublishObserved(ctx, f.proposal, f.search, f.observation, f.replay, wire.NewDeadlineWriter(pw)); err == nil || out.ACKObserved || out.Delivery != "" {
				t.Fatalf("unexpected current output %+v %v", out, err)
			}
			state := recoverState(t, s, se.current.ID)
			if state.Intent != nil || state.Evidence != nil || state.Provenance != nil {
				t.Fatalf("unexpected durable records %+v", state)
			}
			entries, err := os.ReadDir(filepath.Join(d, "artifacts", "sha256"))
			if err != nil || len(entries) != 0 {
				t.Fatalf("unexpected artifact files %d %v", len(entries), err)
			}
			readEOFWithoutResult(t, pr, pw)
		})
	}
}

type ackControl struct {
	*sqlite.Store
	mode string
}

func (a ackControl) CommitCurrentDecision(ctx context.Context, c sqlite.CurrentAttempt, d *wire.PublicationDraft, v int64) (sqlite.Ack, error) {
	ack, err := a.Store.CommitCurrentDecision(ctx, c, d, v)
	if err != nil {
		return ack, err
	}
	switch a.mode {
	case "late":
		<-ctx.Done()
		return ack, nil // controlled delayed OBSERVATION of an actual successful underlying transaction
	case "lost":
		return sqlite.Ack{}, errors.New("controlled loss of ACK after actual successful commit")
	case "duplicate":
		return a.Store.CommitCurrentDecision(ctx, c, d, v) // actual idempotent existing readback, not fresh ACK
	}
	return ack, err
}

func TestCurrentLostLateAndRecoveredACKNoDelivery(t *testing.T) {
	for _, mode := range []string{"late", "lost", "duplicate"} {
		t.Run(mode, func(t *testing.T) {
			f := loadSynthetic(t)
			s, files := openFixture(t, t.TempDir())
			se, _, _, _ := admit(t, f, ackControl{s, mode}, files, 1000000)
			pr, pw := pipe(t)
			out, err := publish(se, f, wire.NewDeadlineWriter(pw))
			if err == nil || out.Delivery != "" || out.ACKObserved != (mode == "late") {
				t.Fatalf("unsafe ACK %+v %v", out, err)
			}
			st := recoverState(t, s, se.current.ID)
			if st.Intent == nil || st.Evidence == nil || st.Provenance == nil || st.Delivery != "" || st.Abandoned != (mode == "late") {
				t.Fatalf("unexpected real durable history %+v", st)
			}
			if _, err := publish(se, f, wire.NewDeadlineWriter(pw)); !errors.Is(err, ErrClosed) {
				t.Fatal("duplicate publish permitted", err)
			}
			readEOFWithoutResult(t, pr, pw)
			t.Logf("%s control: actual durable intent retained, abandoned=%v; no bytes", mode, st.Abandoned)
		})
	}
}

func TestCurrentPossibleDeliveryAndIndependentCallerCutoff(t *testing.T) {
	for _, mode := range []string{"closed reader", "independent late caller"} {
		t.Run(mode, func(t *testing.T) {
			f := loadSynthetic(t)
			s, files := openFixture(t, t.TempDir())
			callerClock := wire.StartCallerClock()
			se, _, _, _ := admit(t, f, s, files, 2000000)
			pr, pw := pipe(t)
			if mode == "closed reader" {
				_ = pr.Close()
			}
			if mode == "independent late caller" {
				time.Sleep(10 * time.Millisecond)
			}
			out, err := publish(se, f, wire.NewDeadlineWriter(pw))
			st := recoverState(t, s, se.current.ID)
			if !out.ACKObserved || st.Intent == nil || st.Abandoned {
				t.Fatalf("unexpected intent %+v %+v", out, st)
			}
			if mode == "closed reader" {
				if err == nil || out.Delivery != "unknown" || st.Delivery != "unknown" {
					t.Fatalf("unsafe output failure %+v %v", out, err)
				}
			} else {
				if err != nil || out.Delivery != "complete" {
					t.Fatalf("bad producer %+v %v", out, err)
				}
				caller, err := wire.NewCaller(callerClock, core.CallerBinding{RequestIdentity: f.binding.Identity, Authority: f.binding.Authority, CapabilityHash: f.replay.CapabilityHash,
					ProducerDeadline: core.Micros(se.current.CutoffUS), CallerCutoff: 1000})
				if err != nil {
					t.Fatal(err)
				}
				_, _ = caller.Receive(wire.NewFrameReader(pr), f.v)
				if caller.Decision() != core.DecisionPending || caller.Finish(true, true) != core.DecisionFallback {
					t.Fatal("late independent caller rejected candidate")
				}
			}
			if _, err := publish(se, f, wire.NewDeadlineWriter(pw)); !errors.Is(err, ErrClosed) {
				t.Fatal("duplicate publish permitted", err)
			}
		})
	}
}

type crashACK struct{ *sqlite.Store }

func (a crashACK) CommitCurrentDecision(ctx context.Context, c sqlite.CurrentAttempt, d *wire.PublicationDraft, v int64) (sqlite.Ack, error) {
	ack, err := a.Store.CommitCurrentDecision(ctx, c, d, v)
	if err != nil {
		return ack, err
	}
	// Separate owned FD; the parent SIGKILLs the actual child before the
	// covering current ACK becomes observed by the live publication consumer.
	barrier := os.NewFile(3, "current-ack-barrier")
	if _, err = barrier.Write([]byte{1}); err != nil {
		return sqlite.Ack{}, err
	}
	time.Sleep(30 * time.Second)
	return sqlite.Ack{}, errors.New("parent did not kill")
}

func TestCurrentPublicationCrashChild(t *testing.T) {
	d := os.Getenv("RTL_CURRENT_ACK_CRASH_DIR")
	if d == "" {
		t.Skip("self-exec fixture only")
	}
	f := loadSynthetic(t)
	s, files := openFixture(t, d)
	se, _, _, _ := admit(t, f, crashACK{s}, files, 2000000)
	result := os.NewFile(4, "result-output")
	_, err := publish(se, f, wire.NewDeadlineWriter(result))
	t.Fatalf("unexpected live child result %v", err)
}

func TestCurrentCrashBeforeACKAfterActualCommit(t *testing.T) {
	d := t.TempDir()
	br, bw := pipe(t)
	pr, pw := pipe(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child := exec.Command(exe, "-test.run=^TestCurrentPublicationCrashChild$")
	child.Env = append(os.Environ(), "RTL_CURRENT_ACK_CRASH_DIR="+d)
	child.ExtraFiles = []*os.File{bw, pw}
	var logFile *os.File
	logFile, err = os.Create(filepath.Join(d, "child.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer logFile.Close()
	child.Stdout, child.Stderr = logFile, logFile
	if err = child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()
	_ = bw.Close()
	_ = pw.Close()
	if err = br.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	marker := []byte{0}
	if _, err = io.ReadFull(br, marker); err != nil || marker[0] != 1 {
		b, _ := os.ReadFile(logFile.Name())
		t.Fatalf("missing actual current post-commit barrier %v: %s", err, b)
	}
	if err = child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err = child.Wait(); err == nil {
		t.Fatal("expected killed child")
	}
	if st, ok := child.ProcessState.Sys().(syscall.WaitStatus); !ok || !st.Signaled() || st.Signal() != syscall.SIGKILL {
		t.Fatalf("not actually killed %v", child.ProcessState)
	}
	if err = pr.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(pr)
	if err != nil || len(data) != 0 {
		t.Fatalf("unexpected result bytes %d %v", len(data), err)
	}
	s, files := openFixture(t, d)
	f := loadSynthetic(t)
	st := recoverState(t, s, f.binding.Identity.AttemptID)
	if st.Evidence == nil || st.Intent == nil || st.Provenance == nil || st.Abandoned || st.Delivery != "" {
		t.Fatalf("lost ACK actual crash state %+v", st)
	}
	for _, a := range []sqlite.Artifact{st.Evidence.Witness, st.Evidence.Replay} {
		if err = files.Verify(context.Background(), local.Ref{SHA256: a.Digest, Bytes: a.Bytes}); err != nil {
			t.Fatal(err)
		}
	}
	t.Log("actual SIGKILL: current evidence+provenance+intent durable; no caller frame, not abandoned, ACK never observed; recovery cannot publish")
}

func TestCurrentCorruptArtifactRefusedBeforeSQL(t *testing.T) {
	f := loadSynthetic(t)
	d := t.TempDir()
	s, files := openFixture(t, d)
	se, _, _, _ := admit(t, f, s, files, 1000000)
	raw, err := f.observation.JSON()
	if err != nil {
		t.Fatal(err)
	}
	ref := local.Ref{SHA256: fmt.Sprintf("%x", sha256.Sum256(raw)), Bytes: int64(len(raw))}
	if err = files.Publish(context.Background(), bytes.NewReader(raw), ref); err != nil {
		t.Fatal(err)
	}
	actual := filepath.Join(d, "artifacts", "sha256", ref.SHA256[:2], ref.SHA256)
	// Test-only fault injection: same filename/length but wrong current bytes.
	raw[0] ^= 1
	if err = os.Chmod(actual, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(actual, raw, 0400); err != nil {
		t.Fatal(err)
	}
	if err = os.Chmod(actual, 0400); err != nil {
		t.Fatal(err)
	}
	pr, pw := pipe(t)
	out, err := publish(se, f, wire.NewDeadlineWriter(pw))
	if err == nil || out.ACKObserved || out.Delivery != "" {
		t.Fatalf("corrupt artifact admitted %+v %v", out, err)
	}
	st := recoverState(t, s, se.current.ID)
	if st.Intent != nil || st.Evidence != nil || st.Provenance != nil {
		t.Fatalf("unexpected corrupt artifact SQL %+v", st)
	}
	b, err := os.ReadFile(actual)
	if err != nil || !bytes.Equal(b, raw) {
		t.Fatalf("corrupt existing digest path overwritten %v", err)
	}
	readEOFWithoutResult(t, pr, pw)
	t.Log("actual same-length wrong-byte digest name failed readback; not overwritten, no evidence/intent or frame")
}

func TestCurrentBlockedNativePipeNoRetry(t *testing.T) {
	f := loadSynthetic(t)
	s, files := openFixture(t, t.TempDir())
	se, _, _, _ := admit(t, f, s, files, 1000000)
	pr, pw := pipe(t)
	_ = pr // keep receiver open but deliberately not reading
	if err := pw.SetWriteDeadline(time.Now().Add(20 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	fill := make([]byte, 4<<20)
	n, err := pw.Write(fill)
	if n == 0 || err == nil || !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("native pipe pressure unavailable: %d %v", n, err)
	}
	out, err := publish(se, f, wire.NewDeadlineWriter(pw))
	if err == nil || !out.ACKObserved || out.Delivery != "unknown" {
		t.Fatalf("blocked current handoff %+v %v", out, err)
	}
	state := recoverState(t, s, se.current.ID)
	if state.Intent == nil || state.Abandoned || state.Delivery != "unknown" || state.DeliveryFrameDigest != "" {
		t.Fatalf("unsafe blocked delivery state %+v", state)
	}
	if _, err := publish(se, f, wire.NewDeadlineWriter(pw)); !errors.Is(err, ErrClosed) {
		t.Fatal("retry after possible delivery", err)
	}
	t.Logf("actual native pipe full after %d bytes; current ACK ready=%dus deadline=%dus, possible delivery recorded unknown with no retry", n, out.ReadyUS, se.current.CutoffUS)
}
