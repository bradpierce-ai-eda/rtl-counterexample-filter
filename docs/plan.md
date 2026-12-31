# Woven plan: build and test an RTL counterexample filter

## Current authority and state

| Field | Current value |
| --- | --- |
| Plan revision | 0.2, 2026-12-30; prior state preserved at commit `eb3980e9daec1e54e33dae385f1f0e5930017689`. |
| Authorized now | Enhance and review the woven plan and repository guidance; publish the revision requiring reviewed spec and architecture documents before implementation and synchronized documentation, code, and tests. |
| Implementation authority | This request updates the plan and repository guidance. It does not execute the new design-document stage or start prototype implementation. A later execution request must enter D0 first. |
| Target | Native Darwin/ARM64; Apple A18 Pro MacBook Neo; 8 GB unified memory; at least two worker processes from the first runnable slice. |
| Completed in this revision | Planning requirements for a reviewed spec, reviewed architecture, and continuing documentation/code/test synchronization; updated milestone dependencies and contributor guidance. Review evidence is recorded in `docs/review.md`. |
| Design gate D0 | CLOSED. `docs/spec.md` and `docs/architecture.md` are required future products; neither is represented as written, reviewed, or accepted by this planning revision. |
| Repository setup | Public repository created. Initial 13-file set verified against prepared UTF-8 contents at commit `c94e4a8612a1466e35cf61487f68e30eda45e73d`; see the setup receipt below. |
| Not yet demonstrated | Native tool installation, prototype behavior, two-worker execution, cleanup on macOS, host memory use, bug yield, or speed. |
| Canonical project home | [bradpierce-ai-eda/rtl-counterexample-filter](https://github.com/bradpierce-ai-eda/rtl-counterexample-filter). This file owns current progress and next-action state; other documents point here. |
| Next permitted action | Review/use this revision. Once execution is requested, author and review the spec and architecture in D0; do not enter S0 or write prototype code before the gate passes. |
| Stop boundary | Do not represent proposed commands as installed software or planned tests as observed results. No VM rental or paid service is authorized or needed for the initial plan. |

Method basis for revision 0.2: private workspace protocol CURRENT re-retrieved, observed modified time 2026-12-24T01:51:51.405Z, revision ending `UzShXcE_SbxnO`; runtime kernel, complete construction sequence P0–P9, applicable execution/acceptance/recovery controls, and design-review gate inspected through bounded reads with truncated passages recovered. The current repository was read at `eb3980e9daec1e54e33dae385f1f0e5930017689`. Unrelated protocol sections were not loaded for plan construction. No private protocol text or source identifiers are included here.

## What completion should make possible

A fresh contributor can clone the public repository, follow a tested native Mac recipe, run two workers on small RTL comparisons, inspect a real counterexample, replay it independently, and see honest time/memory results. A training system can use a confirmed mismatch to reject an incorrect candidate without interpreting a timeout as success or letting an engine crash terminate the coordinator.

The prototype answers two questions separately: does the rejection contract hold on the supported subset, and does this filter find useful mismatches within a small budget? Passing the first does not establish the second.

Initial scope: combinational logic and small single-clock sequential designs with an explicit reset/initialization contract, fixed parameters, defined widths, and supported synthesizable RTL. Start with original, fully defined fixtures. No full equivalence proof, partition matching, arbitrary-state comparison, multiclock semantics, unrestricted SystemVerilog, synthesis-quality ranking, or training integration is required for the first prototype. Unsupported designs return no conclusion. Later scope requires an explicit contract extension and tests.

## Requirements connected to products and checks

| Requirement | Product/component | Construction and direct acceptance check |
| --- | --- | --- |
| Reviewed product spec before implementation | Required future `docs/spec.md`, incorporating [contract](contract.md) by reference | D0: complete initial-scope requirements and interfaces, stable requirement IDs, expected examples, and acceptance-test designs; version-bound review and resolved blockers before S0 or prototype code. |
| Reviewed architecture before implementation | Required future `docs/architecture.md` | D0: component/process boundaries, interfaces, lifecycle, rejection path, resource strategy, rationale and requirement mapping; reviewed together with the spec before S0 or prototype code. |
| Documentation, code, and tests remain synchronized | Spec traceability section, architecture, user documentation, relevant code/tests, and review evidence | D0 establishes the map; each S1–S6 change and handoff applies the synchronization gate below. Behavioral/design amendments are reviewed before implementing them; code, tests, and affected docs land as one coherent change set. |
| Go integration | Planned `cmd/rtlfilter`, `internal/runner`, `internal/protocol` | S1: build native Go executable; no cgo engine embedded in coordinator; process protocol tests pass. |
| At least two actual workers immediately | Worker launcher, default profile, event log | S1: two distinct worker PIDs plus barrier-controlled overlapping jobs; S2 repeats with two real tool jobs. Goroutines alone do not qualify. |
| Fit the 8 GB Mac | Admission budget, Darwin process sampler, profiles, benchmark report | S0/S1/S5: record host architecture, overlap, aggregate memory and pressure; enforce cleanup and stop thresholds; no silent downgrade to one worker. |
| Reject only with a concrete legal mismatch | [Contract](contract.md), miter builder, witness decoder, independent replay | S2/S3: original reference/candidate replay matches the recorded required-output difference, legal inputs, and complete reset prefix. |
| No proof obligation | Backend result normalization | S2: bounded PASS/no bug, timeout, unknown and errors all become `NO_CONCLUSION`; no equivalence status exists in the public API. |
| Contain crashes and timeouts | Parent supervisor, worker/process-group lifecycle | S1/S5: kill/crash/hang/flood fault injection leaves coordinator and the other worker usable and no tracked descendants behind. |
| Useful search choices | Baseline ABC bounded engine; optional `&sim4`; EBMC comparison | S0/S4: verify exact CLI, supported semantics, witness mapping and replay before enabling; S5 measures incremental bug yield. |
| Shareable public project | README, license, contribution rules, source record, reproducible test artifacts | Repository setup now; S6: clean-clone walkthrough, licensing/provenance inspection and documented release limits. |
| Continuity | Current block, milestone receipts, tool lock, evidence manifests | Every slice: version-bound result, checks, unknowns, affected consumers and exact next action; interrupted writes reconciled before retry. |

## Shared execution controls

**Ownership and authority.** The maintainer owns one active slice and integrates its evidence. A checker can be the same person taking a different explicit perspective; no claim of independent expert review follows. This plan authorizes no agent delegation or external messages. When execution is requested, complete D0 before S0 or prototype coding; subsequent ordinary reversible work within the accepted scope can proceed without repeated approval. The current request permits publication of the revised plan and repository guidance. It does not authorize prototype implementation or uploading private designs or confidential conversation material.

**Reviewed design baseline.** D0 is mandatory before implementation, including prototype production code, executable test harnesses, and project-specific installation/build automation. Document authoring, non-executable test designs, and reading upstream documentation are D0 work. Do not bypass the gate with a throwaway prototype later adopted as the implementation. Future empirical installation/performance facts may remain untested, but the initial behavior and architectural decisions needed to begin must be defined and reviewed. A review receipt is bound to the exact spec, contract, architecture, and test-design versions; file presence or this plan's review cannot substitute for their actual review.

**One comparison identity.** Every result binds original source hashes, includes/defines/parameters, top modules, comparison-contract hash, reset/clock/sampling rules, masks/assumptions, tool versions/commits, backend configuration, seed, and filter commit. Cache keys include these fields. Changing any semantic input invalidates dependent witnesses and benchmarks until replayed under the new identity.

**One rejection gate.** The only rejection status is `MISMATCH_CONFIRMED`. A backend's SAT/FAIL, exit code, generated testbench or internally checked AIG trace is only a proposed witness. The coordinator's validation path must check legality and replay the original RTL. The public alternative is `NO_CONCLUSION` with a reason. See the [contract](contract.md) for exact meanings.

**Two processes and a shared budget.** Default execution starts two separate Go workers and demonstrates concurrent search on small jobs. Engine subprocesses and replay consume the same global process, memory, disk and time budgets; tools must not fan out unnoticed. Normal profiles require at least two configured workers. A one-worker setting is available only for an explicitly labeled benchmark baseline. A pool may wait for resources or decline an oversized job; it must not quietly rewrite two workers into one.

**Containment has limits.** Use platform-specific process-group lifecycle handling, cancellation, bounded output capture, and explicit waits. Go's default `CommandContext` cancellation is not a process-tree guarantee. Audit every engine's subprocess behavior. Native macOS sampled RSS and resource controls do not provide a Linux cgroup-style hard aggregate memory boundary. Record this limit and stop before pressure becomes unacceptable; do not claim that an 8 GB host can never be exhausted.

**Writes and restart.** Keep each job in its own directory. Write complete witness/result objects to temporary names and atomically rename only after validation; interrupted output is not a result. Before a repository update inspect the actual current commit, preserve history with a normal commit, apply the smallest coherent change, and read back changed files. After interruption inspect whether a write or run landed before repeating it. A receipt belongs in this file or the associated evidence manifest, rather than a second competing status document.

**Evidence.** A command not run is `NOT_RUN`; absent evidence is not zero time, zero memory or a successful check. Each completed slice records its output commit, tested object and host, check result, evidence path, limits and exact successor. One supported witness is enough; collecting or minimizing more is optional and cannot delay the initial rejection.

## Documentation ownership and synchronization gate

| Document | Responsibility | Required creation/review point |
| --- | --- | --- |
| Required future `docs/spec.md` | Product purpose, initial scope, normative external behavior and interfaces, stable requirement IDs, acceptance examples, and requirement-to-design/code/test traceability | D0, reviewed before implementation; maintained through every later slice |
| [contract.md](contract.md) | Normative comparison, witness, replay, and result semantics, incorporated by reference from the spec | Included in D0 review and reopened with any semantic change |
| Required future `docs/architecture.md` | How components, interfaces and process boundaries satisfy the spec; design rationale and failure/resource behavior | D0, reviewed against the same spec/contract baseline before implementation |
| `README.md`, [macos.md](macos.md), required future `docs/usage.md` | Entry point, installation, CLI usage, worked comparison/replay examples, diagnostics, limitations and troubleshooting | Structure planned in D0; actual supported commands/examples added with the implementing slice and verified from a clean clone in S6 |
| [testing.md](testing.md) and tests as implemented | Acceptance/fault scenarios, independent expected outcomes, and reproducible checks | Test designs reviewed in D0; executable tests and results accompany implementation changes |
| [review.md](review.md) | Version-bound findings, repairs, acceptance limits, and design-review receipts | D0 and affected later design reviews; historical records retained |
| This plan | Scope, dependencies, current authority, gate state, progress and restart | Updated at coherent milestone transitions |

The spec incorporates the comparison contract by reference rather than duplicating its normative definitions. The architecture and user guide refer to those requirements. If documents disagree, block the affected implementation/acceptance and reconcile the intended behavior; do not choose whichever wording the code happens to satisfy. This plan controls work order and authority, not an alternative technical definition.

For every implementation change and milestone handoff:

1. **Bind the baseline before coding.** Identify the reviewed spec/contract/architecture versions and affected requirement IDs. For new behavior or an architectural change, update and review the affected documents before implementing that change. A bug fix restoring an already reviewed requirement may use the existing baseline; a refactor still needs an architecture-impact check. Editorial or traceability/status-only edits need focused text/link/consistency checks and an applicability record for unchanged reviewed requirements, without an automatic full D0 review. If their semantic impact is uncertain, review the affected design before proceeding.
2. **Design the check from the requirement.** Give each changed behavior an observable acceptance or regression check with expected outcomes independent of the new implementation. Include relevant failure and two-worker scenarios. A test written only to reproduce the implementation's structure does not supply this evidence.
3. **Deliver one coherent change set.** Include the code, meaningful new/updated tests, affected spec/contract/architecture sections, user examples/diagnostics, and relevant test documentation in the same PR or linked commit series before marking the slice complete. Documentation review commits may precede code in that series; do not merge/release a partial series or defer documentation to a later milestone. If a document or test needs no change, state the affected requirement and why the existing treatment remains sufficient; do not force meaningless edits.
4. **Reconcile actual artifacts.** Maintain one traceability section in `docs/spec.md`: requirement ID and normative location; architecture section; implemented code location or planned component; named test/check and expected outcome; current implementation/test status with evidence. D0 uses planned locations and NOT_RUN; later slices replace them with actual locations/results. Requirements, implemented behavior, architecture, user instructions, and tests must agree. CI checks examples/schemas/links and relevant tests where feasible, while direct review checks meanings that CI cannot establish. A green CI run alone cannot clear drift.
5. **Review, record, and stop on drift.** The maintainer inspects the actual diff and records affected baseline versions, requirement IDs, document/test changes or justified non-impact, executed checks/host and remaining limits in the ordinary PR/slice receipt. Unresolved semantic conflict, missing required tests/docs, or stale design review blocks acceptance of the affected change. Reopen only the affected D0 review and downstream checks; retain valid unrelated evidence.

The gate is a required workflow and review condition. This planning revision does not claim branch protection or automated enforcement exists. S1 adds feasible automated documentation/interface checks with the first executable checks; S6 verifies the full published user path. Do not report planned CI or a requirement-to-test mapping as executed test evidence.

## Dependencies and reconciliation

D0 first creates and reviews the initial-scope spec, architecture, and acceptance-test designs as one consistent baseline. S0 then checks the available native toolchain against that baseline. Any S0 discovery requiring a changed behavior or design returns to the affected D0 review before implementation. S1 builds the two-process supervisor against the reviewed baseline and tool binding. S2 completes a small real comparison through the rejection gate. S3 extends that same path to sequential traces. S4 adds search diversity only after the end-to-end gate is trusted. S5 compares quality and resource use; S6 packages only the demonstrated capability. Every slice applies the documentation synchronization gate.

Some preparation can overlap without parallel agents: S0 tool probes and original fixture drafting are independent after the contract is fixed; S1 process-fault fixtures do not need solver results. Their merge is S2, where real tools must satisfy the already tested lifecycle and witness interfaces. S4's backend results merge at the same replay gate. No downstream slice is complete merely because its predecessor is expected to succeed.

| Slice | Substantive question | Required predecessor/output consumed | Output used next |
| --- | --- | --- | --- |
| D0 | Are the product spec and architecture sufficiently defined, consistent, and reviewed to start implementation? | This revision, existing contract/test designs, accepted Go/two-worker/8 GB requirements and upstream documentation | Reviewed spec/contract/architecture/test-design baseline and explicit gate receipt for S0–S6 |
| S0 | Which native toolchain can support an honest first comparison? | Passed D0 gate; reviewed baseline | Exact tool/build/semantics manifest and any reviewed design amendments for S1–S2 |
| S1 | Can two processes run and fail independently within one budget? | S0 platform binding; current D0 baseline and reviewed worker protocol | Supervisor/protocol and fault evidence for S2 |
| S2 | Can the smallest real mismatch be found and independently replayed? | S0 tools + S1 lifecycle + original comb fixtures | Trusted end-to-end rejection path for S3–S4 |
| S3 | Can sequential witnesses preserve legal reachability and sampling? | S2 path + explicit single-clock contract | Full-prefix witness path for S4–S5 |
| S4 | Which additional search gives useful witnesses without weakening the gate? | S3 semantics and reusable validation | Qualified backend profiles for S5 |
| S5 | Is the two-worker filter useful and stable on the actual 8 GB Mac? | Pinned S2–S4 builds and benchmark corpus | Reproducible evidence and limits for S6 |
| S6 | Can another person reproduce what we claim from a clean clone? | S5 evidence + all public documentation | Initial demonstrable release or precise experimental stop |

## D0: Are the product spec and architecture reviewed before implementation?

**Purpose and consumer.** Produce the explicit, reviewed design baseline that S0–S6 will implement and test. The current comparison contract is necessary but is not a complete product spec. A plan review establishes neither document's review acceptance.

**Entry and authority.** Enter when execution of the pre-implementation work is requested. Bind this plan revision, current `docs/contract.md`, `docs/testing.md`, Mac/tool rationale, and the accepted requirements for Go, two actual workers, 8 GB native macOS operation, independent replay and honest no-conclusion results. Read upstream documentation as needed. Write documentation and non-executable examples/test designs only; preserve the existing scope and no-rental constraint. Missing empirical tool/host facts must be labeled untested and assigned to S0/S5. This plan revision defines D0 but does not execute it.

**Bounded work, in order.**

1. **Author `docs/spec.md`.** State users/use cases, scope/exclusions, supported initial RTL/reset/value/sampling semantics, and the contract's normative role. Define initial CLI commands/options/defaults and exit behavior; comparison input, result and witness formats with field types, bit/cycle ordering, validation rules and versioning; statuses/reasons and malformed-input behavior; two-worker scheduling/cancellation behavior; configurable aggregate resource/deadline policies; replay/provenance/cache rules and diagnostic behavior. Mark intended interfaces as specified but unimplemented. Include internally consistent success, no-conclusion and invalid-input examples. Give material requirements stable IDs and map each to a planned component and observable acceptance check, including negative/fault cases. Scope later features explicitly; no placeholder may defer a decision needed to implement the initial subset.
2. **Author `docs/architecture.md` against that spec.** Explain Go package/component responsibilities, coordinator/two-worker/native-tool process boundaries, all owned descendants and platform-specific cancellation/reaping, versioned worker/backend/replay interfaces, the end-to-end miter/search/export/independent-replay/commit path, result state transitions and simultaneous completion behavior. Define resource admission/accounting, replay reserve, bounded I/O, job isolation, cache identity/atomic writes and restart. Map each material requirement to its implementing mechanism and test seam. Explain tool/alternative choices and measured-versus-assumed limitations. Use a compact process/data-flow diagram where it helps. Define baseline worker messages, schemas and examples here or by reference to the spec; avoid competing copies. No native library may bypass the coordinator's process isolation or witness gate.
3. **Review the exact documents.** Record candidate commit/blob identities and review the spec for completeness, testability and agreement with accepted requirements; review the architecture for a plausible mechanism for every requirement and consistency with the spec/contract/test designs. Walk a valid combinational witness, a sequential reset prefix, no bug before deadline, an invalid/spurious witness, worker/tool crash with a surviving sibling, concurrent completions, host pressure, and interrupted result/cache writes. Trace each case through interfaces, ownership, lifecycle, external result and acceptance check. Inspect whether the ordinary user path explains inputs, outputs, limitations and recovery without hidden conversation context.
4. **Repair and accept a consistent baseline.** Preserve first findings in `docs/review.md`, resolve blocking omissions/contradictions, and recheck the affected literal revisions. The maintainer owns integration and a distinct review pass; record actual author/reviewer identities and perspective, including when the same maintainer does both. Separate reviewers may help but no extra agents or mandatory human approval are inferred. A review summary, unchanged file presence, empty template, or intended future review cannot pass D0.

**Output and home.** Complete initial-scope `docs/spec.md` and `docs/architecture.md`, any reconciled contract/test-design changes, the spec's traceability section, planned user-guide structure, and a version-bound D0 review receipt in `docs/review.md`. The plan's front block records CLOSED, CHANGES_REQUESTED, or PASSED with the receipt and exact reviewed baseline. Future files receive links only after creation.

**Acceptance and handoff.** Both documents exist with substantive initial-scope content; required interfaces, failure cases and expected acceptance outcomes are defined; every material requirement maps to a design mechanism and named planned check; walkthroughs expose no unresolved blocker; and the actual reviewed versions, findings/dispositions, limits and final PASSED decision are recorded. Tests and host claims remain NOT_RUN. Pass only this document-design gate, then hand the exact baseline to S0 within the existing execution authorization. Passing D0 alone never creates authority to implement.

**Unknowns, repair and restart.** Missing initial-scope behavior/interface decisions, inconsistent documents, or a missing review receipt are BLOCK STEP for S0 and all prototype implementation. Unknown native feasibility/performance is BLOCK CLAIM for that empirical claim and may be carried into S0/S5 with a specific test, provided it does not conceal an unresolved design obligation. S0 findings or later semantic/design changes reopen the affected D0 review before code changes; update dependent examples and planned checks. On interruption, inspect saved document versions and review findings before resuming the unfinished author/review question. A newly saved draft never inherits acceptance from an older version.

## S0: Which native toolchain can support an honest first comparison?

**Purpose and consumer.** Establish executable facts before selecting engine flags, fixtures, or performance expectations. S1 needs Darwin lifecycle behavior; S2 needs a native search/export/replay path.

**Entry and authority.** Enter only under execution authority after D0 has PASSED. Bind its exact reviewed spec/contract/architecture/test-design versions and receipt; read this plan, [toolchain](toolchain.md), and [Mac guide](macos.md). Work in the repository and disposable local build/run directories. Probe the actual Mac; a Linux development host or generic Apple-silicon CI is not evidence about this Mac.

**Bounded work.** Record OS, architecture, available memory, Go version, compiler, tool paths and versions. Install/probe native Icarus, Yosys, SBY, and ABC using a verified recipe. Build upstream components serially or with low compiler parallelism so installation itself fits. SBY's Python runtime is a dependency, not our integration language. Select one baseline bounded engine that exports a witness. Probe `&sim4` availability separately; do not make the first prototype depend on a command missing from a packaged ABC.

**Output and home.** Add `tools/versions.lock` with exact releases/commits, binary architecture, source/license URLs and build choices; a proposed `rtlfilter doctor` report and native setup evidence under `benchmarks/results/<run-id>/`. Record actual commands only after trying them. Bind the chosen engine/export/replay sequence explicitly for S2.

**Acceptance.** Every selected executable is ARM64 or a clearly disclosed compatible mode, launches successfully, and handles a tiny original fixture. Search output can be mapped back to original primary inputs; no necessary assumption or initialization rule is silently dropped. A user following the recipe can distinguish core tools from optional experiments.

**Unknown/repair and handoff.** Missing `&sim4` is CARRY and blocks only that backend; retain the established ABC bounded baseline. An unavailable baseline export or unsupported reset mapping is BLOCK STEP for S2; evaluate a bounded Yosys SAT or EBMC path and return any changed behavior/architecture to the affected D0 review before implementation. A change of frontend or executable version reopens relevant export/semantics smoke checks. Reconcile the tool manifest with the reviewed spec/architecture and documented setup recipe before handing it to S1, with S2's exact future tool binding.

## S1: Can two processes run and fail independently within one budget?

**Purpose and consumer.** Make isolation and actual parallelism part of the first executable. S2 must inherit a tested process boundary rather than add it after engine integration.

**Entry.** Use S0's actual platform/tool manifest and the current D0-reviewed spec/contract/architecture. Implement the reviewed versioned request/result protocol, resource accounting fields, shutdown behavior, and worker identity; unresolved protocol design returns to D0 rather than being decided silently in code. Proposed layout: `cmd/rtlfilter`, `internal/{supervisor,runner,protocol,budget}`; ordinary Go standard-library packages first.

**Bounded work.** Build a Go coordinator and two long-lived worker processes, each running one comparison job at a time. Use separate work directories and bounded JSON messages; large traces stay in bounded files. Implement a short-lived diagnostic/test backend that can wait at a barrier, emit a proposed witness, hang, crash, flood output, spawn a tracked child, or return malformed output. Execute tools without shell interpolation. Implement process-group-aware cancellation, drain limits, and wait/reap behavior on Darwin and Linux separately. Record engine threads and descendants against the shared budget. Verify the chosen worker/engine group arrangement; killing only the worker can strand grandchildren.

**Output and home.** Commit the launcher, protocol, budget configuration and fault fixtures with synchronized spec/architecture/traceability and user/developer instructions under the shared synchronization gate. Add feasible documentation/interface checks to CI with these first executable checks. Record event logs containing distinct worker PIDs, job IDs, start/end times and termination reasons. Add the native Mac profile, initially two workers.

**Acceptance.** A barrier proves two independent jobs are simultaneously running, with two worker PIDs and distinct engine/test children. Inject a crash/hang/cancellation in one; the coordinator survives, the other job finishes, and every tracked descendant is gone after cleanup. Oversized logs and malformed messages remain bounded and cannot become a confirmed mismatch. `go test`, appropriate race tests, and Darwin integration checks pass. A worker restart has a bounded retry policy; no infinite crash loop.

**Unknown/repair and handoff.** Unreliable descendant cleanup is BLOCK STEP for running real tools through that path. Unmeasured memory use is BLOCK CLAIM for 8 GB suitability, not a reason to replace the two-process design. Record the cause and repair the lifecycle before S2. A later cancellation/protocol change reruns these faults and affected real-tool paths. Accept S1's commit and lifecycle evidence into S2.

## S2: Can the smallest real mismatch be found and independently replayed?

**Purpose and consumer.** Establish the complete rejection path on simple combinational examples before trusting more search or sequential complexity.

**Entry.** Bind S0's exact tool manifest, S1's accepted supervisor commit and current D0-reviewed spec/contract/architecture. Implement the reviewed manifest/witness formats, legal-input rules, required output bits and stable naming; amend and review any needed change before coding it. Begin with original fixtures that have fully defined behavior and small exhaustively checkable input spaces.

**Bounded work.** Build a shared-input miter with an OR of required-output differences. Run a small bounded baseline (SBY/ABC `bmc3`, or the explicitly selected S0 alternative). Decode its proposed witness. Compile the original two modules into a fresh Icarus replay invocation, apply only legal primary inputs, and sample settled outputs using the declared schedule. The simulator, rather than an engine log line, supplies the observed mismatch. Add a trivial case where a deliberately weak fixed testbench misses a bug and the filter supplies the missing input.

**Output and home.** Add `internal/{design,backend,witness,replay}` and `testdata/{comb,negative-controls}`. Implement the relevant reviewed CLI subset (`run`, `replay`, `doctor` as specified in D0); document supported syntax and a worked comparison/replay example in `docs/usage.md` with the corresponding tests. Distinguish remaining specified-but-unimplemented commands. Save a normalized witness and replay observations with source/contract hashes; update architecture and requirement traceability in the same change set.

**Acceptance.** Exhaustively enumerate tiny fixtures to establish their independent expected mismatch sets. Confirm every rejected witness belongs to that set. Correct/semantically equivalent controls, corrupted traces, stale hashes, missing outputs, unsupported constructs, bounded no-bug, tool errors and replay errors never reject. Two real comparisons overlap using S1's two workers. A backend failure followed by valid replay cannot bypass the required complete trace/provenance checks.

**Unknown/repair and handoff.** Unclear width/signedness, X handling or witness mapping is BLOCK STEP for the affected case; narrow the subset or fix mapping. Do not infer witness validity from the same AIG model that generated it. Changes to miter construction or replay scheduling invalidate all affected S2 controls and downstream S3–S5 evidence. Accept the complete rejection path, not just a solver SAT result.

## S3: Can sequential witnesses preserve legal reachability and sampling?

**Purpose and consumer.** Extend the trusted S2 path to bounded single-clock behavior without accepting unreachable-state differences. S4 search can then use saved states only with legal path provenance.

**Entry.** Use the accepted S2 commit, current reviewed spec/contract/architecture, and original small counters/FSMs/pipelines with a specified reset protocol. Apply the reviewed reset polarity, edge behavior, initial conditions, latency alignment, legal input transitions and output-valid windows; any extension needs its affected D0 review before implementation.

**Bounded work.** Implement the reviewed witness cycle/edge semantics and export the whole input/reset prefix from the accepted initial condition. Replay it against both original modules without forcing internal registers. Support only initialization patterns that lower faithfully. Detect a bug after a short sequence, a reset bug, and an output bug behind a validity condition. Include an unreachable-state-only difference that must not reject. No unproven internal cutpoints or arbitrary state snapshots enter the rejection path.

**Output and home.** Extend witness schema/decoder and `testdata/sequential`; document the supported reset and sampling subset. Preserve trace cycle numbers, first differing bit/value, and replay artifacts.

**Acceptance.** On tiny finite-state fixtures, an independent exhaustive reachable-state/input traversal supplies expected short mismatch traces. Valid sequential witnesses replay from reset; invalid transitions, missing prefixes, incompatible initial state, masked outputs and a changed contract do not reject. A mismatch beyond the selected bound remains no conclusion for that run. Testbench scheduling and the search model agree on the first checked cycle.

**Unknown/repair and handoff.** Unconstrained or X initial state is BLOCK STEP for that case until given a supported contract, not silently all-zero state. Multiclock, complex memories and unsupported temporal semantics stay excluded. A reset/sampling change reopens S3 and dependent backend/benchmark cases. Accept S3's supported subset and full-prefix path into S4.

## S4: Which additional search gives useful witnesses without weakening the gate?

**Purpose and consumer.** Evaluate search diversity through the existing result/replay interface. Do not build a new verifier merely to add engines.

**Entry.** Use S3's stable comparison/witness contract, current reviewed spec/architecture, pinned tools, and baseline cases. Add one backend at a time; bind exact supported engine CLI and witness encoding. Review any changed adapter interface, cancellation/resource strategy or supported semantics before implementation, then synchronize code, tests and docs before performance comparisons.

**Bounded work, in order.** First add ABC simulation (`sim3`) if useful as a low-cost baseline. Then gate ABC `&sim4`: pin its source, build native, verify command/flags, unsupported-input detection, witness export, state-prefix provenance and replay mapping. Its rarity-guided reachable-state simulation plus short seeded BMC closely matches the intended opportunistic search, but is experimental here. Do not silently discard constraints to satisfy a backend. Next, if the main path is sound and affordable, compare EBMC bounded search through its own frontend. Keep engine libraries outside the coordinator. Reuse previously confirmed input sequences for the exact comparison contract before new search; cache entries remain validated and versioned.

**Output and home.** Backend adapters/profiles, capabilities and status mappings in `internal/backend`; an exact tool lock; tests and a small ablation report. A disabled optional backend has a recorded reason rather than a fabricated success.

**Acceptance.** Each enabled backend passes the same witness-validation and fault suite. A bounded PASS/UNSAT within the searched depth maps to no conclusion. The first no-conclusion result does not cancel another useful running search; only a confirmed mismatch or exhausted shared budget does. Cached witnesses are replayed before reuse. New engines must contribute measured bug yield or another stated benefit to enter the default profile.

**Unknown/repair and handoff.** Missing `&sim4`, unacceptable build cost, fragile export or no measurable benefit permits a completed negative finding for that experiment. EBMC is optional and may stop at a documented capability finding. Search from internal targets is allowed only with concretely reachable top-level replay. A new backend does not reopen an unchanged supervisor, but does rerun its specific descendant/failure behavior. Accept only qualified profiles into S5.

## S5: Is the two-worker filter useful and stable on the actual 8 GB Mac?

**Purpose and consumer.** Decide whether the prototype is useful under the intended budget, and identify what limits its throughput. S6 may claim only these demonstrated results.

**Entry.** Freeze the filter/tool versions, current reviewed spec/contract/architecture, and public original corpus. Reconcile the spec's traceability section with actual code, tests and supported user instructions before benchmarking. Adopt [testing.md](testing.md)'s measurement definitions and [macos.md](macos.md)'s provisional resource profile. Keep tuning fixtures separate from held-out evaluation families. Later external/LLM examples require redistributable provenance and their own validity review.

**Bounded work.** Run clean correctness and lifecycle regressions before timing. On the actual 8 GB Mac, measure two-worker batches with cold and warm preparation, fixed seeds/bounds and repeated runs. Record elapsed time through independent replay, preparation/search/replay breakdown, confirmed bugs per wall-clock minute, timeout/crash reasons, aggregate process-tree memory estimate, pressure/swap observations, overlap and cleanup latency. Compare with the same small simulation workload and an explicitly labeled one-worker benchmark baseline; two remains the default. Measure an actual bounded-search-only baseline against added simulation/`&sim4`/corpus reuse when enabled. Do not assume two workers double throughput.

**Output and home.** Commit a small sanitized benchmark manifest, raw bounded metrics and a readable report under `benchmarks/`. Large transient tool output remains local/ignored. Record unsupported cases and denominators, not just successful runs.

**Acceptance.** All confirmed results replay. Correct controls have no false rejection in the tested set; this is empirical coverage, not a universal proof. Both workers demonstrably overlap real work. The run fits the measured resource thresholds, handles forced failures, and leaves no tracked tool processes. Report both incremental bug yield and cost; no supported speed or quality preference is an admissible result. A single dramatic case cannot establish overall throughput.

**Unknown/repair and handoff.** If pressure is excessive, reduce design size, unrolling depth, engine memory/threads or simultaneous builds while retaining two workers on admitted small jobs. If overhead dominates, measure reuse of reference preparation or persistent out-of-process engines before considering native embedding. An unavailable actual Mac blocks the Mac suitability claim and S6's Mac-tested release, while allowing an honestly labeled experimental repository. Rent infrastructure only after a separately requested need is established. Accept the measured envelope or precise limitation into S6.

## S6: Can another person reproduce what we claim from a clean clone?

**Purpose and consumer.** Publish a useful initial artifact that a contributor or training-tool author can evaluate without this conversation.

**Entry.** Bind the S5 evidence manifest, exact code/tool commits, and matching reviewed spec/contract/architecture versions, or explicitly choose a documentation-only/experimental release with all unrun claims withheld. Recheck current public files and licenses before release.

**Bounded work.** Run the documented native install, build, two-worker demo, witness replay and focused regression commands from a clean clone. Add CI for Go formatting/vet/tests/race checks and supported tool smoke cases; verify available native macOS runner architecture before choosing labels. CI proves its own host only. Review README/CLI wording for the two-status contract, scope restrictions and installation prerequisites. Include original fixtures, contribution guidance, dependency notices and a minimal reproducible issue format. Keep private designs, screenshots, personal workspace instructions, local paths and credentials out of public artifacts.

**Output and home.** A tagged initial release when justified, or an explicitly experimental repository plus next blocker. Update README navigation, native recipe, tool lock and this current-state block together; commit a compact release/test receipt.

**Acceptance.** The clean-clone commands produce the described observable results; documentation explains the first counterexample and why no conclusion is not a pass. Audit the spec's traceability section against the actual architecture, code, named tests/results, CLI help, and user examples; resolve drift before acceptance. Public claims trace to actual evidence. All accepted requirement rows have either a demonstrated pass or an explicit withheld claim. A plan's existence, a green CI run or D0's design review does not satisfy the runtime requirements.

**Unknown/repair and handoff.** A failed fresh install blocks the tested-install claim; repair that path and recheck its consumers. A license/provenance gap blocks publishing the affected material, not unrelated original work. Completion stops at this initial scope; multiclock support, training integration, larger hardware, fuzzing campaigns and more engines are separate follow-on decisions.

## Repository organization as the code arrives

| Path | Responsibility and creation slice |
| --- | --- |
| `README.md`, `docs/` | Public explanation, contract, plan, checks, tool rationale (setup now) |
| Required future `docs/spec.md` | Normative product requirements/interfaces and requirement-to-design/code/test traceability (D0; reviewed before implementation) |
| Required future `docs/architecture.md` | Reviewed component/process design, interfaces, lifecycle and rationale (D0; maintained with changes) |
| Required future `docs/usage.md` | User guide, supported CLI and comparison/replay examples (structure in D0; tested content with implementing slices) |
| `cmd/rtlfilter/` | CLI/coordinator and worker entrypoints (S1) |
| `internal/supervisor/`, `internal/runner/`, `internal/budget/`, `internal/protocol/` | Process lifecycle, resource accounting, versioned messages (S1) |
| `internal/design/`, `internal/backend/`, `internal/witness/`, `internal/replay/` | RTL preparation, engines, normalized traces, independent replay (S2–S4) |
| `testdata/` | Original comparison fixtures and adversarial traces with expected outcomes (S1–S3) |
| `tools/versions.lock`, `scripts/` | Exact engine/tool versions and tested native setup helpers (S0 onward) |
| `benchmarks/` | Corpus manifests, metrics schema, small evidence and interpretation (S5) |
| `.github/workflows/` | CI added when executable checks exist (S1/S6) |

Do not create empty spec/architecture files or placeholder review receipts to pass D0, fake implementation files, or green placeholder tests to fill the layout. Each implementation slice applies the synchronization gate: reviewed design first, then a coherent change set with code, meaningful tests, evidence and affected documentation.

## Unknowns and reopening rules

| Unknown | Consequence and owner | Next action / trigger |
| --- | --- | --- |
| Initial-scope spec/architecture content and their actual review acceptance | BLOCK STEP: S0 and all prototype implementation; D0 maintainer/reviewer | Author both documents, walk the required scenarios, resolve blockers and bind the actual PASSED receipt before advancing. |
| Later documentation/code/test drift or stale design review | BLOCK STEP: acceptance of the affected change; slice maintainer | Review changed design/behavior before coding, synchronize artifacts and recheck affected requirements; do not inherit an old receipt for changed content. |
| Actual native tool/build support on A18 Pro and current macOS | BLOCK CLAIM: installation/suitability; S0 maintainer | Probe actual host in S0; never infer success from source availability. |
| Which packaged ABC includes usable `&sim4` | CARRY; blocks only that backend; S4 maintainer | Check pinned source and smoke export before enabling. |
| Practical aggregate memory/pressure threshold | BLOCK CLAIM: 8 GB envelope; S5 maintainer | Calibrate S1/S5; reduce per-job scope rather than silently remove a worker. |
| Reference constrains behavior the spec leaves open | BLOCK STEP for affected comparison; contract owner | Require explicit required-bit/validity/legal-input contract or exclude case. |
| Tool witness cannot map to a legal top-level input prefix | BLOCK STEP for rejection on that path; replay owner | Repair export/mapping or return no conclusion. |
| Added search improves real candidate rejection | CARRY; BLOCK CLAIM: benefit; S5 maintainer | Run held-out comparisons with preparation and replay costs included. |
| Public corpus can be redistributed | BLOCK STEP for publishing affected examples; maintainer | Use original fixtures until provenance/license is established. |

On changed contract, source, tool, host or configuration, locate the earliest affected slice and invalidate dependent results explicitly. Preserve still-applicable checks. A stronger future claim requires its own evidence; uncertainty is not an instruction to keep researching indefinitely.

## Completion and restart receipt

The current planning handoff consists of this revision, its linked contract/test/Mac/tool documents, repository contribution/agent/PR guidance, and [review.md](review.md). The user explicitly required reviewed spec and architecture documents before implementation and synchronized documentation/code/tests. This revision plans those products; it does not assert D0 has run or passed. Runtime rows remain untested. The prior plan is preserved by Git history; historical receipts below keep their as-of meaning, including their superseded S0 next-action wording. Current authority and next action come only from the front block.

At each later slice boundary append: `slice; input commits and reviewed spec/contract/architecture/test-design identities; output commit; affected requirement IDs and documentation/code/test synchronization disposition; question answered; direct checks and host; evidence path; accepted limits; stale downstream uses; next slice or stop`. Keep the front block synchronized with the newest receipt without rewriting historical receipts.

After interruption, first read the actual repository HEAD and this current block, inspect any partial run/write, bind the active card and exact inputs, and continue its unfinished check. A resume instruction restores context; it does not authorize a larger phase.

### Setup receipt (2026-12-30)

The public repository was created under `bradpierce-ai-eda/rtl-counterexample-filter`, with `main` as the default branch. The initial 13-file set at commit `c94e4a8612a1466e35cf61487f68e30eda45e73d` was read back through the GitHub connector; all 13 UTF-8 contents matched the prepared files exactly. Local relative-link checks, a scan for private workspace paths/contact markers, and Git whitespace checks passed. The published plan's headings and tables were inspected in GitHub's rendered view. Apache-2.0 was recognized on the repository page.

The GitHub connector's content write returned `Resource not accessible by integration` for this newly created repository; the authorized files were published through GitHub's signed-in upload/editor interface instead. Readback succeeded. This does not establish that connector write access is fixed for later changes.

Scope accepted by these checks: plan/repository construction, saved-content identity, navigation and visible structure. Runtime, native installation, concurrency, crash containment, memory fit and bug yield are all NOT_RUN. Next substantive action remains S0 when implementation is requested. This receipt records the verified initial commit; its containing follow-up commit changes only this plan's setup state/receipt and requires its own readback.

### Revision 0.2 planning receipt (2026-12-30)

The user required reviewed spec and architecture documents before implementation and continuing synchronization of documentation, code and tests. This amendment starts from `eb3980e9daec1e54e33dae385f1f0e5930017689`; its Git history preserves the prior plan. D0 now precedes S0 and all prototype implementation, including executable harnesses/build automation. Later milestones consume the reviewed baseline; substantive changes reopen the affected review before coding. The same coherent change set must carry relevant documentation, code, meaningful tests, and traceability updates, with justified non-impact where appropriate.

The maintainer reviewed the actual amended plan and its nine corresponding repository guidance/doc files against those requirements and walked the disruptions recorded in `docs/review.md`. Local relative-link/anchor, private-path/contact-marker, code-fence, gate-order/required-clause, unchanged historical-receipt, and core-invariant checks passed. This is planning/artifact evidence only. Publication of this amendment is complete only after all ten changed files are read back from the public repository and match the intended contents.

D0 remains CLOSED: the spec and architecture are required future deliverables, not empty files created to imply completion. Neither document review, prototype implementation, CI enforcement nor native Mac execution has occurred in this amendment. Once execution is requested, the next substantive action is D0 authoring and review, with the exact current plan and existing contract/test designs as its inputs.
