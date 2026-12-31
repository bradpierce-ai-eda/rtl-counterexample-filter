# Testing and benchmark design

These tests are planned. Record execution evidence through the current slice in [plan.md](plan.md); do not treat this checklist as results.

## Design review before executable tests and implementation

D0 reviews the initial-scope spec, comparison contract, architecture and acceptance-test designs before S0 or prototype code. The required future `docs/spec.md` assigns stable IDs to material requirements and maps each to its normative text, architecture mechanism, planned component, named acceptance/fault check, expected observation and current test status. Planned locations and NOT_RUN are valid at this stage; they do not establish runtime behavior. Review the actual documents and walk their scenarios, rather than passing the gate because filenames exist. Keep version-bound findings and resolved blockers in `docs/review.md`.

## Synchronization checks for each implementation change

| Question | Direct check and disposition |
| --- | --- |
| Was the corresponding behavior/design reviewed before coding? | Bind exact spec/contract/architecture identities and D0 or affected amendment receipt; missing/stale review blocks the affected change. |
| Does the test express the intended requirement? | Read the normative requirement and independent expected outcome, including relevant negative/fault/two-worker cases; do not accept a test merely because it follows the new implementation. |
| Are documents, code and tests delivered together? | Inspect the actual coherent change set and affected user/developer examples, diagnostics and schemas. Record justified unchanged treatment; do not defer necessary documentation to a later milestone. |
| Can each implemented requirement be traced? | Resolve the spec's traceability entries to actual architecture sections, code and named tests/results. Unimplemented requirements stay explicit; planned tests remain NOT_RUN. |
| Does a changed CLI/schema/example remain consistent? | Run relevant help/schema/example checks when executable support exists; review semantics and compatibility directly. S6 repeats the documented user path from a clean clone. |
| Do checks actually support the claim? | Record host, versions, executed commands and limits. CI can check structure and tests but cannot alone certify semantic alignment or Mac resource fit. |

The maintainer applies these checks at each milestone handoff as well as code review. S1 adds feasible automated documentation/interface checks alongside the first executable checks. A failure reopens only the affected design review and dependent tests. Editorial-only changes use relevant text/link checks; this policy does not require meaningless test or document edits.

## Adapter contract-test designs required in D0

Resolve [interfaces.md](interfaces.md) in the actual D0 spec/architecture. For each applicable design below, define boundary/capability versions, fixtures, invocation and fault point, independent expected domain observations and public/store state, cleanup/recovery, and receiving slice. A named interface or a list of test titles is insufficient. These are non-executable designs until D0 passes and implementation is authorized.

| ID | Stimulus / question | Expected invariant and direct check | Execution slice |
| --- | --- | --- | --- |
| AD-01 | Inspect dependency graph, core-facing types and startup wiring | Consumer-owned domain contracts; core has no concrete engine/driver/SQL transaction or OS-process-mechanics dependencies; concrete adapter selection lives in composition; combine dependency checks with direct policy review | S1; extend with each boundary |
| AD-02 | Supported, unsupported, unknown or stale required capabilities; constraint/reset/mask a backend cannot represent | Core admits only qualified compatible requests; otherwise bounded qualification, alternate qualified path or no conclusion with diagnostic; no dropped requirement; bind exact effective tool/configuration/platform | S1 preflight; S2–S4 real qualifications |
| AD-03 | Run a supported search request through each enabled full frontend/search/export pipeline | Proposals normalize to the same domain meaning and preserve source-level identities; an independent frontend need not consume a common AIG; bounded no-bug is no conclusion, not proof | S2 baseline; S4 each added backend |
| AD-04 | Fixed exported traces with bit/port/cycle permutations, full/missing reset prefix, truncation and contradictory widths | Expected normalized inputs/events or explicit invalid-witness diagnostic; no invented values or arbitrary initial-state acceptance; compare with hand-specified expected trace | S2; S3 sequential; every affected decoder |
| AD-05 | Adapter claims PASS/SAT/confirmed, replay observes equal or masked/unknown outputs, or storage returns a validation flag | Only shared-core legality, original-RTL observations and required publication/commit steps can confirm; search/replay/store claims cannot bypass policy; use adversarial fault adapters | S1 core reactions; S2–S3 real result path |
| AD-06 | Replay known original-RTL input sequences under declared reset and sampling, with completed, partial and failed runs | Structured observations match independently expected values/events; core interprets legality, required-bit masks and concrete differences; no success from simulator exit alone | S2 real simulator; S3 sequential; each added replay adapter |
| AD-07 | Tool-specific no-bug, unsupported, malformed trace, crash, timeout, cancellation, replay and storage errors | Structured evidence/diagnostics retain distinctions and provenance; core maps to the declared no-conclusion reason; no generic pass/fail shortcut or log-string verdict in core | S1 fault paths; S2–S4 real adapter paths |
| AD-08 | Cancel/expire while descendants run or pipes/output fill; two worker jobs overlap | Runner honors declared cleanup/return/lifetime and bounded-output behavior on each supported OS; reuse lifecycle suite with real children and enabled tools; monitored memory is never reported as a hard cap | S1; S2/S4 tools; S5 measured envelope |
| AD-09 | Coherent store operation fails midway, returns twice or restarts after commit | Atomic outcome/witness/provenance semantics, stable idempotent identity and recovery; reuse applicable DB-01–DB-13 against the real selected SQLite driver, not only a fake store | S1–S2; S4–S6 as DB features arrive |
| AD-10 | Wire a diagnostic/fault implementation in place of one boundary | Core orchestration/policy uses the same domain contract without new vendor branches or signature changes; no second production store or plugin framework needed | S1; extend with S2 boundaries |
| AD-11 | Missing/altered required artifact, failed publication, weaker-than-required durability, or crash at file/DB/delivery boundary | Stable verified references or explicit failure; core withholds confirmation on missing required guarantees; reuse DB-03–05/10 and real filesystem tests; no cross-boundary atomicity claim | S1 publisher seam; S2 real artifacts; S6 restore |
| AD-12 | Cross-run/attempt/source return, changed adapter/tool/configuration, incompatible message/trace version | Core rejects stale identity/version associations and invalidates affected qualification; provenance binds exact supported contracts; unrelated attempts remain usable | S1 identities; S2–S4 real returns; S6 compatibility |

Use a reusable suite with explicit per-adapter capability applicability. Every enabled production adapter runs its applicable real-tool/driver/platform checks when introduced or changed. Record supported test coverage and genuinely unsupported cases; a missing required check blocks qualification, rather than becoming a silent skip. A disabled optional backend can remain NOT_RUN with a reason. Fakes/fault adapters validate core decisions and wiring, not native semantic fidelity, SQLite recovery or process cleanup.

Tests check common meanings and promised guarantees on supported cases, not equal bug yield, identical first witnesses, or equal runtime between engines. Search diversity is measured separately in S5. Reuse shared correctness, DB and lifecycle checks instead of maintaining parallel suites with inconsistent policy. Design changes require affected D0 review before code; executed results later bind exact adapter/capability/tool/platform versions.

## SQLite consistency, recovery and migration test designs required in D0

The [storage brief](storage.md) and [architectural principles](design-principles.md) are D0 inputs. Before passing D0, bind each applicable design below to the actual schema/interfaces, injection point, independent expected database/artifact/public state, recovery action and responsible implementation slice. A scenario label alone is insufficient. Requirements apply to the initial supported schema/features; genuinely future upgrade paths are marked not applicable with a version/scope reason until introduced. These are designs, not executed tests.

| ID | Stimulus / question | Expected invariant and direct check | Execution slice |
| --- | --- | --- | --- |
| DB-01 | New database, repeated startup and multiple configured connections | Exactly one supported schema/history; read back required settings; every relevant connection enforces foreign keys and constraints; no orphan validation/witness associations | S1 |
| DB-02 | Two workers return together; duplicate messages or the same witness arrive | Both workers overlap useful work while the coordinator serializes short commits; run/attempt identities stay correct; deduplication does not merge distinct attempts or create conflicting public results | S1–S2 |
| DB-03 | Abort/crash during outcome/witness/provenance transaction | Transaction is wholly absent or committed; a partial/pending record never becomes a confirmed result; read actual state before retry | S1; real witnesses in S2 |
| DB-04 | Crash before/after required-file finalization and before database commit | Required-file publication and identity rules hold; unreferenced files do not imply success; cleanup preserves referenced evidence; essential and optional artifacts are treated differently | S2 |
| DB-05 | Database commit succeeds but process dies before response/acknowledgment | Restart recovers the same committed result ID; repeated delivery is deduplicable; no new attempt/outcome or exactly-once-delivery assumption is invented | S1–S2 |
| DB-06 | Interrupted run, stale/late worker return, second coordinator startup or reused PID | Review-defined ownership and attempt transitions hold; no stale result overwrites newer work; saved PIDs do not authorize killing unrelated processes; resume/retries are bounded | S1 |
| DB-07 | Busy/locked store, exhausted disk, unwritable path, corrupt/unsupported store or storage cancellation | Bounded wait/buffering and explicit diagnostics; no false mismatch, uncontrolled retry or silent alternate catalog; required persistence failure reports `storage_failure`; supervisor can still enforce its tested lifecycle policy | S1–S2 |
| DB-08 | Bootstrap/current schema and every supported older-schema upgrade; newer-schema open | Version/history and data invariants match independently expected records; supported upgrades preserve identities/provenance; unsupported newer schemas are refused without destructive changes | S1; extend whenever migration paths are added |
| DB-09 | Interrupt/fail at migration boundaries, then restart/retry | Approved transactional/backup recovery leaves a known supported state or an explicit safe stop; history/version cannot falsely assert success; rerun does not duplicate destructive work | S1; each migration change |
| DB-10 | Consistent backup/restore with configured journal/sidecars and required artifacts | Restored schema/relationships and essential artifact identities are verified before use; backup is not an unsafe copy of only the open main file; known witness/query records survive | S1/S2 as features arrive; clean workflow in S6 |
| DB-11 | Compatible/incompatible witness lookup, changed contract/source, stale validation flag | Indexed query returns the independently expected candidates; current-source replay is always required; a database flag or cache hit alone never rejects | S4 |
| DB-12 | Benchmark queries/exports over seeded records including failures, retries, NULL/unknowns and unsupported cases | Match independently calculated populations/counts and version/configuration filters; one candidate counted once where required; unknown is not zero; consistent export snapshot is reproducible | S5 |
| DB-13 | Bounded growing corpus, concurrent reports and two active workers | Measure commit/query/checkpoint/cache/memory/disk costs and backpressure under the shared budget; no transaction holds engines/replay hostage; thresholds/settings and lost-sample limits are reported | S1 configuration checks; S5 actual growth/resource runs |

Use deterministic barriers and faults at publication/transaction/migration boundaries, temporary file-backed databases and independently specified expected records. Test the selected real driver/SQLite behavior, not only mocks of the store interface. Process-kill tests check process-interruption recovery; they do not establish power-loss durability. Assign stronger durability evidence only if the declared claim requires it. Include migration/restore/user instructions in the documentation/code/test synchronization checks when those paths change.

## Correctness and failure matrix

| Test family | Example stimulus | Required observation |
| --- | --- | --- |
| Two actual workers | Two jobs held at a synchronization barrier | Distinct worker/child PIDs; both running before release; measured overlap |
| Real parallel work | Two small independent tool comparisons | Both execute concurrently within the shared budget; each result remains correctly associated |
| Worker isolation | Worker crash; tool abort; hang; tracked grandchild; malformed message | Coordinator survives; sibling completes; affected job has a reason; cleanup removes tracked descendants |
| Bounded resources | Output flood; full log quota; oversized trace; per-job/overall deadline | Bounded memory/disk/output; no deadlock; cleanup completes; no false mismatch |
| Tiny combinational truth sets | Original small add/compare/mux circuits and targeted mutants | Every confirmed witness belongs to independently enumerated legal mismatch set |
| Equivalent controls | Rewritten expressions and other semantically equivalent small RTL | No rejection; any proposed witness fails replay or legality checks |
| Extra bug yield | Mutant missed by a deliberately weak fixed testbench | Filter produces a legal replayed vector; report this as a case study, not a general speed claim |
| Sequential reachability | Small counter/FSM; bug after a short sequence | Entire legal reset/input prefix reproduces required mismatch |
| Spurious abstract state | Difference visible only in unreachable state | No confirmed rejection from arbitrary states or unproven cutpoints |
| Semantics | Invalid input; masked output; latency/reset mismatch; width/signedness; X/Z; scheduling edge | Declared supported semantics honored; ambiguous/unsupported cases yield no conclusion |
| Witness corruption | Flipped input bit; swapped order; missing prefix; truncated or stale trace | Current-source replay/legality/identity gate rejects proposed witness |
| Status normalization | SAT without valid trace; bounded PASS; UNSAT to depth N; UNKNOWN; nonzero exit | Only successful qualifying replay produces `MISMATCH_CONFIRMED` |
| Parallel result races | UNKNOWN first; two witnesses; canceled partial output; worker replacement | Useful search continues after UNKNOWN; at most one committed public rejection; no partial result accepted |
| Cache identity | Changed contract/source/tool; two workers propose the same witness | Coordinator-owned transactional storage and deduplication; provenance preserved; current replay required |
| Preparation identity | Includes/defines/parameters/top mapping changed | Cache invalidation and comparison hashes prevent cross-case reuse |

The process fixtures must use explicit readiness signals, deadlines and barriers rather than assertions about arbitrary sleep lengths. Fault injection should validate lifecycle invariants, not mirror implementation functions. Test the public result boundary and actual process behavior.

For tiny sequential fixtures, independently enumerate reachable states and legal inputs to a small depth. This supplies expected behavior without trusting the same solver/frontend that produces the proposed witness. Do not assert that every arbitrary mutant is inequivalent; a mutation may preserve behavior. Classify unknown labels honestly.

## Resource profile to calibrate

Begin on small cases with two worker processes, one job per worker and one engine thread where the engine supports it. Candidate starting points are an approximately 3 GiB aggregate process-tree RSS stop threshold, approximately 1 GiB per active job, and 30 seconds total per comparison with 5 seconds reserved for replay/cleanup. Keep the remaining budget for coordinator/workers and frontend variation. These numbers are hypotheses to measure, not hard enforced memory guarantees or demonstrated feasibility.

If the host is already under memory pressure, decline or pause the run with a visible reason. Preserve the two-worker configuration. Reduce admitted case size and per-job search bounds before testing larger designs. Do not launch simultaneous heavyweight source builds alongside benchmarks.

## Benchmark record

For each case/run record:

- Filter commit; original corpus and comparison hashes; exact engine/solver/simulator commits; native architecture; macOS and Go versions; profile, threads, seeds and bounds.
- Cold/warm preparation status; wall time from admission through validated replay or final no conclusion; queue delay separately; preparation/search/export/replay/cleanup durations; exit reason.
- Confirmed mismatches; unique incorrect candidates rejected (one candidate counts once); no-conclusion reasons; incorrect/correct/unknown corpus labels and their source.
- Estimated aggregate process-tree RSS with sampling interval/method; largest process; observed host pressure/swap deltas and known missed-peak/double-counting limits. Do not sum individual-process high-water marks and call that a simultaneous measured peak.
- Distinct worker PIDs, active-job intervals/overlap, actual engine processes and threads, crash recovery and cleanup latency.
- SQLite driver/library/schema versions and effective settings; commit/query/busy/checkpoint overhead, bounded database/journal/cache/disk growth, artifact publication cost and export query/snapshot provenance.
- Search/replay/runner/store/artifact adapter identities, capability-contract revisions and qualification evidence for the effective tool/configuration/platform; distinguish unsupported from untested support.

Primary comparison: additional confirmed incorrect candidates per total wall-clock minute at the declared budget, with correctness and resource limits preserved. Include preparation and replay costs because candidates change. Present raw denominators, repeat variability, timeouts, tool failures and unsupported cases. Separate cold-start latency from steady batch throughput.

Compare the default two-worker configuration with an explicitly labeled one-worker measurement baseline and the same simulation workload. This baseline does not change the product default. Separate scheduling concurrency from engine diversity: first compare the same backend, then ablate simulation/rarity/BMC/corpus reuse. Use a held-out set of design families rather than tuning and evaluating on near-identical mutants.

A useful negative result is admissible: for example, elaboration dominates, an engine contributes no extra bugs, or memory pressure erases a concurrency benefit. Record the next specific engineering question rather than assuming optimization will help.

## Publication of evidence

Keep original redistributable fixtures, versioned SQL migrations, corpus metadata, bounded metrics, commands and interpretation in Git. Live SQLite databases and sidecars remain in ignored local working directories. Query operational records and publish sanitized versioned JSON/CSV snapshots with enough provenance to reproduce the report; exports are not a second mutable catalog. Ignore transient logs, compiled outputs and large traces by default. An explicitly selected sanitized witness/demo can be committed in its fixture directory. No proprietary HDL, local personal paths or private machine identity is required to reproduce a result.

CI should run Go formatting/vet/tests and meaningful race/lifecycle checks. Add native tool smoke coverage when those commands exist. The actual target Mac must still run the two-worker correctness/resource demonstration; a green workflow on another host does not establish the 8 GB envelope.
