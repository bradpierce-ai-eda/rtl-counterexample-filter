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
