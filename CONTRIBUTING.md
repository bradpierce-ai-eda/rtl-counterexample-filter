# Contributing

Start with [the current plan and scope](docs/plan.md). The project is initially a plan and is intended to grow in small end-to-end slices with code, meaningful tests, relevant documentation and measured evidence together.

Before implementation, D0 requires a complete initial-scope `docs/spec.md` and `docs/architecture.md`, reviewed against the comparison contract and acceptance-test designs. The receipt identifies exact versions, findings, repairs and any remaining limits. A document's existence or a green CI run does not replace this review. The current gate state lives in the plan; this planning update does not create or accept those future documents.

Before coding a change, identify its requirement IDs and reviewed spec/architecture baseline. Review changed behavior or design first. Include code, tests, affected spec/contract/architecture and user/developer documentation in the same PR or coherent linked commit series. Keep the spec's traceability section aligned with actual components and named checks; record expected outcomes and actual test status. When a document/test is unaffected, explain why the existing treatment remains sufficient. A fix restoring already reviewed behavior need not invent a new requirement, but must include the relevant regression evidence. Missing documentation/tests or unresolved drift blocks completion of the affected change.

Follow [the architectural principles](docs/design-principles.md): reuse strong maintained foundations when they fit, unless their total added cost or constraints are disproportionate. Explain consequential custom replacements and dependency tradeoffs in the architecture. SQLite is the preferred durable operational store; D0 must review [the storage brief](docs/storage.md) and its named failure tests. Storage/migration changes need compatibility, transaction/recovery and backup/restore evidence appropriate to the change, alongside schema/driver versions and affected requirement IDs. Keep live databases/journals local; publish portable sanitized exports and versioned migration source.

Please keep these invariants:

- Follow [Go package selection and qualification](docs/go-packages.md): D0 reviews dependency/version/build/license/role decisions and GP-* designs. Later changes include pins, reviewed SQL/generator inputs, generated adapter code, affected docs and real dependency checks together. Keep generated/vendor types below the thin interfaces and correctness policy in the shared core. Bind upgrade evidence to exact versions/platform; test dependencies and goroutine checks do not certify native process cleanup.
- Follow [the interface brief](docs/interfaces.md): consumer-defined contracts, explicit qualified capabilities and shared-core correctness policy. Changes to an adapter must update affected capability/provenance definitions and applicable AD-* contract evidence. Keep vendor formats, SQL objects and platform process mechanics below their boundaries. Fault adapters test core reactions; enabled production adapters also need real-tool/driver tests.
- The normal first-version execution profile uses at least two separate worker processes.
- Only a legal original-RTL replayed counterexample can produce `MISMATCH_CONFIRMED`. No witness means no conclusion, not an equivalence pass.
- Preserve complete sequential reset/input prefixes; do not substitute unreachable states or unproven cutpoints.
- Keep native engine crashes outside the coordinator; test actual child/descendant cleanup.
- Record the host, exact source/tool versions, configuration and limits with measurements. Separate planned checks from tests actually run.
- Use original or clearly redistributable RTL. Do not include employer code, private conversation exports, credentials, machine-specific paths or confidential logs.

A useful bug report includes the filter commit, comparison manifest, minimal redistributable RTL, tool versions, exact command, expected versus observed result, and a small sanitized log or witness. Include macOS/architecture and worker count for lifecycle/resource issues.

Before changing semantics, identify the affected contract fields, downstream caches/witnesses and tests, and follow the plan's design re-review and invalidation rules. Prefer a small reviewable change over adding several engines or unsupported language features at once. Apache-2.0 covers original contributions; preserve third-party notices and provenance.
