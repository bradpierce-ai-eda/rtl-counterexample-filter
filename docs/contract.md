# Comparison and witness contract

This is the proposed semantic contract. Implementation progress lives in [plan.md](plan.md).

The required future `docs/spec.md` incorporates this document as its normative comparison/witness definition; `docs/architecture.md` explains how the implementation enforces it. The contract is one part of the product spec. D0 reviews these documents and acceptance-test designs together before implementation. Later semantic changes require affected review before coding, synchronized docs/code/tests, and the invalidation checks in the plan.

## Public results

| Status | Meaning | Consumer action |
| --- | --- | --- |
| `MISMATCH_CONFIRMED` | A concrete legal input trace makes a required output differ between the original reference and candidate under the declared comparison contract, and independent simulation replay observed that difference. | The consumer may reject this candidate under this contract. |
| `NO_CONCLUSION` | No reportable confirmed mismatch completed in this run. The reason distinguishes an unsuccessful search from failure to validate or publish its result. | Continue the existing workflow, for example a testbench or another checker. Do not infer equivalence. |

Reasons distinguish `budget_exhausted`, `bounded_no_bug`, `unsupported`, `tool_failure`, `invalid_witness`, `replay_failure`, `storage_failure`, and `cancelled`. A frontend syntax error can be reported as a diagnostic, but this filter does not turn it into a witnessed functional mismatch. A caller may separately apply its own compile policy.

For combinational designs a witness may be one input vector. For sequential designs it includes the complete legal reset/initialization and input prefix. One witness is enough. A stopped or unsuccessful search says nothing about unsearched inputs or later cycles.

## Comparison manifest

Version and hash a manifest with these fields before search:

- Original source files and content hashes, include files, defines, parameters, top names and port mapping.
- Clock, edge and reset rules; accepted initial conditions; first checked cycle; latency alignment if explicitly supported.
- Input legality and protocol restrictions, with the same executable interpretation in search and replay.
- Required output bits and validity conditions; explicit don't-care treatment. A mask cannot be inferred just to excuse a found mismatch.
- Supported value semantics, widths, signedness, frontend/lowering choices and treatment of memories/black boxes.
- Tool versions, backend profile, seed, resource budget and filter commit for the particular run.

The initial subset uses fully defined, two-state behavior after its prescribed reset, with no unresolved X/Z values in checked inputs/outputs. Search lowering may use binary models only where that faithfully implements the declared subset. Replay uses original RTL; case inequality on an X is not automatically evidence of a specified binary mismatch. Unknown or unsupported semantics yield no conclusion.

A reference implementation supplies comparison behavior; it does not automatically define every allowed behavior of a prose spec. If the comparison contract cannot distinguish required behavior from a reference's incidental choices, exclude that case or explicitly limit the rejection claim to reference mismatch.

## JSON structure, exact values and compatibility

Use versioned JSON objects and published JSON Schemas for structured comparison requests, results and portable witnesses, and bounded JSON Lines for coordinator/worker streams. Original RTL remains in source files; native prepared/search/replay models remain backend-specific artifacts; SQLite remains the operational authority. [json-formats.md](json-formats.md) defines the D0 obligations and later IO-* qualification.

Initial normalized RTL values have an explicit positive width and a binary string of exactly that width, most-significant bit first, preserving leading zeros. No host floating-point value, implicit padding/truncation/sign extension or inferred radix may substitute. D0 fixes literal fields/limits, port/range/lane and supported parameter/type/signedness mappings, metadata integer/units rules, masks and reset/cycle/sampling order. X/Z, omitted bits or unknown observations cannot become binary zeros or don't-cares. Unsupported or incomplete evidence withholds confirmation.

D0 must author/review actual initial schemas and accepted/rejected examples alongside the spec/architecture. Define strict duplicate/Unicode/trailing-data parsing before schema validation, owned typed conversion and explicit cross-field/semantic checks. Bind immutable kind/version schemas and offline dependencies, closed-field/required-feature rules, supported reader/writer/worker versions and compatibility/conversion policy. A schema-valid object is not evidence of legal reachability or a required mismatch. Unsupported versions, ignored correctness fields or a schema/codec success cannot bypass the rejection gate. Keep same-contract normative schema/domain/caller tests unchanged; review genuine test corrections or deliberate version changes before implementation.

## Normalized witness

Proposed versioned fields:

| Field | Required meaning |
| --- | --- |
| `schema_version`, `comparison_hash` | Exact decoding and semantic identity |
| `source_hashes`, `tool_run_id` | Original design identity and generation provenance |
| `steps` | Ordered complete primary-input/reset values, with cycle/edge schedule and bit widths |
| `check_event` | Defined sampling event after settling, not an ambiguous simulator timestamp |
| `output`, `bit`, `reference_value`, `candidate_value` | Required concrete difference observed during replay |
| `legality_evidence`, `replay_record` | Contract checks, simulator/version, observations and successful completed replay |

The decoder must handle bit order, widths, renamed/hierarchical signals, vector slicing and cycle indexing explicitly. Reject missing/contradictory data. Do not drive internal state or accept an arbitrary engine state as an initial state.

## Rejection gate

The shared core owns this policy and its public result/reason interpretation. [Search adapters](interfaces.md) return proposals and structured search outcomes; replay adapters return observations and completion evidence. Their capability contracts must satisfy the comparison's requirements before dispatch. The core checks normalized identities, legality, full prefix, required bits/sampling and replay observations, then coordinates the artifact/store/delivery sequence below. An adapter cannot bypass this gate with its own verdict or silently weaken a constraint. Faithful frontend lowering, trace conversion and replay scheduling remain adapter obligations, checked by their contract tests.

1. Check exact comparison/source identity and parse the complete bounded witness.
2. Reconstruct the legal full primary-input prefix. Check restrictions and required-bit validity.
3. Replay original RTL in a fresh simulator process under the prescribed schedule. Do not replay only the optimized AIG or use internal register forces to skip reachability.
4. Check the expected required concrete output mismatch and successful completion of replay. Partial output, engine log text or a simulator crash is insufficient.
5. Publish required immutable artifacts under the reviewed file/durability policy, then commit the current attempt's final outcome, validated-witness association and validation provenance in one SQLite transaction through the coordinator. Only after successful commit report `MISMATCH_CONFIRMED` and cancel redundant searches for that candidate. Required persistence failure yields `NO_CONCLUSION` with `storage_failure` through an available diagnostic channel.

For simultaneous proposals, validation may produce several valid witnesses; retain one deterministically by a declared ordering if practical. Do not promise identical first-witness discovery under parallel scheduling. A no-conclusion result from one search must not cancel another useful search before the shared budget ends.

Original-RTL replay checks witnesses using a different tool path; it is not mathematical protection against all frontend, simulator or harness bugs. Small exhaustive fixtures and negative controls test this trusted boundary. The project must describe this engineering guarantee at the strength its model and validation support.

The [storage brief](storage.md) supplies D0's consistency/recovery/migration obligations. SQLite protects record transactions; ordinary artifact files and result-delivery channels need explicit publication/reconciliation. A stored validation flag cannot replace replay evidence. Recoverable result identities and deduplication must handle commit-before-delivery crashes without an exactly-once-delivery claim. This revision adds design requirements; no database implementation or D0 acceptance is implied.

## Budgets and isolation

A job's elapsed budget covers strict decoding/schema/domain validation, preparation, cache validation/load/copy/shared-build waiting, search, witness export/encoding and replay. Reserve a replay allowance; stop initiating new search when it would consume that allowance. If validation cannot finish, return no conclusion. A run also has an explicit overall deadline and budgets for memory, processes/threads, output and disk, including bounded schema reuse, framing/canonicalization and diagnostics. Charge a shared physical preparation once in run totals while retaining each waiting job's actual elapsed latency.

The coordinator, two worker processes and all tools share the total budget. Per-engine limits alone are insufficient. A worker/tool failure must not convert to a success or terminate unrelated work. macOS memory sampling is approximate; the prototype promises tested cleanup behavior within a measured envelope, not a hard VM boundary.

Cached input sequences can be tried early for a compatible spec/contract, but a cache hit is never a rejection without current-source replay. Cache metadata must prevent stale contract/source assumptions and unsafe concurrent writes.

[Prepared-reference caching](reference-cache.md) is a separate search optimization. Its key binds effective reference/preparer dependencies and any baked-in semantics, while each result still binds the current candidate and full comparison/run/attempt identity. Both workers may load one compatible immutable bundle into private working designs. No prepared model, metadata readiness or previous validation can replace original-RTL replay or the rejection/publication gate. Missing/corrupt/incompatible preparation must be diagnosed and rebuilt or bypassed only through a qualified bounded fresh path; required result persistence cannot be bypassed.
