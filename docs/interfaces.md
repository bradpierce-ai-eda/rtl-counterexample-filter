# Thin interfaces and capability contracts: D0 design brief

This is an accepted planning input to [D0](plan.md#d0-are-the-product-spec-and-architecture-reviewed-before-implementation), alongside the [contract](contract.md), [storage brief](storage.md) and [architectural principles](design-principles.md). It requires actual interface and capability definitions in the future spec/architecture; it is not a finalized Go API, implementation, or passed D0 review.

## Five boundaries, one shared correctness policy

Use small interfaces defined by their consumers and stable domain values. Keep concrete adapter construction in the startup/composition code. Application policy depends on these contracts; it does not import concrete engines, SQLite driver types, tool log parsers or platform process mechanics. Adapters depend on the domain contracts they implement. Standard Go facilities such as contexts and errors remain available; there is no need to wrap every library call.

| Boundary | Consumer-facing contract | Details owned below the boundary |
| --- | --- | --- |
| Search backend | Comparison requirements, bounded search request and identities in; proposed normalized witness or structured search outcome/diagnostic out | Its whole preparation, frontend, miter/model construction, search and source-level witness conversion pipeline; commands, flags and native trace formats |
| Replay backend | Original sources, normalized input/reset prefix and sampling request in; structured per-event output observations, completion and diagnostics out | Simulator compilation/invocation, harness generation, scheduling implementation and output decoding |
| Operational store | Coherent domain operations such as committing one validated outcome with its provenance, recovering an attempt, and finding compatible witness candidates | SQL/schema/driver objects, connections, transaction mechanics, indexes and migration execution; no table-by-table CRUD choreography in the core |
| Tool runner | Bounded execution request in; identity, exit/cancellation/cleanup observations and resource measurements out, qualified by declared platform guarantees | Process creation/groups, output draining, descendant tracking, waits/reaping and Darwin/Linux differences |
| Artifact publisher | Bounded staged artifacts and required publication guarantees in; immutable identity-bearing references or explicit failure out | File placement, rename/flush policy, identity verification and cleanup mechanics |

A consumer may be the core or another adapter: search/replay adapters can consume the runner without the core constructing tool commands. D0 places each interface at the narrowest real consumer and defines the dependency graph; the five boundaries do not require five direct calls from the coordinator or one large common interface.

The shared core owns comparison/source/attempt identity checks, supported semantic requirements, legal inputs and reachable full reset/input prefixes, required-output masks and sampling meaning, interpretation of replay observations, public statuses/reasons, admission/deadline policy, and the required artifact/store/delivery ordering. It decides whether a result qualifies under the comparison contract. Search adapters only propose witnesses; replay adapters supply observations. Neither an engine's PASS/SAT, a simulator's exit code, nor a stored validation flag can authorize rejection by itself.

Adapters implement faithful lowering, observation and enforcement mechanisms; central policy does not remove their correctness obligations. The runner enforces the execution limits requested by policy using its declared mechanisms. The store enforces atomicity, identities and constraints for its domain operations. The publisher implements the requested artifact guarantees. The shared core checks their outcomes and withholds confirmation if a required guarantee or step is absent.

No universal netlist or AIG representation is required at the application boundary. In particular, an EBMC adapter may use its own frontend and preparation path. Commonality is in comparison requirements, normalized proposals, observations and lifecycle contracts, not an imposed Yosys pipeline. A proposed witness and a replay-validated witness have distinct meanings even if they share trace fields; D0 must define their types and permitted transitions.

## Prepared-reference reuse below the search boundary

Resolve [reference-cache.md](reference-cache.md) in D0 alongside the five contracts. The actual preparation consumer gets a small domain seam for compatible ready artifacts or explicit miss/failure, with key, artifact identity, provenance and lifetime semantics. The preparer owns tool formats, pass sequences and source/mapping conversion. The coordinator owns shared-build admission/short metadata writes; store/artifact adapters implement existing mechanisms. Keep SQL rows, vendor models and file-publication choreography out of the core. This seam does not require another generic plugin boundary or a common AIG across engines.

Declare preparation format/context/version, required mapping and reuse/ownership guarantees as applicable capabilities. A shared immutable bundle can serve both workers while each loads a private working design. Full comparison/current-source validation and publication policy remain core-owned; a reference key excludes candidate-only inputs unless they affect preparation. D0 resolves cancellation, invalidation, corrupt-entry/fresh fallback and active-reader retention; RC-* qualifies them under L1–L4 before application use. An adapter without that qualified checkpoint uses its own qualified fresh path, rather than claiming another backend's cache capability.

## Explicit capabilities before dispatch

D0 defines a typed, versioned capability contract appropriate to each boundary. Each declaration is bound to adapter identity, tool/library version, effective configuration and platform where relevant. Distinguish supported, unsupported and not-yet-established capabilities; an untested declaration is not qualification evidence. Keep the required declaration small enough for the initial subset, with explicit extensions when scope grows.

| Capability area | What must remain visible to its consumer |
| --- | --- |
| Semantic subset | Supported RTL/value semantics, clocks/reset/initialization, memories and black boxes; representable legal-input constraints, output-valid masks and sampling/latency rules |
| Witness and replay | Supported trace/schema versions, bit/port/cycle mapping, full-prefix export, original-source replay, observable values/events and successful-completion requirements |
| Lifecycle and resources | Deadline/cancellation behavior, descendant cleanup, output/disk bounds and measurements; distinguish enforced limits from monitoring and expose platform restrictions |
| Storage and artifacts | Coherent operation/transaction guarantees, schema/protocol compatibility, idempotent identities, recovery and required file/durability guarantees; database/file/delivery operations are separate boundaries |
| Failure and provenance | Structured unsupported/error/cancellation outcomes, applicable reason mapping, source/run/attempt/configuration identities and bounded raw diagnostic references |

The shared core matches job requirements against qualified capabilities before dispatch. A missing, unknown or incompatible required capability cannot be treated as support: use a bounded qualification probe, another qualified adapter, or report no conclusion with a precise diagnostic. Never silently drop an input constraint, reset rule, mask, required artifact, or cleanup requirement to make a backend run. A changed tool/configuration/platform invalidates affected qualification until rechecked; unrelated evidence remains usable.

Keep meaningful differences visible. A two-state search backend and a four-state simulator need a reviewed common supported interpretation, not a blanket interchangeable label. Approximate macOS memory monitoring must remain approximate. Preserve tool-specific diagnostics and provenance for investigation through bounded artifact references without making the core parse vendor log text or dispatch on vendor names. Backend-specific tuning belongs in reviewed adapter configuration at composition, not an untyped options bag spreading through the core.

## D0 deliverables and adapter tests

D0 must establish the [compatibility baseline and four testing levels](testing.md#four-required-testing-levels): core units, adapter units, reusable shared contract tests and preserved consumer compatibility cases. Contracts include behavior, errors/capabilities and ownership/lifetimes, not just Go signatures. A same-contract implementation change runs the retained contract bodies/domain fixtures/expectations/applicability/callers unchanged; mechanical construction/setup and engine-specific raw unit fixtures may vary without changing the common meaning.

Qualify a component through its consumer-facing API and real required dependencies before connecting it into the application, following [the readiness gate](testing.md#component-qualification-before-application-integration). Core units can use controlled fakes, and standalone component harnesses can use actual files/databases/tools. An integration discovery may justify revising a boundary: review the affected design/compatibility/baseline first, requalify changed components and callers, then reattempt the connection and system tests. Correctness/publication policy remains in the shared core.

Resolve the [Go package brief](go-packages.md) alongside these contracts. SQLc-generated types/queries, driver objects, Cobra commands, telemetry structs, waveform codecs and OS primitives stay inside their consuming adapters/composition. Normalize owned domain values across the boundary, including copying borrowed codec buffers when needed. Package callbacks, generic errors, generated rows or helper success cannot decide rejection or reorder required publication. Applicable GP-* tests qualify the selected real dependencies without adding a second correctness policy.

D0 must put the initial-scope domain values, capability requirements, status/error meanings and version compatibility rules in the spec/contract, and the small Go interface shapes, dependency direction, ownership, lifetimes, cancellation and composition in the architecture. Define who owns buffers/files and when calls complete. Resolve how worker messages carry these meanings without duplicating competing schemas. Exact package and method names are design decisions, not requirements to invent an extensible framework.

Resolve [JSON formats](json-formats.md) at these boundaries: actual initial versioned schemas/examples, strict decoder and offline validator, exact-width binary RTL values and port/type/cycle mapping, framed messages, explicit supported reader/writer versions and normalized identity. Wire DTOs and codec/schema/canonicalizer library types stay inside protocol/adapter code; the core consumes owned domain values and structured failures. Structural validation cannot move legality/reachability, masks/sampling, mismatch or publication policy into a codec. IO-* and retained L1–L4 qualify implementations before the consuming connection, including real streams, schema facilities and source-level observations; schema compatibility alone does not certify a native backend.

Review concrete substitution walks: an independent-frontend search adapter; an unsupported reset/constraint; a malformed or stale proposal; replay that completes with no required difference; cancellation while a tool has descendants; and storage/artifact failure after valid replay. Follow each through the shared policy, external result and recovery path. Preserve first findings and bind the actual reviewed versions in the D0 receipt.

The reusable [AD-01–AD-12 contract-test designs](testing.md#adapter-contract-test-designs-required-in-d0) must be resolved in D0 with fixtures, independent expected observations, fault points, applicability and implementation slices. Later, run applicable tests for every enabled production adapter against its real tool/driver/platform. An optional disabled backend may remain untested with an explicit reason. A fake or fault adapter tests core reactions and substitution seams; it does not certify SQLite, a simulator or native process cleanup. Reuse the DB and lifecycle suites rather than cloning them under a second mechanism.

Contract conformance means consistent meanings and guarantees for supported cases. It does not require engines to find the same bugs, choose the same first witness, or take the same time. A reviewed capability difference may legitimately change which jobs an adapter can run. Add an alternative production adapter only for a real benefit; a second database, public plugin SDK, runtime discovery system or generic framework is not required to prove the seam exists.

## Upstream design basis

[Go's interface review guidance](https://go.dev/wiki/CodeReviewComments#interfaces) supports consumer-owned interfaces shaped by actual use. D0 must ground these boundaries in the initial operations and failure cases; avoid speculative methods added only for mocking or hypothetical replacements.
