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
