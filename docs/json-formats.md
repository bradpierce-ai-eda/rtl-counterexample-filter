# JSON formats, RTL values and compatibility: D0 design brief

This is an accepted planning input to [D0](plan.md#d0-are-the-product-spec-and-architecture-reviewed-before-implementation). It requires actual versioned JSON Schemas, value/compatibility definitions and test designs to be authored and reviewed with the spec/contract/architecture before implementation. It is not the completed schema set, a selected codec/validator version, a passed D0 review or executable qualification. Current authority lives in [plan.md](plan.md).

## Formats have distinct roles

| Material | Initial format and ownership |
| --- | --- |
| Reference and candidate source | Original Verilog/SystemVerilog files and identified dependencies; source text is not converted into a JSON circuit description |
| Comparison request and individual result | Versioned JSON objects; schemas define structure and the spec/contract defines meaning |
| Portable normalized counterexample | Versioned JSON with exact RTL values, complete input/reset prefix and explicit mapping/sampling identity; large traces may be bounded referenced files |
| Coordinator and worker stream | Size-bounded JSON Lines, one complete versioned object per line; large models/traces travel by verified artifact reference |
| Durable operational state | SQLite under the existing coordinator-owned store, including schema/contract provenance where relevant; JSON exports are derived interchange, not another catalog |
| Prepared reference and native search/replay traces | Qualified backend-specific files, potentially RTLIL and native witness/waveform formats; JSON metadata and adapters do not force a universal engine representation |
| Benchmark export | Versioned JSON/CSV snapshots initially; Parquet is a possible later bulk-analytics export, not a worker protocol |

Protobuf, TOML and TOON are not initial alternate encodings of the same API. A later need for generated clients, human-edited settings or LLM prompt compression can justify a scoped design decision and adapter, with its own compatibility/qualification evidence. Do not add several interchangeable codecs just to demonstrate an interface.

## D0 must produce the actual schema baseline

Author the initial JSON Schema documents and non-executable accepted/rejected examples in proposed `schemas/` and fixture locations, with final paths bound in D0. These are design artifacts, permitted alongside spec authoring; codec code, executable project harnesses and native qualification still follow the gate. Do not add empty schema files in this planning amendment.

The actual spec/contract owns field meanings and semantic requirements. The schema set is normative for each version's structural constraints. The architecture owns parsing/validation order, codec and validator selection, domain conversion, framing, bounds and error handling. Resolve inconsistencies before acceptance; neither Go struct tags nor generated output may silently redefine the schema or semantics. Reuse shared definitions for bit values, identities and messages rather than copy competing definitions.

D0 must bind:

- Exact dialect/vocabularies (Draft 2020-12 is the preferred starting point), immutable schema identifiers/versions and bundled dependency hashes. Record `$schema` and `$id` on schema documents, distinguishing them from instance `kind`/`schema_version` fields. Select a schema by the supported kind/version table, not a caller-controlled URL.
- Complete initial request/result/witness/worker schemas and any supported export/bundle metadata schema; envelope fields, required data, allowed branches/status combinations, types, bounds, units, absent versus null semantics and additional-property rules. Define which structural and cross-field checks are enforced outside JSON Schema.
- Strict decoder and maintained schema-validator/compiler choices under [Go package selection](go-packages.md), exact intended versions/minimum Go/build/license basis and qualification designs. Pin any generation and commit its reviewed inputs/outputs. A handwritten JSON Schema engine is not required.
- Offline schema resolution: use only the pinned bundled schema graph, with bounded compilation and validation. A `$ref`, schema identifier or `format` name cannot trigger arbitrary network reads or unreviewed code. State which `format` checks are assertions; do not assume every validator enforces annotations.
- Concrete independent accepted/rejected fixtures, original lexical bytes where necessary, expected normalized domain values/diagnostics, exact caller/schema baseline and [IO-01–IO-12](testing.md#json-and-rtl-encoding-qualification-designs-required-in-d0) assignments. D0 reviews designs and examples; actual executable results remain NOT_RUN.

## Parse strictly before schema and semantic validation

Use RFC 8259 JSON with an explicit stricter application profile. Require valid UTF-8 and Unicode scalar strings, exact case-sensitive field names, one top-level object and no BOM, comments, trailing commas or extra trailing values. Reject duplicate member names at every nesting level after decoding escapes, including `kind` and `\u006bind`. A schema validator operating on an already-collapsed object cannot recover a discarded duplicate.

Bound input bytes, nesting, strings, collections, decoded allocations and diagnostics before allocating from untrusted lengths. Parse into a temporary owned representation and publish it to the application only after every required check succeeds. An error must not leave a partially decoded request or stale reused struct in circulation. Distinguish missing, null, false, zero and empty values as the reviewed field contract requires; never invent default constraints, reset values or output masks.

Validate the supported kind/version and pinned schema, then perform explicit domain/cross-field checks and qualified capability matching before tool dispatch. For example, JSON Schema may constrain a bit string's alphabet and width range, but equality between its length and another field, agreement with a particular port, legal reachability and required-output interpretation need additional checks. Codec/validator success cannot confirm a mismatch. The shared core still owns legality, full prefixes, masks/sampling, result classification and required replay/publication.

Malformed initial requests are diagnosed before admission under D0's CLI/input-error policy. Malformed worker returns or witness artifacts affect their bound attempts and use the existing no-conclusion/failure policy. Define those mappings and recovery without introducing an equivalence or malformed-input-as-mismatch result.

## Exact initial RTL value representation

Use an explicit positive width and a binary string of **exactly that many bits**, most-significant bit first. Preserve leading zeros. The initial wire representation has one alphabet (`0` and `1`) and one bit order; do not accept unsized decimal numbers, host floating point, implicit truncation/sign extension, `0b`/`0x` prefixes, separators or several guessed radices as equivalent spellings. D0 fixes the literal field names, limits and shared schema definition.

Illustrative value objects, not the complete future request schema:

```json
{"width":5,"bits":"00001"}
```

```json
{"width":5,"bits":"11111"}
```

The second is the same five bits whether the bound RTL type interprets them as unsigned 31 or signed negative one. Signedness and type come from the explicit supported declaration/parameter contract; the codec must not change the bits based on a host integer conversion. HDL parameter overrides also need explicit supported kind/width/signedness rules rather than frontend inference from an untyped JSON number. Unsupported parameter types remain outside the initial subset.

D0 defines port identities, packed dimensions/ranges and the map from normalized bit position to source index. For a normalized W-bit value, string position zero represents bit W-1, and normalized bit zero is the least-significant bit. An ascending source range does not reverse numeric significance by accident: for `[0:7]`, normalized bit zero maps to source index 7; for `[7:0]`, it maps to index 0. Define supported packed-array flattening and any lane order explicitly; unsupported shapes cannot be guessed. Test non-palindromic values so an accidental reversal is visible.

Masks use explicit matching widths and a declared meaning for every bit. D0 defines input completeness, event/cycle ordering, reset prefix, sampling units and required-bit validity under the comparison contract. X/Z or missing replay observations cannot be coerced to zero, omitted bits or don't-cares. Preserve a diagnostic/structured unsupported or unknown observation and withhold confirmation under the supported two-state contract. Supporting four-state interchange later needs an explicit versioned extension and tests.

Metadata integers such as widths, counts and cycle indices have reviewed finite field bounds and units within the interoperable exact range from -(2^53-1) to 2^53-1 (with narrower sign/range limits per field); use strings where a larger exact identifier/counter is required. D0 defines numeric lexical normalization, accepting only exactly valid values before typed conversion and canonicalization. Test exponent/fraction spellings, boundaries and near-integer values explicitly; conversion through `float64` must not round an invalid value into a valid count. Measured fractional metrics, where supported, have a separate finite-number/units/missing-data definition and never encode RTL bits.

## Compatibility is explicit acceptance, not silent field dropping

Published schema versions are immutable. D0 defines a supported reader/writer matrix for requests, results, worker messages, witnesses and persisted/exported data, plus exact version identifiers and evolution rules. Schema dialect, data version, semantic comparison contract, worker protocol, prepared-model/key format and SQLite migration version have different meanings; define their relationships rather than reuse one global number.

Initially use closed records. Reject unknown fields, kinds, required features and unsupported versions instead of silently dropping them; define unknown status/reason handling so an older reader cannot mistake it for a confirmed or successful result. If D0 reserves a bounded annotation extension area, it must be explicitly non-semantic. A new assumption, reset rule, mask or required capability cannot hide there.

An additive field is compatible only where the old/new reader/writer rules and tests establish it. A newer minor-looking version is not automatically accepted by an older strict reader. Record allowed conversions with independent expected semantics; never silently downgrade a requirement. A same-contract implementation replacement runs the retained normative schema/domain fixtures, expectations, applicability and callers unchanged. Deliberate wire or semantic changes require affected review and a new compatibility/test baseline before implementation; preserve old suites for versions still supported. A genuine baseline defect follows the existing explicit correction process.

D0 specifies worker startup/version agreement before dispatch, deterministic diagnostics for incompatible data, and recovery of persisted records without reinterpreting old bytes as the current version. SQLite migration does not itself upgrade a witness or justify reusing validation. Current-source replay remains mandatory wherever a saved input sequence is tried again.

## Canonical meaning and artifact bytes have separate identities

Pretty printing, object-member order and equivalent permitted escapes must not accidentally change a semantic comparison or preparation key. Define a versioned normalized identity projection and canonical encoding in D0, using RFC 8785 JCS as the preferred established basis where its input restrictions fit. Qualify the actual implementation with published expected vectors; ordinary JSON marshaling is not evidence of JCS conformance.

Perform strict parsing and exact domain normalization before canonicalization. Wide RTL values remain strings and bounded integer metadata must be exact; JCS's numeric model cannot restore precision already lost by a decoder. Preserve semantically meaningful array order, source dependency closure, exact source-file byte hashes, bit widths, signed/type metadata and the three identity scopes in [reference-cache.md](reference-cache.md). A candidate-only or envelope-only change cannot unnecessarily partition reference preparation; an effective baked-in dependency must change its key.

An immutable artifact's content identity still hashes its actual bytes. Two differently formatted JSON files can have the same normalized semantic identity and different artifact hashes. State which identity each operation needs, including absence/default normalization, schema/contract binding and domain separation. An encoding/version change invalidates only the dependent eligibility, readiness and measurements according to the reviewed mapping; it never relabels historical provenance or bypasses current-source replay.

## Framing, ownership and resource qualification

D0 binds reviewed clock origins, elapsed units, deadline eligibility and separate replay/readiness/commit/handoff/cleanup observations under the contract; missing or pending phase evidence is not zero time. Initial schema designs must also represent applicable benchmark bank-snapshot/mode/update-policy identities separately from prepared-reference keys. These are operational/measurement meanings, not RTL numeric encodings or a second correctness policy. DL/WB checks reuse the strict IO and supported caller/version baseline. Specify separate evidence/terminal intent/original eligibility/handoff state, nonterminal unresolved-recovery diagnostics, offered/ingress/admitted/not-started/terminal dispositions and paired workflow-arm/stage identities. No pending delivery becomes a new confirmed outcome, and an unadmitted case cannot disappear from an offered population. Bind exact independent elaboration-context/observation identity and input-trust scope without accepting caller-controlled tool commands. RP/AR/EV and revised DB-05/DL-05 extend the planned baseline, not implemented wire versions. Include the versioned comparison authority, eligibility evidence and actual caller decision-window/acceptance/fallback observations where applicable; complete framed current result validation precedes caller action. Nonterminal/transport observations are not extra terminal filter statuses. RP-05, DL-06 and EV-04 reuse the existing schema/IO/caller baselines. Bind RP-06 deterministic eligibility and DL-07 launch/registration and uncertain cleanup observations where applicable; EV-05 budget/comparator identities/raw versus confirmed outcomes and EV-06 full-sample screening reason/effort and eligible-offered mapping reuse existing benchmark schema/records. No new public filter status. Represent EV-07/08 stage/profile/order and actual accepted versus no-conclusion/censored, complete costs, and optional RC-13 distinct artifact identity/state or fresh compile in existing versioned evidence. RP-07 causal predicate authority/sampling and legal prefix remain semantic core checks, not schema success.

Worker writers emit compact JSON objects followed by LF, with embedded newlines escaped. Readers bound each frame and decoded content; an empty line, log text, malformed object or unterminated final IPC frame is not a usable message. D0 defines line-ending acceptance, partial-read/EOF behavior, message IDs, ordering, backpressure and bounded error/cleanup policy. Keep protocol output separate from bounded diagnostic streams. A missing newline must not create an unbounded buffer or hang.

Use the existing runner/protocol and store/artifact seams. Wire DTOs, schema-validator types and raw native trace formats stay below the small consumer interfaces; the core gets owned domain values and structured failures. A JSON Lines stream is not a new operational journal. Compile/cache only the bounded pinned schema set, qualify concurrency/ownership of the selected library and account for both workers, validation, encoding/copying, schema memory, file I/O and diagnostics in the shared budget. Schema reuse does not imply an unlimited dynamic cache or a common model in RAM.

D0 may gather bounded upstream-only feasibility facts before final acceptance; S0 then binds/rechecks selected native prerequisites and reuses still-applicable evidence. Project codec/harness/adapter implementation remains after D0. S1 independently qualifies strict codecs, schema handling, framing and compatible callers before wiring the first two-worker application. S2 qualifies real requests/results/witness conversion and cache identity with original-RTL replay; S3 adds full sequential/index mapping; S4 reuses unchanged contracts with new adapters; S5 measures costs and exports; S6 exercises the published schema/examples and compatibility/replay workflow from a clean clone. Run applicable IO-* with the existing AD/GP/DB/RC suites and all four testing levels, in dependency order before the relevant application connection.

## Primary basis to pin and recheck

- [RFC 8259](https://www.rfc-editor.org/rfc/rfc8259): JSON syntax, Unicode, duplicate-name interoperability and numeric limits.
- [JSON Schema Draft 2020-12](https://json-schema.org/draft/2020-12): structural validation, bundled schema documents and explicit format vocabularies.
- [JSON Lines](https://jsonlines.org/): UTF-8 records and newline framing; our IPC profile adds object, size and completion requirements.
- [RFC 8785](https://www.rfc-editor.org/rfc/rfc8785): established canonicalization with explicit input/numeric restrictions.
- [Go JSON](https://pkg.go.dev/encoding/json) and [JSON v2](https://pkg.go.dev/encoding/json/v2): inspect actual selected Go release/API/defaults rather than assume duplicate-name or numeric behavior.
- [Go JSON Schema validator candidate](https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6): evaluate dialect, loaders, number/error behavior, limits and exact release under the package/readiness policy. Source availability is not qualification.
