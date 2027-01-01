# Plan review and repairs

Reviewed object: the initial 0.1 plan and linked contract, tests, Mac guide, tool rationale, README and contribution rules. This is the maintainer's instruction-level review, not independent empirical validation, a fresh reader test, or evidence of prototype execution.

## First findings and dispositions

| Challenge | Defect risk identified while assembling the plan | Repair in the saved candidate | Recheck / limit |
| --- | --- | --- | --- |
| Two workers could be only two goroutines or idle slots | Requirement might appear in prose without actual parallelism | S1 barrier/PID evidence; S2 real-tool overlap; two-process default; one-worker baseline only for measurement | Requirements map, S1/S2 and testing matrix agree; runtime untested |
| A tool's SAT trace might be spurious under the original RTL | Search and internal AIG replay could share the same wrong assumptions | Independent original-RTL replay, full prefix, legal inputs, bit/mask/identity checks in contract/S2/S3 | Every enabled backend routes through the same rejection gate; implementation untested |
| Native Mac memory caps might sound stronger than they are | An engine cap or Go heap setting does not bound all children | Explicit aggregate monitoring, approximate RSS/pressure limits, process accounting and no hard-isolation claim | Mac guide/test metrics distinguish policy from guarantee; calibration unrun |
| Optional novel source command could block the whole project | Packaged ABC may lack usable `&sim4` | S0 baseline binding; separate S4 source/export gate; a negative finding can complete that experiment | Dependency map permits progress without `&sim4`; CLI/export untested |
| A crash fix could kill one PID but leak grandchildren | Go context cancellation alone does not contain the tool tree | Explicit Darwin/Linux group design, tracked descendants, fault tests and bounded wait/output handling | S1 blocks real-tool use on unreliable cleanup; runtime untested |
| Finding no bug could become training acceptance | Bounded PASS, timeout or process exit can be misread | Two public statuses; reason codes; no-conclusion does not cancel useful sibling search | Contract and all stage acceptance tests preserve distinction |
| Source build/CI might be confused with the actual 8 GB host | A green other-host run would overstate feasibility | Actual-Mac S0/S5 gate; native runner checks; NOT_RUN evidence labels | S6 withholds Mac-tested release when that host is unavailable |
| A planning request could launch a substantial build | Scope could grow past the request | Current authority and S0 entry explicitly separate planning/setup from implementation | Stop boundary and restart instructions agree |

## Disruption walks against the actual plan

| Disruption | Detection and decision | Affected outputs and legal recovery |
| --- | --- | --- |
| Reference/spec interpretation changes on a valid-output window | Comparison manifest hash and S3 validity tests | Invalidate affected witnesses/caches/metrics; revise contract and replay before rejection claims resume |
| Corrected bit ordering or cycle index in an exported trace | S2 exact mismatch-set check; S3 independent short reachable-state oracle | Repair decoder, quarantine old witnesses and rerun dependent backends/benchmarks; unrelated lifecycle tests remain valid |
| Engine updated or the expected source/command is missing | S0 tool lock/capability smoke; S4 optional gate | Pin available baseline or record no conclusion for unsupported engine; do not invent flags or silently remove constraints |
| Host memory/OS differs from the assumed Mac | Doctor report and S5 host binding | Recalibrate platform evidence; withhold inherited 8 GB claim; retain portable contract/code evidence |
| A contract caveat disappears from the README | S6 actual-output check against requirement map and contract | Restore reader-facing caveat and recheck relevant claims; an accurate plan alone does not clear public docs |
| One backend says UNKNOWN before another has a witness | S4 normalization and parallel-race test | Keep useful search running within shared budget; accept only after validation |
| Two jobs change/write the same cache entry | Comparison identity and atomic write tests | Keep validated immutable entries; retry/read actual final object; never accept a partial record |
| Interrupted witness/result write or uncertain Git push | Atomic result gate; shared write/restart controls | Inspect actual file/HEAD/remote before retry; preserve unfinished work and resume the active slice |
| Good examples conceal an omitted pivotal negative test | S2/S3 explicit negative controls and S6 requirement-by-requirement inspection | Affected correctness gate remains untested/blocked until the missing test runs |
| New search method has no reference performance output | S4 qualifications and S5 measured ablation | It may be experimental or disabled; withhold benefit claims without blocking the baseline |
| An implementation helper proposes a broader successor | Current authority and one-active-slice rule | Record proposal; continue only the specified next slice within actual authorization |

Monetary denominators, paper pagination, blind avatar exposure and multi-author research merges do not apply to this software planning artifact. Analogous consequential issues (units, process identity, actual host, hidden assumptions, tool versions and shared-source changes) have explicit checks above.

## Requirement coverage and handoff

The requirement-to-product map in [plan.md](plan.md) covers Go, two real workers, 8 GB host constraints, validated rejection, no-proof status, crash isolation, qualified engines, a public repository, and restart continuity. Each row has an actual card and observable test. The saved documents contain these tests and the dependency/repair paths; the tests themselves have not run.

The plan is ready for review and later implementation within its stated scope. A public repository setup claim still requires remote verification. The next substantive step, once implementation is requested, is S0; no broader build or performance acceptance is inferred from this review.

## Revision 0.2: reviewed design documents and continuing synchronization

The records above describe the original 0.1 planning review and retain their historical meaning. Revision 0.2 supersedes its S0-first order with D0, a mandatory pre-implementation spec/architecture review. The accepted instruction for this revision is to require reviewed spec and architecture documents before implementation and keep documentation, code and tests synchronized. The prior repository state is preserved at commit `eb3980e9daec1e54e33dae385f1f0e5930017689`.

Reviewed object: the actual revision 0.2 plan and corresponding README, repository agent/contribution/PR guidance, document index, comparison-contract introduction, Mac entry guidance and test-design additions. Review perspective: maintainer's instruction-level completeness and adversarial scenario review. This is not a review of a completed product spec or architecture; those remain required future D0 outputs. No independent reviewer, human signoff, runtime test, native install or automated branch enforcement is claimed.

### First findings, repairs, and focused rechecks

| Finding | Repair in revision 0.2 | Focused recheck and disposition |
| --- | --- | --- |
| Requiring document filenames would permit empty templates or an unreviewed draft to unlock coding | D0 requires substantive initial-scope interfaces/requirements, an architecture mechanism/test mapping, scenario walkthroughs, exact candidate versions, findings, repairs and an explicit PASSED receipt | D0 acceptance and repository agent/contribution rules reject file presence and plan review as substitutes; PASS for plan instruction coverage |
| Original S1/S2/S3 wording deferred interface and witness decisions until implementation | Moved definition/review of worker messages, CLI/data formats and cycle/reset semantics into D0; changed later entries to implement the reviewed baseline or reopen affected review | Dependency map, S0–S4 entry/work clauses and next-action block now agree; PASS for plan instruction coverage |
| The old S0-first handoff could bypass the new gate after restart | Updated the current front and dependency map; labeled preserved setup/0.1 review receipts as historical | Current next action is D0, S0 explicitly requires D0 PASSED, and old receipts cannot supply authority; PASS for plan instruction coverage |
| General encouragement to write documentation would allow code to land while its docs/tests lag | Added a per-change synchronization gate, one spec traceability section, contributor/agent requirements and PR questions, plus milestone and S6 checks of actual artifacts | Changed requirements/design must be reviewed before coding; coherent delivery and no-drift acceptance are explicit; PASS for plan instruction coverage |
| Re-reviewing every traceability status edit could become a maintenance bottleneck | Limited renewed D0 review to affected behavior/design; focused consistency checks and applicability records cover nonsemantic updates | A test-status/link edit cannot silently change semantics, but does not force a full design review; PASS for plan instruction coverage |
| Multiple normative documents could drift or a green CI result could conceal disagreement | Spec incorporates the contract by reference; architecture/user docs map to requirements; unresolved conflict blocks affected acceptance; CI is one source of evidence | Single-owner document table, conflict rule and direct semantic review cover the actual meaning; no automation is claimed installed; PASS for plan instruction coverage |

### Disruption walks for this amendment

| Stimulus | Detection and required disposition |
| --- | --- |
| A contributor starts S1 with two spec/architecture templates but no review | D0 receipt/content acceptance fails; S0/S1 and all prototype code remain blocked until actual document review is complete. |
| An architecture change is coded after review of an older worker protocol | Exact reviewed identities and requirement mapping expose staleness; review the changed design before implementing it and rerun affected lifecycle/interface tests. |
| S0 discovers the selected backend cannot export the specified trace | Return the proposed replacement/interface change to affected D0 review; preserve unrelated design decisions and do not continue with undocumented behavior. |
| New CLI output changes code and tests but leaves the user guide stale | Synchronization checks and S6 actual user-path reconciliation block affected completion despite green unit tests. |
| A bug fix restores the unchanged reviewed contract | Bind the existing requirement/design and add relevant regression evidence; justify unchanged documentation where sufficient rather than demand cosmetic edits. |
| Only traceability test status changes after a run | Focused consistency/evidence check plus unchanged-requirement applicability record; no automatic whole-design restart. |
| Two documents disagree about no-conclusion behavior | Normative ownership/conflict rule blocks affected acceptance; reconcile spec/contract and their examples/checks before coding or accepting changed behavior. |
| A repository write lands only part of this revision | Inspect current HEAD/files, reconcile the actual delivered set, and withhold the synchronized-update claim until every affected policy/doc is published and verified. |

### Accepted requirement coverage and remaining work

| Accepted requirement | Actual destination and direct inspection | Disposition |
| --- | --- | --- |
| Reviewed spec before implementation | Plan D0 spec content and acceptance, explicit CLOSED front state, S0 entry, agent/contribution/PR rules | PASS for the planned requirement; spec authoring/review NOT_RUN |
| Reviewed architecture before implementation | D0 architecture content, joint scenario/mechanism review and version-bound receipt before S0/code | PASS for the planned requirement; architecture authoring/review NOT_RUN |
| Keep documentation, code and tests synchronized | Shared synchronization gate, traceability ownership, S1–S6 handoffs, tests matrix and contributor/PR guidance | PASS for the workflow specification; code/tests/CI enforcement NOT_RUN |
| Preserve Go, two workers, 8 GB host and rejection semantics | Existing requirements and lifecycle/replay/resource acceptance remain in place; amendment changes sequencing and documentation obligations | PASS for instruction preservation; empirical claims remain untested |
| Update the public repository | Publish the coherent changed-file set and verify remote bytes/links before claiming delivery | Publication/readback required separately from this content review |

Planning completion does not pass D0. The next substantive stage, once execution is requested, is to author and review the actual spec and architecture under D0. Subsequent implementation remains gated by that result and the actual execution authorization.

## Revision 0.3: SQLite and architectural reuse

Accepted instruction: make SQLite the preferred persistent operational store; cover consistency, recovery, migrations and testing in D0; prefer strong suitable existing components over ad hoc alternatives unless their added cost is disproportionate. The prior state is commit `58b014a056c4adab8e337f7e25765bf6c4b47f48`. Earlier records retain their as-of meaning.

Reviewed object: revision 0.3 plan, new `design-principles.md`/`storage.md`, and affected repository/contract/test/Mac/tool guidance. Perspective: maintainer's instruction-level requirement coverage and disruption review, not an independent product-design review. D0 remains CLOSED; no final schema/driver, database implementation, migration execution, native test or benchmark is claimed.

### First findings and dispositions

| Finding / challenge | Repair and actual plan location | Disposition and scope |
| --- | --- | --- |
| Replacing scattered records with a database could leave a second mutable JSON catalog | Plan's one-store control and storage ownership table make SQLite preferred/authoritative; files/interchange/exports have separate roles | PASS for planning coverage; runtime untested |
| Single-writer SQLite could be mistaken for single-worker search | Coordinator owns short commits, workers never write the DB, and transactions never span engines/replay; S1/DB-02 require real two-worker overlap | PASS for instruction coherence; throughput unmeasured |
| A database transaction cannot atomically commit external files or deliver stdout | Storage boundary walkthroughs and DB-03/04/05 separate artifact finalization, database commit and idempotent delivery/recovery | PASS for planning coverage; no exactly-once-delivery or power-loss claim |
| A stored validation flag could become a substitute for actual witness correctness | Contract retains independent legality/replay and requires committed provenance before confirmation; DB-11 replays cache hits against current sources | PASS for semantic guard preservation |
| Foreign keys or connection/durability behavior might be assumed from defaults | D0 requires per-connection enforcement/readback, pinned driver/library, bounded resources and reviewed journal/durability policy | PASS for explicit design obligations; settings not selected/tested |
| Migration, newer-schema or backup handling could be postponed until data already exists | Storage brief makes policy part of D0 acceptance; DB-08/09/10 cover initialization, supported upgrades, interruption, refusal and consistent restore with artifacts | PASS for planning coverage; migration source/tests remain future |
| Reuse rhetoric could justify a large framework or hide unexamined custom plumbing | Design-principles decision criteria require fit/maturity/target/total-cost rationale and narrow custom exceptions, with decisions in the architecture | PASS for user principle coverage; no component superiority claim |
| Existing Go wording could prohibit a native SQLite driver accidentally | Toolchain now excludes embedded verification engines via cgo, while requiring an explicit maintained SQLite driver/library choice in D0 | PASS for scoped wording repair; no driver selected |
| Preferred-store exception could contradict a SQLite-specific rejection contract | Storage brief requires an accepted alternative to reconcile contract/architecture/tests in D0 before implementation; it is never a runtime fallback | PASS for exception consistency |

### Disruption walkthroughs

| Stimulus | Required detection, decision and affected successor |
| --- | --- |
| Two workers complete while a report reader holds a snapshot | D0 bounded connection/transaction/journal policy; DB-02/13 check overlap, bounded wait/checkpoint growth and correct per-attempt records before S1/S5 acceptance. |
| Crash after artifact rename but before result commit | Unreferenced file is not a result; DB-04 recovery reconciles actual state, preserves referenced evidence and performs only reviewed safe cleanup. |
| Commit succeeds but response is lost | DB-05 returns/re-delivers the same committed identity; no duplicate attempt or cross-channel exactly-once assumption. |
| Stale worker response or saved PID appears after restart | DB-06 binds current run/attempt/ownership and refuses stale transitions; no unrelated process is killed from a database row. |
| Disk fills or a store cannot be opened | DB-07 gives explicit bounded failure and `storage_failure`; no mismatch, uncontrolled retry or silent JSON fallback. |
| A migration fails after updating some rows or a newer schema is opened | DB-08/09 require supported transaction/backup recovery or a safe stop, with history/data invariants; no destructive downgrade or falsely advanced version. |
| A backup omits required external artifacts or WAL state | DB-10 supported snapshot/restore verifies schema, relationships and essential artifact identity before reuse. |
| A benchmark query drops timeouts or treats unknown as zero | DB-12 compares complete independently expected populations/NULL semantics and reproducible exports; S5's result stays unaccepted until repaired. |
| A familiar home-grown store is proposed instead of SQLite | D0 requires concrete fit/disproportionate-cost evidence, a reviewed bounded alternative and reconciled contract/tests; initial implementation convenience alone does not clear the exception. |
| A dependency is attractive but expensive on the 8 GB Mac | Record total-cost estimates/limits and assigned native measurements; choose within scope using evidence, reopen affected design if findings change it, and retain two-worker/no-rental requirements. |

### Requirement-to-product check

| Accepted requirement | Direct treatment in the saved candidate | Disposition |
| --- | --- | --- |
| SQLite preferred for persistent operational records | Plan requirements/one-store control, storage role table, S1/S4/S5 integration and repository guidance | PASS for planned requirement |
| Consistency and recovery in D0 | Explicit schema/connection/transaction/identity/file/delivery/ownership obligations, walkthroughs and DB-01–07/10 designs | PASS for design instructions; actual D0 review NOT_RUN |
| Migrations in D0 | Selected established mechanism, versioned history/SQL, supported upgrades/refusal, backups/interruption policy and DB-08/09 | PASS for design instructions; implementation/tests NOT_RUN |
| Testing woven through construction and acceptance | D0 design binding; S1 minimal store/fault checks; S2 real witness boundaries; S4 lookup/replay; S5 queries/growth; S6 clean restore/upgrade/user path | PASS for planned coverage; no runtime pass implied |
| Architectural beauty through best suitable reuse unless disproportionately costly | Dedicated principles, concrete decision basis and exception path, reflected in D0 and contributor/agent/PR guidance | PASS for selection policy; no extra approval/delegation authority created |
| Keep documentation/code/tests synchronized and gate implementation | Existing synchronization gate preserved; new storage/principle inputs and migration effects included; D0 remains CLOSED | PASS for instruction preservation |

Content review clears this planning amendment only. Link/anchor, file-identity and publication readback checks are recorded separately at delivery. The next substantive authorized execution stage remains D0 authoring/review when requested; this amendment does not execute it.

## Revision 0.4: thin interfaces, capabilities and shared-core policy

Accepted instruction: enhance the woven plan/repository with thin interfaces, explicit capability contracts and adapter contract tests in D0, keeping correctness policy in the shared core. Reviewed baseline: `cd158c16a366e3185f12810b0b40bf2cafed95e7`. Earlier records retain their as-of meaning. Reviewed candidate: revision 0.4 plan, new interface brief, AD-* designs and corresponding core/storage/tool/contributor guidance. Perspective: the same maintainer's instruction-level content and adversarial disruption review; no independent reviewer or completed D0 product-design review is claimed.

### Findings, repairs and focused rechecks

| Finding / challenge | Actual treatment in this candidate | Disposition and scope |
| --- | --- | --- |
| A generic backend interface could force EBMC through Yosys and destroy the intended frontend independence | Interface brief gives search its full preparation/frontend/search/normalization pipeline; D0, S4 and AD-03 permit independent pipelines sharing domain meanings | PASS for planning coverage; tool behavior NOT_RUN |
| An adapter returning a verdict could duplicate or weaken correctness policy | Contract rejection gate and interface brief distinguish proposals, observations and shared-core decisions; D0 resolves types/transitions; AD-05/06 exercise bypass attempts | PASS for policy ownership requirements; implementation NOT_RUN |
| Hiding limitations behind the same method signatures could silently lose reset/constraint/mask semantics | Capability tables, preflight and qualification bind exact versions/configuration/platform; AD-02/12 reject missing, unknown or stale required support | PASS for explicit contract/qualification design; actual support unestablished |
| A store wrapper exposing generic CRUD could leak transaction ordering into application logic | Storage brief and D0 require coherent outcome/witness/provenance operations, with SQL/driver/transaction mechanics below the boundary and application policy in core | PASS for planning coverage; actual schema/API still D0 work |
| Five boundaries might be mistaken for five direct core dependencies or a large common interface | Interface brief names the narrowest real consumer, allows search/replay to consume the runner and keeps concrete construction in composition; D0 fixes the dependency graph | PASS for dependency direction; no package/API implementation claimed |
| Fault-adapter success could be reported as native conformance, or engine diversity judged by equal yield | Testing and interface briefs require applicable real-tool/driver/platform evidence, reuse DB/lifecycle suites and separate conformance from S5 yield/timing | PASS for evidence obligations; all AD tests remain NOT_RUN |
| Replaceability could become a mandatory plugin framework or second production database | Brief/principles explicitly require small interfaces and fault substitution, not a public SDK or redundant production implementations | PASS for scope/cost control |
| Planning requirements could appear complete while D0 slips past missing capability/test details | D0 output/acceptance/unknowns explicitly require reviewed contracts, concrete expected outcomes/applicability and receipt; current gate remains CLOSED | PASS for sequencing and scope preservation |

### Disruption walks against revision 0.4

| Stimulus | Detection, decision and affected successor |
| --- | --- |
| Search backend cannot express a required input restriction | Capability preflight/AD-02 blocks that dispatch; use qualified alternative or no conclusion, never remove the restriction. A new semantic mechanism returns to affected D0 review. |
| EBMC's frontend differs from the baseline and emits a different trace | Its adapter owns preparation/conversion; AD-03/04 check supported domain meaning and exact mapping. Shared-core rejection policy remains unchanged. |
| Tool version or configuration changes after qualification | Bound identity/AD-12 invalidates affected capability evidence; rerun relevant native probes/contracts before relying on it. Unrelated verified adapters remain usable. |
| Engine reports PASS or SAT, but original replay has no required concrete mismatch | AD-05/06 and the shared gate produce no confirmed mismatch; a log line or simulator exit cannot override the observations/policy. |
| Store operation fails after witness replay succeeds | Coherent store contract, AD-09/11 and DB-* boundaries withhold confirmed publication and diagnose failure; no partial result or alternate mutable catalog appears. |
| Canceling an engine leaves a grandchild or blocked pipe | AD-08 uses actual processes and declared OS guarantees; fix/qualify that runner/tool path before real use. A fake runner pass does not clear it. |
| Two conforming engines find different witnesses or only one finds the bug | Contracts do not require equal yield or discovery order. Validate any proposal through common policy and measure benefit/cost separately in S5. |
| Contributor swaps a driver and modifies core to handle SQL rows | AD-01/09 and architecture review expose leakage; repair the domain operation boundary and run actual driver/recovery tests, not only interface mocks. |

### Accepted-requirement coverage and handoff

| Accepted requirement | Actual destination and direct inspection | Disposition |
| --- | --- | --- |
| Thin interfaces in D0 | Interface brief's five-boundary table, consumer/dependency/composition rule; plan D0 deliverables/acceptance and S1–S4 checks | PASS for planned treatment; final APIs/review NOT_RUN |
| Explicit capability contracts in D0 | Brief's capability/preflight rules; D0 definitions/qualification obligations; S0 probes, AD-02/12 and version-bound handoffs | PASS for planned treatment; qualifications NOT_RUN |
| Adapter contract tests in D0 | Twelve distinct AD-* designs, independent expected outcomes/fault/applicability requirements, actual-adapter evidence and slice assignments | PASS for test-design obligations; concrete D0 binding and executable tests NOT_RUN |
| Correctness policy in the shared core | Contract rejection-gate ownership; interface/core responsibility split; D0 acceptance and AD-05/06/09/11 | PASS for policy design instructions; runtime enforcement NOT_RUN |
| Preserve prior accepted requirements | Existing reviewed-design gate/synchronization, SQLite/DB suite, mature reuse, Go, two workers, full-prefix original-RTL replay and measured 8 GB limits retained | PASS for instruction preservation; empirical claims remain withheld |
| Update repository coherently | Thirteen affected public files including this review; local artifact checks and remote exact-content readback required at publication | Delivery evidence recorded separately; content review alone cannot claim publication |

This review clears the planning amendment's stated instruction coverage only. D0 remains CLOSED; no spec/architecture document, final API, SQLite implementation, native tool qualification or executable contract test is represented as completed. The next substantive stage, when execution is requested, is actual D0 authoring/review using these inputs.

## Revision 0.5: Go package selection and later qualification

Accepted instruction: enhance the woven plan/repository with Go package selection in D0 and qualification tests in later slices, preserving thin interfaces and shared-core correctness policy. Baseline: `26c8e68dd55f8f843fe1926b20b259e333abcb2a`. Reviewed candidate: actual revision 0.5 plan, new Go-package brief, GP-* designs and affected repository/architecture/storage/tool/Mac guidance. Earlier receipts retain their as-of meaning. This is the same maintainer's instruction-level coverage and adversarial disruption review, not independent review of a completed product spec/architecture or executed qualification.

### Findings, repairs and focused rechecks

| Finding / challenge | Actual treatment and focused inspection | Disposition and limit |
| --- | --- | --- |
| A useful-package shortlist could be mistaken for an approved dependency stack | Go brief distinguishes provisional candidates from D0's selected/deferred/unnecessary decisions; D0 requires intended versions, role, build/license/fit rationale and bound GP-* designs | PASS for selection instructions; actual choices/review NOT_RUN |
| S0's package-pin reference could precede the module files S1 must create | S0 now explicitly consumes D0's intended pins and upstream observations; S1 binds actual module files and project runtime/build facts | PASS for corrected sequencing; native evidence NOT_RUN |
| A query generator could move SQL types or transaction choreography into core | Go/storage/interface briefs retain generated queries/types inside the store adapter and coherent domain operations; GP-02/03 reuse AD-01/09 and real DB tests | PASS for boundary/policy preservation; code/generation NOT_RUN |
| Package convenience could be overclaimed as containment, durability or complete monitoring | Source-bound go-cmd/renameio/gopsutil limits are explicit; GP-04/05/09 require actual runner/telemetry/filesystem evidence and preserve approximate/missing-data qualifications | PASS for honest guarantees; real package qualification NOT_RUN |
| Generic error-group cancellation could kill useful sibling search after no conclusion | Shared controls/brief distinguish domain results from fatal errors; GP-07 binds this exact two-worker scenario | PASS for required behavior/test design; runtime NOT_RUN |
| Test parallelism or package probes could bypass the two-process/8 GB requirement | S0 forbids a single-worker project smoke shortcut; S1/GP-07 and Mac guide bound test concurrency while retaining real PID/barrier and native fault tests | PASS for scope and process invariants; host fit unmeasured |
| Generated code could compile while its schema/generator/SQLite feature basis is stale | GP-02/03/10 bind reviewed inputs, generator/module/runtime versions, independent query results and upgrade invalidation; S6 checks separate user and regeneration paths | PASS for reproducibility obligations; actual regeneration NOT_RUN |
| Adding package versions to another catalog could create conflicting authority | Brief assigns future go.mod/go.sum, generation inputs and observed tool lock distinct roles; architecture uses its existing decision table | PASS for ownership; no empty module files or registry created |
| Conditional helpers could turn into mandatory engines or another waveform database | VCD/file helpers remain conditional, alternatives need no automatic implementation, and actual package applicability is required | PASS for bounded reuse; no optional capability claim |

### Disruption walkthroughs

| Stimulus | Detection, decision and affected successor |
| --- | --- |
| Selected driver needs an unavailable compiler or newer Go | D0 build decision plus GP-01/S0 detects mismatch; withhold that path, repair prerequisites or review an alternative before code. No unannounced runtime driver fallback. |
| Schema changes but generated queries are stale, or a generated field crosses the core boundary | GP-02 and AD-01 fail independent query/build/dependency checks; update reviewed inputs/generation/adapter and synchronized docs/tests before affected acceptance. |
| Fresh pooled connection loses required SQLite settings; migration aborts midway | GP-03 reuses real DB-01/07–10 tests and expected state; repair driver/goose configuration or recovery before store publication qualifies. |
| Tool ignores SIGTERM or floods stdout without newline | GP-04 and AD-08 test real bounded capture/escalation/waits and sibling survival; wrapper API success cannot clear containment. |
| Mac process enumeration fails or a metric changes units | GP-05/S5 retain unknown data and versioned metric meaning; no zero sample, hard-memory or complete-descendant inference. Requalify affected telemetry/claims. |
| One worker returns ordinary no conclusion while the other can find a witness | GP-07/AD policy test keeps useful search within the shared budget; change error/result handling without weakening central classification. |
| Parallel test cases multiply default two-worker invocations | GP-07 and Mac setup require bounded integration-test scheduling; retain two workers per normal run and measure the actual aggregate budget. |
| Codec callback reuses bytes after normalization saved a slice | GP-08's multi-event/borrowed-buffer fixture exposes mutation; fix adapter ownership, invalidate affected traces and rerun original-RTL controls. |
| Atomic rename succeeds but a required file is absent after interruption | GP-09 reuses file/DB/delivery walks; core withholds affected confirmation, reconciles identities and never infers cross-boundary atomicity or power-loss durability. |
| Package update changes API/defaults or generator output | GP-10 reopens affected design/qualification and generation; exact pins/provenance and dependent measurements change together, with unrelated evidence retained. |

### Accepted-requirement coverage and handoff

| Accepted requirement | Actual destination and direct inspection | Disposition |
| --- | --- | --- |
| Go package selection in D0 | New brief's candidate/boundary table and decision obligations; plan D0 entry/work/output/acceptance/unknowns and existing architecture decision ownership | PASS for planned treatment; package selection and actual D0 review NOT_RUN |
| Qualification in later slices | Ten GP-* designs with expected outcomes/applicability; explicit S0–S6 receiving clauses and brief's slice map, linked to AD/DB/lifecycle rather than duplicate policy | PASS for woven test obligations; executable/native qualification NOT_RUN |
| Preserve thin interfaces | Interface/Go/storage briefs isolate generated/library/CLI/telemetry/OS types and mechanisms; contributor/agent/PR rules and GP-01/02/10 carry enforcement | PASS for instruction preservation; implementation NOT_RUN |
| Preserve shared-core correctness policy | Go brief and plan keep identity, legality/reachability, output/sampling, classification and publication ordering in core; GP-03/07–09 reuse common gate tests | PASS for policy ownership; runtime NOT_RUN |
| Preserve previous accepted requirements | D0 remains CLOSED before S0/code; Go/two-worker/8 GB/replay/no-conclusion, preferred SQLite/mature reuse and doc/code/test synchronization remain; comparison contract/license unchanged | PASS for planning preservation; stronger claims withheld |
| Update the repository coherently | Fourteen changed public files; actual local artifact checks and remote exact-content readback required at delivery | Content review alone cannot establish publication |

This review clears the planning amendment only. Final package/API/driver/version selection, spec/architecture authoring/review, native builds, generation, package tests and benchmarks remain NOT_RUN. The next substantive stage, when execution is requested, is D0 authoring/review using this revision and its briefs. Publication/readback evidence is separate from this content disposition.

## Revision 0.6: four testing levels, stable contracts and component readiness

Accepted instruction: require core-unit, adapter-unit, shared-contract and consumer-compatibility testing; establish the compatibility baseline in D0; retain contract tests unchanged for same-contract implementations; and make components work before application integration while allowing integration to reveal a reviewed need to iterate boundaries. Baseline: `1b0ef6e32bde7adec3a356b2bcacb0c2c18c1f1d`. Reviewed object: actual revision 0.6 plan/testing/interface/package/storage/Mac/tool guidance and corresponding repository conventions. This is the same maintainer's instruction-level coverage and disruption review, not independent product-design acceptance or executed L1–L4 evidence. Historical records remain unchanged.

### Findings, repairs and focused rechecks

| Finding / challenge | Actual treatment and focused inspection | Disposition and limit |
| --- | --- | --- |
| Adapter/native suites left fast unit and caller compatibility obligations implicit | Testing now defines L1 core units, L2 meaningful adapter units, L3 reusable real contract checks and L4 preserved caller cases; D0 and slice entries require concrete mappings and independent outcomes | PASS for all four planned levels; executable tests NOT_RUN |
| A baseline defined only after the first implementation could bless its accidental behavior | D0 freezes substantive contract/domain/capability meanings, caller examples/fixtures/expectations and exact design identities; later executable realization must match before integration | PASS for pre-implementation baseline requirements; actual D0 baseline/review NOT_RUN |
| Changing assertions or capability applicability could make an incompatible replacement look conforming | Same-contract rule retains normative contract bodies/domain fixtures/expectations/applicability/callers unchanged; mechanical factories are distinct; genuine test defects need a reviewed independent correction | PASS for baseline-retention instructions; no existing executable suite is claimed |
| Freezing native trace fixtures would prevent legitimate independent frontends | Retained fixtures are consumer/domain fixtures; engine-specific raw L2 fixtures may differ while expected normalized meanings remain independently checked | PASS for stable meanings without forcing a common frontend |
| Earlier S2 wording connected real adapters before executing qualification | Rewrote it to qualify separately before coordinator connection; S1/S2 now have ordered qualification, readiness, assembly and integrated-check substeps | PASS for repaired actual dependency order; integration NOT_RUN |
| Earlier Mac wording labeled the two-worker assembly as S0 work | Mac entry now distinguishes S0 native prerequisites, S1 component qualification/assembly and S2 real-tool integration | PASS for repaired slice order; actual host work NOT_RUN |
| A global two-process reading could make isolated component tests impossible | Explicitly distinguish isolated post-D0 helper harnesses from the first normal application assembly, which retains two real workers/PID/barrier/fault evidence | PASS for both component-first and two-worker requirements |
| Passing units or upstream package probes could be mistaken for working real components | Readiness requires exact implementation/contract/tool/host, qualified prerequisites and applicable real L3/L4 plus meaningful units before the consuming connection | PASS for evidence and blocking rules; no readiness receipt fabricated |
| Strict stability could prevent necessary learning from integration | Triage implementation defect versus boundary/test defect; review changed design/version/baseline before code, requalify components before retry, then rerun affected system checks | PASS for bounded iteration with shared-core policy intact |
| More policy could create duplicate test registries or ceremonial approvals | Reuse existing traceability/slice/review records and AD/GP/DB/lifecycle suites; scoped non-applicability never waives required evidence; no coverage quota or extra human gate | PASS for bounded administration and meaningful tests |

### Disruption walkthroughs

| Stimulus | Detection, decision and affected successor |
| --- | --- |
| An adapter builds but fails a required consumer-facing case | Component readiness fails and blocks that application edge; repair and rerun its unit/contract/caller checks before wiring. A later system pass cannot replace prior qualification. |
| A new backend passes after changing a baseline error expectation or skipping a required capability | Baseline/diff and L4 review reject the same-contract claim; restore unchanged checks or review an explicit contract/compatibility amendment before changed implementation. |
| Backend uses a different frontend and native trace encoding | Raw L2 fixtures may change; retained L3 domain inputs/meanings and L4 caller checks remain unchanged for the supported contract. Engine yield remains a separate measurement. |
| Core tests use a fake store that returns an error after valid replay | L1 checks withheld confirmation; this cannot certify SQLite. The real store must separately pass L2/L3/L4 and DB transaction/recovery cases before integration. |
| The isolated runner harness needs one child before a coordinator exists | Allowed after D0 as component qualification; no normal application profile is reduced. S1 later assembles two workers and proves real overlap/isolation. |
| Tool or host changes after a component passed | Exact identity/applicability check makes affected readiness stale; requalify before the next connection and dependent claims, preserving unrelated evidence. |
| Two independently qualified components expose incompatible ownership during integration | Preserve the failing scenario, stop that edge, review the affected boundary/lifetime/compatibility baseline, then requalify components/callers before retry and system checks. No silent moved policy or weakened assertion. |
| A test is demonstrably wrong under the unchanged normative contract | Preserve the failure and independent evidence; review/version the test-baseline correction and recheck affected uses. Do not claim the original retained baseline passed. |
| A future optional backend has no implementation or readiness | It stays unqualified/disabled with a reason; it does not block the first supported slice, and its fake cannot authorize enabling it. |
| Readiness exists but the integrated two-worker/original-RTL case fails | Component evidence remains bounded; repair the affected implementation or reviewed boundary and requalify before retry. Integration/resource acceptance and dependent measurements remain blocked. |

### Accepted-requirement coverage and handoff

| Accepted requirement | Direct treatment in the actual candidate | Disposition |
| --- | --- | --- |
| Require all four testing levels | Testing L1–L4 definitions and applicability; D0 concrete designs/baseline acceptance; ordered S1/S2 and later S3–S6 cases; agent/contribution/PR rules | PASS for planned requirement; implementation NOT_RUN |
| Compatibility baseline in D0 | Substantive definitions/callers/domain fixtures/independent expectations/identity/evolution before code, bound to the exact actual D0 documents and receipt | PASS for design obligations; actual baseline review NOT_RUN |
| Unchanged contract tests for same-contract implementations | Retained normative bodies/fixtures/expectations/applicability/callers; narrowly mechanical setup distinction; explicit test-correction and new-contract paths | PASS for preservation rule; no runtime pass implied |
| Components work before application integration | Version-bound readiness before the exact consumed connection; qualified lower dependencies, separate real component harnesses, explicit S1/S2 order and failed/stale-evidence blocks | PASS for dependency/test order; actual component qualification NOT_RUN |
| Integration may require iteration on boundaries | Failure triage, affected D0/baseline/compatibility review, component requalification before retry and affected system rechecks | PASS for repair loop; no new execution authority |
| Preserve prior accepted requirements | Shared-core correctness and thin interfaces, unchanged comparison contract, package/storage/AD/GP/DB obligations, Go/two-worker/8 GB, original-RTL replay/no-conclusion and synchronized docs/code/tests retained | PASS for instruction preservation; empirical claims withheld |
| Coherent repository update | Fourteen changed public files; local artifact/row/history checks and remote exact-content readback required at delivery | Publication is separate from this content disposition |

Content review clears this planning amendment only. D0 remains CLOSED; no spec/architecture/baseline acceptance, implementation, executable unit/contract/caller suite, component readiness, native integration or benchmark is represented as completed. Once execution is requested, enter D0 using this revision and establish/review the actual baseline and ordered designs before code.

## Revision 0.7: prepared references shared across candidates and workers

Review date: 2026-12-30 Pacific. Baseline: `1c9d02f8e4d27f7c342a67940bd0e34ccd89fdd9` (revision 0.6); all 17 public files matched the local starting contents. The request authorizes enhancing and publishing the plan/guidance for prepared-reference caching with explicit identity, invalidation and qualification tests. It does not execute D0 or implement the cache.

The same maintainer constructed and reviewed the literal revised plan, new reference-cache brief, RC-01–RC-12 designs and affected contract/storage/interface/package/tool/Mac/contributor guidance. This was a briefed instruction-level review, without delegated agents, independent expert endorsement or runtime evidence. The review asks whether a contributor can resolve D0 and then build, qualify and connect the cache using the named inputs and checks, while retaining prior correctness and stability requirements.

### First findings and disposition

| Finding or challenge | Repair in the actual candidate | Recheck and limit |
| --- | --- | --- |
| The prior current rule put full comparison fields in every cache key, preventing reuse across candidates | Plan separates reference/preparer, artifact and current comparison/run/result identities; the brief enumerates dependencies and exclusions; RC-01/02 test sensitivity and candidate-only reuse | PASS for consistent planned scopes; canonical encoding and actual keys remain D0/implementation work |
| A draft sentence conflated the pre-build key with the built artifact hash | Corrected the shared control: key selects compatible preparation; the selected immutable bundle has a separate verified content identity | PASS for literal separation; no artifact has been built |
| Prior S5 wording deferred reference reuse until overhead dominated | S2 now requires actual cached preparation/readback qualification and both-worker use; S5 measures benefits and costs of that implemented path | PASS for construction/dependency order; no speed claim |
| A cached miter or bound-specific artifact would unnecessarily depend on a candidate/search | Checkpoint is before candidate-dependent joint processing and unrolling; key includes every rule actually baked in; per-candidate processing stays downstream | PASS for boundary rule; exact passes/format/mapping must be chosen and reviewed in D0 |
| A common cache representation could couple the top to Yosys and exclude EBMC | Preparation remains backend-owned with opaque domain references/capabilities and existing store/artifact/runner seams; another backend may qualify its own checkpoint or fresh path | PASS for thin boundaries; no new generic plugin or common AIG imposed |
| A ready row or successful serialization could be mistaken for model fidelity or validation | Required-file/context integrity and independent fixed-stimulus truth/reachability/mapping qualification precede use; current original-RTL replay and required SQL result publication remain mandatory | PASS for explicit separate evidence questions; actual model/native qualification NOT_RUN |
| Two simultaneous misses could build twice, or one cancelled waiter could cancel both jobs | One admitted producer per key, bounded shared lifetime and stale-producer exclusion; RC-05–07 use actual files/SQLite/processes and two-worker integration after component readiness | PASS for mechanism/check obligations; no runtime concurrency pass |
| An optional cache failure could be used to bypass required persistence | Qualified bounded fresh fallback applies only to acceleration; required outcome/provenance/artifact failure still withholds confirmation and cannot create another catalog | PASS for failure-policy separation; exact diagnostics/transitions are D0 decisions |
| Requiring equal netlist bytes, first witnesses or time-limited yield would test the wrong property | RC-03 compares saved/read-back and fresh behavior/mapping on independent fixed-stimulus oracles; discovery/yield remains S5 empirical evidence | PASS for appropriate planned oracle |
| Cache reuse could hide prewarming cost, double-count waits or imply shared RAM | RC-12 records entry state and build/load/validation/I/O/wait costs; one physical build counted once, job latency includes each wait; two private loaded models are measured | PASS for units/accounting and explicit limits |

### Concrete disruption walks

| Stimulus | Detection, decision, affected consumer and legal recovery |
| --- | --- |
| Candidate B replaces candidate A, with unchanged reference and preparer | Separate identity control and RC-02 retain preparation eligibility while changing full comparison/result identity; S2 still replays B's proposal on B's original RTL. A's validation cannot transfer. |
| The selected source packet omits an included file, its search-order rule or a baked initialization assumption | D0 complete-closure/key rules and RC-01 expose the missing premise; block that key/checkpoint design, restore the dependency/context and recheck affected preparation/replay uses. A hash of the top file alone cannot clear the gate. |
| Source changes after hashing, or cached metadata names the old reference while the manifest names a new one | Snapshot/lifetime and full current identity checks block use; bind the actual closure, invalidate affected lookup/model/benchmark evidence and qualify the repaired path. Historical provenance is retained rather than relabeled as current. |
| Both workers miss on the same key, then one job's deadline expires | One producer serves surviving interested jobs under RC-05/07; cancellation cannot inherit the expired waiter's lifetime for the other. Whole-run expiry stops the build and descendants; no lock spans waiting. |
| Builder dies after finalizing files but before readiness commit | RC-06 and file/DB recovery inspect actual state; unreferenced files cannot imply readiness. Reconcile or rebuild under the reviewed bounded policy before notifying readers. |
| Ready commit lands before notification, then a superseded producer returns | Indexed lookup/recovery returns the complete current artifact; producer identity prevents stale overwrite and bounded wake/recheck avoids an endless wait. Inspect before retrying a possibly landed publication. |
| Mapping file is missing, altered, or replaced between validation and load | RC-04 required hashes/format and safe reader lifetime block the hit; invalidate/diagnose and use bounded rebuild or qualified fresh path. Current-source replay is still required if search proceeds. |
| Cleanup runs while two workers load; later a prepared artifact is evicted | RC-08 protects active readers. Optional prepared-model retention is distinct from essential committed source/replay evidence; S6 must replay saved results after optional cache eviction. |
| Optional cache storage is unavailable and required result SQL commit later fails | RC-10 permits only qualified fresh acceleration fallback; required persistence failure still means no confirmed delivery. No alternate JSON catalog is introduced. |
| Search implementation changes tool/format/platform or uses an independent frontend | RC-11 invalidates affected preparation/readiness; run retained supported contract/caller/domain suites unchanged, qualify new dependencies before connecting, or use a qualified fresh path. Review a real boundary amendment before code. |
| Cached path finds a witness but fresh path times out, or independently serialized bytes differ | RC-03 asks whether both preparations preserve the fixed input/output/mapping contract, not equal discovery or bytes; RC-09 still requires current original-RTL replay. S5 reports time-limited yield separately. |
| Two jobs each wait for one shared build, and the report adds both waits as physical preparation cost | RC-12 rejects that denominator: physical build once in run totals, each actual wait in its job's elapsed latency. Repair metrics/reporting and recheck dependent throughput claims. |
| Target host, budget or assumptions change, or only source documentation is available | Bind exact context/host/readiness; invalidate affected eligibility and empirical claims, preserving unrelated evidence. A source-backed checkpoint candidate or NOT_RUN result can complete planning, never native qualification. |
| A handoff proposes immediate cache implementation or a native benchmark | Current authority/D0 CLOSED block that broader successor; retain the proposal but stop at the revised plan. Execution must enter actual D0 authoring/review first. |

Monetary cases, blind reader exposure and agent-return merges are not applicable to this documentation amendment. Their relevant analogues (cost units, omitted source premises, stale embedded source identities, interrupted publication and unauthorized successors) were walked above. These are instruction tests, not executed process faults or RTL experiments.

### Accepted-requirement coverage and handoff

| Accepted requirement | Actual product and direct inspection | Disposition |
| --- | --- | --- |
| Reuse prepared references across candidates and both workers | Reference-cache checkpoint/identity/ownership sections; plan D0/S1/S2/S3 construction and outputs; RC-02/03/05; README operation | PASS for planned mechanism and two-worker check; runtime NOT_RUN |
| Explicit identity | Complete effective ordered source/preparer/format/baked-context dependencies; separate artifact hash and current comparison/result identity; RC-01/02/04/11 | PASS for explicit obligations; final encoding/cutpoint selection remains D0 |
| Invalidation | Dependency/version changes miss/invalidate; corruption/partial publication cannot hit; reader-safe eviction and restart/late-return rules; RC-04/06/08/11 | PASS for planned failure/recovery paths; actual transitions/qualification NOT_RUN |
| Qualification tests woven into construction | Twelve RC designs with independent expected outcomes and slices, mapped to L1–L4/readiness; S0 upstream probes, S1 fixture foundations, actual S2/S3 model qualification before integration, S5/S6 measurements/reproduction | PASS for design/ordering; no executable test or adapter readiness is claimed |
| Preserve stable thin layers and shared-core correctness | Backend-owned opaque artifacts and capability contracts; unchanged same-contract test/caller rules, reviewed boundary iteration, current-source independent replay and required result commit | PASS for preserved policy and boundary obligations |
| Preserve SQLite and coherent mature reuse | Indexed metadata under one coordinator, immutable files through existing publisher, bounded shared coordination and recovery; no alternate catalog/service/framework | PASS for architectural fit and ownership; final schema/packages remain D0 |
| Fit the two-worker 8 GB plan without inventing results | All preparation/wait/validation/I/O/private models admitted/accounted; warm useful overlap separate from cold waiting; RC-12 actual target cold/warm/fresh measurements | PASS for measurement obligations; benefit and memory fit withheld |
| Keep documents/code/tests synchronized and respect authority | New brief linked from current plan/index/README/rules; affected storage/interface/contract/package/tool/Mac/contributor guidance aligned; current D0 stays CLOSED | PASS for planning alignment; implementation and D0 execution excluded |

Local artifact checks passed for relative links/heading anchors, fences/whitespace, private markers, preserved history/license/ignore rules, closed/ordered D0, all twelve unique RC rows, and all 35 prior AD/GP/DB rows unchanged. The coherent publication contains sixteen changed public files (including this review and the new brief), eighteen total. Publication is complete only after remote contents match the intended bytes. Runtime, Mac, cache and L1–L4 qualification remain NOT_RUN. The next substantive step after an execution request is D0 authoring/review with this revision and all existing briefs; there is no new approval ceremony or implementation authority in this receipt.

## Revision 0.8: versioned JSON, exact RTL values and compatibility

Review date: 2026-12-30 Pacific. Baseline: `ab168a4c1a551df63f3966d25ef2282a2f5a070b` (revision 0.7); all 18 public files matched the local starting contents. The user authorized enhancing/publishing the plan and repository for versioned JSON and JSON Schemas, exact RTL encoding and compatibility rules in D0, with qualification in later slices. This amendment does not execute D0, author the final schema set or implement codecs/tests.

The same maintainer reviewed the actual changed plan, JSON brief, IO-01–IO-12 designs and affected contract/interface/storage/cache/package/tool/Mac/contributor guidance. This is a briefed instruction-level review; no delegated agents, independent expert panel, cross-language/native experiment or runtime qualification is implied. Primary JSON/Schema/Lines/JCS and Go documentation supports the choice of foundations, not our future implementation's conformance or performance.

### First findings and repairs

| Challenge | Actual treatment or repair | Disposition and evidence limit |
| --- | --- | --- |
| Naming JSON without actual schemas could leave the stable boundary to accidental implementation | D0 must author/review real initial versioned schema files, bundled dependencies and non-executable accepted/rejected examples with spec/contract/architecture; empty files or this amendment cannot pass | PASS for required design products and gate order; actual schemas/review NOT_RUN |
| Requiring schemas in D0 could conflict with the existing prohibition on prototype harnesses | Plan/rules distinguish schema data/examples as D0 design artifacts from later codec/harness/native execution; current D0 remains CLOSED and no placeholder schema is created | PASS for consistent authority and sequence |
| JSON Schema cannot recover duplicate names after a parser collapses them | Strict raw lexical checks precede schema/domain conversion; escaped equivalent names, Unicode/trailing data and partial decode have raw-byte IO-01/08 cases | PASS for check placement; actual parser NOT_RUN |
| Wide values and metadata can be corrupted before validation by host numbers | Initial RTL encoding is exact-width MSB-first binary strings; typed signed/parameter/range rules and exact bounded metadata checks precede conversion/canonicalization; IO-03–05 includes near-integer and wide values | PASS for exactness obligations; actual conversion/mapping NOT_RUN |
| String length, packed ranges and legal prefixes are not established by a schema-valid object | Explicit cross-field/source-index/type/cycle checks, independent comb/reachable-state observations and the unchanged original-RTL gate remain required | PASS for distinct structural/semantic evidence questions |
| Strict unknown-field rejection conflicts with a casual promise of additive compatibility | Closed initial records, immutable schema IDs and explicit supported reader/writer/worker matrix replace automatic minor-version or field-dropping assumptions; non-semantic annotations cannot carry constraints | PASS for explicit compatibility policy; exact matrix is a D0 product |
| Canonical JSON could erase precision or wrongly replace artifact-byte identity | Strict exact normalization precedes a qualified canonical encoding; semantic identity projections remain separate from actual file hashes, source-byte hashes and preparation/result scopes | PASS for identity separation and IO-10 checks; canonicalizer selection NOT_RUN |
| Canonicalization or a global schema version could destroy prepared-reference reuse | Cache brief and IO-10 preserve candidate-independent dependency keys; only affected encoding/mapping contracts invalidate preparation, not unrelated result/worker envelope versions | PASS for preserved cache semantics |
| Validator/library types or successful validation could become a second correctness policy | Wire DTOs/validator types remain below consumer seams; the core gets owned domain values and retains legality/replay/publication decisions; IO-09 supplies adversarial cases | PASS for thin boundaries/shared-core policy |
| Parser/validator defaults, network schema resolution or unbounded frames could undermine containment | D0 binds exact selected API/dialect/vocabularies/loaders and offline schema graph; bounded parse/compile/cache/stream/diagnostic costs and real EOF/flood faults precede wiring | PASS for qualification/resource obligations; no package-default or 8 GB claim |
| Draft wording recorded D0 acceptance before enumerating the new schema conditions | Reordered actual acceptance paragraph to require cache and JSON/schema/value/compatibility designs before the walkthrough/receipt decision; simplified missing-prerequisite rule | PASS for literal gate consistency |

### Concrete disruption walks

| Stimulus | Detection, decision, affected consumer and legal repair |
| --- | --- |
| Input includes both `kind` and an escaped spelling of the same member name | IO-01 strict decoded-name duplicate check rejects before schema selection; no first/last-member choice reaches admission. Preserve raw bytes and bounded diagnostic. |
| A value has 129 bits or a leading zero; host conversion rounds or truncates it | Exact binary string/width rules and IO-03 independent values expose the error; block that codec/decoder's readiness, repair and requalify before S2 wiring, then rerun replay controls. |
| A non-palindromic input moves between ascending and descending source ranges | D0 bit-to-source mapping and IO-04 real observations detect reversal; normalized LSB/source index mapping is explicit. Correct the adapter and requalify affected witness/replay/cache mapping. |
| A signed all-ones vector is serialized as an untyped negative decimal | Initial value/type contract refuses the alternate representation; preserve exact bits and explicit supported signed/parameter context. Recheck original-RTL values rather than infer host sign extension. |
| A nearly integral number rounds to a valid cycle count, or null is treated as reset zero | IO-05 checks exact numeric/presence/units semantics before typed conversion; preserve the invalid/unknown classification and withhold dispatch or confirmation. Fix codec/domain checks and dependent fixtures. |
| An otherwise valid request has an output width inconsistent with its port or lacks a legal reset prefix | Structural schema pass cannot clear IO-09/core checks. Block affected use, restore the missing premise or exclude the case; full current-source replay and publication are still necessary. |
| A newer producer adds a constraint that an older reader would ignore | IO-07 supported-version/closed-field/required-feature rules refuse unsupported data before work; no silent downgrade. Review a deliberate contract/matrix/schema amendment before changed implementation. |
| A worker dies after writing valid JSON text but before the IPC newline, or floods a frame | IO-06 complete-frame/byte/depth/timeout rules reject partial data and bound buffering; runner cleanup and sibling survival are tested before normal wiring, then with two actual PIDs. |
| A schema references an unbundled remote URL or declares a format that the validator only annotates | IO-02/11 loader/vocabulary checks block that schema capability; use pinned offline definitions and explicit assertions, review the actual choice, then qualify the real validator. |
| Equivalent JSON formatting changes a comparison key; meaningful source order does not | IO-10 independent canonical/projection vectors distinguish the cases. Repair identity construction and recheck dependent cache/result eligibility; source bytes and meaningful arrays remain binding. |
| The JSON result envelope version changes but reference preparation inputs do not | Reference-key scope and IO-10 preserve compatible preparation; full current result/protocol identity and supported-reader checks still change. Do not relabel historical provenance. |
| A schema file is overwritten at the same published version, or DB migration opens an old witness | Immutable schema/version and supported-data matrix detect the mismatch. Refuse or explicitly convert under reviewed rules; migration alone cannot reinterpret bytes or reuse validation. |
| Decoder returns an error after mutating a reused object, then another worker result arrives | IO-08 owned temporary conversion prevents partial/stale data publication; check independent expected domain outcomes and attempt identities, repair and requalify before integration retry. |
| Request validation passes and an adapter reports confirmed without a required difference or SQL commit | IO-09 reuses AD/DB/core rejection tests: current legal original-RTL observations and publication remain decisive. A schema/adapter flag never authorizes rejection. |
| Target Go/API/host or validator changes after component qualification | IO-11/readiness bindings stale only affected evidence; retain supported contract/caller fixtures unchanged, qualify the actual replacement before wiring and recheck dependent system/measurement uses. |
| Only schema definitions and source documentation exist, or a handoff proposes implementing now | D0/schema/example design may be the next authorized work after an execution request; current authority stops at publishing this amendment. No planned IO case or local documentation JSON parse becomes a codec/native pass. |

Monetary case models, blind reader exposure and avatar merge controls are not applicable to this documentation amendment. Their relevant analogues (numeric units, omitted governing width/type/prefix premises, stale embedded schema/version references, interrupted stream/publication and unauthorized successors) were walked explicitly. These are design-path checks, not executed RTL or process experiments.

### Accepted-requirement coverage and handoff

| Accepted requirement | Actual destination and direct inspection | Disposition |
| --- | --- | --- |
| Versioned JSON and JSON Schemas | JSON brief format/schema sections; plan D0 schema/example products and S1–S6 consumers; contract, README/index and contributor/rules/PR guidance | PASS for required formats/design products; actual schema authoring/review NOT_RUN |
| Exact RTL encoding in D0 | Initial positive-width/exact binary/MSB/leading-zero rules, signed/parameter/source-index/mask/cycle definitions required in actual spec/contract/shared schema; IO-03–05/09 | PASS for explicit encoding and mapping obligations; literal final fields/limits reviewed in D0 |
| Compatibility rules in D0 | Immutable supported schemas, exact reader/writer/worker acceptance matrix, closed fields, explicit unknown/default/version handling and distinct schema/semantic/cache/DB versions; IO-07/10/11 | PASS for compatibility obligations; no implicit forward-compatibility claim |
| Qualification in later slices | Twelve IO designs with raw/domain fixtures and independent expected outcomes, L1–L4/readiness mapping; S0 upstream facts, S1 real codecs/streams, S2/S3 real RTL values, S4 substitutions, S5 costs and S6 published workflow | PASS for test design/dependency order; executable tests NOT_RUN |
| Stable thin interfaces and shared-core correctness | Owned domain conversion below consumer seams, unchanged supported normative schema/domain/caller baseline, scoped amendment/requalification, original-RTL replay and SQL publication | PASS for preservation; schema validation cannot confer correctness |
| Preserve reference cache and SQLite architecture | Separate canonical semantic/artifact identities and dependency-complete preparation keys; offline bounded schemas, existing store/artifact/runner mechanisms and version-bound stored/exported data | PASS for coherent ownership and invalidation rules |
| Keep documents/code/tests synchronized and scope honest | Current plan/restart, briefs, actual-future schema creation point, IO tests and root guidance align; actual D0 stays CLOSED and all historical receipts/test rows retained | PASS for planning alignment; implementation/host/performance claims withheld |

Local artifact checks passed for links/anchors, whitespace/fences, private markers, two illustrative JSON value objects, preserved history/license/ignore rules, D0 order/closed state, twelve unique IO designs and all 47 prior AD/GP/DB/RC rows unchanged. Seventeen changed public files form the amendment, nineteen total. Exact remote readback is required to complete publication. These checks support document integrity/design coverage only. D0 remains CLOSED; no actual schema set, codec/harness, native run, compatibility qualification or measured benefit is claimed. The next substantive action after an execution request is D0 authoring/review with this revision and the full required schema/example/design baseline.

## Revision 0.9: adversarial code review includes style

Review date: 2026-12-30 Pacific. Baseline: `9a6c96bf577ce807cc4ad2f0e5180b8b6fd6b73e`; all 19 public files matched local starting contents. The user required adversarial code review about style as well as correctness. The same maintainer reviewed this documentation amendment as a briefed design pass, without agents or an independence claim. No implementation exists to supply an actual code-style review.

| First finding or challenge | Actual treatment and recheck |
| --- | --- |
| Existing formatting/testing checks did not require an adversarial maintainability judgment | Contributor policy now requires a distinct actual-code pass on names, flow, abstraction, idioms/ownership, reuse and comments/tests; plan, testing, rules and PR template bind it to exact changes. PASS for the planning requirement. |
| A generic style promise could be deferred until after problematic components were integrated | Component findings/dispositions/rechecks precede the consuming application connection; new glue is reviewed before slice acceptance/merge. D0 defines the baseline; S0–S6 name their concrete consumers. PASS for operative order. |
| Subjective preference could become endless churn or a compulsory nit quota | Findings need locations and concrete readability/maintenance consequences; blocking versus optional disposition, justified declines and scoped no-findings results are explicit. PASS for proportionality and honest evidence. |
| Cleanup could break the stable contract or move core policy | Supported normative schemas/domain fixtures/callers remain unchanged; semantic/boundary changes first reopen design/compatibility review. Relevant tests and literal repaired code are rechecked. PASS for preserved constraints. |
| A new contributor-policy sentence duplicated mutable project status | Replaced that sentence with a pointer to plan/slice receipts. Detailed style policy stays in CONTRIBUTING; other files link to it. PASS for ownership and consistency. |

Concrete disruption walks: (1) tests and formatting pass but generic helpers obscure the flow: the distinct style pass records a material finding and blocks that component connection until repair/disposition and recheck; (2) a reviewer merely prefers another local name: record optional polish or justified decline, not a mandatory rewrite; (3) a style proposal renames a supported API or changes error meaning: review compatibility/design first, preserve supported baseline tests, then requalify; (4) code materially changes after review: rebind the candidate and recheck affected paths before acceptance rather than inherit a stale receipt; (5) generated output looks awkward: review schema/SQL/generator sources and meaningful API output, regenerate rather than hand-edit it; (6) the author conducts a separate adversarial pass: record actual identity/perspective, with no false independence or agent authorization; (7) only this plan exists: D0 and actual code review remain unperformed. These are instruction-level walks, not executed code experiments.

Accepted requirement → actual location → direct disposition: adversarial style coverage is explicit in CONTRIBUTING's six review areas and required pass (PASS for plan coverage); usable execution/repair evidence is specified in exact-commit PR/component/slice receipts and S0–S6 timing (PASS for process coverage); style is distinct from correctness, formatting and tests without replacing them (PASS for scope); prior D0/contract/shared-core/two-worker/schema/cache/storage/testing obligations remain intact (PASS for preservation). Actual Go style-baseline review, code findings and runtime quality remain NOT_RUN. No fresh or external expert review is claimed.

Local link/anchor, whitespace/fence, private-marker, D0 order/closed-state, unchanged history/contract/license and all 59 prior AD/GP/DB/RC/IO row checks passed. Nine public files form the amendment, nineteen total; publication completes only after exact remote readback. The next substantive action after an execution request remains actual D0 authoring/review, now including the style baseline/process. No code implementation, style cleanup, native run, new test level/tool or extra approval ceremony is authorized by this amendment.

## Revision 0.10: our style scope, read-only imports and reviewed generation

Review date: 2026-12-30 Pacific. Baseline: `0eacbca733f618abe3b9d3de92666f657f3c85c5`; all 19 public files matched the local starting contents. The same maintainer inspected the assembled 0.10 amendment against the accepted requirements and walked the disruption cases below. This is a documentation/design review, without agents or an independence claim. It neither executes D0 nor reviews nonexistent implementation. Historical receipts retain their as-of scope; the current ownership policy governs subsequent work.

### First findings, repairs and literal rechecks

| Finding or challenge | Treatment in the assembled candidate and recheck |
| --- | --- |
| The earlier substantive-code/style language could encompass dependency internals | CONTRIBUTING now owns an explicit authored/imported/generated matrix; plan D0/S0–S6, working rules, testing and PR guidance consume it. Style repairs target our authored code/inputs and API use. PASS for scope. |
| A directory-based exclusion could misclassify copied, vendored or upstream-generated source | Provenance determines ownership even inside the repository. Such code stays imported/read-only and qualified, rather than becoming our style or regeneration target. PASS for classification. |
| Read-only imports could be mistaken for permission to skip qualification or an OS enforcement guarantee | Behavior, capabilities, licenses, build and compatibility checks remain required. D0 defines source-integrity methods and separate writable build products; hard sandbox enforcement is not claimed. PASS for preserved obligations. |
| A pin/checksum slogan could miss the actual Go build list, altered vendor source or native build | The Go brief distinguishes minimum requirements, minimal version selection, selected build facts and go.sum integrity. It names the scope of go mod verify and requires appropriate vendor/native checks. No parallel version catalog or mutable replacement shortcut is introduced. PASS for precise pin/integrity coverage; actual verification NOT_RUN. |
| Awkward or defective generated output could invite a manual fix | Review owned inputs/configuration, use pinned generation in a disposable tree, compare outputs and qualify actual APIs/callers. Deterministic formatting may be part of the recipe; hidden semantic normalization or output hand edits cannot clear drift. PASS for repair path; actual regeneration NOT_RUN. |
| A tempting upstream fix or negative test could alter a real installed/shared dependency | Select/requalify a pinned release/alternative or record the affected blocker; source patch/fork work is outside scope. Negative integrity tests use isolated fixture copies. PASS for bounded recovery. |
| New ownership machinery could weaken stable contracts or create another test framework | Existing component decisions/receipts, GP-02/10 and applicable AD/IO/DB checks carry the policy. Four additional scenario designs preserve all 59 normative rows and L1–L4/shared-core rules. Unselected roles may be explicitly inapplicable; consumed dependencies still need qualification. PASS for proportionality and preservation. |

### Concrete disruption walks

1. A formatter selects a copied dependency and generated Go: reject the selection before writes, correct its provenance-based scope and keep those sources unchanged.
2. An upstream bug blocks an adapter: do not patch its source under a style or integration label; qualify a pinned release/alternative or stop the affected path with its limitation recorded. Core correctness does not weaken.
3. Someone hand-edits generated query code: clean generation exposes the diff; repair/review owned SQL/configuration or tool selection, regenerate and run real query/caller checks before acceptance.
4. A generator or dependency upgrade changes an exposed type: review compatibility/design first, bind the new effective pins and qualify affected retained contract/caller tests before connection. Earlier readiness is not inherited.
5. Module-cache verification passes but a vendor/native fixture is altered: use the appropriate source/build comparison; the cache check cannot clear that evidence gap. Run corruption cases only in isolated fixtures.
6. A native build needs writable generated files: D0's supported build/output layout supplies them while preserving imported source. Build success cannot authorize a source patch or imply hard OS containment.
7. A generator emits awkward names: inspect our reviewed inputs and caller ergonomics; change a supported API only through the existing compatibility process, then regenerate rather than restyle the output body.
8. No generator/vendor role is selected, or only these documents exist: mark only the unused role inapplicable. Do not invent tooling, execute D0 or report dependency integrity, regeneration, code style or host tests as passed.

### Accepted-requirement coverage and handoff

| Accepted requirement | Actual destination and direct disposition |
| --- | --- |
| Style review is limited to our code | CONTRIBUTING ownership/style policies; README/index, working rules and PR template; D0 baseline, slice review scopes and testing synchronization. PASS for required scope and repair timing. |
| Imported dependencies stay read-only and version-pinned | Ownership policy and Go/tool/Mac guidance; D0 provenance/effective-pin/integrity/build decisions; later scope/source/upgrade qualification designs. PASS for planning coverage, not actual source verification. |
| Generated code comes from reviewed inputs | Ownership/generation policy; D0 exact input/tool/recipe/output decisions; GP-02/10 and new stale/manual-output/API scenarios before connection, S6 clean-clone check. PASS for planning coverage, not reproducibility evidence. |
| Existing design, tests and correctness remain synchronized | D0 stays CLOSED; original contract/interface/cache/JSON/storage documents and all 59 normative rows remain byte-exact. Four testing levels, two normal OS workers and shared-core rejection/publication policy are retained. PASS for preservation. |

Local document checks passed for links/anchors, whitespace/fences, private markers, current ownership/slice/gate clauses, preserved receipt history and unchanged baseline files/test rows. Twelve public files form the amendment, nineteen total; exact remote readback is required to finish publication. No dependency is installed, upgraded, patched or regenerated by this amendment. Actual code/style, integrity, generation, native and L1–L4 results remain NOT_RUN. The next substantive action after an execution request is D0 authoring/review with the ownership, pin and generation decisions included.

## Revision 0.11: explicit retargetability with initial Mac qualification

Review date: 2026-12-30 Pacific. Baseline: `75fd74e5a469f39d85357f3aadcc9074c9eb06f8`, verified as current main and matched against the prior exact 19-file readback and local files. The same maintainer reviewed the assembled amendment and literal repairs, without agents or an independence claim. Coverage is the new portability requirement and its integration with accepted design/contract/testing/ownership rules. This is a planning review, not D0 execution, code review, cross-compilation or native qualification.

### First findings, dispositions and rechecks

| Finding or challenge | Treatment and direct disposition |
| --- | --- |
| OS details were already below interfaces, but retargetability was not an explicit D0 acceptance condition | The interface brief now owns the platform design input; plan requirements, shared controls, D0 required treatment/output/acceptance/blockers and S0–S6 consumers require it. PASS for explicit requirement and construction/check path. |
| Inherited S1 wording required Darwin and Linux lifecycle implementations while the initial qualification target was the Mac | S1 now implements the initial Darwin adapter; future Linux/other targets use the same supported consumer contract with their own native readiness. README, Mac/tool/package guidance and current plan consistently distinguish initial from deferred targets. PASS for reconciled scope. |
| A platform seam limited to process launch would miss telemetry, file/SQLite behavior, tool paths and native caches | Platform ownership includes lifecycle/cleanup/measurements, filesystem publication/recovery, native driver/tool/build/setup and configurable host profiles. Units/unknowns and cache compatibility have direct designs. PASS for boundary coverage without a new framework. |
| A port could claim compatibility by skipping a required case, changing a caller or normalizing away a failure | Retain common bodies/domain fixtures/expectations/applicability/callers unchanged for a same-contract port; separate mechanical setup and extra L2/native fixtures. Deliberate changes first follow reviewed compatibility/version rules. PASS for retained guarantees and four-level treatment. |
| A Go cross-build, fake runner or successful Mac test might be treated as another platform's support | Target/capability/version-bound native evidence is required before connection and support claims. Deferred-target unknowns do not block the initial Mac; missing required guarantees still block their affected path. PASS for scoped evidence and uncertainty. |
| Draft toolchain prose called retargetability a reviewed D0 requirement and could imply the future gate had already run | Changed the literal sentence to require review in D0. Current state and review limits keep D0 CLOSED and all implementation/native evidence NOT_RUN. PASS for accurate status. |

### Concrete disruption walks

1. A Darwin process type reaches the shared core: D0 dependency/type ownership and S1 AD-01/10 inspection catch the leak. Repair our adapter/composition boundary, preserve domain semantics and requalify before connection.
2. A future target cannot clean up tool descendants: AD-02/08 and GP-04 with actual native processes block required-capability dispatch/readiness. A platform skip or weaker assertion cannot pass it; implement the guarantee or review a deliberate contract change before code.
3. A monitor changes units or returns no sample: GP-05 and the platform design normalize units/unknowns below core admission. Missing data is not zero or enforced memory isolation; recheck affected profiles and measurements.
4. A new target alters a retained caller or test expectation: the compatibility diff/readiness gate refuses silent weakening. Mechanical setup may differ; substantive changes need the existing reviewed baseline/version amendment and affected rechecks.
5. A developer copies a Mac prepared model or 8 GB profile to another OS/CPU/build: RC/GP context checks require qualified cache reuse or rebuild and target-specific resource calibration. Current-source replay and publication remain mandatory.
6. A CI build succeeds on a different host: it supports its own declared build/test scope, not native cleanup/replay/storage or the user's Mac envelope. Withhold the stronger support claim until actual target checks run.
7. A second OS implementation is proposed as a prerequisite to D0 or the initial release: the explicit target matrix keeps it deferred. Review the retargeting mechanism now; the initial native prototype qualifies the Mac with two workers.
8. Publication stops after only part of the amendment lands: inspect branch/main identities and exact files before retry. Finish the coherent documentation set, preserve prior history and withhold completion until readback; no interrupted planning write authorizes D0/code.

These are actual-text design-path walks, not executed process/RTL experiments. Monetary arithmetic, blind reader exposure and avatar configuration are inapplicable to this amendment; relevant changed-host/unit, omitted-guarantee, stale-evidence and interrupted-write cases are covered above.

### Accepted-requirement coverage and handoff

| Accepted requirement | Actual destination, direct check and disposition |
| --- | --- |
| Make retargetability explicit in D0 | Plan requirement rows, D0 required treatment/output/acceptance/blockers; interface platform section and concrete testing designs. Direct inspection finds both mechanism and expected checks before S0. PASS for planning coverage. |
| OS-neutral core and platform adapters | Core/domain/wire semantics and host configuration are separated from lifecycle/resource, file/driver and native tool/path/build mechanisms; composition selects concrete implementations. AD-01 and platform designs inspect the actual future graph/types/call paths. PASS for design obligation; implementation NOT_RUN. |
| Unchanged contract tests for same-contract ports | Retained L1 cases, L3 common bodies/domain fixtures/expectations/applicability and L4 callers are explicit in interfaces/testing/contributor/PR/plan guidance. Mechanical setup and additional native fixtures cannot weaken domain assertions; all 59 existing AD/GP/DB/RC/IO rows remain byte-exact. PASS for preserved baseline and qualification design. |
| Keep the user's Mac as the initial qualification target | Current target, scope, D0 and every slice preserve A18 Pro/8 GB/Darwin/ARM64/two workers; Linux/other targets are deferred, with native evidence required for later support. Inherited unconditional Linux implementation wording was repaired. PASS for target/scope consistency. |
| Preserve prior correctness and ownership constraints | Original contract/storage/cache/JSON baselines, four testing levels/readiness, shared-core replay/publication, owned-only style review, read-only pinned imports and reviewed generation remain. No code, dependency, schema or generated output was added/changed. PASS for preservation. |

Local document checks passed for relative links/anchors, whitespace/fences, private markers, current D0/scope/slice clauses, preserved receipt history and unchanged baseline files/test rows. Thirteen changed public files form the amendment, nineteen total. Exact remote readback is required to finish publication. D0 stays CLOSED; actual design acceptance, native Mac/other-target support, adapters, code/style, cross-build, L1–L4, integrity/regeneration and performance remain NOT_RUN. The next substantive action after an execution request is actual D0 authoring/review, now including these retargetability decisions.

## Revision 0.12: Make front door with Task-owned recipes

Review date: 2026-12-30 Pacific. Baseline: `e967f4173ea195930d022e088b2e2b43282e9b20`, verified as current main and matched against the prior exact 19-file readback and local files. The same maintainer inspected the assembled amendment and literal repairs, without agents or an independence claim. The accepted direction is `make <target>`: Make bootstraps/verifies Task and forwards; Taskfile.yml owns recipes. This is planning review, not D0 execution, installation, executable automation or native validation.

### First findings, dispositions and rechecks

| Finding or challenge | Actual treatment and direct disposition |
| --- | --- |
| A thin-shim description alone did not establish which command is the developer front door | README, contributor/rules/PR, package/tool/Mac guidance and plan consistently make Make the entry point and Task the recipe owner. `install-task` works without Task and no Task-to-Make recursion or duplicated Make/CI recipes is permitted. PASS for direction/ownership. |
| A presence-only lookup and incomplete install example could select an unrelated version or install into an unreachable path | D0 binds exact release/minimum Go, existing tool pin ownership, explicit install/invocation path and real upstream package name. Wrong/shadowed Task and missing Go/network/install failure have direct tests; no latest or assumed PATH. PASS for design obligations, not installed-tool evidence. |
| Generic forwarding could interact with default goals, same-named files, internal Makefiles, arguments or failure codes | D0 must define these meanings and expected observations; later actual Make/Task fixtures verify dispatch, arguments, collisions and nonzero failure without promising identical numeric exit codes. PASS for required contract/test coverage; no literal sketch is treated as tested code. |
| Two automation layers could create nested unbounded parallelism or skip required checks | The combined Make/Task/test/build budget preserves the Mac envelope and component-before-connection order. Missing readiness stays missing despite cached/stub success; actual lifecycle tests still establish cleanup. PASS for preserved order and evidence. |
| Adding Task to a provisional package shortlist could make the user's selection look undecided | The package introduction now explicitly identifies Task/Make as selected, with only exact release/bootstrap details left to D0; other package recommendations retain their provisional status. Literal wording rechecked. PASS for decision consistency. |
| A planning choice could prematurely create executable build automation or add runtime coupling | Actual Makefile/Taskfile and harnesses arrive in S1 after D0/S0. Developer tools remain outside the OS-neutral core and released-binary requirements. D0 stays CLOSED; no executable files/tools are added here. PASS for scope. |

### Concrete disruption walks

1. Task is absent and Go's bin directory is not on PATH: the reviewed bootstrap installs/verifies the pinned tool at an explicit location and forwarding invokes it. S1/S6 tests this actual path; a printed install command is not success.
2. A different executable named task is available: version/identity/path qualification refuses that shortcut. Use the selected pinned tool or stop the workflow with a diagnostic before requested recipes run.
3. Installation fails or is interrupted while another Make process starts: the bootstrap contract withholds dispatch and partial executable publication; inspect/repair actual state and requalify repeated/concurrent behavior rather than blindly retry a possibly landed write.
4. A forwarded goal matches a directory or Makefile/include: concrete default/collision tests require the intended task to run, with internal file handling excluded from task dispatch. Repair the owned shim and recheck the literal supported mapping.
5. An argument contains spaces or a task exits unsuccessfully: preserve the reviewed argument boundaries and diagnostic/nonzero failure mapping through both layers. Do not treat successful bootstrap as success of the requested work.
6. Make parallel goals and Task dependencies both launch expensive checks: the combined concurrency design/test must bound the whole developer workflow and preserve ordered readiness, without changing the filter's two actual workers into one.
7. A Task recipe skips a required test, formats dependencies or repairs generated output by hand: existing readiness/ownership/regeneration policy blocks affected acceptance. Repair owned recipes/inputs and run the actual retained checks; wrapper success cannot clear the gap.
8. A cross-platform Task executable builds or CI passes elsewhere: this supports only its actual scope. Qualify our Make/shell/commands on the initial Mac and separately on future claimed targets, retaining supported contracts/callers unchanged.

These are design-path checks of the actual text, not executed Make/Task, process or RTL experiments. Monetary arithmetic, blind reader exposure and avatar settings are inapplicable; relevant changed-host/unit, missing-prerequisite, stale-evidence and interrupted-write cases are covered above. Official Task sources informed the mechanism choices; selected native Make/shim behavior remains unqualified.

### Accepted-requirement coverage and handoff

| Accepted requirement | Actual destination, direct check and disposition |
| --- | --- |
| Make is the developer entry point | Plan current authority, requirements, shared controls, D0 acceptance and S0–S6; README and developer guidance explicitly start with make. PASS for required direction. |
| Thin Make bootstrap/forwarding with Taskfile.yml recipes | Package workflow section owns the design input; future root files have assigned creation/qualification homes. D0 defines pin/install/dispatch/default/argument/failure/concurrency and single recipe ownership. PASS for construction path, not implementation. |
| Ensure Task is available before forwarding | `install-task`, real package path, exact pin/identity/explicit path and failure/retry/concurrency designs precede use. S0 probes prerequisites; S1 actual fixture/native checks and S6 clean clone bind evidence. PASS for planned mechanism/tests. |
| Preserve existing project constraints | Retargetability/core/platform and comparison/storage/cache/JSON baselines, all 59 normative AD/GP/DB/RC/IO rows, L1–L4/readiness, initial Mac/two-worker profile and read-only/imported/generated style scope remain. PASS for preservation. |

Local document checks passed for relative links/anchors, whitespace/fences, private markers, current D0/slice/workflow/target clauses, preserved history and unchanged baseline files/test rows. Eleven changed public files form the amendment, nineteen total; exact remote readback is required to finish publication. No Makefile/Taskfile, tool installation, dependency pin selection/change, executable test or implementation is claimed. D0 remains CLOSED and all installation/automation/native/runtime qualification remains NOT_RUN. The next substantive action after an execution request is D0 authoring/review with the Make-to-Task contract included.

## Revision 0.13: Four review findings repaired

Review date: 2026-12-30 Pacific. Baseline: `3b9ff243519fc324d47580154cb7d53316988382`, freshly retrieved as current main; all 19 public files matched local starting contents. The same maintainer reviewed the assembled candidate and literal repairs without agents or an independence claim. Scope is the four accepted findings and preservation of earlier requirements. This is actual-text planning review, not D0 acceptance, upstream preflight, code review of an implementation or native/runtime qualification.

### First findings, dispositions and literal rechecks

| Accepted finding | Repair in the actual candidate and direct disposition |
| --- | --- |
| The budget stopped at replay although confirmation requires file publication and SQLite commit | The contract now defines reportable readiness after required artifact finalization, successful commit acknowledgement and current identity/terminal/deadline eligibility. It distinguishes replay, readiness, bounded handoff and cleanup. Whole-batch throughput counts delivered eligible confirmations through final handoff/cleanup; queue/cache waits and publication costs remain visible. D0-E3/8, S1-E2/3/7, S2-E4 and S5-E3/5/7 receive concrete DL-01–04 designs. PASS for mechanism/test-design coverage; runtime NOT_RUN. |
| Witness-bank learning or prior trials could contaminate comparisons despite reference-cache labels | Testing now owns explicit initial bank snapshot/provenance/eligibility/mode and reset/update controls. Fixed comparisons default to frozen tuning/prior-data banks, excluding held-out-derived discoveries and resetting arms/replicates. Optional chronological learning has separately declared initial exposure, order and epoch boundaries. Reference warmth is an independent dimension. D0-E8, S4-E4/5 and S5-E2/5/6/7 receive WB-01–04. PASS for controlled-evaluation design; actual controls NOT_RUN. |
| D0 could finalize tool-dependent choices before S0 feasibility evidence | D0 now permits narrowly bounded direct upstream-tool preflight before final design acceptance under future execution authority. Exact observed facts and fully specified reviewed hypotheses have different status. Known failed required premises need repair/alternatives; missing design cannot be relabeled a hypothesis. S0 reuses applicable evidence and tests changed/unestablished premises. Project Go, adapters, codecs, executable project harnesses and Make/Task implementation remain behind D0 and assigned to later slices. D0-E1/2/6/7 and S0-E1–5 receive FP-01–03. PASS for order/scope; no preflight was run. |
| Topic paragraphs, bounded work and abbreviated acceptance summaries supplied competing completion routes | D0 and S0–S6 now each contain exactly one ordered workflow and one authoritative exit checklist, with stable exit IDs and evidence binding through the existing receipt/traceability. Policy briefs define detailed obligations; the shared synchronization gate is incorporated in exits. Missing required evidence blocks acceptance; optional non-applicability needs a scope/capability reason. PASS for one execution route per card, with 53 exits and no legacy competing Acceptance/Bounded-work block in the live cards. |

The assembled text was challenged again for three loopholes. A timed-out commit could still have landed: the repaired contract requires reconciliation of absent/committed/uncertain facts, stable identities and essential artifacts, without assumed rollback or a changed finalized public outcome. Commit success alone is insufficient for live eligibility or delivery. A feasibility hypothesis could waive missing design: the actual text instead requires a precise design, later check and failure consequence, and repairs known failures. A chronological option could become extra compulsory implementation: it is explicitly optional and is qualified only if selected. These are literal policy repairs/rechecks, not evidence that the future mechanisms work.

### Concrete disruption walks

1. Replay ends at 29 seconds of a proposed 30-second budget, but required publication/commit acknowledgement ends at 34 seconds. DL-01 and the contract refuse an in-budget confirmation, retain replay/readiness/overrun measurements and produce the appropriate live no-conclusion outcome. A replay-only stopwatch cannot improve the published throughput.
2. Deadline expires while a transaction is in flight, followed by a late or duplicate completion after public no conclusion. DL-02 reconciles absent, committed and uncertain states using stable attempt/result identity. Preserve actual committed facts/provenance; do not assume rollback, erase evidence, relabel it as a new on-time run or emit a conflicting terminal confirmation.
3. Commit/readiness succeeds but the bounded output channel stalls, or cleanup takes additional time. DL-03/04 withhold delivered-success claims, preserve pending/failure information and include handoff/required cleanup in whole-batch wall time. Readiness does not imply external receipt or instantaneous interruption of every OS call.
4. An earlier arm, replicate or held-out pilot contributes a saved witness to a later fixed trial. WB-02 detects/refuses the changed starting state or invalidates that controlled-comparison claim. Reset from the declared snapshot and rerun the affected trial; preserve the original observations as contaminated evidence rather than rewriting them.
5. Reference preparation is warm while the bank is empty, or the bank is warm while reference preparation is cold. WB-01/04 bind/report both independent identities and costs. Bank eligibility does not become a reference-key partition, a second mutable catalog or permission to reuse prior validation.
6. Parallel online discoveries arrive across a declared epoch boundary. If chronological mode is selected, WB-03 freezes each epoch view and records actual eligible updates/origins/costs at the declared boundary. Arms receive the same initial exposure and observation opportunities, without cross-feeding or a promise of identical subsequent discoveries.
7. A selected checkpoint loses mapping information or an upstream export/reset prerequisite fails in preflight. FP-01 requires a faithful reviewed alternative or scope/design repair before final D0 acceptance. Source availability or a tool launching is insufficient. No project adapter or normal single-worker prototype is introduced to conceal the failed premise.
8. Native host evidence is unavailable, or a later build changes. FP-02 permits only a fully specified reviewed hypothesis with its exact check/owner/failure consequence; required missing evidence blocks dependent use. S0 reuses applicable facts and rechecks changed ones. Neither this amendment nor generic CI establishes this Mac's runtime support.
9. A proposed preflight authors a Go codec or executable project harness. FP-03 rejects that scope before execution. Author/review the actual D0 baseline first; project components follow their lower-first readiness path. The first normal application assembly remains two real workers.
10. An implementer finishes workflow steps but omits an exit linked to a detailed brief, or tries an old abbreviated acceptance route. The single-card execution rule requires all applicable exits plus the shared synchronization gate, with actual bound evidence. Repair a stranded obligation's workflow/exit mapping before acceptance; no system pass retroactively certifies a component. Experimental S6 claims cannot rewrite earlier readiness.
11. Publication stops after only some amended files land. Inspect branch/main/file identities before retrying, finish the coherent set and exact readback, and preserve history. Partial planning publication neither passes D0 nor authorizes code.

These walks assess the literal plan and independent expected dispositions. No deadline, SQL/process, native RTL, bank experiment or clean-clone runtime test was executed. Monetary calculations, blind reader trials and agent configuration are inapplicable to this amendment.

### Preservation map for accepted requirements

| Existing requirement | Resolved workflow/exit and policy home |
| --- | --- |
| Reviewed substantive spec/architecture before project implementation; synchronized code/tests/docs and version-bound traceability | D0 steps 3–6 and E1/7/9; every later card's final exit and the shared synchronization gate. Bounded upstream-only evidence precedes final acceptance without creating project code. |
| Opportunistic sound rejection, no equivalence inference, supported subset and shared-core correctness | D0-E1/3/7; S1-E2, S2-E1/3/4, S3-E1/2/4, S4-E2/3 and S6-E5; contract/interfaces retain legality, original-source independent replay, full prefixes and no arbitrary-state/unproven-cutpoint rejection. |
| Go integration, external engines, OS-neutral core/platform adapters, initial A18 Pro 8 GB Mac and future separately qualified targets | D0-E3/6, S0-E1–5, S1-E1/3/5, S5-E1/4 and S6-E1/5. No second OS implementation or rented VM becomes an initial prerequisite. |
| At least two real normal workers with actual overlap, failures, bounded descendants/I/O and honest telemetry | S1 workflow/ E3/5/7, S2-E5, S3-E5, S5-E4 and S6-E2; component helper processes remain allowed, normal one-worker downgrade remains prohibited. |
| Preferred mature suitable components, thin interfaces, explicit capability contracts and shared policy | D0 topic map/E3/4/6/7, S1-E1/2 and S4-E1/2; principles/interfaces/Go briefs retain concrete fit/cost exceptions, no mandatory framework or extra adapter. |
| SQLite consistency/recovery/migrations/backups, coordinator short writes and file/commit/delivery boundary | D0-E3/4, S1-E3, S2-E4, S5-E3/7 and S6-E2; storage brief/DB rows. No worker SQL, transaction across tools/waits or second mutable catalog. |
| Read-only pinned imported source, writable build layout, owned-only adversarial style review and regeneration from reviewed inputs | D0-E6, S0-E4/5, S1-E6, S2-E6, S3-E3/5, S4-E6 and S6-E6; ownership/style/Go briefs. Imported internals are not style targets; generated fixes are not hand edits. |
| Four testing levels, stable common contract/domain/caller baseline and components qualified before connection | D0-E7, S1-E1/8, S2-E1/2, S3-E1–3, S4-E1/2 and S6-E5; testing/interfaces. Retain supported suite bodies/fixtures/expectations/applicability/callers unchanged, with reviewed defect/version changes and scoped requalification. |
| Actual native baseline/export/replay evidence before adapters and optional backend diversity only after readiness | D0-E2, S0-E2/3, S2-E1, S3-E2 and S4-E1–3/5; toolchain/testing. SBY Python remains upstream only; optional sim/EBMC paths need their own evidence and cannot force a common AIG. |
| Prepared reference reused across candidates/both workers, exact keys/mappings/invalidation/private loads/recovery/retention | D0-E4, S1-E4, S2-E2, S3-E3, S5-E5 and S6-E3; reference-cache/RC rows retain one producer, cross-run reuse, fresh fallback, current-source replay and essential evidence after cache eviction. |
| Versioned strict JSON/Schemas, exact RTL width/bit/type/cycle encoding and supported compatibility | D0-E5/7, S1-E2, S2-E1/3, S3-E1/2 and S6-E5; JSON brief/IO rows retain offline validation, canonical semantic identity distinct from byte hashes and no ignored correctness fields/rounding/downgrade. |
| Make front door with thin bootstrap/forwarding and Task-owned recipes | D0-E6, S0-E4, S1-E6 and S6-E1/6; every later synchronization exit updates affected recipes. Exact pins/path/arguments/errors/collisions/concurrency remain required; no runtime Task dependency or duplicate workflow logic. |
| Independently expected combinational/sequential witnesses, negative controls and honest benchmark claims | S2-E3/5, S3-E2/4, S4-E5, S5-E2–7 and S6-E4; exhaustive tiny mismatch/reachable sets, weak-testbench case study, full prefix/sampling, invalid/no-bug controls, held-out families, ablations and allowed negative conclusions remain. |
| Public reproducibility, original/redistributable fixtures, licenses/privacy and accurate limitations | S6-E1–7 and stop/handoff; clean-clone native evidence, saved-source replay, storage/cache/bank recovery and actual support claims, with no proprietary RTL, private instructions, secrets or personal paths. |

All 59 original normative AD/GP/DB/RC/IO test-design rows remain byte-exact. Eleven additional FP/DL/WB rows specify future cases rather than test results. The historical plan receipt tail and full prior review remain byte-exact prefixes; LICENSE and .gitignore are unchanged. No implementation, dependency release selection, actual D0 spec/architecture/schema product, executable harness, Makefile or Taskfile was added.

Local document checks cover links/anchors, whitespace/fences, private markers, eight unique card workflows/exits and their 53 IDs, D0 ordering/CLOSED state, timing/bank/preflight policy clauses, the retained rows/history and unchanged inventory. Seventeen changed public files form the amendment, nineteen total. Exact remote readback is required to finish publication. D0 remains CLOSED; actual preflight, design acceptance, L1–L4/native/runtime/generation/style implementation evidence, two-worker fit and useful yield remain NOT_RUN. After an execution request, the next substantive action is D0 step 1, followed by its complete baseline and exit review.

## Revision 0.14: Recovery, replay and workflow evaluation

Baseline: verified main commit `a1d5671d61f2edb84e2db89044bc5f59cbdfe890`. The subsequent adversarial review found four substantive gaps in 0.13. The user authorized all four repairs with previous requirements preserved. This is an actual-text planning review by the editing maintainer, not an independent implementation audit or qualification run. The current plan's front block governs scope.

| First finding | Disposition and actual-text recheck |
| --- | --- |
| DB-05's committed-result retry could conflict with original deadline eligibility or uncertain prior delivery. | Correct DB-05 explicitly, add DL-05, and distinguish durable evidence, pre-output intent, live eligibility and delivery in [the contract](contract.md#budgets-and-isolation) and [storage](storage.md#publication-and-recovery-walkthroughs-required-in-d0). Commit time is not acknowledgment; all required pre-output acknowledgments are counted. Indistinguishable histories cannot authorize a new verdict. Preserve original identities and exact eligible-payload retry only where established. |
| Replay could bind the wrong design or accept untrusted source-provided observations; process supervision alone does not make arbitrary RTL safe. | [Replay context and trust](contract.md#independent-original-rtl-replay-and-input-trust) binds complete separate original contexts, common legal stimulus and trusted observation. RP-01–04 qualify namespace/macro/include/dependency, observer and staging/dispatch boundaries. An unsupported configuration is refused; initial native inputs are trusted inspected fixtures, not arbitrary generated code. |
| Standalone filter yield does not establish the improvement Patrick's testbench-first workflow actually needs. | [Verification-workflow comparison](testing.md#verification-workflow-comparison) and EV-01–03 require paired testbench-only and filter-plus-identical-fallback arms, full costs, independent labels, extra/overlapping/missed detections and explicit fallback budget/exposure. Inspected representative generated cases where available, otherwise restrict claims. Keep standalone experiments and allow a negative result. |
| Eager input read-ahead, pull scheduling and unadmitted tails could change clock origins and denominators across benchmark arms. | [Arrival/admission controls](testing.md#arrival-and-admission-evaluation-controls) and AR-01–03 freeze finite common offered manifests and releases, count all offered candidates and separate observed ingress from unknowable upstream time. Start before arm-dependent decoding/dequeue; no restarted budget or hidden tail. Bound framing/backpressure and record actual termination/cleanup. |

### Reviewed correction to the stable baseline

The previous DB-05 row at the baseline commit is retained below as historical evidence of the inconsistency, not as another live test instruction.

\| DB-05 \| Database commit succeeds but process dies before response/acknowledgment \| Restart recovers the same committed result ID; repeated delivery is deduplicable; no new attempt/outcome or exactly-once-delivery assumption is invented \| S1–S2 \|

The amended DB-05 in [the live test matrix](testing.md) now checks the same durable evidence identity while separately determining whether an original eligible result exists and whether delivery could have occurred. A commit-only record is insufficient. This is a reviewed correction of an unsound expected outcome, not a permission to weaken contract tests for adapter changes. The remaining 69 previous test rows are byte-for-byte unchanged; DL-05, RP-01–04, AR-01–03 and EV-01–03 add eleven future designs. Preserve the 53 authoritative exit IDs and eight single ordered workflows; these tests and their future D0 baseline remain NOT_RUN.

### Concrete disruption walks

| Disruption | Rechecked policy and receiving evidence |
| --- | --- |
| Evidence commits, but its acknowledgment is lost or late. | Evidence cannot confer deadline eligibility. S1/S2 DB-05/DL-01/05 distinguish actual durable records from observed on-time acknowledgment. |
| Identical durable intent appears after a crash before eligibility or after possible handoff. | Withhold conflicting terminal result and automatic confirmation; nonterminal uncertainty and actual evidence survive. Recovery never creates a new clock or exactly-once promise. |
| A designer requires one more durable transition before output. | Its acknowledgment is inside readiness, not a hidden second deadline boundary. D0 defines exact finite transitions and S1/S2 fault tests. |
| Top/module names agree, macros/includes differ, or a stale shared reference slips into replay. | RP-01/02 requires exact context provenance and independent oracle; reject ambiguous binding instead of silently renaming or comparing two copies. |
| A candidate attempts path escape, configuration alteration or fake completion. | RP-03/04 requires trusted observation and bounded reviewed dispatch, with harmless controlled negative fixtures. No proof of sandbox from process groups/private paths; no unsupported source execution. |
| Filter rediscovers every easy baseline bug but catches nothing new. | EV-01/02 records overlap, extra and missed counts, skipped fallback and all costs; net utility remains an empirical question. |
| Filter's time leaves too little fallback time, or the result channel stalls. | Apply the declared shared deadline, count every affected case and separately compare matched fallback budgets. Non-delivered eligible results do not skip fallback. |
| No representative generated candidates can be inspected or redistributed. | EV-03 and RP scope restrict generalization; no fabricated dataset or unsafe execution. |
| Different reader speeds or worker counts leave a late offered tail unadmitted. | AR-01/02 preserves common offered origins/deadlines, bounded admission and full reconciled population, counting actual termination even if output or cleanup is incomplete. |
| Live upstream time or cross-process monotonic timestamp origin is unknown. | AR-03 declares observable ingress and measurement domain, leaves unavailable latency unknown and refuses invalid comparisons. |
| Bank contamination or changed cache state could explain paired-arm differences. | Retain WB/RC frozen starting-state identities, resets and held-out split. Account for physical shared work, shadow observations and study costs separately. |

### Accepted-requirement preservation

| Requirement group | Actual owner and qualification path |
| --- | --- |
| Reviewed spec/architecture/JSON schemas, traceability, synchronized changes, one workflow and exit list per slice, bounded D0 upstream feasibility | Current D0 workflow/E1–E8 and shared gate; S0 reuses narrow evidence, no project implementation before D0 passes. |
| Legal witnessed rejection only; thin interfaces/capabilities; shared-core policy; exact source/manifest/value semantics | Contract, interfaces and JSON briefs; D0-E3/E7, S1/S2/S3; retained AD/IO plus RP and DL. |
| Preferred SQLite consistency/recovery/migrations and reusable immutable reference preparation across candidates and workers | Storage/reference-cache briefs; D0/S1/S2/S4/S6; retained DB/RC/GP designs with DB-05 correction and DL-05. No second mutable catalog. |
| At least two real normal workers on native Darwin/ARM64 A18 Pro 8 GB; OS-neutral core and qualified platform adapters | Mac/interface briefs, S0/S1/S5/S6; unchanged common supported contract/caller cases, native evidence required. AR adds matched offered work for one-worker measurement baseline only. |
| Four testing levels, compatibility baseline, standalone component readiness before integration and reviewed boundary iteration | Testing/interface briefs, all slice gates, preserved tests, new scoped RP/AR/EV/DL designs. |
| Prefer suitable mature pinned packages/read-only imported code; generated code from reviewed inputs; owned-code adversarial style; thin Make entry and Task recipes | Package, ownership, contributor and root guidance; D0 selects, S0–S6 qualify and reproduce; no edits to dependencies or automation implementation. |
| Observable deadline/readiness/delivery/cost; independent frozen witness-bank and reference-cache states; meaningful evaluation | Timing, bank/arrival and workflow designs; S5-E2/E3/E6/E7 and S6-E4; DL/WB retained, AR/EV added. |

Document checks cover exact baseline/history preservation, IDs, links, anchors, table shape, whitespace and scope. They do not certify the proposed state machine, isolation, benchmark result or native toolchain. No actual D0 design acceptance, executable tests, dependency installation, prototype code or performance evidence is claimed. Initial trusted-fixture restriction and nonterminal unresolved recovery are conservative design decisions requiring actual D0 review before implementation.


## Revision 0.15: Binary eligibility, caller authority and early cost

Baseline: verified main `02d9e3708898e92315a35e64a939a6d4ce9857e5`. The user accepted four further review findings and asked to preserve previous requirements and avoid unnecessary machinery. Actual-text planning review by the editing maintainer; not an independent implementation audit. The current front of [plan.md](plan.md) governs authority and next action.

| First finding | Literal amendment and disposition |
| --- | --- |
| Binary-valued checked outputs can conceal X optimism through internal unknown control or state. | [Comparison contract](contract.md) now makes operational two-state/initialization eligibility and trace evidence prerequisites, including explicit refusal of unestablished cases. RP-05 tests a nested if/else example with equal binary behavior but different observed output under hidden X, plus initialized controls and a true mismatch. D0 defines conservative operational method; S2/S3 actually qualify it. No general X-analysis engine or full equivalence proof. |
| Reference disagreement, although valid under one contract, may not authorize skipping a spec-based testbench. | Contract public action and comparison authority clauses, corrected EV-01 and EV-04 bind the intended consumer decision before execution. Reference-only findings stay visible without becoming stronger spec verdicts; actual complete current eligible authorized acceptance before decision cutoff, not handoff or benchmark truth label, allows skipping fallback. |
| Coordinator hang/crash can defeat its own supervision and a successful restart is not caller protection. | [Caller failure and decision boundary](contract.md#caller-failure-and-decision-boundary), DL-06 and EV-04: independently bounded external wait/termination/cleanup, real process/partial-frame/late-result faults and one closed caller decision distinct from filter terminal state. Use existing CLI/runner/experimental driver, safe fallback when possible, explicit stop for unresolved resource hazard. No extra permanent daemon, catalog, normal worker, training integration or fictitious exactly-once guarantee. |
| First meaningful end-to-end cost evidence arrived too late relative to infrastructure investment. | [FP-04](testing.md#feasibility-evidence-before-design-acceptance) adds bounded direct-command tuning-side stage-cost observations in D0/S0, without project code, and a real scoped two-worker cost/paired-workflow decision after S2 before progressing into S3. Preliminary and real negative/unknown evidence can prompt reviewed redirection or supported stop, not automatic continuation. No positive speedup threshold or held-out contamination. |

### Reviewed correction to the existing test-design baseline

EV-01 previously treated delivery of an eligible filter result as sufficient for skipping fallback. Its earlier expected outcome remains historical at the baseline commit, not a live alternative assertion:

> \| EV-01 \| Known testbench-detected and missed bugs, equivalent/valid alternatives and unknown-label cases; a fake filter emits eligible, late, unsupported, error or pending results \| A runs the declared baseline; B skips fallback only on delivered eligible confirmation, otherwise invokes the same testbench subject to declared workflow limits. No failure/unknown becomes rejection; paired populations and skip/fallback/overlap/extra/missed labels match independent expectations. \| D0 design; S2 small trusted case study; S5 controlled workflow \|

The corrected EV-01 now requires actual current accepted eligible authority-matching confirmation by the caller decision cutoff, with the same fallback subject to safe resource and workflow limits. EV-04 tests the distinct reference-only versus exact-reference-authorized and receiver identity/late/duplicate cases. Correcting this expected outcome is not permission to change supported same-contract assertions for an implementation substitution. The other 80 previous named designs remain byte-for-byte unchanged. Four new designs (RP-05, DL-06, EV-04, FP-04) bring the total to 85. All eight workflows and 53 exit IDs are preserved.

### Disruption and consistency walks

| Concrete disruption | Actual checked plan path and consequence |
| --- | --- |
| Both binary branches are 1 but an X in internal q selects a final else of 0. Checked output is concrete. | RP-05 and rejection gate steps 2/4 require operational admissibility/observation evidence. This is a false positive outside the binary prerequisite, not evidence of a required binary mismatch. S2/S3 control plus faithful initialized true mismatch; no proof of whole-design equivalence. |
| Reset leaves unknown control/state that can affect the required sample. | D0 defines conservative accepted subset/checks; S3 actual source/prefix/initialization tests refuse unestablished eligibility without forcing state. S4 substitutions preserve applicable cases. |
| A legal design disagrees only with the reference's incidental choices, while spec-based testbench would accept it. | EV-01/04 preserves the finding as reference mismatch; pre-bound authority, not label lookup, determines whether caller may reject. Fallback runs under declared limits. Exact-reference-required consumer is a separately qualified authority control. |
| Coordinator dies, blocks in file/SQL, or fills output pipe; its original terminal status is missing. | DL-06 real external caller must end its wait without coordinator cooperation, attempt qualified cleanup and choose fallback if safe and within declared bounds. No inferred rollback or fabricated filter verdict; actual evidence/uncertain delivery stays separately recoverable under DB-05/DL-05. |
| An incomplete/mismatched result is handed to the channel, or a duplicate eligible result arrives after fallback closes its decision window. | Complete current supported frame/identity/authority/cutoff gates actual acceptance. No partial/stale/late result changes the earlier caller decision; no fresh in-budget credit for recovered output. The standalone handoff metric remains distinct. |
| A current authorized result is accepted before later channel failure. | D0 defines completion conditions and caller decision cutoff. Once accepted, a subsequent abnormal exit cannot invent a conflicting decision. Observed failure/cleanup still counted; no exactly-once promise. |
| Cleanup cannot be established or pressure is unsafe. | Caller records incomplete/unsafe disposition and stops further unsafe dispatch; do not promise reliable execution under machine-wide failure or run a new testbench blindly. |
| Direct tool stages cost more than the proposed budget, or a bound prevents obtaining all timings. | FP-04 D0/S0 stores observed scopes and explicit unknowns, preliminary decision/alternatives; adverse results require reasoned reviewed continuation or stop, not a claimed full-filter speedup. The probes remain direct upstream work. |
| S2 confirms a tiny mismatch but its qualified two-worker full cost offers no plausible net benefit. | S2-E5 and stop/handoff require a scoped proceed/review/stop disposition. A negative stop preserves functional evidence, and S3 is not authorized by functional completion alone. S5 remains the held-out study if actually reached. |
| An attempted fix adds a new X engine, external daemon or persistence ledger, or sneaks a project executable into preflight. | D0 scope and existing core/replay/runner/CLI/store/driver/receipt owners constrain solutions. Choose a narrow supported subset and reuse qualified mechanisms; review a material scope change first. |

### Accepted-requirement preservation

| Requirement group | Location, direct review and disposition |
| --- | --- |
| Four new findings and no unnecessary machinery | Literal contract, FP/RP/DL/EV designs and D0-E2/E3/E5/E7/E8, S0-E3, S1-E2/E3/E7, S2-E1/E4/E5/handoff, S3-E4 and S4–S6 affected exits explicitly cover the above stimuli and dispositions. No new public files, production service, generic X analysis or duplicate store/framework. Planning PASS only. |
| Reviewed spec/architecture/schema baseline, documentation/code/test synchronization and authoritative gated workflow | Front remains D0 CLOSED; shared and per-card order/acceptance rules intact; upstream-only preflight not project implementation; later review actual definitions before code. Eight cards and 53 exact exit IDs retained. |
| Legal witnessed mismatch only, shared-core correctness and thin interchangeable capability contracts | Contract and interface owners unchanged; operational binary eligibility and authority guard the existing gate/decision rather than adding an adapter verdict. L1–L4 and independent lower-first readiness, baseline retention, reviewed corrections and iteration remain required. |
| SQLite, consistency/recovery/migrations, exact original eligibility, prepared references shared across candidates/workers | Existing storage/cache mechanisms preserved; amended DB-05 and DL-05 unchanged. Caller decision observations use existing run/attempt/benchmark records, not a second mutable authority or extra mandatory pre-output write. RC/DB designs unchanged. |
| Versioned JSON/Schemas/exact RTL values; source namespace, trust and portability | JSON brief, original source closure/trusted observer, RP-01–04 and IO designs retained; caller uses complete current supported framed results and no stronger trust guarantee. OS-neutral core, target-specific mechanics, native Mac A18 Pro 8 GB and at least two actual workers unchanged. |
| Mature Go components/read-only pinned imports; generated code from reviewed inputs; owned-code adversarial style; Make front door to Task recipes | Existing brief, contributor rules and every slice gate retained; early probes use existing direct commands, no new code/dependency/service installed. |
| Controlled offered load, cache/bank reset/exposure, full cost and paired workflow | AR/WB/DL/RC retained; EV-01 corrected and EV-04 added for actual caller outcome/authority; standalone handoff metric distinct. FP-04 early tuning cases and S2 cost not held-out evidence; all offered/unadmitted/unknown outcomes still count. |

Document checks are against the actual edited text and immutable prior contents, not an assertion of implementation or native success. D0 remains CLOSED; actual specification, architecture, reviewed schema/test baseline, operational binary-eligibility and caller design, all probes, component/process tests, implementation and measurement are NOT_RUN. Initial trusted scope and original deadline/recovery constraints remain. No newly proposed checks were executed by this planning amendment.


## Revision 0.16: Determinism, stronger baselines, launch races and applicability

Baseline: verified main `ccea5c26ac7a93a4bc13ea93cf11714e000c994e`. The user accepted the four findings of the preceding adversarial review and asked to preserve existing requirements without unnecessary new machinery. This is a same-maintainer, actual-text design-path review, not an independent expert audit, implementation review or native test. Current authority remains in the front of [plan.md](plan.md).

| Finding retained from review | Repair and direct acceptance path |
| --- | --- |
| Binary behavior can be scheduler-dependent: separate same-edge blocking assignments can produce different known q/y observations, even after settling. | [Contract](contract.md) now distinguishes determinism from binary eligibility; reject unqualified cross-process state races, conflicting drivers and combinational feedback independent of one simulator ordering. RP-06 adds D0 scope, S1 refusal, S2 comb and S3 sequential real controls before connection. No general race-analysis engine. |
| Comparison only to a weak testbench cannot establish an advantage over simple differential simulation or a capped conventional LEC. | [EV-05](testing.md#verification-workflow-comparison) adds simple differential simulation and feasible ordinary timed LEC as comparative experiments, not production dependencies. Pre-bound several short budgets, same acceptance endpoints/full costs and matched workload/reuse; native proof/PASS, raw FAIL, comparable confirmation and caller rejection are different. D0/S0 bounded direct probes, S2 FP-04 decision, S4 freeze, S5 held-out, S6 claim audit. |
| A descendant can be created while the coordinator/worker fails before its identity reaches the caller; known PID cleanup can miss it. | [Caller boundary](contract.md#caller-failure-and-decision-boundary) and DL-07 bind topology, ownership at launch, registration/notification windows, actual independent cleanup evidence and safe stop if unknown. D0 design, S1 real barrier fault before application connection and actual external caller, S2 tool path, changed S4 paths and S5/S6 claimed behavior. No extra supervisor/ledger or unsupported hard containment. |
| A selected executable subset can conceal low applicability and the cost of inspecting generated candidates. | EV-06 in the existing evaluation controls records sample/provenance before screening (not before authorization), all dispositions and inspection/setup costs, full-sample applicability/yield and conditional offered-runtime yield. No unsafe execution or invented unknowns. D0 protocol, S2 tuning-side walk, S4 held-out frame freeze before screening, S5 reconciliation using existing records, S6 scope audit. |

### Disruption and consistency walks

| Concrete disruption | Checked plan path and consequence |
| --- | --- |
| Both designs use binary initialized values, but `q = d` and `y = q` run in different same-edge processes. Reordering source/process definitions can select different outcomes. | RP-06 and rejection gate steps 2/4 require deterministic admissibility; a comparison cannot confirm by choosing the simulator order or relying on repetition. S3 race-free initialized true mismatch remains supported; S2 has comb single-driver/feedback negatives. |
| A qualified simulator always emits one concrete answer for the racy fixture, or a different search tool produces a witness. | Core does not grant admission from observed binary values or one successful tool; unchanged RP-05 and new RP-06 are distinct prerequisites for enabled paths. S4 requalifies changed paths under the common contract. |
| A native comparator returns proof/PASS or FAIL sooner than the filter, but only the latter has an eligible published result. | EV-05 records raw native outcomes/times independently and only compares same-endpoint confirmed yield after the required validation/publication costs. No proof becomes a filter verdict; unavailable or noncomparable arm withholds the corresponding advantage claim. |
| A 30-second run finds a witness at 8 seconds; an attempted report credits it to a 1-second profile, or only runs the easy testbench. | EV-05 pre-binds actual short-budget trials, comparable initial cache/bank state, reserve and full costs; no extrapolated on-time confirmation or weak-only conclusion. S2 decision remains scoped and may stop; S5 held-out data cannot tune the profiles. |
| Coordinator is killed after a worker creates an engine group but before registration, possibly reparenting the engine. All listed PIDs exit. | DL-07 S1 controlled real process barriers and external observation check coverage, not just a list; S2 repeats on real tool launch. If native ownership/termination cannot establish coverage, DL-06 caller stops unsafe fallback/dispatch and retains unresolved hazard. Avoid unrelated process signals or assuming PID reuse confers authority. |
| Registered worker dies during engine creation or an unconfirmed process outlives the cutoff. | Same launch/cleanup contract, bounded independent wait; report actual incomplete resource/cleanup disposition. No requirement for hard OS resource isolation, fictional lifecycle pass, or extra daemon. |
| Prespecified sample is 100 candidates, only 20 are executable; 5 confirmed eligible witnesses are observed. | EV-06 records 20/100 applicability, 5/20 conditional yield and 5/100 whole-sample confirmed yield (not 95 correct), with all unknowns and exclusions. AR counts all 20 offered executable cases, including unadmitted. Existing DB-12/export checks reconcile separately. These counts are hypothetical expected arithmetic, not actual data. |
| A source lacks access permission, redistributability, or inspected deterministic eligibility; pre-screen inventory is incomplete. | Use permitted metadata/counts, never unsafe execution; no invented missing membership or denominator. Record actual inspection/selection effort and one-time versus marginal costs, preserve scoped provenance and withhold population-wide generalization. Frozen held-out selection rule cannot be adjusted from search results. |
| Someone proposes a new race parser, resident lifecycle daemon, full LEC adapter or second screening DB as the repair. | Existing core/replay/runner/driver/SQLite and bounded workflows own the four additions. Comparison-only tooling may remain direct/external. A material new scope needs separate review and authority, not an assumed D0 necessity. |

### Accepted-requirement preservation

| Requirement group | Literal treatment and scope |
| --- | --- |
| New findings | All four have normative policy and independent expected observations in RP-06, DL-07, EV-05 and EV-06, requirement/unknowns rows and receiving authoritative workflows/exits from D0 through S6 as applicable. No new architecture subsystem. |
| D0 reviewed actual spec/architecture/schemas before code, synchronized docs/code/tests and one ordered workflow per slice | Current front remains CLOSED; exact baseline and historical receipts preserved; no project code in preflight. All eight workflows and 53 exit IDs retained. |
| Go, thin consumer contracts, shared-core correctness, four testing levels, stable common tests, actual lower-first qualification and owned style | Existing requirements untouched; four new rows supplement all 85 unchanged inherited named designs. Semantic checks/refusal stay core-owned; native mechanics remain below adapters; revised evaluation stays in the same driver. No imported dependency edits or generated outputs. |
| Preferred SQLite, recovery/migrations, artifact/publication timing and candidate-independent prepared-reference reuse | Store and JSON briefs reuse existing run/attempt/benchmark/measurement records; no new mutable catalog or pre-output acknowledgment. No saved PID kill authority; previous DB/DL/RC/IO tests and deadline/uncertain-delivery contract remain unchanged. |
| Retargetability, two workers on A18 Pro 8 GB, Make front door/Task-owned recipes, pins and source ownership | Existing OS-neutral core and supported native lifecycle qualification retained; benchmark comparator only where feasible; no added platform, VM, solver implementation, or production LEC dependency. Existing Make/Task, design and test ownership controls remain authoritative. |
| Controlled benchmark, paired A/B workflow, bank/cache independence, whole-batch time and early feasibility | AR/EV/WB/FP retained unchanged as test designs; EV-05 adds separate stronger arms and short-budget cost/confirmation comparison, EV-06 adds pre-screen accounting, neither replaces paired workflow or permits held-out contamination. FP-04 preliminary and S2 scoped investment decisions still block automatic progression. |

The exact revised text is the review stimulus; prior history and unchanged files are compared to the verified baseline. This records planning coverage and hypothetical path checks only. All native evidence, empirical comparison/screening measurements, runtime tests and D0 acceptance remain NOT_RUN.


## Revision 0.17: Prevention, ordering, causal legality and witness-first search

Baseline: verified main `c451c6b8b8afc6f120859a2793443ee30cdfefb0`; 19 local source blobs matched the live branch before alteration. User accepted the selected preventive measures and all four findings. This is a same-maintainer literal plan review and hypothetical disruption walk, not outside feedback, runtime validation or authority to implement.

| First finding or accepted preventive measure | Actual repair and next direct test/disposition |
| --- | --- |
| A/B did not test whether the filter should run first. | EV-07 adds C while retaining A/B; common whole-workflow and declared stage budgets, same offered population, actual authorized decisions, resource-safe survivors and timing. D0 binding, S2 tuning, S4 freeze, S5 held-out, S6 reproduction. PASS planning coverage; empirical outcome NOT_RUN. |
| The legality/validity contract did not state causal dependencies and whose output determines a required comparison. | Contract comparison manifest and RP-07 separate exogenous and reviewed observation-derived/authority predicates; reject only at a legal prefix, required control cannot self-mask; refuse unqualified relational scope. D0, S2 comb and S3 sequential real positive/negative tests before wiring; S4 retained qualification. PASS planning coverage. |
| No proof obligation does not prevent engines spending effort on proof. | EV-08 compares feasible existing effort/horizon/cone/seeded simulation profiles with ordinary bounded baseline, actual first reportable witness, complete costs including restarts and censored no-witness outcomes. No unproved cutpoints, forced state, new solver or proof credit. D0/S0 native probes, S2 tuning, S4 optional ablation/freeze and S5/S6 scoped claims. PASS planning coverage. |
| Replaying each witness may repeatedly compile the same reference. | Optional RC-13 independently compiled original-reference artifact, distinct kind/key and context/integrity, fresh process per replay, existing producer/files/SQLite/retention, fresh fallback and real cost/qualification before enable. D0/S0 feasibility, S2 actual, S3 sequential if claimed, S5/S6 measure/reproduce. Mandatory search cache, current replay and persistence intact; explicit negative/fresh-only option. PASS planning coverage. |
| Installation, meaningful demo, newcomer documentation and diagnostics. | Existing S0 prerequisite, S1 clean documented setup and negatives/rechecks, D0 demo definition, S2 runnable regression + saved replay/valid control/newcomer walkthrough, S6 clean clone/release repeat; README labels example planned. No additional host or VM. PASS planning coverage; actual native/user tests NOT_RUN. |
| User outcome, prior art, lawful representative workloads, investment criteria and external usefulness critique. | D0 use-case/proportionate prior-art/corpus intake/criteria, S0/S2 FP-04 decision based on tuning, S4 refresh/freeze, S5 independent held-out disposition. S2 seek critique only if available and separately authorized; otherwise explicit missing external evidence, not false independence. PASS planning coverage. |
| Minimal justified architecture, experimental vs stable behavior, maintenance burden, removal of unnecessary machinery. | Existing design-principles, D0/S4 architecture decisions, style and same-contract review; no mandatory extra mechanisms. Preserve reasons, reconsider triggers and user-facing limitations. PASS planning coverage. |
| Reproduce early experiments, preserve negative results, resume from repository, no AI-provider dependency. | Early qualification policy, S0 command/provenance receipts, repo-only walkthrough each major handoff, S2 demo and S6 build/test/replay/claims. Decisions and negative evidence use existing docs/benchmark records; no separate system. PASS planning coverage. |
| Public repository stewardship. | Rights at corpus intake, minimal sanitized issue/repro instructions in CONTRIBUTING and README, clear support/experimental status, same Task recipes for CI and developer path retained. S2 and S6 inspect actual instructions. PASS planning coverage. |

### Concrete disruptions and repairs

- If the baseline testbench quickly rejects many candidates while search spends most of each budget on preparation, A/B/C and FP-04 measure both orders including entered/skipped costs and unadmitted cases. If C gets a testbench pass, it is predeclared a survivor rather than a closed acceptance; the common overall clock is not reset. A late filter result cannot reverse a closed decision. If cleanup remains unsafe, no next stage launches. The current text explicitly distinguishes this two-stage decision policy from late delivery.
- A valid alternative stalls while the reference is ready. Later reference-driven requests are not necessarily legal for that alternative; a data mismatch there cannot reject it. A required ready/valid difference at the earlier legal event is a different case. RP-07 tests both and prevents dropping a required control bit from the mask. A reference-only disagreement still cannot authorize spec rejection. Unsupported causal dependencies refuse rather than inventing a relational model.
- Shallow bounds consume effort with no witness; a deeper or selected cone profile finds a candidate vector. EV-08 charges its work and independently replays the complete legal prefix; no native PASS credit or arbitrary internal-state assignment. If no pinned profile adds benefit, keep the ordinary baseline.
- The replay harness includes stimulus or a caller-specific context in the compiled file. RC-13 requires those baked dependencies in its identity, so the purported cross-candidate reuse may disappear; keep fresh compilation if it does. Corrupt/stale or actively read artifacts use existing invalidation/retention/fresh fallback; no previous result or live simulator state is cached.
- S1 passes only in the developer's warm working directory. Clean isolated setup with declared starting dependencies fails the early check; repair documentation and repeat instead of waiting for release. Missing or wrong tool must produce useful diagnostics. A runnable demo exercises the real worker path rather than copying an expected result. If no outside participant exists, do not claim independent user evidence.
- A promising generated corpus is not redistributable or inspected, or a simpler method wins. Use authorized original/metadata-only alternatives, withhold representative-use claims, preserve negative costs and execute the predeclared proceed/redirect/stop check; no retrofitted criterion or unsafe enlargement.
- A fresh maintainer has only the repo; instructions refer to private context or an AI subscription. The handoff walk detects the missing input and requires repair, S6 verifies ordinary independent operation. Existing architecture/review records handle removing unnecessary owned code without weakening common contracts.
- Interrupted publication or changed branch HEAD: the parent is fixed, the prior Git commit remains intact; compare expected main before atomic publication and re-read all 19 blobs. A stale lease blocks update; inspect actual head before retry. No broader authority inferred from a plan review.

### Preservation and actual-text rechecks

The requirement table, shared controls, authoritative card work/exits, receiving unknowns and supporting policies now cover each accepted addition. All original 89 normative test-design rows and 53 exit IDs remain unchanged; four supplementary rows RP-07, EV-07, EV-08, RC-13. Existing Go/two workers/8 GB initial target and retargeting, SQLite and schema/versioned JSON, thin interfaces, capability and common-core correctness, L1–L4 compatibility/readiness, mandatory shared search-reference caching, immutable artifacts, original-source fresh-process replay, reportable deadline and independent caller/launch cleanup, separate bank/cache state, AR full population/EV-05 and EV-06, Make-to-Task, imported read-only pins/generated-inputs/owned-style, license and privacy, prior history and D0 lock are preserved. The earlier EV-01 and EV-02 A/B designs deliberately remain; C is an additive EV-07 design and not a change to their fixtures/expectations. RC-01–12 mandatory search preparation obligations remain; RC-13 is optional, distinct and does not supersede them. D0 is still closed and all future runtime tests and independent feedback remain NOT_RUN. No additional framework, risk database, platform, mandatory backend, agents or messages.

Focused sequencing recheck: S1 bootstrap checks exercise only currently implemented recipes, and actual assembled diagnostic build/check is repeated at step 6 from the documented clean environment before S1 acceptance. RP-07 core policy cases qualify in S1, actual comb and sequential observations qualify before affected replay wiring in S2/S3. These repair placement ambiguities without relaxing any prior readiness gate.


## Revision 0.18: Free hosted CI and physical Mac discipline

Planning review against main `44190e05bc6677c35b4f2727ab7cd860500cddc9`, using the current plan, testing/retargetability and repository guidance. User requested explicit free public hosted test use and confirmed the resource constraint as a design discipline. This is a same-maintainer document/scenario review, not independent external review or executed CI.

| Issue if CI is only a general promise | Repair and direct text recheck |
| --- | --- |
| Portability deferred until after a Mac-only implementation | D0 target matrix and D0-E6/E7 bind staged portable/native scope; S1 steps 1/2/6 and S1-E8 exercise portable macOS ARM64/Linux x86-64 before affected integration and on changes, without mandatory extra native implementation. Unchanged applicable shared/caller checks and existing readiness rules remain. |
| A hosted pass is mistaken for target qualification | Plan shared controls/S5-E4, interfaces and Mac guide keep the actual A18 Pro 8 GB two-worker run, lifecycle, pressure and resource/performance evidence required. More resource headroom in CI does not relax thresholds or permit one-worker substitution. Portable-only passes do not qualify a native path. |
| Clean installation is only verified on a familiar machine | S6 step 1/E1 and hosted CI testing designs require fresh hosted macOS ARM64/Linux x86-64 runs without project caches using documented lane-specific steps, recording preinstalled prerequisites. Full actual Mac user path stays independently required; Linux portable setup is not full Linux support. |
| Free CI drifts into expensive, fragile or unsafe infrastructure | Existing D0 architecture/test matrix owns versioned labels, pin/permissions/fixture limits, bounded jobs/fanout/artifact retention, failure/availability and exact evidence. CI uses Task recipes, not duplicate logic; no paid runners, arbitrary RTL, self-hosted Mac, hidden caches, extra ledger/framework or production dependency. |

Walks: Linux passes portable tests with no native adapter (no native claim); an ARM64 lane is unavailable (NOT_RUN and affected acceptance blocked pending repair or reviewed scope); hosted 16 GB pass with actual 8 GB Mac pressure (resource claim withheld; maintain two workers and fix bounds); fresh image lacks an implicit tool (document or fix and re-run); a new platform passes cross-build but fails native cleanup (no support or unsafe dispatch). These are design expectations, not observed execution. Verified required receiving steps/exits in the revised plan and consistent policy in testing, interfaces, Mac guide, contributor rules and PR template. Retain prior named test designs, IDs, all eight workflows and earlier receipts; prior contracts, correctness policy, cache/SQLite/schema requirements and component readiness are unchanged. D0 remains CLOSED and all implementation/CI/physical Mac evidence NOT_RUN.

## D0 execution receipt (2026-12-31)

Reviewer relationship: single author/maintainer internal adversarial review, no independent human or external agent acceptance. Starting verified main dd5fa543db735251edbe0b5425a62c1fad32b2c9. Actual candidate spec, architecture, schema, examples and evidence now exist; proposed pins, immutable formats, sample traces, requirements and test-location plan are substantive but not accepted. Source identities and narrow schema check recorded in [D0 evidence](d0-evidence.md). No executable project artifacts, native probes, package installation, CI, S0, Mac access or measured performance. The user requested a report before S0.

### First design findings and repairs

| Finding | Repair / literal recheck | Disposition |
| --- | --- | --- |
| D0-F1 Circular durable payload/readiness: requiring exact bytes including timestamp before the very ACK that establishes readiness. | Architecture D transitions now bind canonical decision body excluding ready_us/result_id, exact semantic ID, required witness/replay artifact ACKs and intent before checking readiness, complete bounded envelope after eligibility and separate handoff/caller. v1 no automatic redelivery; evidence-only vs intent-only lost-ACK/output histories explicitly distinct. | Design repair reviewed internally; SQLite/producer/caller timing/identity tests still NOT_RUN. No exact persisted result-frame claim. |
| D0-F2 Single-request CLI left unclear how same coordinator and two workers share a reference across candidates. | Added batch manifest with bounded paths/hashes, ordered release offsets and run cap, exact one origin, full offered dispositions, distinct active slots, source roots and external caller. Added batch branch/example; checked structural validation again. Single run may leave worker idle; actual first application still requires two genuinely overlapping worker processes with separate jobs. | Repair drafted; actual batch incomplete/oversized/arrival identity and export schema fixtures still need review. |
| D0-F3 Unqualified observation-dependent predicate and previous-input rule with undefined initial sample. | v1 explicit current exogenous equality only, constant masks; reject relational/ready/candidate-controlled validity and prior-step condition. Schema predicate const=current; T4/T6/T7 and RP-07 refusal scenarios bound; consent to narrow supported initial subset is a D0 choice, not an experimental result. | Repair drafted; need precise source-admission/eligibility criteria and complete sequential/witness/authority examples. |
| D0-F4 Tool selection from host discovery could be mistaken for tested installation or security-fresh pin. | Recorded exact public tag resolution, Go/package minimum metadata, tool absence and precise S0 receiving probes; selected conventional established mechanisms; no automatic installs or claim of source availability implying native support. | Scoped source review complete, actual native claims NOT_RUN. Freshness/transitive build/OS-specific premises to verify in authorized S0. |

### Required gate review (not a PASSED receipt)

| Exit | Candidate evidence and remaining gap |
| --- | --- |
| D0-E1 | Actual spec/contract/architecture/schema/examples exist. Candidate R1–R5 trace mechanism families; need finished requirement-by-requirement literal trace and review of all affected fields alongside actual baseline. Source-admission design incomplete below. |
| D0-E2 | Source and host discovery, scoped H1–H7, predeclared fixture and economic/rights criteria and later consequences recorded, no native availability claimed. Some exact direct commands for sequential mapping, conventional EQY baseline and native controls still need completion/verification; prior art preliminary, no novelty claim. No representative screened corpus secured. |
| D0-E3 | Five seams, caller/process group ownership, core gate, explicit publication state cases, current-exogenous predicate authority, fresh compile. Important open design issue: exact deterministic/initialized trusted-source admission needs an explicit supported construct/check matrix, including how original inspection evidence is bound and how rejection/unknown is recorded in current replay; known output bits insufficient. Need resolve process ownership and deadlines in core/worker/caller messages and independent fault scenarios precisely (not claim native support yet). |
| D0-E4 | Initial logical SQLite schema, PRAGMA/one-writer/backup/migration/intent/cache decisions authored. Need complete logical FK/check/query and artifact state transitions incl interrupted backup/migration, exact input closure/prep identity and optional fresh path, literal consistency walk with wire fields. Actual SQL not authorized. |
| D0-E5 | Draft 2020-12 bundle, seven positive/five negative structural examples and four structural-valid domain/caller negatives rechecked. Still missing full sequential positive+negative complete prefixes, exact replay observation/eligibility evidence object (current artifact digest not full format), worker action-specific shape conditions, identity projections for source contexts/eligibility/decision and export dispositions/phase/authority including pre-screen sample. These are design gaps, not empirical hypotheses or permission to add code. Candidate v1 not yet freeze/published as accepted immutable baseline; changing it requires review and recheck. |
| D0-E6 | Initial pins, capabilities/seams, Make/Task and free CI matrix with immutable actions, OS-neutral core and actual Mac qualification separated, read-only dependency choice. Need complete source/license/security/prerequisite review, exact project setup path and test-lane applicability mapping; actual build/version proof scoped S0. |
| D0-E7 | All 93 prior named rows preserved, qualification mapping/location, fixture/fault/oracle designs and four levels; need freeze precise common L1–L4 fixture/caller payloads (including complete sequential, replay/intent and launch-registration fault boundary), exact applicable lanes and unchanged contract rechecks. No implementation/tests run. |
| D0-E8 | Draft matched A/B/C, direct sim/LEC, full sample, bank/cold/warm, decision and cost criteria. Need exact versioned export/phase and independent population/sample reconciliation cases with full predeclared costs and all caller statuses; no real label/coverage/performance conclusions. |
| D0-E9 | Real draft reviewed and four findings recorded; remaining blockers above prevent acceptance. Review full scenario list against repaired literal spec/architecture/schema/fixtures and bind exact accepted version before S0. |

Priority for further D0 work (can be done without the physical Mac): close source eligibility/inspection and replay/worker/identity wire design, complete SQLite/intent/cache and sample/report cases, finish exact contract/caller/CI fixtures and per-requirement review. Native unknowns have receiving tests and must not be mislabeled design acceptance blockers solely because Mac unavailable. If an exact native premise actually fails at authorized S0, reopen affected design. No implicit permission to enter S0; current request stops here after publishing/report.

Candidate blob identities (Git SHA-1 blob object, not a final accepted baseline; this receipt intentionally does not hash itself):
- `docs/spec.md`: `ee47c68d901ad44a1f778fab34d4569e82bcb886`
- `docs/architecture.md`: `db759ab5f18b5b1aec53ad9784b2147907827166`
- `docs/schema-v1.json`: `6fe94e0b68e1583ad1882947bb78c266e2813cd8`
- `docs/examples-v1.json`: `c9adb11b212d0c7a921c2e1c3ba48976ad8551f3`
- `docs/d0-evidence.md`: `42748311b4d36ff2f7b1f0749432f9f593f8d9f5`
- `docs/testing.md`: `7c345f6cd8b3aa1982f337075e37fae6c7046de0`
- `docs/contract.md`: `9a37435483e15989a63909cebc6eecddb62ea259`
- `docs/plan.md`: `261135ea7d745df93844219c35410e508a164635`

## D0 acceptance receipt r0.20

**Disposition: PASSED, D0 design only.** Date 2026-12-31; starting main bc8cb5f40ee09a0e0bb7ba1c89bb8a318e9d8bb1. User authorized continuation of D0, further adversarial review and a report before S0. Review method: same-maintainer explicit opposing perspectives (caller, HDL semantics, platform/storage failure, evaluator, clean contributor). No independent human review, agents, native execution, project implementation, installation, CI or user Mac access. Sources and scoped later checks in [D0 evidence](d0-evidence.md). The previous r0.19 receipt remains historical, not current gate state.

### Adversarial rounds and repaired findings

| Finding / attack on candidate design | Literal repair and recheck |
| --- | --- |
| R20-F1: an inspection flag or concrete binary y may conceal uninitialized internal control, ordinary same-edge race or uninspected closure; a replay of both copies of one module could agree falsely. | R1 exact admitted expression/driver/clock/reset/side-effect matrix, trusted operator record bound to source bytes and dependency inventory, separate reference/candidate roots and no-follow verified staging, fixed schedule, complete known observation and literal reset cross-check. T6/T7 fail even if output binary; T8 same top/macro isolated. A dishonest review or unestablished native corroboration remains a trust boundary/refusal, not proof or sandbox. |
| R20-F2: raw current-prefix witness/worker JSON did not bind all identities; a stale/cancelled done might authorize a result. | Exact bundled defs incl action-specific worker envelopes, review/prefix/replay/identity/authority, sequence, job binding and typed target, capability qualification and no worker verdict. Complete sequential positive/negative, stale worker, wrong context/identity and lexical/domain negatives. Same request no implicit retry, only fresh explicit run. |
| R20-F3: post-commit late ACK or group creation before PID registration could allow conflicting terminal or unsafe fallback. | Architecture G one immutable intent slot, abandonment with known-no-output and no second intent, uncertain history never redelivered. Clock after required ACK; external caller strict cutoff and complete LF; atomic group spawn, non-reaping anchor/caller ownership, bounded TERM/KILL and group member qualification, unresolved stop if not proven. Recheck exact cutoff, partial LF, after LF then death, anchor loss and both launch gaps via DL-01–07/DB-05. |
| R20-F4: cache/model path could change after validation, generation reused after eviction, or backup declared durable while artifacts missing. | Exact prep descriptor model/map/generation, persistent monotone generation, lease/private load actual bytes, identity-based no-follow staging, required evidence paths, local SQLite compound identity/FK/unique constraints, settings on recreate, immutable transaction/intent states, offline staged verified/synced no-replace backup/restore. Stale returns rejected; lost ACK not inferred rollback; lease blocks eviction. |
| R20-F5: synthetic report had only accepted/handoff labels and impossible overlap; testbench decision might be attributed to filter; screened-out denominator disappears. | Producer status/reason/attempt/result and independent caller/decision time/source, runtime offered reason vs screen reason, explicit clocks and phase cost; corrected two-slot synthetic schedule, 100 rows, 14950us screening, 8/20 and 8/100, two admitted not started retained. Hand-calculated A/B/C and unavailable comparator/late/unsafe controls. |
| R20-F6: source availability looked like build/security qualification, Make/Task/CI portability could be a hidden platform or pressure workaround. | Reviewed Go pin go1.27.5, EQY v0.59 comparator pin, role/minima/direct license/source record and unknown effectives/transitive checks S0; explicit .tools path, bounded Task bootstrap/one goal, unchanged portable contract checks on both free standard runners; no native support from hosted passes. |
| R20-F7: requirement families and named test rows alone were not sufficiently actionable; examples could disagree with schema or pass-order pin. | Stable R01–R60 per literal requirement; four levels with concrete original values, real-versus-fake, failure barriers, scope and expected results. Corrected prep recipe identifier and dependent key/mapping hashes together; authoring-only structural and identity validation re-run. Preserve exactly 93 original rows and 53 exit lines. |
| R20-F8: a consumer holding witness digest could not retrieve it; raw group-empty check conflicts with unreaped anchor. | Content-addressed path, coordinator job-owned staging/role verification, replay from unchanged bytes. Anchor kept until qualified live-member observation, exclude anchor zombie only after non-reaping check, then reap; never signal after identity loss. Native feasibility S0/S1, unknown => stop/review. |

### Exit-by-exit review

| Gate | Final disposition and evidence |
| --- | --- |
| D0-E1 | PASS: actual spec/architecture/contract/schema plus example and meaningful CLI/demo workflow; 60 literal requirement traces with receiving checks, original 93 named rows preserved. |
| D0-E2 | PASS: exact upstream identities/role/prior art and original T1–T8 probes H1–H7, conventional EQY config/version and short budget/time mapping, RC-13 fresh choice, rights/sampling and proceed/redirect/stop criteria. No actual native feasibility/cost evidence; scoped unknowns with receiving checks and dependent claim blockers. Continue bounded S0 if separately authorized; stop or review alternative on failed premise. |
| D0-E3 | PASS: A–G small consumer seams, explicit capability and current job binding, original trust/determinism matrix and exact prefix/authority, source context/observation, ownership/caller lifecycle, reserve and clock/ACK transitions, fail-closed late/uncertain output. RC-13 fresh processes, no compile reuse claim. |
| D0-E4 | PASS: local SQLite owner, exact logical keys/constraints/state transitions/settings/migrations/backup/restore, artifact byte identity and immutable paths, generation/lease/retention/invalidation of candidate-independent checkpoint + private model. Real DB/native guarantees still S1/S2. |
| D0-E5 | PASS: reviewed closed local v1 schema, 21 structural accepts/14 structural rejects/17 structural-valid domain/caller negatives, lexical negative data, exact width/range/sign/clock/causality/identity, typed IPC/replay/intent/export. Independently recomputed illustrative hashes/timing; actual Go parser/JCS/schema qualification NOT_RUN. |
| D0-E6 | PASS: pinned selected/deferred stack, roles/licenses/prerequisites, read-only dependency/generated input policy, Make forwarding and Task-owned recipes, exact portable hosted lanes, native retargetability and target profile, AI-independent setup/diagnostic/clean-clone path. |
| D0-E7 | PASS: v1 L1–L4 data and test design baseline, all 93 named cases unchanged plus concrete clock/fault/authority/cache/SQLite/ABI/CI tests and receiving scope, unchanged same-contract tests and lower-first readiness. Actual executable tests S1+. |
| D0-E8 | PASS: explicit sample/offer denominators, separate bank/cache identities and resets, chronological option, three orderings with original remaining budget/actual caller acceptance, simple baselines, matched short budget and investment gate, synthetic full records and independent arithmetic. No actual usefulness or representative corpus availability claim. |
| D0-E9 | PASS: repaired findings and final consistency walks below; exact file identities bound, no unresolved design criterion. Runtime hypotheses not mislabeled passes. |

### Final consistency walks and checks

- T2: a=1111 y=1 vs 0; illegal/masked/equal/unknown trace cannot confirm; T3 same design no mismatch is NO_CONCLUSION, no proof; T4 requires reset prefix and legal known post-edge state. Hidden X/race/ready-dependent source refused before confirmation, no candidate-controlled mask. Reference-only mismatch cannot skip spec-based fallback.
- Late/uncertain SQL, committed intent with unclear ACK or possible LF, partial frame, valid LF before caller cutoff then crash: distinct eligibility/delivery/acceptance states, no stale retry, fallback only after resource cleanup. Child-before-registration and uncertain anchor => qualified group cleanup or unresolved stop, never infer from PID snapshot. No runtime guarantee until S1 tests.
- Same ref + changed candidate reuses compatible prepared bytes; changed source/format/pin invalidates; one producer, two private models, no old validation. Revoked generation cannot publish, lease not evicted; corrupted required evidence stops. Backup/restore staged and offline.
- Fixed bank/held-out provenance and pre-screen sample retained; T1 rediscovery, T2 incremental, T3 no invented proof. A/B/C sums 3000/15000/11000us arithmetic only; full actual cost incl queue/cleanup measured later. Missing comparator or representative rights => narrow conclusion/stop. No testbench bypass without authority.
- Fresh public clone, PATH shadow/missing Task/Go/compiler, portable Linux succeeds but Darwin native unqualified, hosted lane unavailable, actual 8 GB pressure with two workers: actionable prerequisite/refusal, no paid runner or substitution. Actual Mac mandatory. Source changes reopen affected qualification, immutable imported source, owned style and generated inputs only.
- Verified Draft202012Validator schema and expected structural classification on all 52 example objects; independently recomputed SHA-256 of T2/T4 source/context/review/prefix/witness/replay/evidence/result/capability/preparation/mapping and sample/offers/bank projections, scalar expected observations and synthetic exactly-two-slot schedule/population arithmetic. Disposable document checks only, not Go tests or general JCS conformance. Exact 93 named rows/53 exit lines unchanged from r0.19; 60 unique trace rows. No executable project files introduced.

### Stop and receiving handoff

D0 gate passes design review. No S0 or code authorization inferred. H1–H7, target availability/compilers/checksums/transitives/native semantics/timing, actual corpus rights/representative applicability, real L1–L4/native/cache/SQLite/caller/CI/performance/clean-clone checks remain NOT_RUN. Source inspection and desired profile do not establish behavior. S0 requires the physical Mac for its initial target gate at the appropriate point, and progression stops/reopens design if prerequisites or preliminary economic premises fail. No automatic use of paid service or user device. Report before S0.

### Bound reviewed baseline (Git SHA-1 blobs; receipt itself and resulting commit bound by Git)

- `README.md`: `8e93665b06c6380bf10ecd254f6cfa5168a65816`
- `docs/README.md`: `910aeed5458f8b7382d4189ece6ac1eea5bb8ede`
- `docs/architecture.md`: `cea18db72e2dfc67ce6428c5dca176c8472a8a7e`
- `docs/contract.md`: `dd3e75a65b3f45ecae217c651472df2aaa91ff4c`
- `docs/d0-evidence.md`: `1cd7a2d5bb39c54444e083dbfe7ed4bb1cdc7b93`
- `docs/design-principles.md`: `bdb0a2be81069befe1f41df13eb4ba844edcb070`
- `docs/examples-v1.json`: `93cf1d5e112a71b2c8b8a4a59764dfa3ce89c343`
- `docs/go-packages.md`: `1810f6c76645b4ee3de4b721eb06fed16e50b391`
- `docs/interfaces.md`: `94bdd361c8ebe0f5082ae84eeec64a85b83a4e87`
- `docs/json-formats.md`: `206ce1c9ab5873016d5eb8ff331444c249c7208e`
- `docs/macos.md`: `5d5d73f048ed0d3459c687c892b11a42597c949a`
- `docs/plan.md`: `a73382aaa70777e571e765a37442b0716d34404b`
- `docs/reference-cache.md`: `72b517d802464dcad8c1f4314707455e3024f535`
- `docs/schema-v1.json`: `9ced33fe4df16f277591ec3a9497cb2f9bd85026`
- `docs/spec.md`: `131a0a60070d12417c0bb3471897f7e8885c99df`
- `docs/storage.md`: `e9f567b5c55ba9da4db0bae3849346058421fd63`
- `docs/testing.md`: `7f7e24fc022ec937d5e73801a178836586152923`
- `docs/toolchain.md`: `bc35370f1c320ef9d30e33834deac9022d5a7db1`

## Revision 0.21 private adapter design amendment

**Disposition: D0 PASSED, amended design only.** Parent main 2b2d613ac4090854ce37b6dec45bf18c7ff07212. The user requested an explicit independently maintained private/proprietary integration path and outward-facing advertising. Same-maintainer focused adversarial review; no independent review, native execution, S0, code, installation, automation or CI. Reopen only the affected interface/composition/package/test/public documentation requirements; preserve r0.20 semantic, schema, original source/deadline and resource profile baseline, native hypotheses and other accepted design choices.

| Focused objection | Repair and literal scenario recheck |
| --- | --- |
| Source separation exists on paper, but internal Go packages cannot be imported by a separate private module. | Architecture A/H and interface review place only needed consumer-owned domain/interface/capability and entry/factory surface in importable adapterapi/app, reusable qualification in development-only adaptertest. Private module composes its binary without internal imports, core fork/patch, private dependency in public code or new plugin framework. PA-01 compiles a real external module before connection; S4/S6 exact pinned published module. |
| Parent may choose private factory but default worker executable or unqualified capability silently replaces it. | Same composed binary re-exec into existing internal mode, explicit registered factory/build/capability identity and role. Unknown, mismatched, stale, unsupported/cancelled path refuses; no arbitrary tool invocation or silent budget/worker/engine downgrade. PA-02 actual distinct two-worker overlap and controlled failure. Trusted in-process Go extensions are not sandboxed; actual qualified guarantees remain mandatory. |
| External integration only looks successful by building, using diagnostic mocks, aliasing default search, or copying/weaking contract tests. | PA-03 shared suite and independent caller fixtures at same version with factory-only binding changes and actual L2; PA-04 separate module using existing selected open tool through its own search factory/invocation/normalized proposal (not default alias) and real independent replay on T2/T3, required two-worker and persistence checks. S4 mandatory seam demonstration independent of optional search experiments; S6 clean public clone/revision path. No claim of full proprietary or arbitrary adapter support. |
| Private tool code, vendor credentials, licenses and private provenance leak or are assumed covered by Apache. | README and contribution policy advertise private/commercial extensions subject to Apache and tool/dependency-specific terms; no forced upstream publication; private operator owns rights/seat count and local records/qualification, default public module/build/CI open-only. PA-05 synthetic privacy and admission fault; no secrets/data/private module URLs in public records; PA-06 release check. No external software authorization inferred from process boundary or project license. |
| Public marketing becomes a runtime claim before implementation. | Prominent README "Bring your own verification tools", private design and public docs links; explicitly designed/planned, not implemented/qualified vendor. S4/S6 public example and instructions tested before advertised operational claim; missing evidence withholds claim, not a green stub. No mandatory proprietary dependency. |

Reviewed affected D0-E1/E3/E6/E7/E9 requirements: actual R61 requirement/design mechanism and scoped privacy/license, composition/API version/qualification and exact receiving tests/public documentation. Existing D0-E2/E4/E5/E8 conclusions and native unknowns unchanged; v1 comparison semantics, JSON schema/example blobs and source/claim scope unchanged. The 53 original numbered exit lines and their ordered slices retained; explicit added mandatory PA acceptance gates in S1–S4/S6. 60 prior trace IDs retained plus R61, 93 inherited named rows unchanged plus PA-01–06 (99 total). No code or test execution; authoring-only byte/trace/case/exit preservation checks. Design review satisfied, all actual new and previous runtime checks NOT_RUN. Source basis: [Go module layout](https://go.dev/doc/modules/layout) and [Apache-2.0](https://www.apache.org/licenses/LICENSE-2.0.html); no advice to redistribute uninspected licensed tools.

**Bound reviewed amended files** (Git SHA-1 blob identities; prior unchanged files retain r0.20 acceptance; review receipt itself and final commit bound by Git):
- `AGENTS.md`: `fbc662fbe4947aae66e7cc18b2a7eee28d4d1e0d`
- `CONTRIBUTING.md`: `aa2bff3f4686806093532f30ba3a34fa0f36fa7a`
- `README.md`: `f87c3c2c976e59f382238fdcd4e599e17a29a691`
- `docs/README.md`: `796ead8c6e1eeaf490f3832f7eccab10795b137b`
- `docs/architecture.md`: `126e6a655a14c98335f3e65d1225bf63e66a8f1a`
- `docs/go-packages.md`: `475533d5babab08d0f5a786ee53f8c964510421f`
- `docs/interfaces.md`: `b360a0e4a99fd177b50f507a348b1b1e7ed6aa38`
- `docs/plan.md`: `409b2cdc75190924c70d8cbcba6cd0515b2bf728`
- `docs/spec.md`: `399c32d2a1e2b6c4660b3be991f59c65a528c161`
- `docs/testing.md`: `3276d3aff9fb39bc37db03a8d9022a5fd27077d6`


## Revision 0.24: Mac Icarus build selection

Scoped source-level adversarial review, starting main 2161cc40be6e1a3fabb34fa530f35b3c5ed1a4a9. Selected exact external Icarus 13.0 Homebrew bottle rebuild 1, not a floating package or local patch. The [exact pinned release](https://github.com/steveicarus/iverilog/blob/dfeee909ed9f20b4870dd93423156c0170c0e1ff/driver/main.c) uses the Apple executable-path API; [upstream patch](https://github.com/steveicarus/iverilog/commit/f20865a5ea4ea7f5cdcbb6d19b0751a9390a8978) adds only the Apple conditional header, and the [fixed formula](https://github.com/Homebrew/homebrew-core/blob/21f55144655ba7cd5622d0782006e5a80d73883a/Formula/i/icarus-verilog.rb) backports exactly that change. The precise source, patch, formula and native bottle identities are bound in [Step C](macos.md#step-c-pinned-icarus-binary-installation-prepared-not-yet-executed).

| Challenge | Disposition |
| --- | --- |
| A patch violates read-only dependencies. | Use the official published binary, no modification to imported source; explicit scoped pin change, retain source/patch provenance and separate license. |
| Package manager silently selects different build or source. | Require exact release/revision/rebuild and native bottle SHA-256, verify downloaded bytes before install; disable updates/upgrades and stop on mismatch. Record actual native binaries and poured receipt. |
| A header change proves behavioral compatibility. | It does not. No runtime claim; unchanged native probe, independent replay, shared-core behavior, common contract/caller tests and all qualification obligations. |
| Mac bottle becomes a universal assumption or prematurely passes S0. | Only initial Darwin ARM64 selected; other hosts independently qualified. Original Go/Task receipt is partial prerequisite evidence; EDA/native performance/two-worker/S0 gate still unpassed. |

Affected source/tool selection reviewed; accepted correctness, schemas, ownership, interface and test scope unchanged. Source-level acceptance of this exact package, not acceptance of the installed binary. Documentation-only amendment; no implementation or project code.


## Revision 0.26: Yosys patch release and source staging

Scoped upstream source and packaging review starting main f57234995aa337a78e37a550c271952b315cf19f. The [upstream v0.59.1 release](https://github.com/YosysHQ/yosys/releases/tag/v0.59.1) documents same-day Pyosys and Liberty quoted-value memory-safety fixes. Tag resolves to 26b51148a80ea546481cf4f0516be97e4ba251cc. [Exact comparison](https://github.com/YosysHQ/yosys/compare/v0.59...v0.59.1) shows five commits and four changed files (CHANGELOG, Makefile version bookkeeping, Liberty parser, Pyosys generator), with no ABC/cxxopts gitlink or selected formal/synthesis frontend/export source changes. See [Step E](macos.md#step-e-pin-and-stage-yosysabc-sources-prepared-not-yet-executed) for identities, actual replay receipt, packaging alternatives and next commands.

| Challenge | Disposition |
| --- | --- |
| Why knowingly install the unpatched earlier release? | Choose exact same-day upstream patch release rather than local source modification. Liberty and Pyosys outside initial selected path; no semantic or safety claim based only on that fact. |
| Release tag or banner could mask different source or compiler behavior. | Resolve tag to full Git SHA; verify both exact submodule gitlinks, clean trees and later actual binary/build provenance. This Git Makefile version string is 0.59+0. Keep unchanged native search/export/replay tests. |
| A current or historical prebuilt package could be quicker. | Current Homebrew is different; historical bottle has old dependency closure and nightly suite has unbound commits. Select verified shallow source with separate build output, one-time build cost disclosed. No floating substitution. |
| A passing fixed-vector simulation proves native filter readiness. | Actual observed smoke only: two isolated original-language compilations, deterministic predetermined points, expected-file/sentinel match, one timeout status, limited direct timing/RSS and process snapshot. Full H/RP/EV checks, actual witness export, S0 exit and S1 still pending. |

Affected tool-pin/build premise reviewed; contract, legal/required behavior, schema, interface, ownership, all numbered exits and test designs unchanged. Source-level selection acceptance only; no native Yosys build or behavior yet. No implementation.


## Revision 0.32: combinational engine limitation and mode-specific search

Scoped review of actual S0 evidence starting main `944b9a0c08f8d13562033ed7712414532c366a2d`, [Step K](macos.md#step-k-sequential-original-replay-and-abc-witness-export-probe-prepared-not-yet-executed). SBY/Click installed, but the exact native ABC bmc3 rejects the combinational miter, SBY reports ERROR/no trace rc=16, ABC child rc=0. Direct composed Yosys SAT found a=1111 earlier with independently verified separate originals and no-model identical control. The D0 architecture already allowed the simpler direct SAT candidate. Resolve the failed combinational bmc3 premise in architecture/toolchain, not in the shared semantic policy. Sequential bmc3 remains unqualified, subject to T4, then S3.

| Challenge | Disposition |
| --- | --- |
| Force a dummy flop to make combinational BMC accept it. | Don't alter a supported combinational problem to accommodate the solver. Direct bounded SAT already established the tiny intended path; retain original semantics and core replay/publication gates. |
| ABC exits zero, so treat result as no bug or a successful search. | The explicit engine ERROR and absent trace require no conclusion, never a pass, proof, mismatch or candidate label. SBY rc=16 is the observed outer status. Preserve diagnostic and bounded cleanup. |
| A passing T2 trial qualifies the general SAT adapter. | Only the exact inspected toy, mapping and separate original confirmation were exercised. S2 L1–L4/AD/RP/RC and unchanged common tests remain required. |
| Sequential bmc3 support follows from installation or the comb rejection. | Neither proves successful sequential export. Test predeclared T4 with exact independent prefix and extra formal observation explicitly distinguished; any unknown witness, absent trace or unsupported behavior blocks that path. Don't promote bounded no-witness to equivalence. |
| Change of engine can move validity policy into an adapter or change external contracts. | No. Mode-specific capability/profile below thin seam, no format/API or required test change. Existing exact required-bit, legal prefix, independently replayed original and publication contract including all deadlines remains authoritative. |

No new project code, dependency patch, required tool, schema, supported original RTL semantics or S0–S6 gate; 61 requirements and 99 named test designs unchanged. Only native prerequisite/search-candidate selection and preflight evidence refined. S0 stays IN_PROGRESS; no S1. Authoring-only static command syntax check; no Step K execution yet.


## Revision 0.33: sequential witness and remaining native checks

Scoped review starting main `984facd5f4a3b199bc7465152fc76d4f1a29ec43`; [native Step K evidence and Step L preparation](macos.md#step-l-remaining-native-feasibility-and-prerequisite-checks-prepared-not-yet-executed). Pinned ABC bmc3 works on the inspected sequential network, with actual FAIL rc=2, AIG witness, map, converted Yosys witness and trace VCD. Independently observed original q values and zero controls agree with the mapped two-edge prefix. No general support claim.

| Challenge | Disposition |
| --- | --- |
| ABC's initial internal q bits are enough to make a mismatch. | Do not force them. The actual reset edge independently sets both originals' q=0; the next legal input d=1 establishes q=1 versus 0. Initial internal values are not stimuli. |
| Three formal frames mean three replay edges; all raw clk values are zero. | Named posedge metadata and phase state determine the two transition inputs and third observation. Replay the full two-edge prefix on the independently specified actual clock/sampling schedule, not raw clk levels or an extra edge. |
| The observed independent original Icarus run proves an automatic sequential adapter. | Only the exact matching expected prefix was run independently, before the raw result. Generic independently prepared sequential composition, full-width decoding, binding, legality, eligibility and actual replay/publication gates remain S3. |
| The limited direct timings demonstrate the filter's advantage. | They establish only toy-stage headroom; Step L adds a pre-bound narrow T2 fixed-stimulus differential baseline at four budgets and more semantic probes. Comparator unavailable pending separately qualified EQY; no proof credit, relative speed or training efficacy claim. |
| S0 is complete because both search candidates launch and find something. | Remaining source/context/mapping checks, prerequisites and FP-04 evidence/manifest review must be bound to the exits; no S1 yet. Step L is upstream-only, no project Go, tests or harness. Optional original compile reuse stays deferred. |

All 61 requirements, 99 named designs and 53 numbered exits retained; no new runtime dependency or product-design change. The new shell block is authoring-only until physical-host output arrives.


## Revision 0.34: S0 acceptance receipt

**Disposition: PASSED, native upstream feasibility only; FP-04 scoped CONTINUE to S1 on separate user authorization.** Date 2026-12-31; starting verified main `158b0ec13c12fef07a146b9366e3b7fe7dd0b1ba`. D0 r0.21 design receipt plus scoped r0.24/r0.26 tool-pin and r0.32 mode-specific search reviews retained. [Observed native receipt](../benchmarks/results/s0-2026-12-31-neo/README.md) binds individual S0-E1–E5; [tool lock](../tools/versions.lock) records exact observed native identities and source-level/metadata-only distinctions. Physical Mac Terminal output supplied by host operator and reviewed against pre-bound expected cases. No assistant claim to have run native code locally. No project implementation, imported-source edits, generated code, actual product tests, two-worker runtime or CI.

| Adversarial challenge | Disposition / repair |
| --- | --- |
| Treat T1 raw model or T4 raw FAIL as an automatically accepted product verdict. | T1 recorded raw only; T2 verified original replay; T4 original observed legal two-edge prefix independently matches actual named inputs, no forced state and third frame is observation. Generic binding/legality/replay/publication still S2/S3. |
| Use T5 identical values to ignore source indexing, or T6/T7 binary outputs to assume deterministic known semantics. | Preserve actual signed/upto metadata, exact width/bit order and source-index distinction. T6 hidden unknown, T7 actual output change on process order; unsupported under reviewed RP-05/06. T8 separate same-named source contexts independently observed, not general staging/sandbox qualification. |
| Misread zero status on optional ABC help as proof it works; infer a win against EQY. | Unknown-command diagnostic despite exit 0; report unavailable only in selected invocation. EQY absent, no comparison claim. T2 fixed baseline completes at 0.03 s and misses actual a=15 but not all differential simulation or LEC alternatives. Preserve EV-05/08 and RC-13 fresh compile decision. |
| Equate old Python SQLite diagnostic with actual Go-linked driver's engine, or disposable Go module graph with qualified build/API. | Lock distinguishes source-derived bundled 3.50.4 and observed Python 3.51.0. Full actual metadata graph and source licenses recorded (Task externally installed; no redistribution audit claimed). Effective app build/minima/security/SQLite/version/dialect/cgo tests remain S1. Standalone Go/Task executable SHA and exact Terminal shell version not captured; archive verification, native Task build metadata and actual command execution bind prerequisite scope, recheck when S1 binds effective developer/worker artifacts. |
| Treat direct `time -l` and zero swaps as whole-host capacity or timeout as process containment. | Only direct-command values and post-run matching process snapshots recorded; no aggregate memory/pressure or worker-death proof. 934.23 s serial setup is separate from runtime. Actual two-worker overlap, resource/cleanup/deadline/SQL publication and full comparison remain gated. |
| Style and repeatability of owned S0 commands. | Reviewed exact Step L source: fresh isolated directory and environment, explicit pinned paths/hash gates, serial bounded commands, fixed trusted fixtures/expected comparisons, no blind reruns or unowned source edits. Static bash/zsh syntax passed on authoring host, actual Step L reached final snapshot. Some diagnostic text inspected rather than automated (T5, T7, optional help); distinguish human review from product test. Historical prepared blocks retain names/anchors; current status and recorded receipt prevent accidental repeat. README corrected stale phase and selections. No imported style review, no project harness introduced. |
| Pass S0 by source inspection or modify the acceptance checklist to make these probes fit. | All five inherited S0 exits individually bound in evidence, no required path blocked at the tiny upstream scope, explicit limits and deferred tests; exact D0 behavior, 61 requirements, 99 test designs and 53 exits unchanged. No S1 authority inferred; stop/report. |

Preliminary economic CONTINUE: concrete rare combinational witness independently reproved where fixed weak testbench missed, usable sequential prefix, inexpensive measured toy stages and enough nominal budget reserve to justify S1 foundations. Actual S2 two-worker cost and eligibility/yield must support separate proceed/review/stop before S3. No accepted-confirmation speed or scientific advantage claim; missing EQY arm restricts it. This review is same-maintainer adversarial review, not independent human sign-off or native runtime test.

## Revision 0.35: sim4 preimplementation and EQY comparator

**Planning/source review only**, 2026-12-31, starting verified main `3f30929b133f57892ba39e695fc6b14fb0c95320`. D0/actual S0 receipts and observed lock unchanged. User requests preimplementation native qualification of a separate ABC `&sim4` candidate. Exact primary source at `f53b0162cdf382f6e504949431fb3a4b3503427e` read: command registration/options, implementation, module.make, writer, build and copyright. No native candidate built, executed, installed or independently replayed yet. Readiness still pending.

| Adversarial objection | Disposition |
| --- | --- |
| Is this a new blocker or another optional S4 experiment disguised as progress? | S1 entry explicitly held until bounded S0 supplement passes native feasibility or user accepts the reviewed negative disposition. No automatic proceed or mandatory runtime profile; retain all existing gates and report before S1. |
| Could the new ABC silently invalidate baseline measurements, or require a giant toolchain upgrade? | Independent pinned source/build/prefix, explicit executable paths and before/after baseline identity plus T2/T4 controls. No in-place source/executable replacement; isolated serial bounded build and stop on pressure/failure. Preserve original S0 facts. |
| Does a registered command or internally replayed AIG trace certify a legal RTL witness? | No. Candidate source refuses unsupported constraints/nonplain and init representations. Require exact primary input mapping, legal full reset/data prefix, known original observations independently replayed and matching/unsupported/timeout controls; no forced state/constraint dropping, stale traces or CEX minimization guesses. Frame CEX writer depends on current ordinary network; verify export/mapping rather than assume command composition. |
| Might a toy positive result predetermine the public backend or relax the two-worker resource target? | Predeclared bounded toy trials measure cost/headroom, not comparative advantage; no default until actual component L1–L4 and S3/S4 integration/benefit evidence; two real workers on Neo remain mandatory. No extra production framework; common contracts unchanged. |
| Does postponing EQY avoid a consequential tough baseline? | Move its separate compatible plugin-enabled Yosys/EQY install and comparator qualification to S4 before S5 freeze; preserve S2 actual matched differential evidence and FP-04. No unsupported relative LEC claim. If comparator unavailable, disclose. No EQY runtime dependency. |
| Is this plan executable or a record of results already obtained? | Step M is a planning outline; later separately authorized native work must have self-contained reviewed commands and actual observations/lock/receipt. Only source registration and restrictions are established in this revision. Review our owned documents and future command inputs, not upstream style. |

No change to public semantics, JSON Schemas, normative contract tests, 61 requirements, 99 named test designs, 53 numbered exits or observed tool lock; added bounded supplementary testing using EV-08/RP controls, before S1. No source modifications or code/runtime qualification. Same-maintainer review, not independent sign-off.

## Revision 0.36: sim4 independent rehearsal

**Positive independent upstream-only rehearsal; native supplement PENDING.** Starting main `dc2555cb291885930912dbbf7ac9269ed0ea08ed`. [Actual evidence](../benchmarks/results/s0-sim4-2026-12-31-linux/README.md), [separate observed identity](../tools/versions.lock), [prepared native M1](macos.md#step-m1-bounded-native-standalone-abc-build-prepared-not-executed). No Mac execution, user-specific absolute paths, project implementation or changes to baseline installation. Same-maintainer adversarial review.

| Challenge | Disposition |
| --- | --- |
| Synthetic oracle or converter output could be mistaken for ABC export. | Actual standalone binary built cleanly; real raw complete traces with strict dimensions, bit values, terminator, map, exact named reset/data and independent fresh original simulations. Synthetic converter sanity explicitly separated. No missing or guessed input bits, forced state or extra clock edge. |
| Constraint stripping could manufacture a false mismatch; exit status is insufficient. | Initial legacy preparer constraint export failed; separately inspected supported formal fixture retains real constraint c=1. Use direct GIA load for the negative, actual explicit refusal with rc=0 and absent trace. Positive path limited to zero-initialized plain unconstrained mapped AIG. Matching and rare pure no-witness are both undecided; never proof or rejection. |
| Two seeds and toy results establish performance superiority or an automatic backend choice. | No. Ordinary bmc3 on the same new engine found the same rare trace; fixed legal simulation miss is deliberately weak. Single tiny trials, direct timings, separate prep/conversion/replay and no full publication costs; conversion startup is material. Preserve EV-05/08 matched budgets and eventual L1–L4, S3/S4 readiness/benefit. |
| Linux build and actual witness success certify the Neo or portable adapter. | No. x86-64 GCC build at -O1, three jobs; older Yosys 0.52 and Icarus 12, exact pinned converter source only. No native memory/pressure/cleanup, installed tool identity, or baseline T2/T4 rerun yet. M1 uses serial native separate build and checks existing pins/hashes before and after; M2 only after binary receipt. Never repoint baseline. |
| Add sim4-specific special cases to the core or another wrapper/harness. | No. Same thin capability/profile/search and witness contracts express effort, raw evidence, unsupported and no-conclusion outcomes; existing shared core owns legal complete original replay and publication policy. No production code/harness, schema, semantics or interface amendment justified by this rehearsal. No EQY installation; comparative-only S4. |
| Style/restart risk in native handoff. | M1 single self-contained fresh bash block, exact private prefix, source-before/after checks, explicit external timeout and separate logs, no global upgrades or imported edits, static Bash syntax check only. Physical operator observes pressure and can interrupt; direct resource measurements and snapshots are not hard aggregate containment. M2 binds actual artifact identity; stop rather than blind retry. |

No change to 61 requirements, 99 named test designs, 53 numbered exits, accepted original D0/S0 or common contract tests; pre-S1 hold unchanged until native disposition and separately authorized S1.

## Revision 0.37: native sim4 M1 and M2 handoff

Starting main `587dfdd1b5eff67bd8c84ecb545db4e9661a76ba`. Actual operator-supplied M1 receipt reviewed against exact prepared prior recipe: private native arm64 ABC build and real help succeeded, preserved six baseline hashes and clean source checks, 295.95s serial build, no reported swaps. The new private executable identity is bound in the observed lock; no witness qualification claimed. M2 prepared and self-reviewed; portable substantive subset through T2 SAT rerun successfully with Linux rehearsal tools, Bash syntax checked, native T4 copied from prior successful Step K with named prefix and clock checks. No physical M2 receipt yet.

| Adversarial challenge | Disposition |
| --- | --- |
| Tool help or zero exit can masquerade as a valid counterexample. | Exact binary hash bound; actual SAT status and new nonempty complete trace, independent map and converter comparison, actual separate original replay with exact observations. Undecided or refusal must not create an artifact. |
| A favorable constrained AIG, unknown latch state, guessed PI or wrong frame can manufacture a hit. | Exact binary/ASCII header shape and zero latch init, map bijection and clock metadata, raw full bit rows and end marker, independently reconstructed named complete prefix, replay only actual first three legal edges; constrained control retains real B/C counts and must refuse. |
| Replacing baseline or silently changing tools undermines comparison. | Hashes and clean source checks before/after; standalone explicit path; repeat prior T2 and T4 with original selected paths after experimental profiles. No EQY or global settings. |
| A long handoff becomes a hidden project implementation or fragile shell state. | Single fresh Bash heredoc, tiny inspected RTL and fixture-specific Python checks only; separate private dirs and explicit external cutoff, source hashes, no installs, no imported edits, stop on mismatch. Timings and process snapshots not aggregate enforcement; no reuse of temporary paths or prior session variables. |

Retained D0, original S0, existing normative contracts and all 61 requirements, 99 named tests and 53 numbered exits. S1 held pending actual native M2 disposition and separately authorized execution.

## Revision 0.38: native sim4 supplement acceptance

**PASS at native tiny-upstream scope.** Starting main `a79d8c50bf6540e2c614033ef398cd9405fd5b15`. Physical operator's actual M2 terminal receipt reviewed against the retained exact command block and all five supplement acceptance criteria: exact private candidate/source/CLI and preserved baseline; bounded native build and resource observations; actual supported legal easy and rare complete witnesses with independently checked mapping and original replay; actual fixed controls, undecided/constraint negatives, baseline SAT/SBY bmc3 and tiny direct-stage costs; synchronized receipt and lock. [Actual native evidence](../benchmarks/results/s0-sim4-2026-12-31-neo/README.md). Same-maintainer review of operator transcript, not independent physical re-execution or formal certification.

| Adversarial challenge | Disposition |
| --- | --- |
| Witness map assumed portable by matching raw vectors? | No. Native rare PI ordering differs from Linux. Named input bijection, initialized plain AIG, full raw bit rows and converter agreement checked; reconstructed four actual raw trace hashes match transcript. Legal original three-edge prefix independently replayed; fourth frame is observation only. Existing common mapping/provenance and replay contracts cover this finding. |
| Claiming all mismatches found because combined mode got two seeds? | No. Pure rare and matching returned UNDECIDED and no artifact; actual constraint retained and refused (rc=0). No proof, no adapter support for constraints or unqualified state. Two combined seeds yielded the same rare vector, not two distinct bugs. |
| New candidate regressed original baseline? | All seven exact executable identities and clean source checks before/after, original T2 SAT positive/no-model control, T4 SBY FAIL/real export with prior hashes matching and independent original observation. Keep separate installations and baseline profiles. |
| Apparent sub-ms engine speed proves useful throughput or two-worker fit? | No. Single tiny samples and direct RSS; conversion/inspection startup is material, ordinary bmc3 found the same rare witness. No total eligible publication/queue/DB time, aggregate pressure or held-out comparison; S1–S5 existing gates remain. |
| Need to change shared core or select sim4 now? | No. Existing semantic/trace/lifecycle/failure/provenance capability contract, core legality/full independent replay and unchanged contract tests suffice; pin new tool/config separately, qualify actual adapter before use. Defer tool-specific profile/default/benefit decision to S4/S5; EQY only comparator. |

All 61 requirements, 99 named test designs, 53 numbered exits, normative schemas and accepted D0/original S0 preserved. Positive supplement pre-S1 entry blocker resolved. S1 awaits separate user authorization, no implementation executed or extra immediate Mac work.

## Revision 0.39: Python-free runtime and direct sequential path

**Reviewed design amendment, no new empirical PASS.** Starting verified main `40ca9cc99281b4820f4927f23e29e670347f5da0`. Retain accepted D0, actual original S0 and native M1/M2 evidence at their original scope. The new mandatory pre-S1 supplement is NOT_RUN; S1 no longer eligible until an accepted disposition and separate execution authorization. Strengthen existing R43/R58 rather than change wire values, outcomes, correctness policy, or public APIs. The accepted prior version remains in Git.

| Adversarial design challenge | Revised disposition |
| --- | --- |
| Does M2 direct bmc3 mean SBY can already be removed from the entire sequential route? | No. Native M2 ordinary bmc3 was on a plain initialized AIG; T4 used SBY and the Python converter for constrained reset/prefix processing. PY-01/02 require actual exact native direct lowering/export of that supported class, without pre-generated SBY models. Inspect relevant SBY source/generated passes rather than assume a command substitution. Preserve and verify constraint gating, initialization and observation frame vs real clocks; an unavailable faithful path blocks S1 pending reviewed alternative. |
| Is this just porting SBY or the full Python witness package into Go? | No. Reuse existing native commands and the Go runner, support only the narrow export and map variants actually needed. Preserve exact identity, reject incomplete/unknown/ambiguous formats and use existing normalized domain interface. Independent original-RTL replay and core policy remain unchanged; no new public interface or solver. If necessary maintenance is disproportionate, ask user before accepting an explicit exception, with documented cost and reconsider trigger. |
| Could both converters agree on a wrong mapping or the engine discard assumptions? | Yes. PY-02/03 use independent known legal prefix/observations, nontrivial constraint positive and illegal-only negative controls, named bit/cycle verification, malformed/stale/unsupported inputs and original separate replays. The upstream converter is a differential oracle, not an independent semantic verdict. No forced state, dropped constraints, silently inferred bits or compare-only equivalence result. |
| Could Python remain a hidden runtime dependency through an executable, script, doctor or failure fallback? | PY-04 requires default dependency inventory, clean declared runtime environment and observed actual invocation closure, including absolute paths and delegated children. Separate optional development, comparison and private dependency graphs. Do not remove system Python or break existing SBY. Actual real default operations and clean release must pass; missing evidence withholds the claim. No silent fallback. |
| Is the conversion cost measured enough to justify a rewrite or performance claim? | No. Small stage observations motivate investigating a narrow direct/native route, not assuming startup cost or speedup. Record comparable stage times, bounded native lifecycle/resource observations, oracle conversion separate from raw search and manual inspection. Later actual Go decoder cost and two-worker measurement remain required. |
| Does another preflight bypass the D0 review or S1 implementation boundary? | No. This is upstream-only direct commands and tiny trusted fixtures, no project executable code until separately authorized S1. No new native installation, no mandatory new standalone engine, no change to the two-worker 8 GB constraint or EQY timing; preserve all prior receipts. PY-01/02 gate S1; PY-03/04 actual code and clean runtime gates remain later. |

Same-maintainer adversarial document review, not independent agent or implementation review. Checked exact retained sets: 61 requirements (R43/R58 strengthened), 99 prior named tests plus PY-01–04 (103), all 53 numbered exits. Contract, normative schema/examples, tool lock and three original S0/sim4 evidence files unchanged byte-for-byte. No claim that a Go decoder, direct T4 path, Python-free execution, clean installation, native product, or performance has passed. Read the [current plan](plan.md#current-authority-and-state) for execution authority; record source findings and actual results in a later scoped receipt before advancing.

**Reviewed amendment file identities** (Git blob SHA-1; this review and resulting commit bound by Git):

- `AGENTS.md`: `fe3ce0979a3297987de4852f7c7628dd40c737e8`
- `README.md`: `648d69c7d28292fa6cef02383cf3c8344cd098ab`
- `docs/architecture.md`: `51532a5ec3c278be5bef5208360409910dd0f485`
- `docs/go-packages.md`: `9cd4b50c1c5637f9f4d7224328958b1261079719`
- `docs/interfaces.md`: `1c5c38191b3c3a959abbad3c117cc81eb0baac48`
- `docs/macos.md`: `8a7b9987ac5ada720e066d37a36de5925c837650`
- `docs/plan.md`: `fc4abb5bd5355850df00c0297d2e0dccc3c0329e`
- `docs/spec.md`: `c3c60024b7eff3f3d76dcbc56d1d4854806af5fb`
- `docs/testing.md`: `a6e9136a1e7b2b61c7ef1d6e23ef9ac6c25ccbcc`
- `docs/toolchain.md`: `0b8e3bda7bb5413a99c9f98bb8bad1bd3f1b7bec`

## Revision 0.40: efficiency by design

**Reviewed design amendment, all new empirical checks NOT_RUN.** Starting verified main `13c603a57679764df8ed0e92267506afbf258a2e`. Seven reasoning-based design opportunities incorporated into existing architecture, plan, test/owned-style gates and receiving components. Retain D0 and actual original S0/M1/M2 evidence, r0.39 Python-free/direct supplemental prerequisite, actual initial 8 GB target and two workers. No implementation, profiling, dependency change, new persistent service, new engine, or new public API. R39 and relevant existing traces strengthened; EF-01–07 additive; public statuses, wire/schema, shared-core policy and rejection authority unchanged. Contract clarification permits atomic evidence+intent, not a weaker ACK or recovery requirement.

| Adversarial challenge | Disposition in the design |
| --- | --- |
| Deeper checkpoint repeats work less often but loses legality, port/state map, shared-input relationships, or combined optimization? | Only candidate-independent passes with exact baked dependency/format keys, independent fresh/read-back comb/reachable semantics and actual both-worker loads. Probe within existing direct supplement; retain the observed shallower checkpoint on negative or disproportionate outcome. No shared mutable netlist, hidden loss of constraints or mandatory extra representation. |
| Fewer native process launches could compromise separate compilation namespace or cleanup / stage timing? | Start with independent candidate compilation context and explicit namespaces, group safe same-work stages only in a private bounded invocation, keep independent original replay invocations, same identities/timeout/refusal rules. Separate native ABC child where necessary. Record launches/intermediates and unknown split timings, use existing runner; do not share persistent native process state. |
| Reusing compiled originals might reuse stale state, wrong schedule or self-reported stimulus? | RC-13 prior negative/deferred remains historical. Reconsider only the stimulus-data interface hypothesis; exact compile-time context, fresh simulator invocation/state on every actual replay, verified legal prefix/observer completion, differentiate from prepared-model cache and bank. No memoized outputs or cached validated verdict; fresh compile fallback. |
| One SQLite commit erases the evidence-only crash history or weakens pre-output intent/ACK? | Both distinct logical records and FK/identity are created in one atomic durable transaction only after verified files, with actual ACK covering both and live eligibility before any handoff. Kill/rollback between inserts produces neither new row; old/evidence-only history remains a required recovery test and no commit timestamp proves ACK. Combined committed/lost ACK, late ACK, pending possible output, partial/complete handoff and caller uncertainty preserve exactly the prior conservative outcomes. Retain the explicit two-commit path if a scoped design constraint requires it; bind one mechanism and actual barrier mapping before S1 code, do not implement both solely to compare. Existing normative DB-05/DL-05 expected outcomes remain; EF-04 adds atomic physical-boundary cases and preserved seeded evidence-only history, not a weakened same-contract test. FULL durability and required files/ACK remain. |
| Batching, direct reads and memoized validation could hide lost telemetry, stale identity or a TOCTOU race? | Only non-gating routine records may be grouped; required records/offer dispositions/cache lifetime and terminal facts obey existing transition rules. Unknown/lost telemetry is incomplete and restricts claims. Direct reads only under verified immutable lease/tool semantics, otherwise streaming copy+hash and required read-back; once-per-owned-identity reuse never substitutes for actual boundary/source/integrity checks. |
| Bank-first becomes an unconditional tax or bypass for an old witness? | No-bank default until scoped qualified evidence warrants change. Bounded legal current prefix replay with unchanged authority/DB/caller gate, count actual observations once only when already complete and bound to current attempt. Miss/failed precheck uses same remaining budget with safe cleanup or no conclusion. WB/AR/EV frozen exposure/denominator and survivor overhead measured independently of cache warmth; no hidden training data or new learning system. |
| Fast monitoring silently misses descendants or weakens limits? | Prefer qualified native observation over repeated process launch, keep coverage/lifecycle/identity/unknown-essential-telemetry stop, 100ms starting policy, independent caller cleanup and advisory monitor limit. Actual GP-05, DL-06/07 and EF-07 on native target before connection; bounded alternative or stop if unsupported, no hard aggregate claim. |
| Is this a new parallel plan or premature optimization project? | No: EF work is woven through existing direct supplement and S1–S6 ordered workflows/exits; default simple mechanism decisions before code, concrete owned-code/style review and receiving tests, S5 actual full costs and evidence-dependent choices. Optional EF negative findings retain the narrower safe baseline and are not new blockers for required direct-path correctness. No claimed speedup or forced A/B implementation solely for profiling. |

Same-maintainer adversarial document review, not an independent agent or implementation review. Checked exact ID sets: all 61 requirements, 103 preceding named test designs and 53 original numbered exits remain; EF-01–07 adds seven designs (110). Schemas, examples, observed tool lock and original native/rehearsal receipts unchanged byte-for-byte; contract only clarifies allowable physical transaction mapping and retains the required logical guarantee. No new technical feasibility result or Mac action. See current plan for authoritative next action and unchanged S1 hold.

**Reviewed amendment file identities** (Git blob SHA-1; receipt and resulting commit bound by Git):

- `AGENTS.md`: `a0c3891542bc9b3bf3dacd690cd4ae8120fcf578`
- `CONTRIBUTING.md`: `984eef34daa4394a0219adb9509c70af8e0ae708`
- `README.md`: `76269ffb5c31c69c47ee3f22dfd07032f51cd4e2`
- `docs/architecture.md`: `90d7fa5e156927a778ed351552c0664f81533bd3`
- `docs/contract.md`: `45945c8ad7d647a8e10070e390affa2a5f1db9db`
- `docs/design-principles.md`: `8a830a1fd6127c9e156a280a12c833e13c57129e`
- `docs/plan.md`: `19ed2756cf615c8d40ba257c3091fb4a8085e570`
- `docs/reference-cache.md`: `8a57ff2fc6cd0ca7476cbfd55be6e65f13a7de62`
- `docs/spec.md`: `b2be3695041ab2f8149897dd2668ebe6ab1951ad`
- `docs/storage.md`: `f3df73eace1e08823b916d7b881af52d11934012`
- `docs/testing.md`: `808a7b343292cab0c6e5a0f0593738e457ce3794`

## Revision 0.41: direct sequential rehearsal

Starting verified main `456317069805b1eecbcb92afa7788bc1873ac8e5`. Reviewed [actual source, commands, raw maps/traces, independent replay, resource scope and native block](direct-sequential.md).

- Wrong initial-state interpretation: fold adds one latch; init-only positions are not original inputs and the raw clock bit is not the clock edge. Use only complete qualified named prefixes after independent original-reset eligibility.
- Dropped assumptions: real illegal-only constraint excludes the prior legal witness; preserve fold semantics and pre/post counts; do not infer native behavior from older Yosys. Matching and short-depth no-witness never prove equivalence.
- Dependency and scope: separate Python oracle follows direct compiled commands; ptrace unavailable, actual full runtime dependency qualification still required. Native wrapper and oracle not run; one block explicitly stops on format/behavior drift rather than claiming success. No broader async/multi-clock/auxiliary semantics or product decoder.
- Efficiency: keep narrow checkpoint, fuse private commands with proven independent context, re-use compiled originals only under receiving RC-13 qualification; no speculative cache or unmeasured speedup. No changed public contract, requirement, schema, tool pin or earlier test expectation.

Disposition: **CONTINUE to native Step N only**. S1 blocked until reviewed native disposition and separate authority. FP-04 is not a product-fit conclusion.

## Revision 0.42: stopped native Step N and revised fixture checks

Starting verified main `a574611332cfe6c0e9574697b7194f0b10c88b19` (r0.41, PR #40). User authorized documentation correction and adversarial review only, with report before further native execution. The [partial native receipt](direct-sequential.md#native-step-n-r041-partial-receipt-2026-12-31-pacific) is grounded in the returned terminal receipt, retained native artifacts and inspection of the exact old guard. It is a partial upstream observation, not a qualification pass. Native Step N performed pinned identity/preflight, five preparations and the legal direct ABC search (frame 2), then stopped on the first position-specific map check. Actual native clk/rst/d indices differ from the older Linux rehearsal; the named stimulus agrees, but legal independent original replay and all following controls/oracles/final checks are absent.

Separate read-only adversarial correctness, qualification-state and maintainability reviews examined r0.41, the actual receipt, pinned Yosys AIGER/ABC source and the revised draft. Findings, repairs and dispositions:

| Finding | Repair/disposition |
| --- | --- |
| Blocking: raw legal and rare checks assumed source port order, even contiguous bus-bit positions; arbitrary reordered maps could falsely stop or be misinterpreted. | Derive ordinary indices by exact AIM name and offset; validate completeness, index range, uniqueness, and all named bits against the exact pinned YWA input/clock/init sections and counts. Init-only entries remain disjoint from original stimulus. Numeric/format/auxiliary drift stops; no assumed port or vector ordering. Independently reviewed against actual native legal and the earlier Linux/rare mappings. |
| Blocking: the old replay commands used expected fixed values, not explicitly the actual validated witness. | Decode all complete binary raw rows with the actual map; check initial folded-latch width, exact rows/terminator, zero clock and named fixture signatures. Use mapped first two/three driven steps for independent original-RTL replay; retain independently fixed d=0 and matching controls. Extra observation frame is never a clock edge. Retain narrow exact zero observation signature, including rare unconstrained final inputs: an otherwise potentially legal alternate signature stops for review rather than becoming invalid or accepted. |
| Blocking: a different shallow export does not establish a depth-only control. Unbounded dimension substrings and unspecified completed no-witness depth could mask incomplete or inconsistent search. | Reuse/cmp the exact legal AIG, AIM and YWA for shallow; change only depth. Check exact native AIG header shape, input/bad/constraint counts, full ABC pre/post counts, effective frame limit, exact assertion frame and exact completed negative depth; no witness file for all negative controls. Distinguish negative results from proof. Pinned ABC source reviewed for diagnostic formats and completed-loop frame count. |
| Blocking: AIM output and duplicate YWA property-map records were initially unchecked; simple clock-prefix grep could mistake clk2 for clk. | Require expected rare sole output and no formal output records, reject duplicate and wrong property counts; recognize non-stimulus internal latch and inverted-latch records. Unsupported fixture requires two distinct exact RTLIL clock connections before refusal; no formal lowering/trace. |
| Blocking: previous guard returned silently; incomplete converter comparison and weak custody of source fixtures. | Explicit error diagnostic identifies failing command/status and retained probe. Full positive named oracle step checks, including rare observation and complete SBY T4 clock/reset/data, remain separate from direct replay. Hash all original fixture inputs and recheck at end; preserve reference and compiled-original integrity and exact control source. No claim of hard isolation or general parser validation. |
| Maintainability/scope: narrow fixture guard versus production JSON/ABC decoder; stale NOT_RUN/current-status records. | Keep the map checks confined to the exact two inspected fixtures/pinned formatting, not a reusable project decoder or general JSON validator. No dependency or supervisor added; upstream converter still parses each positive map separately. Record review hold, retain old Linux rehearsal as predecessor evidence, update plan/current-status links and preserve historic prior gates and tool pins. |

Final targeted static recheck found no remaining blocking document-review issue; the one wording refinement distinguishes the two positive-witness maps from negative trials with no converter input. The outer heredoc and inner Bash body passed syntax-only `bash -n` inspection. The revised embedded AWK logic has not been executed, and neither the revised native block nor any new EDA qualification, CI, runtime test or workload was run in this amendment. Do not treat source inspection or syntax parsing as native evidence.

**Disposition: REVIEW/HOLD.** PY-01/02 remain incomplete; PY-03/04 are later real Go/runtime work. No altered public comparison contract, schema, requirements, numbered exits, test-design semantics, storage/core/runtime/CI/cache design, tool pins or original accepted S0/M1/M2 facts. No repeat installation, project code, native retry or S1 without the respective explicit authority. The next action is reporting this correction, then awaiting renewed native Step N authority. Refer to the [current plan](plan.md#current-authority-and-state) for authoritative state.

**Reviewed document identities** (Git blob SHA-1 for proposed r0.42 bytes; final review record and its base/resulting commit bind the state):

- `README.md`: `7ecb2582606f9ef858b8b8800eec4b34e6e7f5e2`
- `docs/plan.md`: `a31cdd7363960aa5d31f4d2a33aea8c104e560e8`
- `docs/direct-sequential.md`: `caae4f15e92f593fb080af7d108f7bffcbc54bed`
- `docs/testing.md`: `94bfa5340a0e65fce2265886d0a54f23034453b5`
- `docs/toolchain.md`: `e659ae2a717d9b37ea873d3c9e2717bdcc63a0f6`
- `docs/macos.md`: `1d410eb523d0fe94bcd7db23090719037d6f27ae`

## Revision 0.43: completed native Step N and negative-only supplement

Starting verified main `6ef7a2113422a5223b4b7fb9fb00ed1d66320354` (r0.42, PR #41). Actual revised Step N was executed on the physical Neo after user authorization and the saved Terminal receipt was reviewed before S1. The user subsequently authorized preparing a small, negative-only supplement, not executing it. [Completed native r0.42 receipt](direct-sequential.md#native-step-n-r042-completed-receipt-2027-01-01-pacific); the r0.41 stopped attempt and r0.42 command block remain historical evidence. The local full r0.42 terminal receipt SHA-256 is `55c363d576f6bb5cc9430426cd19e1795996f3ccdf78921e8250083fff1463e7`; use the source-safe summarized observations and artifact identities, not publication of private machine paths.

| Finding from the returned receipt and gate review | Disposition |
| --- | --- |
| The prior map-order stop is resolved: the exact revised native procedure completed, including positive mapped traces, independent separate-original Icarus replay and comparison-only oracles. | PY-01 PASS at the tested upstream source/command and fixture scope. Legal constrained frame 2 and initialized rare frame 3 actual mismatch; all expected replay values matched. No claim of an unwritten decoder, default runtime dependency closure or other fixture support. |
| The illegal-only control excluded the tempting mismatch with an additional ordinary supported assumption; matching and exact shallow controls completed the declared bounds without traces. | Correct negative results at that scope, neither general proof nor a test of unsupported constraint/formal forms. The earlier two-clock unsupported fixture was refused before formal lowering/search. No repeat of these accepted controls. |
| The initialized rare path and init-only legal map validation are positive/support checks. Valid map order differing from the older rehearsal caused the r0.41 false stop, not actual ambiguity. | Missing unsupported initialization, unsupported formal/constraint semantics and ambiguous map refusal tests are distinct PY-02 requirements. PY-02 HOLD; retain criteria unchanged, not an exception or acceptance by inference. |
| Bounded native stage times and reported maximum RSS were small at these tiny fixture sizes. The finishing receipt and hash checks completed; matching-process cleanup check found no remaining process. | Sufficient to continue a small, separately authorized negative-only probe, not a product fit, end-to-end overhead, containment, speedup or two-worker resource claim. No aggregate/process-tree RSS or general Python-free result. FP-04 conditional CONTINUE to N2 only, not S1. |
| A negative-case script might confuse unsupported input with ordinary no-witness, a crash, failed preparation or a malformed artifact. | The [prepared Step N2](direct-sequential.md#step-n2-negative-only-native-qualification-supplement-prepared-not-executed) must demonstrate the specified prohibited premise in an independently inspected tiny fixture/artifact, require the precise refusal before lowering/export/search or decode/replay as applicable, and preserve no-verdict outcomes. Do not count a generic nonzero exit, an arbitrary invalid input, an expected marker printed without checking the premise, or a supported artifact as qualification. Bind fresh inputs, retained source-safe hashes, bounded execution/cleanup and separate refusal result in the future receipt. |

Review scope: the r0.42 observations above are empirical native receipt review. N2 is document preparation and review only, not executed evidence. It does not modify or broaden the supported subset, implement a Go decoder or qualify arbitrary init/formal/map cases. Do not relax the exact PY-02 requirement into a check of ordinary constrained/no-witness behavior. Preserve all 61 requirements, 110 named designs, 53 numbered exits, existing contract/schema, native pins and earlier accepted S0/M1/M2 and reviewed design facts. PY-03/04 remain NOT_RUN. No further native execution, CI, project implementation or S1 authorized.

**Disposition: PY-01 scoped PASS; PY-02 HOLD. FP-04 conditional CONTINUE to negative-only N2 after renewed native authority, not S1.** Report the prepared supplement and review, then stop. Accept or revise the eventual complete N2 receipt before asking for separate S1 authority; any reviewed exception requires explicit user approval. Refer to the [current plan](plan.md#current-authority-and-state) for authoritative state.

**Static adversarial review of N2:** two separate reviews inspected the proposed RTLIL and map refusal guards against the pinned tool representation and retained actual maps, without running either. Semantic inspection now requires the same nonconstant enable for actual output-equality assumption and assertion, six assumptions and one assertion, and both original instances' clock/data/reset bindings. The returned receipt still needs explicit review of the enable's observation-phase connectivity. Map corruption uses counted literal edits of copied hash-bound data, exact original AIG and exact extracted r0.42 guard definitions. A separate Bash process with errexit enabled rejects each with status 1, exact intended diagnostic, empty stdout and empty positions; this avoids Bash's conditional suppression of errexit within a function. Check source-status/header command success independently rather than only their output. The additional missing-property-map control is custody, not a substitute for an unsupported semantic constraint. The 60-second budget is for the serial bounded external stages; shell preflight and bookkeeping are not hard contained. Stop on a different formatting/alias or diagnostic and review rather than bypass the check. No broad parser/eligibility claim. Syntax-only checks on the saved block and its inner body; native inspections and guard refusals remain NOT_RUN.
