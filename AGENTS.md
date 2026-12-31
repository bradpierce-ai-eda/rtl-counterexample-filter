# Repository working rules

Read `docs/plan.md` for current authority, active slice, supported scope and next action. Read `docs/contract.md` before changing comparison or result behavior.

- Before S0 or any prototype implementation (including executable harnesses/build automation), D0 must have a PASSED receipt bound to the actual reviewed `docs/spec.md`, `docs/contract.md`, `docs/architecture.md` and acceptance-test designs. Missing files, empty templates, this plan's review, and unreviewed drafts do not pass the gate. Current gate state is authoritative only in `docs/plan.md`.
- Bind affected requirement IDs and reviewed design versions before coding. Review behavioral or architectural amendments before implementing them. Deliver code, meaningful tests, affected spec/contract/architecture and user documentation in one coherent change set; explain justified non-impact rather than making meaningless edits. Keep the spec's requirement-to-design/code/test traceability current. Block affected acceptance on drift or stale review evidence.
- Apply `docs/design-principles.md`: prefer mature suitable components over ad hoc replacements unless total added cost or constraints are disproportionate. Record consequential decisions/exceptions in the architecture; favor coherent ownership and thin integration over duplicated state or speculative frameworks.
- SQLite is the preferred persistent operational store. D0 must resolve `docs/storage.md` and the named `DB-*` test designs: identity/schema, driver/connection settings, transactions and file boundaries, recovery/idempotency, migrations, backups and resource limits. The coordinator owns short writes; workers never write the database or hold transactions through engine/replay execution. No silent fallback or second mutable JSON catalog.
- Only after successful independent replay and required artifact publication may the outcome/witness/provenance transaction commit and a confirmed result be delivered. Storage failure is no conclusion with a diagnostic, never a mismatch. A database flag is not proof, and database/file/output-channel operations are not one atomic transaction.
- Keep integration in Go. Invoke verification engines as external processes; no engine library belongs in the coordinator initially.
- The first runnable slice starts two real worker processes and tests their overlap, isolation and cleanup. Do not silently reduce normal execution to one worker.
- Only validated legal original-RTL replay may emit `MISMATCH_CONFIRMED`. Every other search outcome is `NO_CONCLUSION` with a reason.
- Never accept arbitrary-state or unproven-cutpoint mismatches. Preserve full sequential input/reset prefixes.
- Budget preparation, export and replay as well as search. Account for all worker/tool descendants; macOS monitoring is not hard aggregate isolation.
- Add meaningful tests for semantic changes and actual process faults. Run checks appropriate to the active slice and report the host and limits. Do not invent code, tests, benchmark output or Mac execution claims.
- Before editing, inspect current files/HEAD. Preserve history in ordinary commits; read back changes. After interrupted writes/runs, inspect what landed before retrying.
- Keep current status in `docs/plan.md`; link rather than duplicate mutable progress. A completed planning step does not authorize implementation or release beyond the user's request.
- Public files must be self-contained. Do not copy private workspace instructions, conversations, proprietary RTL, secrets or personal machine paths into the repository.
- No agent delegation or external messages are authorized by this file.
