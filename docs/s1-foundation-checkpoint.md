# S1 foundation checkpoint (unpublished, 2027-01-01 Pacific)

**Disposition: S1 IN_PROGRESS / HOLD, NOT PASSED. S2 is not authorized and was not started.**
Published r0.44 baseline: main commit
`6f6d8bc15fafb1da66fa3bc7e7a716ff8c40e1b4`,
tree `f1adbbe7846466d66678f8537e2dea5e1bbfed17`.
The subsequent explicit S1 authorization permits the ordered foundation work in
[the plan](plan.md#s1-can-two-processes-run-and-fail-independently-within-one-budget).
The managed shell could not resolve github.com for a normal clone. The exact 29 baseline blobs
were recovered through repository read access; this is a verified-source working snapshot,
not an actual clean Git clone. The published r0.44 and all D0/S0/Step N/N2 scopes remain unchanged.
No new native RTL search or replay was run. Nothing here is S1 acceptance or a new published revision.

## Observed foundation checks

Managed physical Darwin ARM64 environment, macOS 26.7.5 build 25G450, Go 1.27.5,
Apple clang 21.0.0, GNU Make 4.4.1, Task 3.45.5. GOMAXPROCS=2 and CGO_ENABLED=1 for
each test invocation; package build fanout -p=1 for the combined run. Development
component probes were separate; no aggregate memory or concurrent-worker capacity
claim is made. Managed sysctl memory/CPU queries were denied; retain S0 inventory
as historic, not a new independent resource measurement.

- Go executable SHA-256: `36596af896fb5cf4601a7a061e2df0df2a9367179692a0bf11a230908ffbf972`.
- Preinstalled reviewed Task executable SHA-256: `b88ee0d27aee1a8b051c220a7c4832206ad5c6653f4aee551cd9143da4c9463b`.
  Actual build metadata: Go 1.27.5, command github.com/go-task/task/v3/cmd/task, module
  v3.45.5, checksum h1:yRBbHYnhviveUFuMiNkF99tyHha6QvhNbDEUrQlST1M=.
- Application dependency requirements now in go.mod/go.sum: JCS v1.0.1, mattn SQLite
  v1.14.32, jsonschema/v6 v6.0.2, indirect x/text v0.14.0. Actual Go package
  dependency list matches these versions. Cached modules pass `go mod verify`.
  Full module graph readback remains blocked by absent cached metadata for x/mod
  v0.8.0, x/sys v0.5.0 and x/tools v0.6.0 (no network). No updated dependency or
  mutable replacement used. Offline test/bootstrapping uses the previously verified
  installed module cache, including file-proxy retrieval of cached Task metadata;
  not independently fetched clean-clone provenance.
- Unchanged v1 schema SHA-256
  `15e54e98c9f4dcf94af9717343cf9dc0874e8550ee29f97edcea7662e8a8f970`;
  examples SHA-256 `275ce837193fcee83d9b51c48ddc3f8c6c4f49260cf85e5ffbfb59165a4262f5`.

| Owned lower scope and trace (not completion of named tests) | Actual observation | Boundaries still open |
| --- | --- | --- |
| `adapterapi/value.go`, `internal/core` (R03, R07, R12, R49–51, R55, DL, RP, IO) | Literal binary widths 1,5,64,65,4096 and above-limit refusal; non-palindromic ascending/descending source mapping, mask/target checks; strict offer/deadline/ACK/currentness policy, unknown delivery and closed caller decisions. | Real typed comparison, capability, normalized projections, legal prefix/inspection, proof of ACK provenance, complete caller/AR population and actual ingress tests. Boolean predicate fixtures are not adapter evidence or a result classifier. |
| `internal/wire` (R49–51, IO, GP) | 21 structural positive and 31 published structural/lexical negative examples; duplicate/Unicode/numeric/limits/role pin/ownership, canonical hash vectors, concurrent schema reuse, actual bounded OS pipe LF/EOF/flood/short-write; race and vet pass. | Full cross-field typed domain conversion, semantic projection, immutable schema production embed, real per-direction queue/backpressure timeout, transport fault integration and retained L3/L4. |
| `internal/store/sqlite`, `internal/artifact/local` (R07,R40,R46,R52–54,R57,R60, DB/RC/EF-04/05) | Linked bundled SQLite 3.50.4, DELETE/FK=1/FULL(sync=2)/busy 100ms/cache -8192/fullfsync=1; actual transactional rollback/idempotency/conflict/restart, ownership lock, migration fault, bounded contention, unknown/corrupt DB refusal, verified digest artifacts/private copies and no-clobber, persistent generation revoke/late return/lease. Actual fixture SQL+files and concurrency. | Fixture schema not complete production schema; actual ACK/intent/migration coordinator crash, backup/restore, full/readonly/GC/cap/waiter schedules, complete file/staging/trust and retained consumer checks. No model fidelity or speed claim. |
| `internal/runner`, `internal/platform/darwin` (R13,R17,R47,R48,R57, DL-06/07, GP, EF-07) | Actual waitid/libproc observations; 10 repetitions each of normal direct exit, output flood, TERM-resistant cancel, launch-gap death with child and grandchild: 40 real fixture process groups all complete/reaped in this repeated test. Two gap runs encountered unknown sample, stopped safely and independently established cleanup. Unrelated fixture heartbeat continued. | Inner scoped cancellation, amplified faults across actual worker/coordinator/caller, pressure/identity fault injection and exact allowlisted source staging, native aggregate memory/ownership/capability, external caller and private re-exec. Unknown observation is not measured zero. |
| `Makefile`, `Taskfile.yml`, `tools/task-entry.sh`, `tools/qualify-task-entry.sh` (R43–46, GP/PY-04) | Actual Task bootstrap/repeat from cached pinned module metadata; exact path/version/build-info check, default and same-name file/dir goals, unknown/multi-goal/variable refusal, recipe failure, lock contention and wrong executable/version refusal. Non-network bootstrap with GOPROXY=off failed and invoked no requested task; retry from local cache proxy passed. | Real clean network clone, independent normal Task direct fanout/interruption/leak qualification, full setup/doctor, product runtime dependency and hosted CI; no application yet. |

Actual combined bounded runs (recorded after all authored component edits):
- `make test` via actual GNU Make 4.4.1 -> actual pinned Task 3.45.5 -> `go test -count=1 -parallel=2 -p=1 ./...`: seven current packages PASS.
  Initial combined attempt used a temp path containing `..`, correctly refused by the runner; five tests failed. Corrected environment to clean absolute physical paths, no weakened validation; re-run PASS.
- `go test -race -count=1 -parallel=2 -p=1 ./...`: seven current packages PASS.
- `go vet -p=1 ./...`: exit 0. Owned Go files gofmt-clean.
- `make check`: formatting, vet and component tests executed; exit nonzero at the intentionally unavailable real build (`cmd/rtlfilter` absent).
- `make test-portable`: six current portable component packages pass on Darwin, followed by explicit nonzero incomplete retained domain/caller/external-adapter gate. **Not a substitute for either actual hosted lane.**
- No assembled application, no fake success stub, no hosted workflow execution, no worker connection attempted. No signed-off component readiness. The raw local receipts and exact-source manifest are retained with the working checkpoint.

## Review findings and receiving decisions

Pre-code scoped EF-04, EF-05 and EF-07 decisions were recorded. File-before-SQL, separately bound logical
evidence and intent with one safe transaction, actual acknowledgment distinct from commit, uncertainty
and no contradictory public outcome remain required. Read-only immutable wire snapshots and exact JCS
canonicalization are lower checks, not full semantic projection. Native waitid/owned anchor and libproc
group observation avoid inferring cleanup from a list of known PIDs. Corrections retained: native zombie
anchor requires positive owned non-reaping exit evidence rather than treating ESRCH as an observation
of no descendants; fixtures must be private and clean paths. No change to normative wire or declared
comparison contract. Component and workflow style reviews are scoped, not independent full integration
reviews. In particular, private predicates cannot authorize results; actual proof and consuming interfaces
require remaining implementation. Direct Task concurrency and interrupted install/lock recovery need
further qualification. Module/tool and artifact metadata provenance clean-install work remains.

## Authoritative S1 exits (all remain HOLD)

| Exit | Current disposition |
| --- | --- |
| E1 | Partial lower tests; meaningful complete L1–L4/readiness and actual clean/assembled build missing. |
| E2 | Partial value/wire/timing/refusal policy; full typed domain/current identities, AR/RP/EV and real caller checks missing. |
| E3 | Real fixture DB/files and outer native runner checks; complete DB/ACK crash, source staging, inner process/pressure and independent caller cleanup missing. |
| E4 | Fixture cache generations/leases and file/SQL observations; complete shared-build/waiter/recovery/cap/metadata/caller checks missing. |
| E5 | NOT_RUN: normal two long-lived workers, real overlapping diagnostic jobs, integrated sibling and fault isolation. |
| E6 | Local pin/module/cache/bootstrap and style observations; full graph/clean setup and final glue/combined concurrency checks missing. |
| E7 | Current packages ordinary/race/vet pass; actual caller/coordinator/worker crash/cutoff/partial delivery, all retained tests and real leak/fanout qualification missing. |
| E8 | Partial no-Python Go/Task build/test mechanism; real app/doctor/setup, both hosted portable lanes, actual target clean qualification and full synchronization remain NOT_RUN. |
| PA-01–03 / applicable PA-05 | NOT_RUN: actual separate private-module import and same-factory two-worker re-exec, public L3/L4 suites. |

**Restart:** preserve this draft and exact lower evidence. First repair/complete component coverage and
actual clean-checkout and hosted checks required before affected connection; bind fresh pre-code design
review/readiness where boundaries change. Implement retained fixtures, typed semantics, crash recovery,
producer scheduling, public/private seams and independent caller. Only then connect and qualify normal
two-worker diagnostic assembly; record all S1 exits and report before S2. No further RTL work authorized.
