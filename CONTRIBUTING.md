# Contributing

Start with [the current plan and scope](docs/plan.md). The project is initially a plan and is intended to grow in small end-to-end slices with code, meaningful tests, relevant documentation and measured evidence together.

Please keep these invariants:

- The normal first-version execution profile uses at least two separate worker processes.
- Only a legal original-RTL replayed counterexample can produce `MISMATCH_CONFIRMED`. No witness means no conclusion, not an equivalence pass.
- Preserve complete sequential reset/input prefixes; do not substitute unreachable states or unproven cutpoints.
- Keep native engine crashes outside the coordinator; test actual child/descendant cleanup.
- Record the host, exact source/tool versions, configuration and limits with measurements. Separate planned checks from tests actually run.
- Use original or clearly redistributable RTL. Do not include employer code, private conversation exports, credentials, machine-specific paths or confidential logs.

A useful bug report includes the filter commit, comparison manifest, minimal redistributable RTL, tool versions, exact command, expected versus observed result, and a small sanitized log or witness. Include macOS/architecture and worker count for lifecycle/resource issues.

Before changing semantics, identify the affected contract fields, downstream caches/witnesses and tests. Prefer a small reviewable change over adding several engines or unsupported language features at once. Apache-2.0 covers original contributions; preserve third-party notices and provenance.
