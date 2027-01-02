package wire

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"
)

func frozenT2Binding() RequestBinding {
	return RequestBinding{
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

func frozenT4Binding() RequestBinding {
	return RequestBinding{
		Identity: core.RequestIdentity{
			RunID: "example_T4", RequestID: "T4_request", CandidateID: "T4_candidate",
			AttemptID:           "166124d8c47b9fe27b1e6c43e38b07bb45a6a1a5e12b20e3b578a30c35fac716",
			ComparisonHash:      "a1f52bba4aa93289b6436bdece52c7279d2773072f4826016c227a7d5517e55d",
			ReferenceHash:       "96e102e25435843e45bec0a09aa805da7badc709d77eb7854bb49826983d4412",
			CandidateHash:       "3af843f7895dda910850a76a33955b125173770f9f1593a3ec4fd6444e5131d5",
			ReferenceReviewHash: "3722fc86f50f668ed1e6ec77ff26777b22849a6899663c6c271eda44f31b0786",
			CandidateReviewHash: "4f4e6ed716bc17c83980bfbdbdc5ba64b1cac600ff362afdcee23a8c51d1434a",
		},
		Authority: api.ExactReference, Budget: api.Budget{DeadlineMS: 30000, Depth: 8, Seed: 0},
	}
}

const fixtureCapabilityHash = "ac16c3e7e68d3aa90f586a9b82dca1dbeda7cb6e1a8d43f1dd8c69a75d6df7c4"

func frozenCapability() core.QualifiedCapability {
	return core.QualifiedCapability{Hash: fixtureCapabilityHash, Declaration: api.Capability{
		Protocol: api.WorkerProtocol, Semantic: api.ComparisonContract,
		AdapterBuild: "85ed1cb6bbf8117f55d4115fd6780904ba706f52d5abfe839b0586317fa01877",
		ToolBuilds: []api.ToolBuild{
			{Tool: "yosys", BuildHash: "f191c6da2e2d983ad000ff9fc42aaabf7d4cd77082fb43a1d51f6118239ab60b"},
			{Tool: "abc", BuildHash: "9191d1ae344b9eb3b1d0efdd3da223d4a00066c1f5d000d2bb08152db8f8861d"},
			{Tool: "sby", BuildHash: "d71bef2495a2a06ffa584af9ac489d9429674aeab7b4d8703d82a4b8a3c76aa4"},
			{Tool: "iverilog", BuildHash: "7f8027c30d1a1b80e34f18fcfbd3f24593dee3f24f64dd450d074038b8c74ca6"},
			{Tool: "vvp", BuildHash: "8cb4644a8f40925ee3eab83c7adb9764f33e62613a0a0a8b89f6a080f3f6454a"},
		},
		HostProfile: "synthetic_only", Scope: "comb_seq", PrepFormat: api.PreparationFormat,
		MaxDepth: 256, MaxWidth: 4096,
		ConfigurationHash: "36c7ffa6cb3157b8a4f03008333b57fb868f9d4d880526a27c47f927bfe9ba04",
		QualificationHash: "c4fa8268c04803c65ed219832794432f94d12977c3b03e7dd683859f65d660a3",
		Features:          []string{"prep", "search", "replay", "inspected_binary", "separate_contexts", "comb", "seq_sync_reset", "current_exogenous", "full_prefix", "trusted_observer", "bounded_cleanup"},
	}}
}

func frozenReplayBinding() core.ReplayIdentity {
	const sim = "769cf0d02488f80a765e5f54d28fb61e0c0bc688d65db5a107439bc0db598eec"
	return core.ReplayIdentity{
		CapabilityHash: fixtureCapabilityHash,
		Reference:      core.SideExecutionIdentity{ObserverHash: "838bf5a992080fa16f592595c63123c415e797b13ee4ec559acf587b03d44fb8", InvocationID: "example_T2_reference", SimulatorBuild: sim},
		Candidate:      core.SideExecutionIdentity{ObserverHash: "b19ed6fe3c90b43e98374d4996700dc9a5935539cb0258b88c95f6baa19bc145", InvocationID: "example_T2_candidate", SimulatorBuild: sim},
	}
}

func TestCurrentTypedConsumption(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	t2 := frozenT2Binding()
	request := checkedRecord(t, v, "request", examples.Accept[0])
	r, err := CheckCurrentRequest(request, t2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CheckCurrentRequest(checkedRecord(t, v, "request", examples.Accept[1]), frozenT4Binding()); err != nil {
		t.Fatal(err)
	}
	hello := checkedRecord(t, v, "worker", examples.Accept[12])
	if err := CheckHelloCapability(hello, r, frozenCapability(), core.Search); err != nil {
		t.Fatal(err)
	}
	proposal := checkedRecord(t, v, "worker", examples.Accept[16])
	pb := ProposalBinding{WorkerID: "w1", JobID: "search1", RunID: t2.Identity.RunID, AttemptID: t2.Identity.AttemptID,
		ComparisonHash: t2.Identity.ComparisonHash, SearchBuild: "f191c6da2e2d983ad000ff9fc42aaabf7d4cd77082fb43a1d51f6118239ab60b", ToolRunID: "example_T2_search"}
	prefix, err := CheckProposalPrefix(proposal, r, pb)
	if err != nil {
		t.Fatal(err)
	}
	replay := checkedRecord(t, v, "replay_observation", examples.Accept[2])
	diff, err := CheckReplayObservation(replay, prefix, frozenReplayBinding())
	if err != nil || diff.Target.Output != "y" || diff.Target.Bit != 0 || diff.Reference != '1' || diff.Candidate != '0' {
		t.Fatalf("wrong frozen synthetic difference: %+v %v", diff, err)
	}

	for _, tc := range []struct {
		name   string
		mutate func(*RequestBinding)
	}{
		{"other_attempt", func(b *RequestBinding) { b.Identity.AttemptID = strings.Repeat("0", 64) }},
		{"other_context", func(b *RequestBinding) { b.Identity.ReferenceHash = strings.Repeat("0", 64) }},
		{"other_review", func(b *RequestBinding) { b.Identity.CandidateReviewHash = strings.Repeat("0", 64) }},
		{"other_authority", func(b *RequestBinding) { b.Authority = api.ReferenceOnly }},
		{"changed_budget", func(b *RequestBinding) { b.Budget.DeadlineMS-- }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := t2
			tc.mutate(&b)
			if _, err := CheckCurrentRequest(request, b); !errors.Is(err, ErrCurrentBinding) {
				t.Fatalf("unsafe binding: %v", err)
			}
		})
	}
	wrongCap := frozenCapability()
	wrongCap.Declaration.MaxWidth--
	if err := CheckHelloCapability(hello, r, wrongCap, core.Search); err == nil {
		t.Fatal("wrong typed capability accepted")
	}
	otherAttempt := mutateRecord(t, v, "worker", examples.Accept[16], func(m map[string]any) { m["attempt_id"] = strings.Repeat("0", 64) })
	if _, err := CheckProposalPrefix(otherAttempt, r, pb); err == nil {
		t.Fatal("stale proposal accepted")
	}
	badWidth := mutateRecord(t, v, "worker", examples.Accept[16], func(m map[string]any) {
		p := m["proposal"].(map[string]any)
		s := p["steps"].([]any)[0].(map[string]any)
		value := s["inputs"].([]any)[0].(map[string]any)["value"].(map[string]any)
		value["bits"] = "1"
	})
	if _, err := CheckProposalPrefix(badWidth, r, pb); !errors.Is(err, ErrConversion) {
		t.Fatalf("wrong-width bit string not refused: %v", err)
	}
	otherJob := mutateRecord(t, v, "worker", examples.Accept[16], func(m map[string]any) { m["job_id"] = "stale_job" })
	if _, err := CheckProposalPrefix(otherJob, r, pb); err == nil {
		t.Fatal("stale proposal job accepted")
	}
	wrongBuild := pb
	wrongBuild.SearchBuild = strings.Repeat("0", 64)
	if _, err := CheckProposalPrefix(proposal, r, wrongBuild); err == nil {
		t.Fatal("stale proposal build accepted")
	}
	wrongSide := frozenReplayBinding()
	wrongSide.Candidate.InvocationID = "wrong"
	if _, err := CheckReplayObservation(replay, prefix, wrongSide); err == nil {
		t.Fatal("wrong replay identity accepted")
	}
	unknown := mutateRecord(t, v, "replay_observation", examples.Accept[2], func(m map[string]any) {
		sample := m["candidate"].(map[string]any)["samples"].([]any)[0].(map[string]any)
		value := sample["outputs"].([]any)[0].(map[string]any)["value"].(map[string]any)
		value["bits"] = "x"
	})
	if _, err := CheckReplayObservation(unknown, prefix, frozenReplayBinding()); err == nil {
		t.Fatal("unknown observation confirmed")
	}
}

func TestWorkerSessionEnvelope(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	frames := make(map[int]Record)
	for i := 12; i <= 19; i++ {
		frames[i] = checkedRecord(t, v, "worker", examples.Accept[i])
	}
	start := func(t *testing.T) *WorkerSession {
		t.Helper()
		s := NewWorkerSession("w1")
		if err := s.ReceiveHello(frames[12], fixtureCapabilityHash); err != nil {
			t.Fatal(err)
		}
		return s
	}
	binding := func(job string, operation core.Operation) JobBinding {
		return JobBinding{Request: frozenT2Binding(), JobID: job, Operation: operation, RemainingUS: 20000000}
	}
	prep, search, replay := binding("prep1", core.Prepare), binding("search1", core.Search), binding("replay1", core.Replay)
	begin := func(t *testing.T, s *WorkerSession, i int, b JobBinding) {
		t.Helper()
		if _, err := s.BindJob(frames[i], b, frozenCapability()); err != nil {
			t.Fatal(err)
		}
	}
	finish := func(t *testing.T, s *WorkerSession, i int) {
		t.Helper()
		if ok, err := s.ReceiveDone(frames[i]); !ok || err != nil {
			t.Fatalf("done: %v %v", ok, err)
		}
		if err := s.ReleaseAfterDone(true); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("ordered_both_directions_cancel_race", func(t *testing.T) {
		s := start(t)
		begin(t, s, 13, prep)
		finish(t, s, 14)
		begin(t, s, 15, search)
		finish(t, s, 16)
		begin(t, s, 17, replay)
		if err := s.BindCancel(frames[19]); err != nil {
			t.Fatal(err)
		}
		if ok, err := s.ReceiveDone(frames[18]); ok || err != nil {
			t.Fatalf("cancelled result accepted: %v %v", ok, err)
		}
		if err := s.ReleaseAfterDone(true); err != nil {
			t.Fatal(err)
		}
	})
	for _, name := range []string{"duplicate_hello", "job_before_hello", "out_of_order", "wrong_sibling", "wrong_job", "wrong_action", "occupied", "unresolved_cleanup", "duplicate_done", "wrong_nested_request", "failed_transport"} {
		t.Run(name, func(t *testing.T) {
			s := start(t)
			var e error
			switch name {
			case "duplicate_hello":
				e = s.ReceiveHello(frames[12], fixtureCapabilityHash)
			case "job_before_hello":
				s = NewWorkerSession("w1")
				_, e = s.BindJob(frames[13], prep, frozenCapability())
			case "out_of_order":
				_, e = s.BindJob(frames[15], search, frozenCapability())
			case "wrong_sibling":
				sib := mutateRecord(t, v, "worker", examples.Accept[13], func(m map[string]any) { m["worker_id"] = "w2" })
				_, e = s.BindJob(sib, prep, frozenCapability())
			case "wrong_job":
				bad := prep
				bad.JobID = "other"
				_, e = s.BindJob(frames[13], bad, frozenCapability())
			case "wrong_action":
				bad := prep
				bad.Operation = core.Search
				_, e = s.BindJob(frames[13], bad, frozenCapability())
			case "occupied":
				begin(t, s, 13, prep)
				_, e = s.BindJob(frames[15], search, frozenCapability())
			case "unresolved_cleanup":
				begin(t, s, 13, prep)
				if _, err := s.ReceiveDone(frames[14]); err != nil {
					t.Fatal(err)
				}
				e = s.ReleaseAfterDone(false)
			case "duplicate_done":
				begin(t, s, 13, prep)
				if _, err := s.ReceiveDone(frames[14]); err != nil {
					t.Fatal(err)
				}
				_, e = s.ReceiveDone(frames[14])
			case "wrong_nested_request":
				bad := mutateRecord(t, v, "worker", examples.Accept[13], func(m map[string]any) {
					m["request"].(map[string]any)["budget"].(map[string]any)["deadline_ms"] = 29999
				})
				_, e = s.BindJob(bad, prep, frozenCapability())
			case "failed_transport":
				s.FailTransport()
				_, e = s.BindJob(frames[13], prep, frozenCapability())
			}
			if !errors.Is(e, ErrWorkerBinding) || !s.Poisoned() {
				t.Fatalf("session failed open: %v", e)
			}
		})
	}
}

func TestActualPipeCallerDecision(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	b := frozenT2Binding()
	for _, name := range []string{"complete", "stale", "partial", "unresolved"} {
		t.Run(name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			defer w.Close()
			cut := core.Micros(2000000)
			if name == "partial" {
				cut = 100000
			}
			caller, err := NewCaller(StartCallerClock(), core.CallerBinding{RequestIdentity: b.Identity, Authority: b.Authority, CapabilityHash: fixtureCapabilityHash, ProducerDeadline: 30000000, CallerCutoff: cut})
			if err != nil {
				t.Fatal(err)
			}
			record := checkedRecord(t, v, "result", examples.Accept[6])
			if name == "stale" {
				record = mutateRecord(t, v, "result", examples.Accept[6], func(m map[string]any) { m["attempt_id"] = strings.Repeat("0", 64) })
			}
			payload, err := record.JSON()
			if err != nil {
				t.Fatal(err)
			}
			if name != "partial" {
				payload = append(payload, '\n')
			}
			if _, err := w.Write(payload); err != nil {
				t.Fatal(err)
			}
			obs, err := caller.Receive(NewFrameReader(r), v)
			switch name {
			case "complete":
				if err != nil || obs != "accepted_authorized" || caller.Decision() != core.DecisionReject {
					t.Fatalf("%s %s %v", obs, caller.Decision(), err)
				}
				obs, err = caller.Receive(NewFrameReader(r), v)
				if err != nil || obs != "closed" || caller.Finish(false, false) != core.DecisionReject {
					t.Fatal("closed caller decision reversed")
				}
			case "partial":
				if !errors.Is(err, ErrFrameTimeout) || caller.Finish(true, true) != core.DecisionFallback {
					t.Fatalf("partial/cutoff not closed: %v", err)
				}
			case "stale":
				if err != nil || obs != "invalid" || caller.Finish(true, true) != core.DecisionFallback {
					t.Fatalf("stale accepted: %v %v", obs, err)
				}
			case "unresolved":
				if err != nil || obs != "accepted_authorized" {
					t.Fatalf("full fixture not accepted: %v %v", obs, err)
				}
				// A real accepted authoritative record remains single-assignment
				// even if later cleanup is unknown. Unsafe fallback is separate.
				if caller.Finish(false, true) != core.DecisionReject {
					t.Fatal("accepted decision changed")
				}
			}
		})
	}
}

func TestActualBatchOfferConsumption(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	raw := examples.Accept[0]
	b := frozenT2Binding()
	// A byte-level independent test oracle over exactly the fixture bytes
	// supplied below; the original published example uses a separately
	// declared source file representation.
	digest := fmt.Sprintf("%x", sha256.Sum256(raw))
	record := mutateRecord(t, v, "batch", examples.Accept[11], func(m map[string]any) {
		m["run_cap_us"] = 25000
		offers := m["offers"].([]any)
		row := offers[0].(map[string]any)
		row["request_sha256"] = digest
		row["release_us"] = 10000
		m["offers"] = append(offers, map[string]any{
			"request_id": "later", "candidate_id": "later_candidate",
			"request_path": "later/request.json", "request_sha256": strings.Repeat("a", 64),
			"release_us": 25000,
		})
	})
	batch, err := CheckBatch(record, b.Identity.RunID)
	if err != nil {
		t.Fatal(err)
	}
	_, deadline, err := batch.CheckOfferedRequest(v, raw, b)
	if err != nil || deadline != 25000 {
		t.Fatalf("wrong original release/cap: %d %v", deadline, err)
	}
	wrongRaw := append(append([]byte(nil), raw...), ' ')
	if _, _, err := batch.CheckOfferedRequest(v, wrongRaw, b); !errors.Is(err, ErrCurrentBinding) {
		t.Fatalf("different exact bytes accepted: %v", err)
	}
	admit := core.Micros(11000)
	start := core.Micros(12000)
	jobDeadline := core.Micros(15000)
	ready := core.Micros(3000)
	rows := []core.OfferObservation{
		{RequestID: b.Identity.RequestID, CandidateID: b.Identity.CandidateID, Disposition: core.Terminal, Admitted: &admit,
			Started: &start, JobDeadline: &jobDeadline, Ready: &ready, ProducerStatus: "MISMATCH_CONFIRMED", Handoff: "complete"},
		{RequestID: "later", CandidateID: "later_candidate", Disposition: core.Unreleased, ProducerStatus: "none", Handoff: "none"},
	}
	summary, err := batch.Reconcile(rows)
	if err != nil || summary.Offered != 2 || summary.DeliveredEligible != 1 || summary.Dispositions[core.Unreleased] != 1 {
		t.Fatalf("wrong full population: %+v %v", summary, err)
	}
	if _, err := batch.Reconcile(rows[:1]); err == nil {
		t.Fatal("missing offered row")
	}
	rows[1] = rows[0]
	if _, err := batch.Reconcile(rows); err == nil {
		t.Fatal("duplicate offered row")
	}
}

func TestActualChildCallerConsumption(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	b := frozenT2Binding()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"complete_fail", "partial_hang", "stale"} {
		t.Run(mode, func(t *testing.T) {
			record := checkedRecord(t, v, "result", examples.Accept[6])
			if mode == "stale" {
				record = mutateRecord(t, v, "result", examples.Accept[6], func(m map[string]any) { m["run_id"] = "wrong" })
			}
			payload, err := record.JSON()
			if err != nil {
				t.Fatal(err)
			}
			path := t.TempDir() + "/typed-fixture.json"
			if err := os.WriteFile(path, payload, 0600); err != nil {
				t.Fatal(err)
			}
			outR, outW := openTestPipe(t)
			inR, inW := openTestPipe(t)
			barrierR, barrierW := openTestPipe(t)
			caller, err := NewCaller(StartCallerClock(), core.CallerBinding{RequestIdentity: b.Identity, Authority: b.Authority, CapabilityHash: fixtureCapabilityHash, ProducerDeadline: 30000000, CallerCutoff: 1500000})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, exe, "-test.run=^TestSyntheticResultChild$")
			cmd.Env = []string{"RTLFILTER_WIRE_TEST_CHILD=" + mode, "RTLFILTER_WIRE_TEST_PAYLOAD=" + path, "GORACE=atexit_sleep_ms=0"}
			cmd.Stdout, cmd.Stdin, cmd.ExtraFiles = outW, inR, []*os.File{barrierW}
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
			_ = outW.Close()
			_ = inR.Close()
			_ = barrierW.Close()
			if err := barrierR.SetReadDeadline(caller.cutoff); err != nil {
				t.Fatal(err)
			}
			var marker [1]byte
			if _, err := io.ReadFull(barrierR, marker[:]); err != nil || marker[0] != 'w' {
				t.Fatalf("child fixture write absent: %v", err)
			}
			obs, err := caller.Receive(NewFrameReader(outR), v)
			if mode == "partial_hang" {
				if !errors.Is(err, ErrFrameTimeout) {
					t.Fatalf("partial child accepted or wrong error: %v", err)
				}
				if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
					t.Fatal(err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			waitErr := cmd.Wait()
			waited = true
			_ = inW.Close()
			if waitErr == nil || cmd.ProcessState == nil {
				t.Fatal("expected actual nonzero fixture exit and reap")
			}
			switch mode {
			case "complete_fail":
				if obs != "accepted_authorized" || caller.Finish(true, true) != core.DecisionReject {
					t.Fatalf("complete current fixture acceptance lost: %s", obs)
				}
			case "stale":
				if obs != "invalid" || caller.Finish(true, true) != core.DecisionFallback {
					t.Fatalf("stale result accepted: %s", obs)
				}
			case "partial_hang":
				if caller.Finish(false, true) != core.DecisionIncomplete {
					t.Fatal("unresolved cleanup permitted fallback")
				}
			}
		})
	}
}

func TestCallerDoesNotRenewEarlierOfferClock(t *testing.T) {
	_, examples, _ := fixtures(t)
	v, err := NewBundledValidator()
	if err != nil {
		t.Fatal(err)
	}
	clock := StartCallerClock()
	b := frozenT2Binding()
	// A caller policy instantiated after its already elapsed original
	// cutoff cannot accept a fully buffered current synthetic result.
	time.Sleep(10 * time.Millisecond)
	caller, err := NewCaller(clock, core.CallerBinding{RequestIdentity: b.Identity, Authority: b.Authority,
		CapabilityHash: fixtureCapabilityHash, ProducerDeadline: 30000000, CallerCutoff: 1000})
	if err != nil {
		t.Fatal(err)
	}
	r, w := openTestPipe(t)
	record := checkedRecord(t, v, "result", examples.Accept[6])
	if err := record.WriteFrame(w); err != nil {
		t.Fatal(err)
	}
	if _, err := caller.Receive(NewFrameReader(r), v); !errors.Is(err, ErrFrameTimeout) {
		t.Fatalf("old caller clock was renewed: %v", err)
	}
	if caller.Finish(false, true) != core.DecisionIncomplete {
		t.Fatal("unknown cleanup accepted")
	}
}
