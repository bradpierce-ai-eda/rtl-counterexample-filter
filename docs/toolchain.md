# Tool choices and source evidence

Source inspection informs this plan; it does not establish native performance or successful installation. Pin exact selected versions during S0 in [plan.md](plan.md).

## Proposed pieces

The user-selected [developer workflow](go-packages.md#make-entry-point-and-task-recipes) is `make <target>` → thin bootstrap/forwarding Makefile → pinned Task running `Taskfile.yml` recipes. D0 reviews exact versions, Make/shell/Go prerequisites, paths/forwarding/error/concurrency and tests. S0 probes actual upstream/native prerequisites; S1 adds project automation after D0. Tool installation is a development concern, not a filter runtime dependency or an alternative two-worker supervisor.

[Retargetability](interfaces.md#retargetability-and-initial-platform-scope) must be reviewed in D0. Keep native commands/builds, discovery/paths, process/telemetry and file/driver mechanisms below platform adapters/composition. Native Darwin/ARM64 on the A18 Pro 8 GB Mac remains the initial qualification target; other OS/CPU targets require selected pinned toolchains and real contract/lifecycle/replay/storage checks before support claims. A successful cross-build or portable witness format does not qualify native tools or cached models. No Linux/Windows implementation is required for initial acceptance.

[go-packages.md](go-packages.md) records the open-source Go shortlist, source-level limits and D0 selection decisions; [GP-* designs](testing.md#go-package-qualification-test-designs-required-in-d0) assign later qualification. No candidate becomes a selected dependency merely by appearing there. D0 separates module/runtime and development/generator roles, pins intended versions and build requirements, and keeps concrete library/generated types behind the thin interfaces. Future `go.mod`/`go.sum` own module requirements; the tool lock records observed effective toolchain/SQLite/build facts without becoming a competing package catalog.

| Piece | Implementation language / role | Selection and limit |
| --- | --- | --- |
| Go | Coordinator, worker processes, protocol, adapters, resource accounting, witness/corpus metadata | Chosen integration language; prefer standard/proven components; no embedded verification engine via cgo in coordinator |
| SQLite and selected Go driver | SQLite C library or maintained Go port/driver as selected; persistent operational records | Preferred embedded store; D0 selects/pins a maintained driver/library and migration mechanism for native ARM64, supported transactions/backups, licenses and measured cost |
| Yosys | C++; RTL lowering/miter preparation | Baseline frontend; supported synthesizable subset must be explicit |
| SBY | Python; existing external verification runner | Convenient initial ABC bounded-search/witness path; external dependency, not our integration language |
| ABC | C/C++; simulation and bounded counterexample search | `bmc3`/`sim3` baseline via SBY; optional experimental `&sim4` source build |
| Icarus Verilog | C/C++; compile and replay original RTL | Initial independent replay path; no full SystemVerilog-support claim |
| EBMC | C++; bounded search with a different frontend | Optional later comparison when baseline rejection gate works |
| Verilator | C++; possible compiled differential simulation | Later candidate if measured replay/batch benefits justify per-candidate compilation cost |

We are building process orchestration, semantic/witness checks and evidence handling, not a new SAT solver. Native engine APIs or large in-process netlist processing are unnecessary for the first version. S2 qualifies candidate-independent reference preparation for immutable reuse across candidates and both workers, keeping native tools outside the coordinator. [The cache brief](reference-cache.md) defines the D0 checkpoint/key/lifecycle decisions; per-candidate miter processing and unrolling still happen afterward. Apply [the architectural principles](design-principles.md): reuse suitable mature components unless total added cost/constraints are disproportionate. Database integration does not embed engines or replace independent replay.

## Primary sources and consequences

All imported engines/libraries/generators remain [read-only and version-pinned](../CONTRIBUTING.md#owned-code-dependencies-and-generated-output). Our style review covers authored adapters, scripts, tests and generation inputs/callers. D0/S0 bind actual module/vendor/native source and build identities, writable build outputs and integrity checks; tool qualification is still required, without rewriting upstream internals. A needed upstream fix is outside the current edit scope. Generated project output comes only from reviewed inputs and the pinned generation pipeline, with clean regeneration/diff and affected contract tests.

S0 tool/package availability and upstream smoke checks do not qualify an unbuilt adapter. Before application integration, exercise its meaningful unit transformations and actual supported consumer-facing contract/caller cases under [L1–L4](testing.md#four-required-testing-levels). Pin the implementation/tool/host evidence; retained common contract/domain fixtures stay unchanged when a frontend or dependency changes within the same contract. Integration-driven boundary changes require affected review and component requalification before retry.

Tool choices sit below the [five thin boundaries](interfaces.md). A search adapter may own its complete frontend/preparation/search/trace-conversion pipeline; EBMC does not need to use the Yosys/AIG path. Replay returns observations for shared-core interpretation. S0 qualifies the exact versions/configuration against declared capabilities, and later implementation runs applicable adapter contracts against real tools. Availability or the same method signatures alone do not establish semantic interchangeability.

1. [Go `os/exec`](https://pkg.go.dev/os/exec), particularly `CommandContext`, `Cancel`, and `WaitDelay`. Default context cancellation targets the started process; process-tree termination and bounded pipe draining need explicit design and platform tests. Do not equate a context deadline with reaping all descendants.
2. [SBY engine reference](https://yosyshq.readthedocs.io/projects/sby/en/latest/reference.html) and [ABC adapter source](https://github.com/YosysHQ/sby/blob/main/sbysrc/sby_engine_abc.py). The adapter permits `abc bmc3` and `abc sim3` in `mode bmc`, sets a depth, and exports an AIGER counterexample. Preserve witness mapping and normalize any bounded no-bug result to no conclusion. Main-branch source is a discovery reference; S0 must pin a tested commit.
3. ABC [`sswSim4.h`](https://github.com/berkeley-abc/abc/blob/f53b0162cdf382f6e504949431fb3a4b3503427e/src/proof/ssw/sswSim4.h) and [`sswSim4.c`](https://github.com/berkeley-abc/abc/blob/f53b0162cdf382f6e504949431fb3a4b3503427e/src/proof/ssw/sswSim4.c), source revision `f53b0162cdf382f6e504949431fb3a4b3503427e`. Rarity-guided simulation uses saved reachable states and short seeded bounded searches, matching the filter's goal. Source exposes timeout, simulation size, BMC depth/time, seed and estimated memory controls. Treat source discovery separately from package availability. Verify plain-AIG/initial-state/constraint restrictions, CLI spelling `&sim4`, exact witness export and original-RTL replay before enabling it. Its internal AIG replay is useful but not the independent RTL rejection gate.
4. [EBMC official site](https://www.cprover.org/ebmc/) and [source](https://github.com/diffblue/hw-cbmc). It offers bounded search over Verilog/SystemVerilog and a Mac Homebrew installation path. Select explicit bounded operation and check trace export/decoding locally. An independent frontend makes it a useful comparison for Yosys-related limitations; that is a rationale to test, not an established advantage.
5. [Icarus source](https://github.com/steveicarus/iverilog) and [Verilator source](https://github.com/verilator/verilator). The initial replay choice should be judged on supported semantics, reproducibility and compilation/replay cost on changing candidates.
6. Nalla et al., [The Art of Semi-Formal Bug Hunting](https://research.ibm.com/publications/the-art-of-semi-formal-bug-hunting), ICCAD 2016, [DOI](https://doi.org/10.1145/2966986.2967079). Supports the search family combining simulation, selected states and short symbolic exploration; it does not establish this prototype's yield or host fit.
7. Anielak, Jakacki and Lasota, [Incremental test case generation using bounded model checking: an application to automatic rating](https://link.springer.com/article/10.1007/s10009-014-0317-2). A related software pattern compares submissions to reference behavior, generates bounded counterexamples, rechecks them, and reuses tests. It is precedent for the integration pattern, not a claim that the hardware design is novel.
8. Yosys [frontend](https://yosyshq.readthedocs.io/projects/yosys/en/stable/cmd/index_frontends.html), [backend](https://yosyshq.readthedocs.io/projects/yosys/en/stable/cmd/index_backends.html) and [formal](https://yosyshq.readthedocs.io/projects/yosys/en/stable/cmd/index_formal.html) commands describe `read_rtlil`, `write_rtlil` and miter construction. Serialized lowered generic RTLIL is a checkpoint candidate; avoid the readable export's lost replayability metadata and qualify required cell/state/source mapping. D0 selects exact passes/format, S0 probes pinned upstream behavior and S2/S3 qualify our fresh/read-back path before reuse. Joint candidate/miter optimization stays downstream; another backend may own a different checkpoint. Stable documentation URLs are not tested version pins.
9. [RFC 8259 JSON](https://www.rfc-editor.org/rfc/rfc8259), [JSON Schema Draft 2020-12](https://json-schema.org/draft/2020-12), [JSON Lines](https://jsonlines.org/) and [RFC 8785 JCS](https://www.rfc-editor.org/rfc/rfc8785) supply interchange/validation/framing/canonicalization foundations. [The JSON brief](json-formats.md) requires actual D0 schemas/examples, strict lexical parsing and exact RTL strings, supported-version rules, bounded offline validation and qualified canonical identity. Inspect the exact selected Go codec/validator/canonicalizer API rather than infer guarantees from a standard's name; IO-* qualifies actual implementations after D0. Backend-native models/traces and SQLite roles remain distinct.

No novelty or patent-clearance claim is needed for this engineering prototype. A larger prior-art or licensing investigation is a separate scope; the plan reuses established mechanisms and records their authors/sources.

SQLite/Go persistence sources and the exact questions to resolve in D0 are collected in [storage.md](storage.md). These include per-connection foreign-key verification, journal/durability and bounded transaction policy, supported backup snapshots and application-owned schema versioning. Pin the actual SQLite runtime version/build and driver/migration dependencies, not merely the Go API name. No driver, final schema or migration library is selected by this planning update.

## Open-source and licensing boundary

| Component | Upstream license to verify at the selected commit |
| --- | --- |
| Go | BSD-3-Clause |
| SQLite engine; selected Go driver/migration dependencies | Verify the SQLite distribution and each separately selected dependency's notices at the pinned versions; do not infer a driver's license from the engine or Go |
| Yosys | ISC |
| SBY | ISC |
| ABC | Permissive UC Berkeley terms in `copyright.txt`; retain exact notice rather than relabeling it MIT |
| Icarus Verilog | GPL-2.0-or-later; inspect bundled portions if redistributing |
| EBMC | BSD-3-Clause |
| Verilator | LGPL-3.0-only OR Artistic-2.0, per upstream notices |
| Original code/docs in this repository | Apache-2.0 |

Initially invoke separately installed tools. Do not bundle their binaries or copy upstream implementation code into this repository as though it were original Apache-2.0 work. A later binary distribution needs its own exact dependency/notice review. This project need not copy Patrick Ostler's reward script; cite the public discussion/repository context separately if desired.
