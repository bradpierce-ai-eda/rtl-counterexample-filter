What behavior or planning question does this change resolve?

Scope: documentation/planning only, bug fix, behavior change, architecture change, or refactor?

Affected requirement IDs and reviewed spec/contract/architecture versions (for implementation, link the PASSED D0 receipt; for a design amendment, link its review before coding):

What contract fields, supported cases, interfaces, witness/cache identities, or downstream claims change? What evidence becomes stale?

Documentation/code/test synchronization: list affected spec, contract, architecture, user/developer docs, code and named tests; explain any justified non-impact. Update the spec's traceability section when it exists.

Component reuse: identify consequential established-component choices or custom replacements and their fit/total-cost rationale under the architectural principles.

Make/Task workflow impact: preserve `make <target>` as the front door, a bootstrap/forwarding-only Makefile and recipe ownership in `Taskfile.yml`. Identify exact Task/tool pins, paths/version/bootstrap, goals/arguments/defaults/collisions, failure/cancellation and combined Make/Task concurrency changes, with qualification evidence or justified non-impact. No duplicate CI/Make recipes, latest install, weakened tests, imported-source formatting or manual generated fixes. Developer automation stays outside runtime correctness policy.

Go package impact: identify module/tool pins, minimum Go/cgo/compiler/platform/license/role changes, generated SQL/query inputs and outputs, and applicable GP-* real-package checks, or justify non-impact. Confirm generated/library types stay below the thin interfaces, core correctness policy is preserved, and required generation is reproducible without making normal binary users install development tools.

Boundary impact: identify affected consumer-defined interfaces, capability/version/configuration contracts and applicable AD-* tests (including real dependencies), or justify non-impact. Confirm correctness/publication policy stays in the shared core, engine/driver/OS details stay below their boundaries, and required semantics are never silently weakened.

Retargetability/platform impact: identify core dependency neutrality, affected platform adapters/composition and target/capability/build/qualification scope, or justify non-impact. Keep the A18 Pro 8 GB Mac as the initial qualification target; no new platform support claim without actual native evidence. Same-contract ports retain normative shared suites/domain fixtures/expectations/applicability/callers unchanged; show mechanical setup changes separately. Check process cleanup, metric units, file/SQLite guarantees, native tools and cache compatibility; review semantic changes before implementation and do not weaken required guarantees.

Storage impact: identify schema/driver/library/migration changes, transaction/artifact/delivery boundaries, compatibility/recovery/backup implications and relevant DB-* tests, or explain why storage is unaffected. SQLite is preferred; an alternative needs the reviewed cost/fit rationale.

Prepared-reference impact: identify checkpoint/key/dependency/format/mapping or baked-semantic changes, both-worker shared-build/private-load behavior, invalidation/corruption/recovery/retention and applicable RC-* qualification, or justify non-impact. Keep full current comparison/result identity and original-RTL replay intact. Explain cache/fresh fallback versus required persistence failures, and separate physical shared-build cost from each job's waiting latency in any cold/warm/fresh measurements.

JSON/schema impact: identify actual schema/dependency/example versions, strict parsing and exact RTL bit/type/index/cycle/numeric rules, worker framing, supported reader/writer compatibility, canonical semantic identity versus artifact bytes and applicable IO-* qualification, or justify non-impact. Bind the reviewed baseline before code; preserve supported same-contract schemas/domain fixtures/callers unchanged. Explain offline validator/codec/canonicalizer pins, generated inputs/outputs, size/lifetime/resource behavior and errors. Schema validity cannot replace core legality, original-RTL replay or required publication.

Slice/gate coverage: identify the authoritative workflow step and every applicable exit-checklist ID, with version-bound evidence or justified non-impact/non-applicability. Policy paragraphs are not alternative acceptance routes. For pre-D0 upstream feasibility work, show the bounded question/commands/fixture/evidence class and remaining reviewed hypotheses; no project implementation is authorized by a probe.

Timing/evaluation impact: identify reportable-readiness versus replay/handoff/cleanup boundaries, deadline/late-commit recovery and applicable DL-* checks. For comparisons bind the initial witness-bank snapshot, mode/update/reset/order policy and WB-* evidence separately from reference-cache warmth; include publication/commit/handoff and declared preparation/update costs in the appropriate totals. Explain justified non-impact. Also identify amended DB-05/DL-05 eligibility/intent/delivery evidence and AR/EV-* common offered schedule, unadmitted dispositions, paired fallback/overlap/full-workflow costs or justified non-impact. Include DL-06/EV-04 caller failure/acceptance/cutoff/rejection-authority and actual fallback dispositions, and FP-04 early stage-cost/decision evidence where applicable, or justify non-impact. Include DL-07 launch/registration ownership and unresolved-cleanup disposition; EV-05 comparator/budget scopes, raw versus confirmed outcomes/full cost, and EV-06 pre-screen sample/eligibility/inspection cost and offered-runtime reconciliation, or justify non-impact.

Replay context/trust impact: identify exact original compilation units/namespaces/defines/includes/top/parameter/library and observation provenance, trusted-fixture scope and staging/runner/side-effect refusal boundaries. Bind RP-* actual evidence or explain non-impact; no untrusted-RTL support claim from process groups/private directories. Include RP-05 operational two-state/initialization evidence (not output concreteness alone), or justified non-impact. Include RP-06 deterministic source/schedule evidence and supported refusal/negative controls, or justify non-impact.

Checks actually run (include host, two-worker behavior when relevant, and limits):

Ownership/pin/regeneration scope: identify our authored files/inputs, read-only imported source and generated outputs by provenance. Confirm style/format/refactor commands target only owned authored material and dependencies remain unchanged at reviewed pins/integrity identities. For an upgrade, show selected-version/provenance changes and applicable qualification; for generation, bind reviewed input/configuration and generator versions, clean regeneration/diff evidence and actual generated API/consumer checks. No local dependency patch or hand-edited generated body is accepted as a shortcut; justify scoped non-impact when no such material changes.

Adversarial code style review (required for substantive changes to our authored code/inputs): bind the owned commit/diff and Go style/design baseline, actual reviewer identity/perspective and scope. Record concrete naming/readability/control-flow/abstraction/idiom/reuse/comment/test findings, blocking versus optional dispositions, repaired commit and literal recheck. Review our dependency use and authored generation inputs/callers; upstream internals are qualification subjects and generated bodies are regenerated, not style-repair targets. Formatting/lint/tests alone do not clear style review. Confirm component review precedes its application connection and our integration glue is reviewed before acceptance; preserve supported contracts/callers and review semantic/boundary changes first.

Testing/readiness: identify applicable L1 core-unit, L2 adapter-unit, L3 shared-contract and L4 consumer-compatibility cases, exact baseline and component/tool/host evidence preceding the next application connection. Same-contract implementations retain normative contract suites/domain fixtures/expectations/applicability/callers unchanged; explain mechanical setup changes separately. For an integration-discovered boundary change or genuine test defect, link the scoped review/baseline amendment, requalification before retry and affected system rechecks. No later integrated pass substitutes for missing prior readiness.

Evidence or documentation updated:

Known unsupported or untested behavior:

Completion check: no unresolved design-review blocker, no documentation/code/test drift, and no planned check represented as an executed pass. Planning-only updates must not mark D0 passed without actual document reviews.
