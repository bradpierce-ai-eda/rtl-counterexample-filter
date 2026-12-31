What behavior or planning question does this change resolve?

Scope: documentation/planning only, bug fix, behavior change, architecture change, or refactor?

Affected requirement IDs and reviewed spec/contract/architecture versions (for implementation, link the PASSED D0 receipt; for a design amendment, link its review before coding):

What contract fields, supported cases, interfaces, witness/cache identities, or downstream claims change? What evidence becomes stale?

Documentation/code/test synchronization: list affected spec, contract, architecture, user/developer docs, code and named tests; explain any justified non-impact. Update the spec's traceability section when it exists.

Component reuse: identify consequential established-component choices or custom replacements and their fit/total-cost rationale under the architectural principles.

Go package impact: identify module/tool pins, minimum Go/cgo/compiler/platform/license/role changes, generated SQL/query inputs and outputs, and applicable GP-* real-package checks, or justify non-impact. Confirm generated/library types stay below the thin interfaces, core correctness policy is preserved, and required generation is reproducible without making normal binary users install development tools.

Boundary impact: identify affected consumer-defined interfaces, capability/version/configuration contracts and applicable AD-* tests (including real dependencies), or justify non-impact. Confirm correctness/publication policy stays in the shared core, engine/driver/OS details stay below their boundaries, and required semantics are never silently weakened.

Storage impact: identify schema/driver/library/migration changes, transaction/artifact/delivery boundaries, compatibility/recovery/backup implications and relevant DB-* tests, or explain why storage is unaffected. SQLite is preferred; an alternative needs the reviewed cost/fit rationale.

Prepared-reference impact: identify checkpoint/key/dependency/format/mapping or baked-semantic changes, both-worker shared-build/private-load behavior, invalidation/corruption/recovery/retention and applicable RC-* qualification, or justify non-impact. Keep full current comparison/result identity and original-RTL replay intact. Explain cache/fresh fallback versus required persistence failures, and separate physical shared-build cost from each job's waiting latency in any cold/warm/fresh measurements.

JSON/schema impact: identify actual schema/dependency/example versions, strict parsing and exact RTL bit/type/index/cycle/numeric rules, worker framing, supported reader/writer compatibility, canonical semantic identity versus artifact bytes and applicable IO-* qualification, or justify non-impact. Bind the reviewed baseline before code; preserve supported same-contract schemas/domain fixtures/callers unchanged. Explain offline validator/codec/canonicalizer pins, generated inputs/outputs, size/lifetime/resource behavior and errors. Schema validity cannot replace core legality, original-RTL replay or required publication.

Checks actually run (include host, two-worker behavior when relevant, and limits):

Adversarial code style review (required for substantive code): bind the reviewed commit/diff and Go style/design baseline, actual reviewer identity/perspective and scope. Record concrete naming/readability/control-flow/abstraction/idiom/reuse/comment/test findings with locations, blocking versus optional dispositions, repaired commit and literal recheck. Explain no-actionable-findings or scoped non-impact with inspected evidence; formatting/lint/tests alone do not clear style review. Confirm component review precedes its application connection and integration glue is reviewed before acceptance; preserve unchanged supported contracts/callers, and review any semantic/boundary change before its implementation.

Testing/readiness: identify applicable L1 core-unit, L2 adapter-unit, L3 shared-contract and L4 consumer-compatibility cases, exact baseline and component/tool/host evidence preceding the next application connection. Same-contract implementations retain normative contract suites/domain fixtures/expectations/applicability/callers unchanged; explain mechanical setup changes separately. For an integration-discovered boundary change or genuine test defect, link the scoped review/baseline amendment, requalification before retry and affected system rechecks. No later integrated pass substitutes for missing prior readiness.

Evidence or documentation updated:

Known unsupported or untested behavior:

Completion check: no unresolved design-review blocker, no documentation/code/test drift, and no planned check represented as an executed pass. Planning-only updates must not mark D0 passed without actual document reviews.
