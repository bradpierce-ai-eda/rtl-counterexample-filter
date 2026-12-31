# Persistent operational records: D0 design brief

This document defines planning requirements for D0 under [the woven plan](plan.md) and [architectural principles](design-principles.md). It is an input to the required future spec and architecture, not a completed schema, driver selection, implemented database, or accepted D0 review.

## Preferred store and ownership

SQLite is the preferred authoritative store for durable operational records. D0 must adopt it unless a reviewed, concrete fit or disproportionate-cost finding justifies a different choice under the architectural principles. An accepted deviation must reconcile the contract, architecture and test designs in the affected D0 review before implementation; it is not a runtime fallback. Do not silently substitute a directory of mutable JSON records, a second live catalog, or an unnecessary multi-backend framework.

| Material | Home and role |
| --- | --- |
| Comparison identities; runs and attempts; tool/configuration provenance; outcomes and reasons; validation history; small normalized witnesses; cache eligibility; bounded benchmark measurements; artifact references | SQLite, with a small schema and explicit relationships |
| Prepared-reference keys, context/format provenance, producer/readiness/invalidation records, artifact identities and bounded cache measurements | Indexed SQLite metadata under the coordinator's existing write boundary; separate from witness eligibility and current validation |
| Original RTL snapshots/references, large traces, generated models and bounded diagnostic logs | Per-job or immutable artifact files; database rows identify required artifacts by identity and role |
| Worker messages, comparison input, imports and public JSON/CSV exports | Versioned interchange; exports are derived snapshots, not a parallel mutable source of truth |
| Spec, architecture, code, migrations, original fixtures and published benchmark evidence | Git; live databases, journals and working artifacts stay local/ignored |

The coordinator owns the database write path and serializes short transactions. Workers send versioned messages and do not write the database directly. Two workers continue search concurrently; no transaction spans tool execution or independent replay. Keep resource/deadline enforcement in the supervisor, with bounded persistence buffers and explicit backpressure, rather than putting scheduling or per-vector simulation activity into SQL.

## What D0 must specify and review

The [Go package brief](go-packages.md) supplies driver alternatives and goose/sqlc candidates. D0 chooses one initial production driver and a proportionate migration/query mechanism, with exact intended versions, runtime/compiler/build requirements and pinned generation when used. Generated query code and SQL/driver types stay inside the store adapter; coherent domain transactions and shared-core correctness/publication policy remain intact. GP-02/03 reuse the real DB-* suite for schema/query agreement, per-connection settings, cancellation, migrations, backup and recovery. A code generator or mock cannot establish runtime SQLite behavior.

Use the [operational-store boundary](interfaces.md) to expose coherent domain operations, not SQL objects or table-by-table CRUD. For example, committing a validated attempt outcome must include its witness association and provenance in one operation/transaction; compatible-witness lookup returns candidates for current-source validation. The shared core owns correctness, allowed application transitions and publication ordering; the adapter implements transactional enforcement, constraints and recovery mechanics. D0 defines both sides together. Contract tests use the real selected SQLite driver as well as fault adapters; no second production store is required.

| Concern | Required design decision and invariant |
| --- | --- |
| Store contract and capabilities | Domain inputs/results, identity/idempotency and transaction guarantees, failure/compatibility/durability semantics, and capability qualification; keep driver/SQL types and transaction choreography below the boundary while preserving core-owned correctness policy. |
| Schema and identity | Define comparison/run/attempt/result/witness/validation/artifact relationships, stable IDs, semantic hashes, field types/units, NULL meanings, uniqueness and required foreign keys. Retries have separate attempt identities. A saved row is not evidence of a valid witness. |
| Driver and library | Select and pin a maintained Go SQLite driver and actual SQLite library version/build, with native ARM64, license, build footprint, cancellation, transaction and backup support considered. Use a small explicit persistence boundary; an ORM or general service is not a prerequisite. |
| Connection policy | Bound pool/cache/statement resources and busy waits. Enable and verify foreign-key enforcement on every relevant connection. Choose and read back journal mode, synchronous/durability settings and, if applicable, WAL checkpoint policy. Record the actual runtime library and effective settings. |
| Coordinator ownership | Define exclusive ownership for a working database, bounded admission/writes and safe startup/shutdown. Concurrent startup must resolve safely without a home-grown distributed locking service. Never hold a database write lock for an engine's lifetime. |
| Transactions and transitions | Define allowed attempt/result transitions, idempotency keys, duplicate/late-message handling and terminal publication. Commit the current attempt's outcome, validated-witness association and validation provenance together. Uniqueness and relational constraints complement application checks. |
| Required external artifacts | Classify essential replay material separately from optional diagnostics. Specify staging, validation, immutable publication, flush/durability policy, and identity checks before a transaction may reference required files. SQLite does not atomically commit ordinary external files. |
| Failure behavior | Define storage failure diagnostics, cancellation and time limits. If required persistence or artifact publication fails, do not emit `MISMATCH_CONFIRMED`; return/report no conclusion with `storage_failure` through an available diagnostic channel. No silent fallback to another mutable store. |
| Recovery and retention | Reconcile unfinished attempts, orphaned staging/final files and required-file references. Do not assume a saved PID is still the same live process. Define bounded retry/resume, retention and cleanup rules that preserve referenced evidence. |
| Migrations and compatibility | Select established migration tooling or a documented equally proportionate use of proven facilities. Keep versioned SQL/history in Git, with a schema version distinct from result/protocol versions. Define supported upgrades, migration ownership/quiescence, backups, transactional boundaries and interrupted-upgrade recovery. Refuse an unsupported newer schema safely; no automatic destructive downgrade. |
| Backup, restore and export | Use a supported SQLite snapshot/backup method and account for essential external artifacts. Validate restored schema, relationships and artifact identities before reuse. Copying only an open database's main file is not the backup procedure. Define portable exports, import validation and provenance. |
| Queries and growth | Identify actual lookup/report queries and indexes, including compatible witnesses and matched benchmark attempts. Bound witness/measurement payloads and batches; record storage/commit/query overhead and growth within the 8 GB/disk envelope. |
| Prepared-reference reuse | Resolve [reference-cache.md](reference-cache.md): dependency-complete reference keys distinct from full comparison identity, immutable bundle hashes/mappings, one current producer per key, ready/publication transitions, stale returns, invalidation, bounded fresh fallback and active-reader-safe eviction. Use indexed lookup and existing file/SQL recovery; no transaction spans builds/waits/tools and no alternate catalog. |

D0 places normative user-visible persistence/diagnostic/compatibility behavior in `docs/spec.md`, the schema and mechanisms in `docs/architecture.md`, and named acceptance/fault designs in `docs/testing.md`. Cross-reference these requirements rather than creating competing definitions. Resolve initial-schema, transaction-boundary, failure, recovery and migration-policy decisions before implementation; actual native operation and measurements remain later evidence.

## Publication and recovery walkthroughs required in D0

1. **Normal result:** search proposes a witness; legality and original-RTL replay succeed; required external artifacts are finalized under the selected durability policy; one database transaction commits the result, small witness/association and validation record; only then is the confirmed result delivered.
2. **Crash before commit:** staged/unreferenced artifacts may exist, but no uncommitted or pending record is accepted as a confirmed result. Recovery inspects actual database/file state and applies the reviewed retry/cleanup policy.
3. **Crash after commit, before delivery:** recover the same committed result identity. Delivery retries must be idempotent or deduplicable; a database commit cannot provide exactly-once delivery across a separate output channel.
4. **Duplicate, late or stale worker return:** bind comparison, run and attempt identities and the current transition; deduplicate or reject it without overwriting a newer attempt or adding a second public outcome.
5. **Missing or altered essential artifact:** withhold affected replay/cache/result use and diagnose the identity failure. Do not discard unrelated valid records or mistake a missing optional log for invalid essential evidence.
6. **Interrupted migration or failed restore:** keep the database in a known supported state or stop with explicit recovery instructions. Preserve histories and confirmed witness provenance; never infer successful upgrade from a version number alone.

SQLite's own journal/transaction recovery handles database mechanics; our code reconciles application attempts and external artifacts. Tests that kill a process do not establish power-loss durability. D0 must state the intended durability model and assign appropriate later evidence, without claiming that our harness revalidates every SQLite guarantee.

## Required test designs and implementation slices

Before connecting storage to the application, qualify its initial coherent operations in a standalone real-SQLite harness with meaningful adapter units, shared contract cases and preserved caller expectations under [L1–L4](testing.md#four-required-testing-levels). Separately, core units use controlled store failures to check that confirmation is withheld. Reuse the DB-* designs: a fake tests the core's reaction, while actual transaction/recovery tests qualify the store. New storage operations qualify before their receiving slice integrates them. Same-contract driver changes retain the contract/caller baseline unchanged; a boundary amendment follows reviewed requalification before another integration attempt.

D0 must bind expected outcomes and injection points for schema/constraint checks, two-worker simultaneous results, interrupted transactions, each database/file/delivery boundary above, bounded busy/locked/full/unwritable/corrupt-store handling, supported migration paths and newer-schema refusal, interrupted migration, backup/restore, and export/query correctness. Include property/invariant checks where useful, with independent expected records and no false confirmed mismatch. Tests and host claims stay NOT_RUN until executed.

S1 independently qualifies minimal store/migration/recovery and fixture-based preparation metadata/lifecycle operations before the two-worker assembly. S2 qualifies real prepared bundles, shared-build/readiness and concurrent private loads before cache integration, then exercises actual validated-witness publication and crash boundaries. Use applicable RC-* with AD/DB/GP tests; a preparation row cannot certify model semantics or witness validation. S3 extends state/reset mapping. S4 adds indexed compatible-witness lookup with current-source replay. S5 measures indexed cache/report growth and queries complete benchmark populations; S6 verifies upgrade/restore, cold/warm reuse, invalidation and documented cleanup from a clean environment. Optional prepared-artifact eviction must preserve essential source/replay evidence for committed results.

## Upstream basis to pin and recheck in D0

- [SQLite transactions](https://www.sqlite.org/transactional.html): reuse transactional record updates; external file/output channels need their own protocol.
- [SQLite foreign keys](https://www.sqlite.org/foreignkeys.html): enable and verify enforcement per connection; do not rely on defaults.
- [SQLite WAL](https://www.sqlite.org/wal.html): consider single-writer behavior, checkpointing and same-host/local-file requirements when choosing journal mode; WAL is not mandatory for this prototype.
- [SQLite backup](https://www.sqlite.org/backup.html): choose a supported consistent snapshot method, then account for referenced external artifacts.
- [SQLite PRAGMAs](https://www.sqlite.org/pragma.html): verify effective settings and distinguish application-owned schema versioning from SQLite internals.
- [Go `database/sql`](https://pkg.go.dev/database/sql): standard API and connection/transaction behavior; a separately selected driver supplies SQLite access.
