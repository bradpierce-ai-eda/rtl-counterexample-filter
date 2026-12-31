# Repository working rules

Read `docs/plan.md` for current authority, active slice, supported scope and next action. Read `docs/contract.md` before changing comparison or result behavior.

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
