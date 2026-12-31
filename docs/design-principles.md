# Architectural principles

These are accepted design-selection rules for [the woven plan](plan.md). D0 must apply them in the actual spec and architecture review; this document does not pass that gate or claim an implementation exists.

For deadline recovery, context isolation and evaluation, reuse the existing SQLite/core/runner/artifact/replay and benchmark boundaries. Distinguish persistent facts from live eligibility and trusted observations from candidate data; do not add a parallel catalog or a general sandbox/plugin framework. Choose an explicit supported trusted-input scope and qualified mechanisms. Evaluate workflow-level value as well as internal throughput, with common arrival and complete population accounting.

## Reuse the strongest suitable foundations

When a maintained, well-tested component solves a required problem well, prefer reusing it over an ad hoc replacement unless its total added cost or constraints are disproportionate. Evaluate the best fit available for our task rather than choosing custom code merely because its first version is short. SQLite is the preferred foundation for persistent operational records; existing verification engines supply search and simulation. Our own code should concentrate on comparison semantics, trustworthy witness validation, bounded orchestration, and thin integration.

Architectural beauty means clear responsibilities, explicit invariants, a small number of coherent mechanisms, and behavior that can be explained and tested. Favor one authoritative operational store, one rejection gate, and explicit interfaces. Avoid duplicated state, competing encodings, generic frameworks for hypothetical needs, or several storage backends maintained just to postpone a decision. Small, purpose-built adapters remain appropriate where established components do not implement our semantics.

## Make the cost exception inspectable

For each consequential foundation choice, D0 records one concise decision in `docs/architecture.md`, alongside the mechanism it supports:

| Question | Required basis |
| --- | --- |
| Does the component fit the actual requirement? | Required guarantees and interfaces, supported semantics, failure behavior, and relevant upstream evidence |
| Can the project depend on it? | Maintenance and test quality, stable API, license/redistribution terms, version provenance and replacement risk |
| Does it fit the target? | Native Darwin/ARM64 support for initial qualification, installation/build and resource costs, the two-worker design and explicit platform assumptions/retargeting boundary; future targets need their own evidence |
| Is reuse proportionate? | Implementation effort saved, integration/debugging effort, dependency/build costs, and long-term maintenance; distinguish measured facts from estimates |
| If custom work is chosen, why? | The candidate's unmet requirement or disproportionate cost, the smallest sufficient alternative, consequences, and a trigger to reconsider |

No arbitrary numerical score or investigation quota is required. A routine standard-library choice may need only a brief rationale. A costly new framework or custom persistence/recovery mechanism needs stronger evidence. Unknown empirical costs get a named test in S0/S1/S5; they must not be invented or used as a vague reason to abandon reuse. Routine choices within the authorized scope do not require another human approval ceremony.

## Keep the system simple through its boundaries

Use bounded upstream-tool evidence before finalizing evidence-dependent D0 choices, while retaining reviewed spec/architecture before project implementation. Label exact design hypotheses and their reopening checks honestly. Execute each slice through its one ordered workflow/exit checklist; link detailed policies instead of accumulating alternative completion instructions.

- Treat consumer contracts as stable behavioral promises, backed by the D0 compatibility baseline and all four testing levels in [testing.md](testing.md#four-required-testing-levels). Qualify components before application connections, retaining shared contract/domain-fixture/caller tests unchanged across same-contract replacements. Use integration feedback to improve boundaries through scoped review, new baseline/compatibility decisions when needed and requalification before retry; preserve shared-core correctness ownership.
- Resolve [Go package choices](go-packages.md) in D0, distinguishing runtime libraries, development/test tools and generated code. Prefer demonstrated fit and total cost over dependency count or a pure-Go label alone. Pin selected versions and generation inputs; qualify actual packages through the existing boundary suites while keeping generated/vendor types and mechanisms below the shared-core interfaces.
- Apply [interfaces.md](interfaces.md): small consumer-defined contracts isolate search, replay, storage, tool lifecycle and artifacts. Bind explicit capabilities to effective versions/configuration, keep concrete wiring at startup, and keep correctness/publication policy in the shared core. Hide implementation details without hiding semantic limitations. No extra production adapter or plugin framework is required just to demonstrate replaceability.
- Make [retargetability](interfaces.md#retargetability-and-initial-platform-scope) explicit in D0: OS-neutral shared policy/domain contracts, platform adapters and composition, configurable host profiles and unchanged supported contract/caller tests for new targets. Qualify the initial Mac first; a cross-build or design seam does not certify another OS/CPU, and no extra initial platform implementation is required.
- Use [versioned JSON and published schemas](json-formats.md) for structured interchange, mature validation/canonicalization facilities and exact-width binary RTL values. Keep strict parsing, structural validation and shared-core semantic policy distinct. D0 reviews actual schemas/examples and compatibility rules; later qualify implementations before wiring while retaining same-contract schema/domain/caller tests unchanged. Avoid several speculative codecs or an ad hoc schema engine.
- Use SQLite transactions, constraints, indexes, and supported backup facilities for database responsibilities. Prefer a maintained Go driver and established migration tooling over inventing a database, journal, or rollback framework.
- Keep two independent worker processes and external verification tools. Serial metadata transactions must not serialize search work or hold locks while engines execute.
- Keep large immutable artifacts in files, process interchange in a defined protocol, and authored specifications/code/tests in Git. Those roles do not require competing mutable catalogs.
- Reuse candidate-independent prepared references through [the cache design](reference-cache.md): one indexed metadata authority and shared producer, immutable bundles and two private working designs. Keep the preparation key separate from full comparison/result identity, qualify fresh/read-back semantics before integration, and preserve original-RTL replay. Measure saved work and load/private-memory costs rather than infer a speedup or a shared RAM copy.
- Reuse does not transfer responsibility for our correctness claim. The filter must still validate input legality, reconstruct a reachable trace, and independently replay original RTL before committing a confirmed mismatch.
- Carry changes through the reviewed spec, architecture, code, meaningful tests, and user documentation together. Prefer a precise scoped repair over accumulating alternate mechanisms.
- Require an actual [adversarial code style review](../CONTRIBUTING.md#adversarial-code-style-review) of our authored code/inputs alongside correctness checks. Challenge unclear names, awkward flow, unnecessary abstraction/duplication, hidden ownership, weak comments and opaque tests even when behavior passes. Scope repairs to material we own; use concrete findings and rechecks, preserving stable contracts/shared-core policy.
- Keep [imported dependencies read-only and version-pinned](../CONTRIBUTING.md#owned-code-dependencies-and-generated-output), qualifying their behavior and our use of their APIs rather than their internal style. Regenerate project output from reviewed owned inputs with pinned tools and reproducible checks. Source ownership follows provenance, even for copied/vendored files; handwritten fixes to dependency or generated bodies are outside the normal change path.

The review question is whether the resulting system is easier to understand, trust, operate, and extend within its resource envelope. Familiarity, popularity, novelty, or an attractive abstraction alone does not answer that question.
