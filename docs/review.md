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
