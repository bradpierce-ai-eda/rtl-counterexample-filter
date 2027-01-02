package adaptertest

// This development-only fixture joins the actual controlled typed adapter,
// durable publication and independent caller lower seams. It must not be a
// runtime factory or an authority for native source/replay trust.
import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/publication"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/store/sqlite"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/wire"
)

const publicationModeKey = "RTLFILTER_TYPED_PUBLICATION_CHILD"
const publicationRootKey = "RTLFILTER_TYPED_PUBLICATION_ROOT"
const controlledProducerUS = 30_000_000
const controlledCallerUS = 4_000_000

func fixtureValue(width int, bits string) map[string]any {
	return map[string]any{"width": width, "bits": bits}
}
func fixtureTarget(t api.Target) map[string]any {
	return map[string]any{"step": t.Step, "event": t.Event, "output": t.Output, "bit": t.Bit}
}
func fixtureSteps(steps []api.Step) []map[string]any {
	out := make([]map[string]any, 0, len(steps))
	for _, step := range steps {
		bindings := make([]map[string]any, 0, len(step.Inputs))
		for _, b := range step.Inputs {
			bindings = append(bindings, map[string]any{"port": b.Port, "value": fixtureValue(b.Value.Width(), b.Value.Bits())})
		}
		out = append(out, map[string]any{"index": step.Index, "inputs": bindings})
	}
	return out
}
func fixtureObservedFields(bindings []api.ObservedBinding) []map[string]any {
	out := make([]map[string]any, 0, len(bindings))
	for _, b := range bindings {
		out = append(out, map[string]any{"path": b.Path, "value": fixtureValue(b.Value.Width(), b.Value.Bits())})
	}
	return out
}
func fixtureSide(side api.ObservationSide) map[string]any {
	samples := make([]map[string]any, 0, len(side.Samples))
	for _, sample := range side.Samples {
		samples = append(samples, map[string]any{"index": sample.Index, "event": sample.Event, "sim_ns": sample.SimNS,
			"inputs": fixtureObservedFields(sample.Inputs), "outputs": fixtureObservedFields(sample.Outputs), "signals": fixtureObservedFields(sample.Signals)})
	}
	out := map[string]any{"context_hash": side.ContextHash, "review_hash": side.ReviewHash, "observer_hash": side.ObserverHash,
		"invocation_id": side.InvocationID, "simulator_build": side.SimulatorBuild, "completion": side.Completion, "samples": samples}
	if side.ExitCode != nil {
		out["exit_code"] = *side.ExitCode
	}
	return out
}

func fixtureRecord(v *wire.Validator, kind string, body map[string]any) (wire.Record, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return wire.Record{}, err
	}
	return v.Validate(kind, raw)
}

// Encode the actually returned typed values, not a substitute observation or
// terminal record loaded from the frozen catalog. These small fixture encoders
// are only used after the common oracle accepts; native worker conversion and
// raw tool trace custody remain separate operational qualifications.
func diagnosticPublicationRecords(ctx context.Context, budget *local.Budget, v *wire.Validator, c diagnosticCase, o diagnosticObserved, root string) (wire.Record, wire.Record, wire.ProposalBinding, core.ReplayIdentity, error) {
	p := o.proposal
	r := o.replay
	steps := fixtureSteps(p.Steps)
	target := fixtureTarget(p.Target)
	trace, err := json.Marshal(map[string]any{"fixture": "controlled_typed_proposal", "steps": steps, "target": target,
		"comparison_hash": p.ComparisonHash, "search_build": p.SearchBuild, "tool_run_id": p.ToolRunID})
	if err != nil || len(trace) == 0 || len(trace) > wire.MaxRecordBytes {
		return wire.Record{}, wire.Record{}, wire.ProposalBinding{}, core.ReplayIdentity{}, errors.New("controlled trace codec")
	}
	// Real private fixture bytes, distinct from the durable evidence store.
	// This is explicitly not a native engine's trace.
	path := filepath.Join(root, "controlled-trace.json")
	permit, err := budget.Reserve(ctx, local.Allocation{Files: []int64{int64(len(trace))}})
	if err != nil {
		return wire.Record{}, wire.Record{}, wire.ProposalBinding{}, core.ReplayIdentity{}, err
	}
	writeErr := os.WriteFile(path, trace, 0600)
	reconcile, done := context.WithTimeout(context.Background(), 500*time.Millisecond)
	_, finishErr := permit.Finish(reconcile)
	done()
	if err := errors.Join(writeErr, finishErr); err != nil {
		return wire.Record{}, wire.Record{}, wire.ProposalBinding{}, core.ReplayIdentity{}, err
	}
	actual, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(actual, trace) {
		return wire.Record{}, wire.Record{}, wire.ProposalBinding{}, core.ReplayIdentity{}, errors.New("controlled trace readback")
	}
	search := wire.ProposalBinding{WorkerID: "fixture_w1", JobID: "fixture_search1", RunID: c.identity.RunID,
		AttemptID: c.identity.AttemptID, ComparisonHash: c.identity.ComparisonHash, SearchBuild: c.searchBuild, ToolRunID: c.run}
	proposal, err := fixtureRecord(v, "worker", map[string]any{
		"kind": "worker", "schema_version": 1, "protocol": api.WorkerProtocol, "worker_id": search.WorkerID,
		"seq": 2, "message": "done", "run_id": p.RunID, "attempt_id": p.AttemptID, "comparison_hash": p.ComparisonHash,
		"job_id": search.JobID, "action": "search", "outcome": "proposal",
		"proposal": map[string]any{"comparison_hash": p.ComparisonHash, "search_build": p.SearchBuild, "tool_run_id": p.ToolRunID,
			"steps": steps, "target": target, "raw_trace": map[string]any{"kind": "raw_trace", "sha256": fmt.Sprintf("%x", sha256.Sum256(actual)), "bytes": len(actual)}}})
	replay := core.ReplayIdentity{CapabilityHash: capabilitySHA, Reference: sideIdentity(c.expected.Reference), Candidate: sideIdentity(c.expected.Candidate)}
	if err != nil {
		return wire.Record{}, wire.Record{}, search, replay, err
	}
	observation, err := fixtureRecord(v, "replay_observation", map[string]any{
		"kind": "replay_observation", "schema_version": 1, "run_id": r.RunID, "request_id": r.RequestID, "attempt_id": r.AttemptID,
		"comparison_hash": r.ComparisonHash, "capability_hash": r.CapabilityHash, "prefix_hash": r.PrefixHash,
		"target": fixtureTarget(r.Target), "reference": fixtureSide(r.Reference), "candidate": fixtureSide(r.Candidate)})
	if err != nil {
		return wire.Record{}, wire.Record{}, search, replay, err
	}
	decoded, err := wire.TypedReplay(observation)
	if err != nil || !reflect.DeepEqual(decoded, r) {
		return wire.Record{}, wire.Record{}, search, replay, errors.New("controlled replay roundtrip mismatch")
	}
	decodedSteps, decodedTarget, decodedPrefix, err := wire.TypedProposal(proposal)
	if err != nil || !reflect.DeepEqual(decodedSteps, p.Steps) || decodedTarget != p.Target || decodedPrefix != c.expected.PrefixHash {
		return wire.Record{}, wire.Record{}, search, replay, errors.New("controlled proposal roundtrip mismatch")
	}
	return proposal, observation, search, replay, nil
}

// Stdout inherited at exec can be blocking/non-pollable. Establish a
// pollable duplicate before NewFile; never call File.Fd on it. The same
// physical pipe is owned by this test child, not shared with another writer.
func publicationOutput() (*os.File, error) {
	fd, err := syscall.Dup(1)
	if err != nil {
		return nil, err
	}
	syscall.CloseOnExec(fd)
	if err := syscall.SetNonblock(fd, true); err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	f := os.NewFile(uintptr(fd), "fixture-result-pipe")
	if f == nil {
		_ = syscall.Close(fd)
		return nil, errors.New("fixture pipe ownership")
	}
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeNamedPipe == 0 {
		_ = f.Close()
		return nil, errors.New("fixture result must be a pipe")
	}
	if err := f.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

func publicationFixtureCase(s diagnosticSuite, mode string) (diagnosticCase, error) {
	if mode == "complete_T4" {
		return s.cases[1], nil
	}
	c := s.cases[0]
	if mode != "reference_only" {
		return c, nil
	}
	// A controlled explicit derivative of T2 (not an altered frozen
	// fixture). Independently retain source/review/target and the known
	// legal a=1111 input; rebind the exact changed authority/identities
	// before either private callback or caller receives the request.
	var request, comparison map[string]json.RawMessage
	raw, err := c.requestRecord.JSON()
	if err != nil || json.Unmarshal(raw, &request) != nil || json.Unmarshal(request["comparison"], &comparison) != nil {
		return c, errors.New("reference-only fixture structure")
	}
	comparison["authority"] = json.RawMessage(`"reference_only"`)
	// Attempt identity is run/request/candidate, not comparison authority.
	// Use a distinct controlled run rather than materializing conflicting
	// comparison identities under the original attempt.
	request["run_id"] = json.RawMessage(`"example_T2_reference_only"`)
	request["comparison"], err = json.Marshal(comparison)
	if err != nil {
		return c, err
	}
	raw, err = json.Marshal(request)
	if err != nil {
		return c, err
	}
	c.requestRecord, err = s.v.Validate("request", raw)
	if err != nil {
		return c, err
	}
	identities, err := wire.RequestIdentity(c.requestRecord)
	if err != nil || identities.Comparison == c.identity.ComparisonHash || identities.Attempt == c.identity.AttemptID ||
		identities.ReferenceContext != c.identity.ReferenceHash || identities.CandidateContext != c.identity.CandidateHash ||
		identities.ReferenceReview != c.identity.ReferenceReviewHash || identities.CandidateReview != c.identity.CandidateReviewHash {
		return c, errors.New("reference-only changed identity fixture")
	}
	c.identity.RunID = "example_T2_reference_only"
	c.identity.ComparisonHash, c.identity.AttemptID = identities.Comparison, identities.Attempt
	c.binding.Identity, c.binding.Authority = c.identity, api.ReferenceOnly
	c.request, err = wire.CheckCurrentRequest(c.requestRecord, c.binding)
	if err != nil {
		return c, err
	}
	c.expected.RunID = c.identity.RunID
	c.expected.ComparisonHash, c.expected.AttemptID = identities.Comparison, identities.Attempt
	b, _ := api.NewBinaryValue(4, "1111")
	steps := []api.Step{{Index: 0, Inputs: []api.Binding{{Port: "a", Value: b}}}}
	c.expected.PrefixHash, err = wire.PrefixIdentityForSteps(identities.Comparison, steps)
	return c, err
}

func withBadObservation(f app.DiagnosticOperationFactory) app.DiagnosticOperationFactory {
	return wrapOperations(f, func(o *app.DiagnosticOperations) {
		replay := o.Replay
		o.Replay = func(ctx context.Context, in api.DiagnosticReplayInput) (api.ReplayObservation, error) {
			out, err := replay(ctx, in)
			if err == nil {
				out.Candidate.Samples[0].Outputs[0].Value, _ = api.NewObservedValue(1, "x")
			}
			return out, err
		}
	})
}
func withStaleSearch(f app.DiagnosticOperationFactory) app.DiagnosticOperationFactory {
	return wrapOperations(f, func(o *app.DiagnosticOperations) {
		search := o.Search
		o.Search = func(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
			out, err := search(ctx, in)
			out.ToolRunID = "stale_fixture_job"
			return out, err
		}
	})
}

// Separate controlled writer holds the real SQLite write lock through
// publication. This is a deliberate fault at the actual dependency, not an
// application path or counterfeit ACK. The fixture never changes the schema.
func competingWrite(ctx context.Context, dir string) (func() error, error) {
	dsn := url.URL{Scheme: "file", Path: filepath.Join(dir, "state.sqlite"), RawQuery: "mode=rw&_busy_timeout=100"}
	db, err := sql.Open("sqlite3", dsn.String())
	if err != nil {
		return nil, err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		_ = conn.Close()
		_ = db.Close()
		return nil, err
	}
	return func() error {
		_, err := conn.ExecContext(context.Background(), "ROLLBACK")
		return errors.Join(err, conn.Close(), db.Close())
	}, nil
}

func writePublicationMark(marker *os.File, b byte) error {
	n, err := marker.Write([]byte{b})
	if err != nil || n != 1 {
		return errors.New("publication fixture barrier unavailable")
	}
	return nil
}

// RunDiagnosticPublicationChild is a development-only entry in the public
// and separate private test executables. Only the explicitly selected child
// exits. No normal worker, tool invocation or native replay trust is claimed.
func RunDiagnosticPublicationChild(catalogPath string, factory app.DiagnosticOperationFactory) bool {
	mode := os.Getenv(publicationModeKey)
	if mode == "" {
		return false
	}
	if err := runPublicationChild(catalogPath, factory, mode); err != nil {
		// Test-only, redacted stage diagnostics; no private errors or paths.
		fmt.Fprintln(os.Stderr, "controlled publication fixture failed:", err)
		os.Exit(19)
	}
	// A producer may fail after handoff. The independent caller's accepted
	// decision must not reverse based on this exit status.
	os.Exit(7)
	return true
}

func runPublicationChild(catalogPath string, factory app.DiagnosticOperationFactory, mode string) (retErr error) {
	origin := time.Now()
	clock := publication.StartClock()
	ctx, cancel := context.WithDeadline(context.Background(), origin.Add(time.Duration(controlledProducerUS)*time.Microsecond))
	defer cancel()
	exe, err := os.Executable()
	if err != nil {
		return errors.New("executable discovery")
	}
	digest, err := executableIdentity(exe)
	if err != nil || digest != os.Getenv(childIdentityKey) {
		return errors.New("executable identity")
	}
	s, err := loadCatalog(catalogPath)
	if err != nil {
		return errors.New("catalog identity")
	}
	c, err := publicationFixtureCase(s, mode)
	if err != nil {
		return errors.New("independent publication fixture binding")
	}
	root := os.Getenv(publicationRootKey)
	stateDir := filepath.Join(root, "state")
	artifactDir := filepath.Join(stateDir, "artifacts")
	if root == "" {
		return errors.New("missing owned fixture root")
	}
	// The child is the single trusted allocation owner in this controlled
	// fixture. Reserve trace, actual DB transactions, journal envelope and
	// artifact writes under the same physical inventory. The deliberate
	// competing SQLite writer is a negative (not an approved second owner).
	budget, err := local.NewBudget(root, 16<<20)
	if err != nil {
		return errors.New("fixture capacity open")
	}
	defer func() {
		if err := budget.Close(); err != nil && !(mode == "db_busy" && errors.Is(err, local.ErrCapacityHold)) {
			retErr = errors.Join(retErr, errors.New("fixture capacity close"))
		}
	}()
	store, err := sqlite.OpenBudgeted(ctx, stateDir, budget, 1<<20)
	if err != nil {
		return errors.New("state open")
	}
	defer func() {
		if err := store.Close(); err != nil {
			retErr = errors.Join(retErr, errors.New("state close"))
		}
	}()
	files, err := local.OpenBudgeted(ctx, artifactDir, budget)
	if err != nil {
		return errors.New("artifact open")
	}
	defer func() {
		if err := files.Close(); err != nil {
			retErr = errors.Join(retErr, errors.New("artifact close"))
		}
	}()
	run := sqlite.Run{ID: c.identity.RunID, Manifest: fixtureSHA, Profile: "controlled lower publication", BudgetUS: controlledProducerUS}
	offer := sqlite.Offer{Run: c.identity.RunID, Request: c.identity.RequestID, Candidate: c.identity.CandidateID, ReleaseUS: 0}
	session, err := publication.New(ctx, store, files, s.v, clock, run, offer, c.requestRecord, c.binding)
	if err != nil {
		return errors.New("current publication admission")
	}
	output, err := publicationOutput()
	if err != nil {
		return errors.New("bounded publication pipe")
	}
	defer output.Close()
	writer := wire.NewDeadlineWriter(output)
	marker := os.NewFile(3, "controlled-publication-barrier")
	if marker == nil {
		return errors.New("publication fixture marker")
	}
	defer marker.Close()
	if err := writePublicationMark(marker, 'a'); err != nil {
		return err
	}

	switch mode {
	case "complete_T2", "complete_T4", "reference_only", "caller_wrong_authority", "late_caller", "db_busy", "kill_before_publication":
	case "stale_search":
		factory = withStaleSearch(factory)
	case "unknown_replay":
		factory = withBadObservation(factory)
	default:
		return errors.New("unknown fixture selection")
	}
	o, err := observeDiagnosticCase(ctx, s, c, factory)
	if mode == "stale_search" {
		if err != errProposalBinding {
			return errors.New("unexpected stale disposition")
		}
		return writePublicationMark(marker, 'n')
	}
	if mode == "unknown_replay" {
		if err != errReplay {
			return errors.New("unexpected replay disposition")
		}
		// Completed rejected replay, known no conflicting output, actual
		// negative current intent ACK precedes its one terminal frame.
		out, err := session.PublishNoConclusion(ctx, wire.ReplayFailure, writer)
		if err != nil || !out.ACKObserved || out.Delivery != "complete" || out.EvidenceID != "" {
			return errors.New("negative current publication")
		}
		return writePublicationMark(marker, 'p')
	}
	if err != nil {
		return errors.New("shared typed oracle refusal")
	}
	if err := writePublicationMark(marker, 'v'); err != nil {
		return err
	}
	if mode == "late_caller" || mode == "kill_before_publication" {
		var barrier [1]byte
		if _, err := io.ReadFull(os.Stdin, barrier[:]); err != nil || barrier[0] != 'g' {
			return errors.New("controlled publication barrier")
		}
	}
	proposal, observation, search, replay, err := diagnosticPublicationRecords(ctx, budget, s.v, c, o, root)
	if err != nil {
		return errors.New("actual typed record conversion")
	}
	var unlock func() error
	if mode == "db_busy" {
		unlock, err = competingWrite(ctx, stateDir)
		if err != nil {
			return errors.New("real competing store write")
		}
		defer func() {
			if err := unlock(); err != nil {
				retErr = errors.Join(retErr, errors.New("competing writer close"))
			}
		}()
	}
	out, err := session.PublishObserved(ctx, proposal, search, observation, replay, writer)
	if mode == "db_busy" {
		if !errors.Is(err, publication.ErrUnacknowledged) || out.ACKObserved || out.Delivery != "" {
			return errors.New("unacknowledged store incorrectly published")
		}
		return writePublicationMark(marker, 'f')
	}
	if err != nil || !out.ACKObserved || out.Delivery != "complete" || out.EvidenceID == "" || out.ReadyUS < out.ValidatedUS || out.ValidatedUS < out.ReplayUS {
		return errors.New("actual durable publication")
	}
	// A second invocation may not deliver or change a current result.
	if _, err := session.PublishObserved(ctx, proposal, search, observation, replay, writer); !errors.Is(err, publication.ErrClosed) {
		return errors.New("duplicate publication refusal")
	}
	return writePublicationMark(marker, 'p')
}

type capturedPublication struct {
	*os.File
	captured bytes.Buffer
}

func (r *capturedPublication) Read(p []byte) (int, error) {
	n, err := r.File.Read(p)
	_, _ = r.captured.Write(p[:n])
	return n, err
}

// Verify durable exact bytes independently after child wait. Recovery never
// authorizes redelivery or serves as proof of actual caller acceptance.
func verifyPublicationRecovery(t *testing.T, s diagnosticSuite, c diagnosticCase, root, mode string, frame []byte) {
	t.Helper()
	dir := filepath.Join(root, "state")
	if mode == "wrong_executable_identity" {
		if _, err := os.Lstat(filepath.Join(dir, "state.sqlite")); !errors.Is(err, os.ErrNotExist) || len(frame) != 0 {
			t.Fatal("unbound executable changed store or wrote output")
		}
		t.Log("unbound executable refused before any durable state or output")
		return
	}
	inf, err := os.Lstat(filepath.Join(dir, "state.sqlite"))
	if err != nil || !inf.Mode().IsRegular() || inf.Size() == 0 {
		t.Fatal("missing actual state file")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	store, err := sqlite.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	state, err := store.Recover(ctx, c.identity.AttemptID)
	if err != nil || state.Current == nil || state.Current.Authority != string(c.binding.Authority) {
		t.Fatalf("current attempt not independently recovered: %v", err)
	}
	if mode == "stale_search" || mode == "db_busy" || mode == "kill_before_publication" {
		if len(frame) != 0 || state.Intent != nil || state.Evidence != nil || state.Provenance != nil || state.Delivery != "" {
			t.Fatal("unresolved current attempt manufactured result or evidence")
		}
		if mode == "db_busy" {
			// Both files were durably published before the actual conflicting
			// SQLite transaction refused the commit. They are not evidence.
			count := 0
			err := filepath.WalkDir(filepath.Join(dir, "artifacts", "sha256"), func(_ string, d os.DirEntry, err error) error {
				if err == nil && d.Type().IsRegular() {
					count++
				}
				return err
			})
			if err != nil || count != 2 {
				t.Fatalf("fault did not reach actual post-file/pre-ACK boundary: files=%d err=%v", count, err)
			}
		}
		t.Logf("recovered current unresolved attempt, no evidence/intent/output: %s", mode)
		return
	}
	if len(frame) == 0 || len(frame) >= wire.MaxFrameBytes || frame[len(frame)-1] != '\n' || bytes.Count(frame, []byte{'\n'}) != 1 ||
		state.Intent == nil || state.Delivery != "complete" || state.Abandoned ||
		state.DeliveryFrameDigest != fmt.Sprintf("%x", sha256.Sum256(frame)) {
		t.Fatal("actual frame/recovered durable delivery identity mismatch")
	}
	record, err := s.v.Validate("result", frame[:len(frame)-1])
	if err != nil {
		t.Fatal(err)
	}
	resultID, err := wire.DecisionIdentity(record)
	if err != nil || resultID != state.Intent.DecisionID {
		t.Fatal("decision identity mismatch after reopen")
	}
	if mode == "unknown_replay" {
		if state.Intent.Status != "NO_CONCLUSION" || state.Intent.Reason != "replay_failure" || state.Evidence != nil || state.Provenance != nil {
			t.Fatal("negative durable terminal contains evidence or wrong reason")
		}
		t.Logf("actual negative result/intent/delivery digest %s", state.DeliveryFrameDigest)
		return
	}
	if state.Intent.Status != "MISMATCH_CONFIRMED" || state.Evidence == nil || state.Provenance == nil || state.Intent.EvidenceID != state.Evidence.ID ||
		state.Provenance.PrefixHash != c.expected.PrefixHash {
		t.Fatal("recovered mismatch provenance not current")
	}
	files, err := local.OpenExisting(filepath.Join(dir, "artifacts"))
	if err != nil {
		t.Fatal(err)
	}
	defer files.Close()
	read := func(a sqlite.Artifact, role string) wire.Record {
		t.Helper()
		if err := files.Verify(ctx, local.Ref{SHA256: a.Digest, Bytes: a.Bytes}); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(filepath.Join(dir, "artifacts", "sha256", a.Digest[:2], a.Digest))
		if err != nil || int64(len(raw)) != a.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != a.Digest {
			t.Fatal("actual artifact readback mismatch")
		}
		out, err := s.v.Validate(role, raw)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	replay := read(state.Evidence.Replay, "replay_observation")
	typed, err := wire.TypedReplay(replay)
	if err != nil || !reflect.DeepEqual(typed, c.expected) {
		t.Fatal("actual replay artifact differs from independent frozen observation")
	}
	witness := read(state.Evidence.Witness, "witness")
	prefix, err := wire.WitnessPrefixIdentity(witness)
	if err != nil || prefix != c.expected.PrefixHash {
		t.Fatal("actual witness prefix mismatch")
	}
	raw, err := witness.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		Check  struct{ Reference, Candidate string }
		Replay struct {
			Artifact struct {
				SHA256 string
				Bytes  int64
			} `json:"replay_artifact"`
		}
	}
	if json.Unmarshal(raw, &w) != nil || w.Check.Reference != "1" || w.Check.Candidate != "0" ||
		w.Replay.Artifact.SHA256 != state.Evidence.Replay.Digest || w.Replay.Artifact.Bytes != state.Evidence.Replay.Bytes {
		t.Fatal("actual witness does not link independent replay or target difference")
	}
	t.Logf("actual durable result %s, replay/witness and handoff independently read back; delivery digest %s", resultID, state.DeliveryFrameDigest)
}

// CheckDiagnosticPublicationCaller is the shared public/external consuming
// fixture. Its parent uses an independent original clock and current binding;
// the child runs the actual typed backend, store and publication via its own
// clock. One direct child per case only (not native descendant qualification).
func CheckDiagnosticPublicationCaller(t *testing.T, catalogPath, testName string) {
	t.Helper()
	s, err := loadCatalog(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	digest, err := executableIdentity(exe)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"complete_T2", "complete_T4", "reference_only", "unknown_replay", "stale_search", "db_busy", "caller_wrong_authority", "late_caller", "kill_before_publication", "wrong_executable_identity"} {
		t.Run(mode, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(root, 0700); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(root, "state")
			if err := os.MkdirAll(filepath.Join(dir, "artifacts"), 0700); err != nil {
				t.Fatal(err)
			}
			outputR, outputW := fixturePipe(t)
			inputR, inputW := fixturePipe(t)
			markerR, markerW := fixturePipe(t)
			c, err := publicationFixtureCase(s, mode)
			if err != nil {
				t.Fatal(err)
			}
			authority := c.binding.Authority
			if mode == "caller_wrong_authority" {
				authority = api.ReferenceOnly
			}
			clock := wire.StartCallerClock()
			callerCutoff := time.Now().Add(time.Duration(controlledCallerUS) * time.Microsecond)
			cleanupCutoff := callerCutoff.Add(4 * time.Second)
			caller, err := wire.NewCaller(clock, core.CallerBinding{RequestIdentity: c.identity, Authority: authority,
				CapabilityHash: capabilitySHA, ProducerDeadline: controlledProducerUS, CallerCutoff: controlledCallerUS})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithDeadline(context.Background(), cleanupCutoff)
			defer cancel()
			cmd := exec.CommandContext(ctx, exe, "-test.run=^"+testName+"$")
			childMode, childDigest := mode, digest
			if mode == "wrong_executable_identity" {
				childMode, childDigest = "complete_T2", "unbound"
			}
			cmd.Env = []string{publicationModeKey + "=" + childMode, publicationRootKey + "=" + root, childIdentityKey + "=" + childDigest,
				"RTLFILTER_FROZEN_CATALOG=" + catalogPath, "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}
			var childDiagnostics bytes.Buffer
			cmd.Stdin, cmd.Stdout, cmd.Stderr, cmd.ExtraFiles = inputR, outputW, &childDiagnostics, []*os.File{markerW}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			waited := false
			defer func() {
				if !waited {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
			_ = inputR.Close()
			_ = outputW.Close()
			_ = markerW.Close()
			if err := markerR.SetReadDeadline(callerCutoff); err != nil {
				t.Fatal(err)
			}
			var prefix []byte
			if mode == "late_caller" || mode == "kill_before_publication" {
				marks := make([]byte, 2)
				if _, err := io.ReadFull(markerR, marks); err != nil || string(marks) != "av" {
					t.Fatal("actual current admission and checked callback barrier absent", err)
				}
				prefix = marks
				if mode == "kill_before_publication" {
					if err := cmd.Process.Kill(); err != nil {
						t.Fatal(err)
					}
				}
			}
			captured := &capturedPublication{File: outputR}
			reader := wire.NewFrameReader(captured)
			received, readErr := caller.Receive(reader, s.v)
			switch mode {
			case "complete_T2", "complete_T4":
				if readErr != nil || received != "accepted_authorized" || caller.Decision() != core.DecisionReject {
					t.Fatalf("actual caller did not accept current frame: %q %v %s", received, readErr, caller.Decision())
				}
			case "reference_only":
				if readErr != nil || received != "accepted_reference_only" || caller.Decision() != core.DecisionPending {
					t.Fatalf("reference-only result incorrectly authorized or refused: %q %v", received, readErr)
				}
			case "unknown_replay":
				if readErr != nil || received != "no_conclusion" || caller.Decision() != core.DecisionPending {
					t.Fatalf("negative result wrong caller disposition: %q %v", received, readErr)
				}
			case "caller_wrong_authority":
				if readErr != nil || received != "invalid" || caller.Decision() != core.DecisionPending {
					t.Fatalf("unauthorized acceptance: %q %v", received, readErr)
				}
			case "stale_search", "db_busy", "kill_before_publication", "wrong_executable_identity":
				if !errors.Is(readErr, io.EOF) || caller.Decision() != core.DecisionPending {
					t.Fatalf("unacknowledged or unresolved attempt gave output: %q %v", received, readErr)
				}
			case "late_caller":
				if !errors.Is(readErr, wire.ErrFrameTimeout) || caller.Decision() != core.DecisionPending {
					t.Fatalf("independent original caller cutoff not observed: %q %v", received, readErr)
				}
				if caller.Finish(false, true) != core.DecisionIncomplete {
					t.Fatal("caller started fallback with actual child still blocked")
				}
				if n, err := inputW.Write([]byte{'g'}); err != nil || n != 1 {
					t.Fatal("late producer barrier failed")
				}
			}
			_ = inputW.Close()
			waitErr := cmd.Wait()
			waited = true
			var exitErr *exec.ExitError
			wantExit := 7
			if mode == "kill_before_publication" {
				wantExit = -1
			} else if mode == "wrong_executable_identity" {
				wantExit = 19
			}
			if !errors.As(waitErr, &exitErr) || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != wantExit || !time.Now().Before(cleanupCutoff) {
				t.Fatalf("direct child reap/exit mismatch: %v; fixture diagnostic: %s", waitErr, childDiagnostics.String())
			}
			if mode == "wrong_executable_identity" && childDiagnostics.String() != "controlled publication fixture failed: executable identity\n" {
				t.Fatal("executable rejection reason not established")
			}
			if err := markerR.SetReadDeadline(cleanupCutoff); err != nil {
				t.Fatal(err)
			}
			tail, err := io.ReadAll(io.LimitReader(markerR, 8))
			if err != nil {
				t.Fatal(err)
			}
			marks := string(append(prefix, tail...))
			wantMarks := "avp"
			switch mode {
			case "stale_search":
				wantMarks = "an"
			case "unknown_replay":
				wantMarks = "ap"
			case "db_busy":
				wantMarks = "avf"
			case "kill_before_publication":
				wantMarks = "av"
			case "wrong_executable_identity":
				wantMarks = ""
			}
			if marks != wantMarks {
				t.Fatalf("actual fixture progress incomplete: %q want %q", marks, wantMarks)
			}
			wantDecision := core.DecisionFallback
			switch mode {
			case "complete_T2", "complete_T4":
				wantDecision = core.DecisionReject
			case "late_caller":
				wantDecision = core.DecisionIncomplete
			}
			if caller.Finish(true, time.Now().Before(cleanupCutoff)) != wantDecision {
				t.Fatalf("caller decision changed or unsafe fallback: %s", caller.Decision())
			}
			if status, err := caller.Receive(reader, s.v); status != "closed" || err != nil {
				t.Fatal("closed caller receipt reopened")
			}
			// After actual reap all remaining bytes on this direct fixture's
			// pipe can be observed without authorizing uptake. No second frame.
			if err := outputR.SetReadDeadline(cleanupCutoff); err != nil {
				t.Fatal(err)
			}
			// LimitReader also prevents the embedded os.File.WriteTo fast
			// path from bypassing our actual byte capture Read method.
			if _, err := io.ReadAll(io.LimitReader(captured, wire.MaxFrameBytes+1)); err != nil {
				t.Fatal(err)
			}
			if captured.captured.Len() > wire.MaxFrameBytes {
				t.Fatal("excess fixture output")
			}
			verifyPublicationRecovery(t, s, c, root, mode, captured.captured.Bytes())
			t.Logf("same executable %s, progress=%s, actual complete bytes=%d, reaped=%d, caller=%s", digest, marks, captured.captured.Len(), wantExit, wantDecision)
		})
	}
}
