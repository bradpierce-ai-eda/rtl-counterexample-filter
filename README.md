# RTL Counterexample Filter

A Go tool under development for finding concrete differences between reference and candidate RTL under a short resource budget.

**Status:** Design and original native upstream feasibility (D0/S0) complete at their scoped acceptance; a separate preimplementation ABC `&sim4` candidate has passed a narrow [Linux rehearsal](benchmarks/results/s0-sim4-2026-12-31-linux/README.md); native Neo qualification is pending. Tiny original RTL probes have demonstrated direct combinational SAT and sequential bounded counterexample export, with independent Icarus observations. No runnable Go application or two-worker runtime qualification yet. See the [S0 receipt](benchmarks/results/s0-2026-12-31-neo/README.md) and [current plan](docs/plan.md).

It is an opportunistic bug filter. One legal input sequence that produces a required-output mismatch is enough. When the budget expires without a confirmed witness, the result is **no conclusion**.

The initial qualification target is native macOS on Apple silicon with 8 GB of memory. The first runnable application version must start **at least two separate worker processes** and demonstrate overlapping work. More workers remain configurable; a rented VM is not a prerequisite.

[Retargetability is a D0 design requirement](docs/interfaces.md#retargetability-and-initial-platform-scope): an OS-neutral Go core, platform mechanisms behind thin adapters and unchanged supported contract/caller tests for new targets. The initial prototype qualifies the user's A18 Pro MacBook Neo; Linux and other OS/CPU targets require their own implementation and native qualification before support is claimed. No additional platform is required for the initial release.

[Free standard GitHub-hosted CI](docs/testing.md#hosted-ci-and-native-qualification) is planned from S1 for portable macOS ARM64 and Linux x86-64 component checks, with more native coverage only as justified. CI is supplementary; the actual 8 GB MacBook Neo remains the initial two-worker runtime/resource qualification target. No hosted test has been run yet.

The planned developer entry point is [Make with Task underneath](docs/go-packages.md#make-entry-point-and-task-recipes): `make <target>` ensures the pinned Task tool is available, then forwards to `Taskfile.yml`, which owns the recipes. D0 reviews this workflow; executable automation arrives in S1 after the design gate. Normal released-binary users do not need these developer tools.

The plan now makes reportable-confirmation timing include required artifact publication and all required SQL commit acknowledgments, including terminal intent, separates witness-bank state from reference-cache state in benchmarks, and gives every slice one ordered workflow and exit checklist. D0 may use narrowly bounded upstream-tool feasibility probes before final design acceptance; project implementation still follows the reviewed gate. See [the current plan](docs/plan.md) for authority and scope.

## Bring your own verification tools

The project is designed as open-source verification infrastructure, not a front end tied permanently to one open-source engine. A company can build a private edition that substitutes its own proprietary or licensed search/LEC engine, simulator, or other component behind the same [thin adapter contracts](docs/interfaces.md#independently-maintained-private-adapters). The existing core still owns legality, independent replay, evidence, deadline and rejection policy. An alternative can have its own frontend, representation and prepared-reference format; it need not adopt Yosys's internals.

We plan a documented build-time composition entry point, importable versioned adapter contracts and reusable qualification suites so independently maintained adapters can reside in a separate private Go module without modifying our core or publishing their implementation. The public distribution will continue to run using the supported open-source tools alone. Each replacement must qualify its actual tool, supported RTL/witness semantics, process/resource behavior and capabilities against the unchanged applicable contract tests before use; changing engines does not automatically establish equivalent coverage, speed or compatibility.

Our [Apache-2.0 license](LICENSE) permits private and commercial adaptations subject to its terms, including redistribution notices when applicable. There is no requirement to contribute a private adapter back. Separately licensed tools and dependencies retain their own terms; the company must have the relevant rights, license seats and permissions. No proprietary code, RTL, commands containing secrets, license credentials or private traces need to be published or submitted to public CI. This is a reviewed design commitment, not a working plugin system or a claim that any vendor tool has already been qualified. See the [planned integration and qualification path](docs/interfaces.md#independently-maintained-private-adapters).

## Start here

- [Reviewed D0 product specification](docs/spec.md)
- [Reviewed D0 architecture](docs/architecture.md)
- [Reviewed versioned JSON Schema](docs/schema-v1.json) and [non-executable examples](docs/examples-v1.json)
- [D0 feasibility, prior art and test design record](docs/d0-evidence.md)

- [Woven implementation and testing plan](docs/plan.md) (authoritative current state and next action)
- [Comparison and witness contract](docs/contract.md)
- [Test and benchmark design](docs/testing.md)
- [Mac setup and resource plan](docs/macos.md)
- [S0 native feasibility receipt](benchmarks/results/s0-2026-12-31-neo/README.md) and [observed native toolchain lock](tools/versions.lock)
- [Tool choices, source evidence, and licenses](docs/toolchain.md)
- [Architectural principles](docs/design-principles.md)
- [SQLite storage design brief for D0](docs/storage.md)
- [Thin interfaces and capability contracts for D0](docs/interfaces.md)
- [Go package selection and qualification for D0](docs/go-packages.md)
- [Prepared-reference reuse and qualification for D0](docs/reference-cache.md)
- [JSON formats, exact RTL values and compatibility for D0](docs/json-formats.md)
- [Plan review and repair record](docs/review.md)

The repository contains the reviewed design, project conventions, pinned native setup commands and initial upstream-only feasibility evidence. Runnable application code and comparative benchmark results will be added at their later milestones. Consult the plan's current-state block for progress. The plan requires separate original elaboration contexts and trusted observations, an explicit trusted-fixture initial scope, conservative recovery of uncertain terminal/delivery state, and testbench-only, filter-first and testbench-first evaluation over the same offered workload. See [the contract](docs/contract.md) and [testing design](docs/testing.md). The supported binary semantics must be operationally qualified (including hidden X optimism); a caller acts only on a complete current eligible result within its decision window and authorized by its comparison contract. The experimental caller can stop waiting on a dead/hung coordinator. Early bounded direct-tool cost observations and a real S2 checkpoint precede larger implementation investment. RP-06 also requires deterministic observations, DL-07 tests process creation before registration, and EV-05/06 compare short-budget simpler refutation methods and count pre-screening applicability and inspection costs. Those product/caller/benchmark checks are still planned, not passed; the S0 receipt distinguishes actual tiny upstream observations from remaining runtime/evaluation work.

Before implementation, the plan requires substantive `docs/spec.md` and `docs/architecture.md` documents, reviewed together with the comparison contract and acceptance-test designs. D0 records the exact reviewed versions, findings and resolved blockers. D0 design acceptance is recorded in [the version-bound receipt](docs/review.md#revision-021-private-adapter-design-amendment). All nine design exits are satisfied; S0's five scoped upstream-feasibility exits passed on the initial physical Mac. S1 awaits separate execution authority. No runnable implementation or native product qualification yet. Subsequent behavior/design changes require affected document review before coding, and every implementation change keeps documentation, code and meaningful tests synchronized.

D0 also authors and reviews actual initial versioned JSON Schemas and accepted/rejected examples. Structured requests, results and portable witnesses use JSON; worker streams use bounded JSON Lines. RTL sources stay Verilog/SystemVerilog, prepared models stay backend-specific and operational state stays SQLite. Initial RTL values use exact-width MSB-first binary strings with leading zeros preserved. D0 fixes strict parsing, field/type/index/cycle meanings, supported reader/writer versions, offline validation and canonical identity rules. IO-01–IO-12 qualifies actual implementations before later integration; a schema-valid object cannot replace original-RTL replay.

SQLite is the preferred store for persistent operational records. D0 must review schema/identity, consistency, recovery, migrations, backup/restore and storage fault tests before implementation. The coordinator owns short database writes while two workers search concurrently; large artifacts stay in files and public exports remain portable. Prefer mature suitable components over ad hoc replacements unless their total added cost or constraints are disproportionate. The storage brief and principles are planning inputs; the reviewed architecture fixes the database design. Implementation and qualification remain future work.

## A small example (planned for S2)

Suppose a candidate ALU implements a rare input combination incorrectly while the existing testbench misses it. The filter seeks a concrete legal input vector, then independently replays both original RTL implementations. An authorized, fully validated required-output mismatch can reject the candidate; if no such witness is confirmed, the filter says no conclusion. The runnable fixture, exact CLI commands, valid control, saved witness and replay will arrive with S2 and remain regression tests. No speed or broader coverage is claimed by this illustration. We will test both filter-first and testbench-first workflows, including the uncompromised testbench-only baseline, rather than assume the preferred order.

Follow the [early setup and demo qualification](docs/testing.md#early-installation-and-user-facing-qualification): test published setup during S1 and after changes, not just release; ordinary build/test/run must not depend on an AI service. Native support and implementation progress remain limited to what the [plan](docs/plan.md) has actually qualified.

## Intended operation

Testing has four required levels: core unit tests, adapter unit tests, shared contract tests and consumer compatibility tests. D0 reviews the compatibility baseline; same-contract implementation changes retain its contract/caller/domain-fixture checks unchanged. Components must pass their standalone qualification before application integration. Integration can reveal a needed boundary change, which follows scoped design review and requalification before retry. The first normal application assembly still uses two workers. See [the testing and readiness policy](docs/testing.md#four-required-testing-levels).

D0 also selects the Go runtime and development packages, with versions, build assumptions, licenses and qualification designs. D0 selected mattn/go-sqlite3, santhosh-tekuri/jsonschema/v6 and gowebpki/jcs with the Go standard library and narrow platform adapters. Task is an external developer tool. S0 obtained exact metadata; alternatives such as goose/sqlc and Cobra are not initial dependencies. The plan assigns actual package build, native fault and resource checks to later slices. Dependencies stay behind the thin interfaces, and correctness policy stays in the shared core.

Five thin boundaries cover search, replay, operational storage, tool execution and artifact publication. Explicit capability contracts expose supported semantics and guarantees. The shared core owns correctness policy and the rejection gate; adapters handle their implementation details. D0 must review these contracts and adapter contract-test designs before implementation. This does not require a plugin framework or several production implementations of every boundary.

The coordinator dispatches reference/candidate comparisons to two Go worker processes. Each worker runs existing verification tools as child processes. A candidate counterexample is replayed using both original RTL designs under their exact independent elaboration contexts, with trusted observations, before it can become a confirmed mismatch. Timeouts, crashes, unsupported constructs, and unsuccessful replay produce no conclusion with a reason when nonconflicting; unresolved possible delivery remains a nonterminal diagnostic, not a new verdict.

The plan requires preparing a fixed reference once and reusing a qualified immutable model across candidates, both workers and later runs. Its key covers the effective reference/preparer dependencies; every result still binds the current candidate and full comparison contract. Each worker loads a private working design. D0 must resolve the checkpoint, identity, invalidation, shared-build/recovery and retention rules; S2 qualifies real cached versus fresh behavior and two-worker reuse before integration. RC-01–RC-12 cover those obligations, and S5 measures cold/warm/fresh costs on the actual Mac. Reuse cannot replace original-RTL replay or imply a speedup.

The initial combinational candidate uses direct bounded Yosys SAT; the sequential candidate uses SBY/ABC bmc3 (the installed bmc3 explicitly rejects combinational networks). Tiny upstream probes establish feasibility, not a generic adapter. ABC's `&sim4` witness-first technique is unavailable in the selected original native invocation. A separate pinned standalone ABC candidate demonstrated actual independently replayed witnesses on Linux; before implementation repeat qualification on the physical Neo without replacing the working baseline. Actual adapter inclusion remains evidence-dependent. EQY is not part of this package or a runtime dependency; defer its separate qualification to comparative evaluation. EBMC is a later comparison backend with a different frontend. These are implementation choices to test, not performance claims. Witness-first profiles are measured against ordinary bounded search rather than assumed faster; optional original-reference replay compilation reuse requires fresh simulation state/qualification. Causal input legality and required-control validity are explicit; unsupported relational behavior yields no conclusion.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Substantive changes to our own code and inputs require an [adversarial style and maintainability review](CONTRIBUTING.md#adversarial-code-style-review) alongside correctness tests. [Imported dependencies remain read-only and version-pinned](CONTRIBUTING.md#owned-code-dependencies-and-generated-output); generated project output is regenerated from reviewed inputs with pinned tools, then checked through our boundaries. Findings, dispositions and repaired-code rechecks stay scoped to material we own. Small reproducible counterexample cases and macOS resource measurements will be particularly useful once the executable exists. Do not submit proprietary RTL. Report defects with a minimal redistributable reproducer, tool/host/version and expected/actual observations; do not include secrets or proprietary designs.

Original repository code and documentation are licensed under [Apache-2.0](LICENSE). External tools retain their own licenses; invoking them does not relicense them.
