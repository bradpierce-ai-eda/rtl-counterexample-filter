# Prepared-reference reuse: D0 design brief


D0 resolution: the exact supported initial choices, mechanisms, test designs and empirical prerequisites are in [architecture](architecture.md), [specification](spec.md), [v1 identity/schema profile](json-formats.md#frozen-v1-wire-and-identity-profile) and [D0 evidence](d0-evidence.md). This brief retains the design obligations and alternatives; do not mistake an unselected option for an initial dependency or a design choice for qualification. The [plan](plan.md) owns authority.

This is an accepted planning input to [D0](plan.md#d0-are-the-product-spec-and-architecture-reviewed-before-implementation), alongside the [storage](storage.md), [interface](interfaces.md) and [Go package](go-packages.md) briefs. It requires reviewed decisions in the actual spec/architecture before implementation. It does not select a final serialization, schema or API, qualify a tool, or claim a speedup. Current authority and progress live in [plan.md](plan.md).

## Prepare the reference independently of each candidate

For a fixed reference and preparation context, save an immutable prepared model and the mapping/provenance needed to use it. Reuse that bundle across candidates, both workers and later runs. The baseline backend must qualify this path in S2 rather than defer it until a performance problem appears.

Place the checkpoint after the selected candidate-independent elaboration/lowering/mapping passes, but before joining a candidate, comparison-dependent optimization and bounded unrolling. Prepare each candidate separately. Load the saved reference into each job's private working design, construct that comparison's miter, and run the remaining processing and search there. A downstream transformation that depends on a candidate, bound or comparison rule cannot be silently promoted into the shared artifact.

For Yosys, a promising checkpoint is serialized generic RTLIL after the selected lowering/mapping passes. D0 must choose the exact passes, format and preserved metadata; S0 probes them at the pinned tool version and S2 qualifies our preparer/load path. This is generic logic preparation, not a requirement for standard-cell technology mapping. If a chosen pass bakes in a library, assumption, output selection or initialization rule, that dependency belongs in the preparation identity.

The search adapter owns its preparation format and tool commands. The top consumes domain identities, capabilities and opaque artifact references, not Yosys objects, AIG nodes or SQL rows. A small preparation/cache seam belongs at its actual consumer; it does not require a sixth broad plugin interface. An EBMC or other backend may have its own qualified checkpoint or a qualified fresh path. It need not consume a Yosys netlist. Keep correctness and publication policy in the shared core.

## Three identities with different purposes

| Identity | What it binds and what it permits |
| --- | --- |
| Prepared-reference key | The complete effective reference/preparer inputs below. Permits lookup of a compatible prepared bundle, without binding it to one candidate. |
| Artifact identity | Content hashes of the actual immutable model, required signal/state/source mappings and provenance files. Permits integrity checks of that particular bundle; the preparation key alone does not certify its bytes. |
| Comparison/run/attempt/result identity | The current original reference and candidate, full comparison contract, tool/profile/seed/budget and generation/replay/publication provenance. Every proposed or confirmed witness remains bound to these current identities. A preparation hit cannot reuse a previous validation. |

D0 defines canonical encoding, hash algorithm/domain separation, field meanings and compatibility rules. The preparation key must include:

- Preparation-contract, key/schema and serialization-format versions; backend/preparer identity and mapping rules/version.
- The complete ordered, resolved reference source/dependency closure and content hashes: includes, compilation units, include resolution/search order, macros/defines, top, parameters, language modes and referenced library/model files. Names or modification times alone are insufficient.
- Exact effective frontend/preparer/tool/binary/plugin/build identities, pass/script sequence, configuration and any preparation seed that can affect the artifact. Normalize or bind environment-dependent inputs; refuse reuse if the effective context cannot be established.
- Every semantic choice baked into the model, including reset/initial state, clocks, value/X handling, memory/black-box models, assumptions, output pruning or validity semantics where applicable. Rules applied only later remain in the full comparison contract, rather than unnecessarily partitioning reference preparation.
- Platform/build compatibility when portability of the serialized bundle has not been qualified.

Candidate sources, per-search seeds/bounds/budgets and run IDs normally do **not** belong in this key. Include one only if it actually changes the cached preparation; preferably keep such processing downstream. A candidate-only edit should keep the same prepared-reference key while changing the full comparison identity. Conversely, an included-file edit, changed parameter, baked-in reset rule or changed preparer must miss or invalidate the affected entry.

Bind preparation to an immutable source snapshot or equivalently verified closure. Replay must use the original source identities of the current comparison. A file edited during preparation or between search and replay cannot inherit the old identity. Do not hash one source revision and prepare or replay another. Replay must preserve each separately bound elaboration namespace/context, even when reference and candidate use identical names or conflicting macros. Apply RP-* together with RC/IO; a valid cache key or source hash cannot establish that the simulator observed the intended pair. Keep the initial trust/staging scope and refuse unsafe dependency resolution.

Independent fresh builds need not have byte-identical netlists or the same generated names. Each published bundle has its own verified content identity; semantic and mapping qualification establishes that a saved/read-back model faithfully represents the intended reference. Do not confuse artifact integrity with proof that the frontend is correct.

Apply [JSON identity and compatibility rules](json-formats.md) to any JSON metadata/key input. D0 defines a versioned normalized identity projection and qualified canonical encoding separately from actual artifact-byte hashes. Pretty printing or member order must not partition semantic keys; source-file byte hashes, meaningful dependency order, exact value/type mappings and every effective baked-in rule remain binding. A result/worker schema version alone must not invalidate unrelated reference preparation, while a changed preparation mapping/identity contract must invalidate its affected entries/readiness. Run IO-10 with RC-01/02/11; serialization or canonicalization success never substitutes for source identity or original-RTL replay.

## One store, one shared build, two private working designs

SQLite owns indexed preparation metadata: key, format/context provenance, readiness/invalidity, artifact references, current producer identity and bounded measurements. Large models and mappings are immutable files under the existing artifact policy. An immutable bundle manifest is permissible; another mutable JSON catalog or a directory scan as the normal lookup path is not.

The coordinator owns the metadata write path and one in-flight preparation per key. On a cold simultaneous request, admit one producer through the existing worker/tool resource budget and attach both interested jobs to that build. Avoid duplicate expensive preparation and reject duplicate or late publication from a superseded producer. Reuse ordinary Go coordination and the existing store/artifact mechanisms; no distributed lock service or new persistence framework is needed.

On a ready hit, both worker PIDs may read the same immutable bundle. Each owns its loaded model and private job directory; candidate renaming, miter construction, optimization and unrolling cannot alter the shared files or another job's design. Reusing disk preparation does not imply a single shared in-memory netlist. Both workers' loaded models and tool descendants still count toward memory use.

Waiting for the initial shared build does not demonstrate overlapping useful search. S2 must separately demonstrate one cold producer and two actual workers doing overlapping real comparisons from a ready artifact, with different candidates and correct result association. The normal configuration remains two workers even when one waits for preparation or resource admission.

D0 must define ownership and bounded lifetimes explicitly: one cancelled waiter cannot cancel a shared build still needed by another; a run deadline or loss of all interested consumers can stop it under the reviewed policy. A cancelled/expired producer cannot later overwrite current readiness. Never hold a database transaction across preparation, waiting, loading, search or replay. Source snapshot and artifact lifetimes must cover every active reader.

## Publication, invalidation and recovery

D0 specifies the small record state machine, producer tokens, idempotent transitions and reader/eviction coordination. The invariants are:

1. A ready entry identifies a successfully completed, validated, fully published immutable bundle. Validate required files, mappings, format and exact key before recording readiness. Use short metadata transactions after file publication; database and filesystem are separate boundaries.
2. Lookup/load checks readiness, context compatibility and required-file integrity before use. A stale database flag, matching filename or partial staging directory is not a hit. Define a bounded validation method that cannot accept changed bytes through an unsafe path or time-of-check/time-of-use gap.
3. Any changed preparation dependency or incompatible key/format/tool/mapping version selects a new key or explicitly invalidates the old entry. Unchanged references remain reusable across candidate-only changes. Invalidation does not rewrite old run provenance or silently inherit qualification for the new context.
4. Missing, corrupt, incomplete or incompatible entries are unusable and diagnosed. Quarantine/invalidate them and allow a bounded fresh rebuild or qualified uncached path if the remaining budget permits. Never use suspect preparation to avoid a timeout.
5. Cache acceleration is optional for a particular run, but required result persistence is not. A cache miss/unavailable optional bundle may fall back to fresh preparation; failure of required SQL outcome/provenance or artifact publication still withholds confirmation. No silent alternate catalog or ignored store failure.
6. After interruption, reconcile actual rows and files before retry: unfinished producers, publication before metadata commit, commit before waiter notification, orphan staging/final files, and stale returns. A restart cannot infer liveness or kill authority from a saved PID. No partial bundle becomes ready, and a valid ready entry cannot be clobbered by a late builder.
7. Bound staging, entries, bytes, validation I/O, waiting queues and retries. Use indexed lookup and proportionate retention. Protect active readers from eviction; do not remove essential original-source/replay evidence of a committed result when evicting an optional prepared model. D0 defines quiescence, cleanup and backup/restore treatment under the existing storage policy.

Use the selected artifact publication and SQLite recovery mechanisms, with applicable AD/DB/GP tests. Process-crash tests check their declared interruption model, not power-loss durability or exactly-once notification.

## Correctness and qualification before integration

The mandatory prepared-model reuse accelerates search only. Optional reuse of separately compiled original-reference simulation artifacts is governed by the next subsection. Every proposal still undergoes the shared core's current comparison/source/capability, legality, full-prefix and required-output checks, original-RTL independent replay, and required artifact/SQL publication gate. A prepared-reference hit is neither a confirmed mismatch nor evidence of equivalence. Reused input sequences from the separate witness bank also require current-source replay.

D0 resolves [RC-01–RC-12](testing.md#prepared-reference-cache-qualification-designs-required-in-d0) into concrete fixtures, independent expected observations, faults, level/applicability and receiving slices. Apply all four testing levels and retain same-contract suites/callers unchanged. Qualify the preparer, serialization/readback, metadata, artifact and concurrent-use obligations with real tools/files/SQLite before connecting the cache to production search. Fixture-only S1 tests cannot certify a native prepared model.

Use tiny combinational truth sets and independently enumerated reachable sequential traces to compare fresh preparation with saved/read-back preparation on fixed stimuli, required observations and mappings. Include candidate changes, include/parameter/tool/context changes, corrupted files, one cancelled waiter, late builders, restart boundaries and active-reader eviction. Check that both cached and fresh paths preserve the intended semantics. Do not demand byte-identical builds, identical first witnesses or equal rejection yield under a time limit; different available search time can legitimately change discovery.

## Optional original-reference replay compilation reuse

The independent replay guarantee requires fresh simulation state and the exact original reference and candidate source/elaboration contexts, not necessarily recompilation of an unchanged reference for every witness. D0/S0 investigate whether the selected simulator supports an immutable independently compiled **original-reference** artifact with current legal stimulus supplied separately as data. Reuse only if the exact independent original-RTL path remains qualified, compilation is candidate/stimulus-independent (or all baked inputs are explicitly bound), and the measured cost warrants it. Use fresh processes, private run state/directories, trusted stimulus and observation and current trace/identity/prefix checks on every replay. Never reuse results, prior validation, live simulator state, the search-prepared model or a candidate-derived observer. If the harness bakes in candidate, stimulus or observation details, they belong to the effective identity; do not claim cross-candidate reuse where independence is absent.

Reuse the existing coordinator-owned indexed metadata, immutable artifact, producer/readers, validation, invalidation, recovery, retention and resource mechanisms, with separate artifact-kind/key domain and exact compile/tool/build/host compatibility. Bind original source closure, top, language/defines/includes/library/parameters, trusted harness/observer/compiler version and all compile-time schedule/observation configuration; bind exact bundle bytes and recheck compatibility/integrity before each load. Apply the existing bounded fresh compilation fallback (or no conclusion) on corruption or incompatibility, without bypassing required persistence. S2 qualifies real fresh-compiled versus reused reference replay on identical stimuli and independent truth observations, both-worker isolation and candidate/compile-context changes before any enabled reuse. Extend qualified state/reset/sampling in S3 if enabled there. RC-13 records eligibility, alternate or missing capability, and fresh/cold/warm compile/load/hash/memory costs in the same receipts. Do not add a second cache subsystem or make this optional optimization a prerequisite for the mandatory search-reference cache. If unavailable, too costly or not independent, retain fresh compilation and record the decision.

## Budget and measured benefit

[Reportable-confirmation timing](contract.md#budgets-and-isolation) includes required file finalization and acknowledged result commit; full measured batch time also includes bounded terminal handoff/cleanup. A cached search speedup cannot omit these costs or turn a late result into an on-time success. All required pre-output intent acknowledgments are included; offered-arrival and wait accounting stays fixed across arms.

[Witness-bank evaluation state](testing.md#witness-bank-evaluation-controls) is separate from cold/warm/fresh prepared-reference state. Fixed comparisons bind an identified frozen bank and reset policy; chronological learning has a separately declared exposure/update protocol. A different bank snapshot does not change the reference-preparation key unless it actually changes baked-in preparation, and neither bank contents nor cache readiness reuse replay validation.

Preparation, validation/hashing, load/copy I/O, shared-build waiting, miter processing, search, export, replay and cleanup all consume the existing budgets. No third unaccounted heavy build may run outside the two-worker admission policy. Account for a physical shared build once in run totals; each waiting job's elapsed latency still includes its own wait. Do not add overlapping waits and report them as physical preparation cost.

S5 compares explicit cold-miss, warm-hit and fresh-bypass runs on the actual 8 GB Mac, with source/tool invalidation cases and cross-run reuse. Record the preparation key/artifact identity, hit/miss/rebuild reason, build/load/validation/wait costs, candidate count, both-worker overlap, disk growth and aggregate memory/pressure. Report any prewarming cost and the cache state at measurement entry. Warm runs cannot hide the work required to create the cache. Sharing a disk model does not promise lower resident memory, higher bug yield or a speedup. If replay-compilation reuse is enabled, distinguish its state from search-model and witness-bank state; charge physical shared builds once, each waiter elapsed latency, load/private state and validation cost, and compare fresh compilation. Preserve original source/replay evidence after optional eviction.

## Upstream serialization basis

- [Yosys frontend commands](https://yosyshq.readthedocs.io/projects/yosys/en/stable/cmd/index_frontends.html): `read_rtlil` loads a serialized internal design.
- [Yosys backend commands](https://yosyshq.readthedocs.io/projects/yosys/en/stable/cmd/index_backends.html): `write_rtlil` supplies a reusable design representation; its readable variant loses perfect replayability metadata. AIG export has its own supported-cell and flattening requirements.
- [Yosys formal commands](https://yosyshq.readthedocs.io/projects/yosys/en/stable/cmd/index_formal.html): miter construction consumes both designs and may do joint processing. That processing stays after the reference checkpoint.

These are source-level reasons to investigate the checkpoint. D0/S0 must bind selected versions/passes and S2/S3 must establish actual roundtrip, mapping and supported initialization behavior. A documentation URL labelled stable is not a tested tool pin.
