# Native 8 GB Mac setup and resource plan

This is a setup plan, not an installation claim. The current project state is in [plan.md](plan.md).

The target is a MacBook Neo with Apple A18 Pro and 8 GB unified memory. Use native Darwin/ARM64 tools. No GPU workload or VM rental is required for the initial counterexample-filter prototype. Docker/Linux guests are optional future compatibility work and add overhead; they are not the starting dependency.

[Retargetability is required in D0](interfaces.md#retargetability-and-initial-platform-scope): keep core policy/contracts OS-neutral and Mac mechanisms behind adapters. This document supplies the initial host recipe and configurable resource profile; it is not a universal hardware assumption. Linux and other OS/CPU targets remain deferred until their own native qualification. Same-contract ports preserve common tests/callers unchanged and add platform-specific setup/native checks; the initial prototype does not need a second OS implementation.

D0 may first perform only the plan's bounded upstream-tool feasibility preflight under execution authorization, recording actual Mac facts or explicit reviewed hypotheses. Project implementation/harness/build automation still waits for the reviewed D0 pass. S0 then binds/rechecks selected native prerequisites, reusing applicable preflight evidence; application components and assembly follow the card workflows in S1/S2. Discoveries changing behavior/boundaries reopen affected review before code and synchronize this recipe/tests.

The SQLite driver/library, migration mechanism and journal/durability policy are selected in D0 and checked on the native target in S0/S1. Keep working databases and sidecars in a local ignored data directory (for example `.local/`); share consistent backups/exports with required artifacts. Bound connection/cache/batch resources and account for database, journal/checkpoint and disk costs within the existing two-worker envelope. No database server, VM, ORM or second mutable catalog is a starting requirement.

[Prepared references](reference-cache.md) use that same indexed store and immutable artifact policy. D0 selects the candidate-independent checkpoint/key and shared-build/retention rules; S2 qualifies real preparation/readback and both-worker reuse before enabling it. One cold build serves interested jobs through existing admission; no unaccounted third heavy producer. Each worker loads its own working model, so shared disk preparation can still cost memory twice. Include validation/load/copy/I/O/wait and prewarming in the measured envelope. Demonstrate warm real-job overlap separately from cold shared-build waiting; do not reduce the default worker count.

[JSON schemas and exact values](json-formats.md) add bounded parsing/validation/encoding and schema compile/reuse costs to the same envelope. D0 reviews actual schemas/examples and fixes data/version/value rules plus selected Go facilities; S1 qualifies real strict codecs/offline validator/framing before the two-worker application, and S2/S3 qualify native RTL mapping. Keep large traces/models in bounded referenced files, schema dependencies local/pinned and caches finite. S5 measures both workers' allocations, copies, frame/file I/O and diagnostics; no serialization-speed or memory-fit claim follows from choosing JSON.

## First native gate

[Make is the planned developer entry point](go-packages.md#make-entry-point-and-task-recipes). D0 fixes the Task pin and bootstrap/forwarding contract; S0 records the actual Mac Make/shell/Go prerequisites, and S1 qualifies the shim/Task recipes after D0. Use an explicit qualified Task path, including when Go's install directory is absent from PATH. Test failed/repeated bootstrap and Make multi-goal/Task concurrency without multiplying heavy builds or normal two-worker runs. S6 verifies the clean-clone `make` workflow; this amendment installs no tool and creates no executable automation.

Keep imported modules/vendor/copied source and native tool source read-only under [the ownership policy](../CONTRIBUTING.md#owned-code-dependencies-and-generated-output), using D0's selected versions/build recipes and source-integrity checks. Put writable build/generated/run artifacts in the declared output locations; an upstream build does not authorize local source patches. Style/format commands select our authored files only. Regenerate our project outputs from reviewed inputs with pinned tools in a disposable check tree, then compare and qualify them; do not run a blanket rewrite across dependency or generated source. Source-integrity/command-scope negative tests use isolated fixtures, not alterations to the user's installed dependencies or shared module cache.

After D0, standalone component unit/contract/caller harnesses may use the helper processes their checks require. Qualify the actual runner/monitor/store and later search/replay components before application wiring, within the host budget. These isolated tests are distinct from the first normal filter assembly, which still starts two real workers and proves overlap/isolation/cleanup. An eventual system pass cannot replace missing prior component readiness. Follow the [four-level/readiness policy](testing.md#four-required-testing-levels) and requalify changed components before retrying an integration-driven boundary amendment.

Resolve [Go package/build choices](go-packages.md) in D0 before this gate. S0 records the actual minimum Go/compiler/cgo and selected-release prerequisites; S1–S3 run project package integration through the two-worker path. Source builds must document any selected driver's C-compiler requirement separately from running a prepared binary. Pin development/generator tools and keep their regeneration/build costs separate from runtime costs. The telemetry adapter must expose missing samples and metric units; gopsutil snapshots do not prove complete child discovery, and native SQLite allocations are not capped by Go heap settings. Bound integration-test concurrency so testscript/parallel tests do not multiply active two-worker runs beyond the host budget. See the GP-* designs in [testing.md](testing.md#go-package-qualification-test-designs-required-in-d0).

1. Check actual macOS version, ARM64 architecture, available memory and developer tools. Record Go and C/C++ compiler versions and binary paths.
2. Verify current upstream installation/build instructions for Icarus Verilog, Yosys, SBY and ABC. Check which ABC executable Yosys/SBY actually selects; bundled and standalone versions can differ.
3. Install/build one component at a time with a conservative build-job count. Record versions/commits in `tools/versions.lock`. Do not publish an untried combined Homebrew command as the tested recipe.
4. Run tiny native compile/simulate/search/export/replay probes. Verify binary architecture and port/bit/cycle mapping. SBY needs Python for its own runner; the project coordinator and adapters remain Go.
5. In S1, qualify the core and initial leaf/diagnostic components independently before connecting the two-worker supervisor; prove overlap using a barrier. In S2, qualify search/replay and extensions before integration, then repeat with two real small comparisons.

ABC `&sim4` may need a pinned source build. It is an optional search backend until its exact witness path passes. EBMC is a later optional independent frontend; upstream provides a Mac Homebrew formula, but A18/native installation and export still require a local smoke test.

## Starting execution profile

These are initial Mac profile values, not constants in shared-core correctness or universal settings. Another host needs explicit configuration and qualified units/measurement/limit behavior, while normal execution retains at least two workers.

| Knob | Proposed starting point | Evidence needed to retain it |
| --- | --- | --- |
| Worker processes | 2, required for the first runnable slice | Distinct PIDs and overlapping useful work |
| Jobs per worker | 1 | Bounded descendant/thread count and clean shutdown |
| Engine parallelism | 1 thread where supported | Actual tool thread behavior recorded |
| Aggregate monitored RSS threshold | About 3 GiB for the entire filter process tree | Actual pressure/peak observations on the 8 GB host; adjust visibly |
| Active-job memory allowance | About 1 GiB each, with reserve for coordinator/frontends | Observed aggregate fit; engine-specific caps where available |
| Comparison time budget | 30 seconds through reportable readiness, including required file publication and acknowledged commit; start with roughly 5 seconds reserved for replay/finalization | Record replay/readiness/terminal handoff/cleanup separately; full batch wall time includes final handoff/cleanup and observed overruns; tune reserve visibly |
| Initial designs | Tiny combinational and short bounded single-clock fixtures | Sound lowering, quick replay, controllable memory |
| SQLite resources | Small schema; bounded connections/cache/witness and measurement batches, resolved in D0 | Native driver/version/settings, commit/query/checkpoint overhead and aggregate host pressure measured in S1/S5 |
| Prepared-reference resources | One admitted producer per key, immutable bounded disk cache, two private loads | RC-* fresh/read-back, invalidation, cancellation and reader-safe cleanup qualification; S5 actual cold/warm/fresh costs, two-worker overlap and memory/pressure |
| Builds during tests | No concurrent heavyweight builds | Reproducible measurements and useful headroom |

The job deadline determines on-time reportable confirmation; overall run/lifecycle limits also bound result handoff and cleanup. A filesystem/SQL operation may overrun or have uncertain completion: withhold an on-time confirmation, reconcile durable state and record the overrun rather than assume rollback or a hard instantaneous cutoff. Default fixed benchmarks use an identified frozen witness bank independently of reference-cache warmth; reset arms/replicates and record bank preparation/update and publication/commit costs under the evaluation protocol. Required durable pre-output intent acknowledgment is also inside readiness. Apply the same offered-arrival clock and arrival/backpressure policy in comparison arms; preserve all unadmitted/pending dispositions. The initial native pilot uses trusted inspected fixtures and qualified independent source contexts/observations. Private folders/process-group cleanup cannot establish arbitrary-untrusted-RTL containment; no such support is claimed.

RSS thresholds are monitored stop policies, not an OS-enforced aggregate hard limit. macOS may compress memory and sampling may miss spikes. `GOMEMLIMIT`, if used, affects Go's managed memory behavior and does not cap external solver/frontend processes. Avoid calling a configured budget a guarantee that the host cannot run out of memory.

If two admitted jobs exceed the measured envelope, reduce their size/depth/engine allowance and rerun with two. If a particular case cannot fit, return no conclusion for it. Do not silently convert the normal profile to one worker. A later request for larger models can be evaluated separately from proving the small two-worker prototype.

## Proposed user workflow once implemented

`doctor` reports host/tool availability and capability gaps. `run` accepts a comparison manifest and uses two workers by default. `replay` checks a saved witness against its exact original sources. `bench` records reproducible correctness/resource measurements. Exact command lines belong here after the corresponding implementation and clean-clone test; none of these commands exists in the initial plan-only repository.
