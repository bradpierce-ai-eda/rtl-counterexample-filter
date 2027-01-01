# S0 native upstream feasibility receipt

**Date:** 2026-12-31. **Run:** s0-2026-12-31-neo. **Scope:** observed trusted tiny upstream probes on the physical MacBook Neo, not application code, production security, formal proof, two-worker runtime or comparative benchmark. Starting verified main `158b0ec13c12fef07a146b9366e3b7fe7dd0b1ba`. Observations were supplied by the host operator, inspected against the predeclared fixtures and commands. No authoring-host result is represented as a physical Mac measurement. Personal paths and host identifiers omitted.

The exact reproducible upstream commands and earlier observations are in [native setup Steps A–L](../../../docs/macos.md), with pins in the [native version lock](../../../tools/versions.lock). D0's approved requirements/contracts/oracles remain in [the D0 evidence](../../../docs/d0-evidence.md#bounded-s0-probes-not-executed-hypotheses-for-receiving-slices). S0 records upstream support at actual scope. S1 onward owns application/component tests. No result here is an application verdict.

## Observations A–K

| Step | Actual bounded observation |
| --- | --- |
| A–C | Native macOS 26.7.5, ARM64, 8 GiB RAM, six logical CPUs, 62 GiB free at inventory. Apple developer tools, separate Homebrew prerequisites, official Go 1.27.5 checksum and native Task 3.45.5 build metadata verified. Exact Icarus 13.0 ARM64 bottle checksum and executable hashes verified; no local source patch. |
| D | GNU timeout returned 124 on smoke; independently compiled same-named T2 originals. 0/1/7/14 agree, 15 differs: ref 1, cand 0. 36 KiB probe; reference initial compile 0.27 s, candidate 0.01 s, sim 0.00 s displayed; no matching residual processes. |
| E–F | Exact clean Yosys/ABC/cxxopts checkouts; C++17 and zlib link check. Serial out-of-tree build 934.23 s, reported maximum RSS 1,100,513,280 bytes; install 1.92 s. Source trees clean, actual ARM64 executables and system library versions recorded, 1.2 GiB build tree/47 MiB install/59 GiB disk free. One-time installation, not runtime cost. |
| G–H | T2 fresh and independently loaded checkpoint at a=15/14 matched independent expected y=1/0. Separately prepared original RTL pair (ref AND, candidate zero), composed shared-input miter, raw SAT a=1111; separate identical-original control no model and no artifact. Same prepared reference reused without byte change. No proof credit. |
| I | Actual Step H witness and checkpoint hashes verified, separately compiled original reference/candidate/control replayed a=1111 -> 1/0/1 and DONE. Compile 0.07/0.00/0.00 s; simulation 0.01/0.00/0.00 s. Clean exact SBY source staged. |
| J | Private Click 8.1.8 wheel/SBY installation and converter launch passed; ABC bmc3 rejected combinational network (child rc=0, SBY ERROR rc=16, no trace, 0.14 s). Retain direct SAT for combinational; no error-to-mismatch or proof. |
| K | Independent original T4 reset/data prefix and all-zero control passed; raw sequential ABC bmc3 bounded depth 4 FAIL rc=2, AIGER map -> Yosys trace and VCD, no SMT solver. Raw named rst,d frames (1,0),(0,1),(0,0), third frame observes previous transition. Actual independently observed two-edge original q=0/0 then 1/0; all-zero q=0/0. No internal init forcing. SBY direct run 0.23 s, RSS 23,953,408 bytes, direct footprint 19,218,720 bytes. |

Steps G–I measured direct T2 SAT/prepare/load stages individually at 0.00–0.02 s displayed, plus separately compiled original replay; these timings are not one end-to-end accepted-result measurement. Earlier exact fixture/model/raw export hashes and actual commands are in the linked native record; no reconstructed missing logs are claimed.

## Actual Step L: remaining observations

All six EDA binary/launcher hashes rechecked OK. Private Click version check passed. Serial direct upstream commands ran to final disk snapshot. Expected oracles were established by the inspection before execution (T1/T5/T6/T7/T8 and legal baseline, see Step L). Process snapshot checks completed with no matching residuals, not proof of full process-tree isolation. 340 KiB disposable probe, 59 GiB available disk at end. Zero swaps *reported by the timed invocations*, not a host pressure measurement.

| Case | Actual observation | Disposition |
| --- | --- | --- |
| T1 easy | Separate reference/candidate preparation and composed SAT model: in_a=0000, gold_y=0, gate_y=1, trigger=1. All three reported 0.00 s, maximum RSS 10,895,360 bytes. | Raw proposal only; simple truth table validates the expected polarity, but no independent engine-witness replay was run for T1. Actual T2 replay remains the demonstration. |
| T5 range/sign | Both signed [0:3] and [3:0] checkpoints preserved signed input width 4, ascending had `upto`, descending did not. Both readback models give y=10 at a=1001 and y=01 at a=0010. Yosys internal positions 0 and 1 correspond to different source indices for each variant; decimal display 9 is not signed-number semantics. All four stages 0.00 s displayed; max RSS 10,731,520 bytes. | Support for exact illustrative bit-position/metadata handling, not general mapper qualification. Always use exact-width bit strings. |
| T6 hidden X | Trusted a transition: a=1, hidden_q=x, y=0, DONE. Compile 0.02 s, simulation 0.00 s. | Ineligible despite known y. Do not confirm a discrepancy from binary required outputs alone. |
| T7 race | Writer-first declaration order: d=1 q=1 y=0; reader-first: d=1 q=1 y=1, both DONE. Compile/simulate 0.00 s displayed. | Unsupported regardless of observed binary values; ordering changed actual output. |
| T8 contexts | Same byte-identical dut.sv with separate include dirs defines differing VAL; ref a=1111 y=1, cand y=0, separately compiled with same trusted observer and DONE. 0.00 s displayed. | Actual original context isolation example; future staging/closure checks still required. |

### Step L artifact identities (SHA-256, relative to local probe)

| Artifact | SHA-256 |
| --- | --- |
| t1/ref.sv | cbd296c9f625d395aedc9f16bd9015a20b840b6b852278cbf9af5bedc6261005 |
| t1/cand.sv | f5bd5804ebc72c8e91438f4541f371a63c6302f72670a60423fde6d46f0f9682 |
| t1/ref.il | c9a85a6b0be8b4e42a9d059dc602c9d921cacc158701dc74ad790928297d2fce |
| t1/cand.il | 66fa936326ae5bec4309c87ba704ffecf0a68b4edd4d0bd316a526559ba53d23 |
| t1/easy.json | 808806c0484e43dc763a1fa728775a636680823c3f952832277012f91d5e5c4a |
| t5/ascending.sv | 0903de6ff2c24df59e846f1832f551cbd3abe068b25e2301a44810806268c0a6 |
| t5/descending.sv | ef6f5417f86416d0e60deb25877e3acd4061585d28688e455be46af1d6a47b39 |
| t5/ascending.il | 88d7e354d69c591070ed497ed00cbbce21a24a07281e93e67be6d5c2db41ae31 |
| t5/descending.il | ff1784fd5d0bcd83a4bb3673de662d2571467d8f917bb9ae04d70b8f2600f245 |
| t6/hidden.sv | b777c2ba941c45269a443326fdb5b9373096f5174f264f3a2b44109e343a608f |
| t7/writer-first.sv | 2f902028a6316e0859811a6cc1688034d1be84df1fe4e82b7da5902c31233f7b |
| t7/reader-first.sv | 08f52519878535fb7569616651cd300e9e0d92ac37ce2f663cc4ffcef4cef1db |
| t7/trusted_tb.sv | fc534f20e07fb443f81f99c6aebe0a409c4bad4d7d4e8aa8bf22d2ec46305e84 |
| t8/reference/dut.sv and candidate/dut.sv | e54f389c27e2db74547221412e771a7edbc3a53036d1d190f0692b38481eaa77 |
| t8/reference/inc/defs.vh | fbacdd37f263f2abd23f0c9038f72164ab8d3d2a2e480320e0948709b949fe05 |
| t8/candidate/inc/defs.vh | 8f0284fb63fcd33a3a897b8619dd9b564800767177f62e2af5704f12042151c7 |
| t8/trusted_tb.sv | 01dfd9b1845382ea0a7f3cabd021c47e77d034050aba59f131e716e55be7967a |
| t2/reference/dut.sv | 10126dfc0705c745c6963645e3a93075002ca76b24e97a4a5459c3291db5d49f |
| t2/candidate/dut.sv | 37ce996359e271a2265d6a780562f8dd00e2ef8e45551027c393fc82c6e06d02 |
| t2/trusted_tb.sv | ebe615c05cc279a81871376edb8b89a4e26134c78daa899195f4f056ddddd395 |

Exact commands emit the fixtures in [Step L](../../../docs/macos.md#step-l-terminal-commands). T2 baseline Step L has a separately formatted equivalent source pair and observer, not falsely treated as byte-identical with the earlier T2 search files.

### T2 fixed-stimulus direct simulation, EV-05 preliminary cost

Each invocation includes both independent original compilations and simulations, exact output comparisons for stimuli 0,1,7,14, and separate bounded cleanup observation. Limit applies to one complete invocation; measured `time -l` is not aggregate whole-tree or caller-confirmation time. Both outputs report y=0 at each vector and DONE. A syntactically successful baseline misses the rare a=15 discrepancy already independently observed in Step I.

| Wall budget, s | External status | Reported elapsed s | Reported max RSS bytes | Reported peak footprint bytes |
| ---: | ---: | ---: | ---: | ---: |
| 0.25 | 0 | 0.03 | 4,915,200 | 1,212,728 |
| 1 | 0 | 0.03 | 4,931,584 | 1,212,728 |
| 5 | 0 | 0.03 | 4,898,816 | 1,212,728 |
| 30 | 0 | 0.03 | 4,915,200 | 1,212,728 |

No accepted-confirmation latency from product, no comparative result against exhaustive/random differential simulation, no matched same-fixture all-budget formal comparison, no EQY (absent on selected host), no proof credit. T2 direct bounded SAT and T4 bounded sequential profile are actual witness-first upstream paths (EV-08 feasibility); no profile comparison or tuning result. Optional ABC `&sim4 -h` output explicitly said unknown command although status 0, hence unavailable in the selected bare invocation; no proof of absence from every possible ABC configuration, no extra install. RC-13 optional independent compiled-reference reuse not taken forward: fresh separate compilation baseline retained; no assumption of speedup. These dispositions deliberately leave comparisons and broader profile qualification to the existing receiving slices.

## Native Go prerequisite evidence (H1/H7, GP-01/10)

Step L reported go1.27.5 darwin/arm64, GOOS=darwin, GOARCH=arm64, CGO_ENABLED=1, CC=clang, CXX=clang++, GOTOOLCHAIN=local, Task 3.45.5; C header syntax check completed. A disposable metadata-only module with the three exact D0 pins downloaded all modules with the official Go proxy/checksum DB in 6.28 s (reported max RSS 33,406,976 bytes), and listed module graph in 0.00 s. No application module, code or package compile; the observed graph is not the final set of linked packages. Direct source license/minimum metadata reviewed at exact pins; transitive license headers inspected at corresponding source tags/commits. An actual linked package/driver/SQLite version/build tags and redistribution notice set will be checked in S1 before using the components. Source-level bundled SQLite `3.50.4` (not system Python SQLite 3.51.0), [exact header](https://github.com/mattn/go-sqlite3/blob/v1.14.32/sqlite3-binding.h#L145-L150) and [driver cgo declaration](https://github.com/mattn/go-sqlite3/blob/v1.14.32/sqlite3.go#L8-L36) inspected: default bundled engine, no libsqlite3 build tag planned. No actual SQLite SQL/driver behavior, ABI or dialect qualification claim.

| Observed graph module | Version | Reported minimum Go (blank = not shown) | Source license basis |
| --- | --- | --- | --- |
| [go-spew](https://github.com/davecgh/go-spew/blob/v1.1.0/LICENSE) | v1.1.0 | | ISC |
| [regexp2](https://github.com/dlclark/regexp2/blob/v1.11.0/LICENSE) | v1.11.0 | 1.13 | MIT |
| [jcs](https://github.com/gowebpki/jcs/blob/v1.0.1/LICENSE) | v1.0.1 | 1.15 | Apache-2.0 |
| [go-sqlite3](https://github.com/mattn/go-sqlite3/blob/v1.14.32/LICENSE) | v1.14.32 | 1.19 | MIT (bundled SQLite separate source notices) |
| [go-difflib](https://github.com/pmezard/go-difflib/blob/v1.0.0/LICENSE) | v1.0.0 | | BSD-3-Clause |
| [jsonschema/v6](https://github.com/santhosh-tekuri/jsonschema/blob/v6.0.2/LICENSE) | v6.0.2 | 1.21 | Apache-2.0 |
| [objx](https://github.com/stretchr/objx/blob/v0.1.0/LICENSE) | v0.1.0 | | MIT |
| [testify](https://github.com/stretchr/testify/blob/v1.7.0/LICENSE) | v1.7.0 | 1.13 | MIT |
| [golang.org/x/text](https://github.com/golang/text/blob/v0.14.0/LICENSE) | v0.14.0 | 1.18 | BSD-3-Clause |
| [gopkg.in/check.v1](https://github.com/go-check/check/blob/20d25e280405/LICENSE) | v0.0.0-20161208181325-20d25e280405 | | BSD-2-Clause |
| [gopkg.in/yaml.v3](https://github.com/go-yaml/yaml/blob/9f266ea9e77c/LICENSE) | v3.0.0-20200313102051-9f266ea9e77c | | MIT for listed ported files, Apache-2.0 remaining files |

Actual disposable graph checksums (not future authoritative project go.sum):

```text
github.com/davecgh/go-spew v1.1.0 h1:ZDRjVQ15GmhC3fiQ8ni8+OwkZQO4DARzQgrnXU1Liz8=
github.com/davecgh/go-spew v1.1.0/go.mod h1:J7Y8YcW2NihsgmVo/mv3lAwl/skON4iLHjSsI+c5H38=
github.com/dlclark/regexp2 v1.11.0 h1:G/nrcoOa7ZXlpoa/91N3X7mM3r8eIlMBBJZvsz/mxKI=
github.com/dlclark/regexp2 v1.11.0/go.mod h1:DHkYz0B9wPfa6wondMfaivmHpzrQ3v9q8cnmRbL6yW8=
github.com/gowebpki/jcs v1.0.1 h1:Qjzg8EOkrOTuWP7DqQ1FbYtcpEbeTzUoTN9bptp8FOU=
github.com/gowebpki/jcs v1.0.1/go.mod h1:CID1cNZ+sHp1CCpAR8mPf6QRtagFBgPJE0FCUQ6+BrI=
github.com/mattn/go-sqlite3 v1.14.32 h1:JD12Ag3oLy1zQA+BNn74xRgaBbdhbNIDYvQUEuuErjs=
github.com/mattn/go-sqlite3 v1.14.32/go.mod h1:Uh1q+B4BYcTPb+yiD3kU8Ct7aC0hY9fxUwlHK0RXw+Y=
github.com/pmezard/go-difflib v1.0.0 h1:4DBwDE0NGyQoBHbLQYPwSUPoCMWR5BEzIk/f1lZbAQM=
github.com/pmezard/go-difflib v1.0.0/go.mod h1:iKH77koFhYxTK1pcRnkKkqfTogsbg7gZNVY4sRDYZ/4=
github.com/santhosh-tekuri/jsonschema/v6 v6.0.2 h1:KRzFb2m7YtdldCEkzs6KqmJw4nqEVZGK7IN2kJkjTuQ=
github.com/santhosh-tekuri/jsonschema/v6 v6.0.2/go.mod h1:JXeL+ps8p7/KNMjDQk3TCwPpBy0wYklyWTfbkIzdIFU=
github.com/stretchr/objx v0.1.0 h1:4G4v2dO3VZwixGIRoQ5Lfboy6nUhCyYzaqnIAPPhYs4=
github.com/stretchr/objx v0.1.0/go.mod h1:HFkY916IF+rwdDfMAkV7OtwuqBVzrE8GR6GFx+wExME=
github.com/stretchr/testify v1.7.0 h1:nwc3DEeHmmLAfoZucVR881uASk0Mfjw8xYJ99tb5CcY=
github.com/stretchr/testify v1.7.0/go.mod h1:6Fq8oRcR53rry900zMqJjRRixrwX3KX962/h/Wwjteg=
golang.org/x/text v0.14.0 h1:ScX5w1eTa3QqT8oi6+ziP7dTV1S2+ALU0bI+0zXKWiQ=
golang.org/x/text v0.14.0/go.mod h1:18ZOQIKpY8NJVqYksKHtTdi31H5itFRjB5/qKTNYzSU=
gopkg.in/check.v1 v0.0.0-20161208181325-20d25e280405 h1:yhCVgyC4o1eVCa2tZl7eS0r+SDo693bJlVdllGtEeKM=
gopkg.in/check.v1 v0.0.0-20161208181325-20d25e280405/go.mod h1:Co6ibVJAznAaIkqp8huTwlJQCZ016jof/cbN4VW5Yz0=
gopkg.in/yaml.v3 v3.0.0-20200313102051-9f266ea9e77c h1:dUUwHk2QECo/6vqA44rthZ8ie2QXMNeKRTHCNY2nXvo=
gopkg.in/yaml.v3 v3.0.0-20200313102051-9f266ea9e77c/go.mod h1:K4uyk7z7BCEPqu6E+C64Yfv1cQ7kz7rIZviUmN+EgEM=
```

### Task developer executable source/build provenance

Step B actual `go version -m` reported go1.27.5 darwin/arm64, CGO_ENABLED=1, GOARM64=v8.0, executable module github.com/go-task/task/v3 v3.45.5 h1:yRBbHYnhviveUFuMiNkF99tyHha6QvhNbDEUrQlST1M=. Task's [go.mod](https://github.com/go-task/task/blob/v3.45.5/go.mod) minimum Go 1.24.0 and [MIT license](https://github.com/go-task/task/blob/v3.45.5/LICENSE) were reviewed. The 55 locally reported dependency versions below have corresponding exact archive checksums in the [pinned upstream go.sum](https://github.com/go-task/task/blob/v3.45.5/go.sum) (blob 0db225ad1ca813edde5fd078db7b98c0ddebcfa7); these rows pair native observed build-list versions with source-pinned checksums, not newly computed local checksums. Task is used as an external developer program, not shipped in our product or linked into its module; its upstream dependency license notices remain in the external installation. Recheck actual local Task build metadata and executable identity at S1 setup. No full transitive Task redistribution audit is asserted; redistribution is not planned.

```text
dario.cat/mergo v1.0.0 h1:AGCNq9Evsj31mOgNPcLyXc+4PNABt905YmuqPYYpBWk=
github.com/Ladicle/tabwriter v1.0.0 h1:DZQqPvMumBDwVNElso13afjYLNp0Z7pHqHnu0r4t9Dg=
github.com/Masterminds/semver/v3 v3.4.0 h1:Zog+i5UMtVoCU8oKka5P7i9q9HgrJeGzI9SA1Xbatp0=
github.com/ProtonMail/go-crypto v1.1.6 h1:ZcV+Ropw6Qn0AX9brlQLAUXfqLBc7Bl+f/DmNxpLfdw=
github.com/alecthomas/chroma/v2 v2.20.0 h1:sfIHpxPyR07/Oylvmcai3X/exDlE8+FA820NTz+9sGw=
github.com/chainguard-dev/git-urls v1.0.2 h1:pSpT7ifrpc5X55n4aTTm7FFUE+ZQHKiqpiwNkJrVcKQ=
github.com/cloudflare/circl v1.6.1 h1:zqIqSPIndyBh1bjLVVDHMPpVKqp8Su/V+6MeDzzQBQ0=
github.com/cyphar/filepath-securejoin v0.4.1 h1:JyxxyPEaktOD+GAnqIqTf9A8tHyAG22rowi7HkoSU1s=
github.com/davecgh/go-spew v1.1.1 h1:vj9j/u1bqnvCEfJOwUhtlOARqs3+rkHYY13jYWTU97c=
github.com/dlclark/regexp2 v1.11.5 h1:Q/sSnsKerHeCkc/jSTNq1oCm7KiVgUMZRDUoRu0JQZQ=
github.com/dominikbraun/graph v0.23.0 h1:TdZB4pPqCLFxYhdyMFb1TBdFxp8XLcJfTTBQucVPgCo=
github.com/dustin/go-humanize v1.0.1 h1:GzkhY7T5VNhEkwH0PVJgjz+fX1rhBrR7pRT3mDkpeCY=
github.com/elliotchance/orderedmap/v3 v3.1.0 h1:j4DJ5ObEmMBt/lcwIecKcoRxIQUEnw0L804lXYDt/pg=
github.com/emirpasic/gods v1.18.1 h1:FXtiHYKDGKCW2KzwZKx0iC0PQmdlorYgdFG9jPXJ1Bc=
github.com/fatih/color v1.18.0 h1:S8gINlzdQ840/4pfAwic/ZE0djQEH3wM94VfqLTZcOM=
github.com/fsnotify/fsnotify v1.9.0 h1:2Ml+OJNzbYCTzsxtv8vKSFD9PbJjmhYF14k/jKC7S9k=
github.com/go-git/gcfg v1.5.1-0.20230307220236-3a3c6141e376 h1:+zs/tPmkDkHx3U66DAb0lQFJrpS6731Oaa12ikc+DiI=
github.com/go-git/go-billy/v5 v5.6.2 h1:6Q86EsPXMa7c3YZ3aLAQsMA0VlWmy43r6FHqa/UNbRM=
github.com/go-git/go-git/v5 v5.16.3 h1:Z8BtvxZ09bYm/yYNgPKCzgWtaRqDTgIKRgIRHBfU6Z8=
github.com/go-task/slim-sprig/v3 v3.0.0 h1:sUs3vkvUymDpBKi3qH1YSqBQk9+9D/8M2mN1vB6EwHI=
github.com/go-task/template v0.2.0 h1:xW7ek0o65FUSTbKcSNeg2Vyf/I7wYXFgLUznptvviBE=
github.com/golang/groupcache v0.0.0-20241129210726-2c02b8208cf8 h1:f+oWsMOmNPc8JmEHVZIycC7hBoQxHH9pNKQORJNozsQ=
github.com/google/uuid v1.6.0 h1:NIvaJDMOsjHA8n1jAhLSgzrAzy1Hgr+hNrb57e+94F0=
github.com/jbenet/go-context v0.0.0-20150711004518-d14ea06fba99 h1:BQSFePA1RWJOlocH6Fxy8MmwDt+yVQYULKfN0RoTN8A=
github.com/joho/godotenv v1.5.1 h1:7eLL/+HRGLY0ldzfGMeQkb7vMd0as4CfYvUVzLqw0N0=
github.com/kevinburke/ssh_config v1.2.0 h1:x584FjTGwHzMwvHx18PXxbBVzfnxogHaAReU4gf13a4=
github.com/klauspost/compress v1.18.0 h1:c/Cqfb0r+Yi+JtIEq73FWXVkRonBlf0CRNYc8Zttxdo=
github.com/klauspost/pgzip v1.2.6 h1:8RXeL5crjEUFnR2/Sn6GJNWtSQ3Dk8pq4CL3jvdDyjU=
github.com/mattn/go-colorable v0.1.13 h1:fFA4WZxdEF4tXPZVKMLwD8oUnCTTo08duU7wxecdEvA=
github.com/mattn/go-isatty v0.0.20 h1:xfD0iDuEKnDkl03q4limB+vH+GxLEtL/jb4xVJSWWEY=
github.com/mitchellh/hashstructure/v2 v2.0.2 h1:vGKWl0YJqUNxE8d+h8f6NJLcCJrgbhC4NcD46KavDd4=
github.com/pierrec/lz4/v4 v4.1.22 h1:cKFw6uJDK+/gfw5BcDL0JL5aBsAFdsIT18eRtLj7VIU=
github.com/pjbgf/sha1cd v0.3.2 h1:a9wb0bp1oC2TGwStyn0Umc/IGKQnEgF0vVaZ8QF8eo4=
github.com/pmezard/go-difflib v1.0.0 h1:4DBwDE0NGyQoBHbLQYPwSUPoCMWR5BEzIk/f1lZbAQM=
github.com/puzpuzpuz/xsync/v3 v3.5.1 h1:GJYJZwO6IdxN/IKbneznS6yPkVC+c3zyY/j19c++5Fg=
github.com/sajari/fuzzy v1.0.0 h1:+FmwVvJErsd0d0hAPlj4CxqxUtQY/fOoY0DwX4ykpRY=
github.com/sergi/go-diff v1.3.2-0.20230802210424-5b0b94c5c0d3 h1:n661drycOFuPLCN3Uc8sB6B/s6Z4t2xvBgU1htSHuq8=
github.com/skeema/knownhosts v1.3.1 h1:X2osQ+RAjK76shCbvhHHHVl3ZlgDm8apHEHFqRjnBY8=
github.com/spf13/pflag v1.0.10 h1:4EBh2KAYBwaONj6b2Ye1GiHfwjqyROoF4RwYO+vPwFk=
github.com/stretchr/objx v0.5.2 h1:xuMeJ0Sdp5ZMRXx/aWO6RZxdr3beISkG5/G/aIRr3pY=
github.com/stretchr/testify v1.11.1 h1:7s2iGBzp5EwR7/aIZr8ao5+dra3wiQyKjjFuvgVKu7U=
github.com/u-root/u-root v0.15.1-0.20251014130006-62f7144b33da h1:Vst9Tvq3G6f6pYBvxy7coi2arDsnOZ3Mkj8MkNarSK8=
github.com/u-root/uio v0.0.0-20240224005618-d2acac8f3701 h1:pyC9PaHYZFgEKFdlp3G8RaCKgVpHZnecvArXvPXcFkM=
github.com/xanzy/ssh-agent v0.3.3 h1:+/15pJfg/RsTxqYcX6fHqOXZwwMP+2VyYWJeWM2qQFM=
github.com/zeebo/xxh3 v1.0.2 h1:xZmwmqxHZA8AI603jOQ0tMqmBr9lPeFwGg6d+xy9DC0=
go.yaml.in/yaml/v4 v4.0.0-rc.3 h1:3h1fjsh1CTAPjW7q/EMe+C8shx5d8ctzZTrLcs/j8Go=
golang.org/x/crypto v0.39.0 h1:SHs+kF4LP+f+p14esP5jAoDpHU8Gu/v9lFRK6IT5imM=
golang.org/x/net v0.41.0 h1:vBTly1HeNPEn3wtREYfy4GZ/NECgw2Cnl+nK6Nz3uvw=
golang.org/x/sync v0.18.0 h1:kr88TuHDroi+UVf+0hZnirlk8o8T+4MrK6mr60WkH/I=
golang.org/x/sys v0.38.0 h1:3yZWxaJjBmCWXqhN1qh02AkOnCQ1poK6oF+a7xWL6Gc=
golang.org/x/term v0.37.0 h1:8EGAD0qCmHYZg6J17DvsMy9/wJ7/D/4pV/wfnld5lTU=
gopkg.in/warnings.v0 v0.1.2 h1:wFXVbFY8DY5/xOe1ECiWdKCzZlxgshcYVNkBHstARME=
gopkg.in/yaml.v3 v3.0.1 h1:fxVm/GzAzEWqLHuvctI91KS9hhNmmWOoWu0XTYJS7CA=
mvdan.cc/sh/moreinterp v0.0.0-20251109230715-65adef8e2c5b h1:vTpx76nZDTP/BAGnnhEXYjM+8nPKe9+I86qCErBvjCw=
mvdan.cc/sh/v3 v3.12.0 h1:ejKUR7ONP5bb+UGHGEG/k9V5+pRVIyD+LsZz7o8KHrI=
```

## S0 acceptance and FP-04 investment disposition

**PASS at upstream feasibility scope; CONTINUE to scoped S1 only on further execution authority.** This is an engineering investment decision, not evidence of useful production yield. Tiny search/preparation and independent Icarus replay consume a small fraction of the nominal 30 s budget on these examples; T2 fixed baseline 0.03 s misses a known witness; T4 actual raw export 0.23 s. A working short baseline and concrete export are enough to justify implementation of qualified foundations (not to bypass S2 gate). Cold installation cost is separate. Resource fit of two simultaneous worker processes, process containment/death/cleanup, queue/IPC/codec/SQLite/reporting/replay costs, exact end-to-end deadline and applicability unknown. No broad security or coverage claim; narrow inspected trusted inputs only. Stop/review if S1 required contracts fail or if actual S2 two-worker economics and accepted-witness evidence do not justify S3. EQY and ABC optional unavailable as described; no comparative advantage claim or need for a paid VM.

| Exit | Disposition and receiving evidence |
| --- | --- |
| S0-E1 | PASS: D0 r0.21 baseline with scoped r0.24 Icarus, r0.26 Yosys and r0.32 mode-specific amendment; A–L actual native target and reviewed scope. Explicit remaining unobserved product/runtime premises belong to S1–S6. |
| S0-E2 | PASS: Yosys/ABC/Icarus ARM64 binary and witness/SBY native Python launchers, actual T2 composed model, T3 no model, T4 mapped prefix, T5 metadata and T6/T7 limitations; selected required upstream mode paths demonstrated at tiny scope. Combinational ABC rejected; optional experiment absent. |
| S0-E3 | PASS: T2 immutable checkpoint roundtrip/compose/repeated load, independent original replay witness, T4 actual export + independently observed matching legal reset prefix; T5 ascending/signed and T8 separate include contexts; RP-05/06 negative cases. FP-04 preliminary continue, EV-05 simple direct baseline at four caps and explicit missing LEC arm; EV-08 actual witness-first bounded profiles, RC-13 fresh compile negative/deferred disposition. No generic mapping, cache/replay or comparator readiness. |
| S0-E4 | PASS: observed exact Go/Task/toolchain/cgo/compiler prerequisites and dependency metadata; verified native source integrity, separate writable builds, source-review licenses and bundled SQLite header/API prerequisite. Product effective linked SQLite version, package/API/fault tests, actual Task recipes and stable tool binary identity qualify in S1. |
| S0-E5 | PASS at documentation/receipt scope: observed tool/version manifest, exact upstream commands and sanitized receipts, scoped reviews and shell syntax checks, retained contracts/oracles and receiving gates. No authored application code, generated code, or tests to review/execute yet. |

S1 consumes the reviewed version-bound documents, immutable v1 schema/fixture contracts, [lock](../../../tools/versions.lock) and this evidence. Start with the Make/Task shim, independently qualify foundations with L1–L4 and actual dependency/host tests, then first diagnostic coordinator/two real workers. S2 search/cache/replay and comparative cost work is not permitted to connect before component readiness. If exact host, tool or config changes, rebind affected evidence. No S1 implementation in this revision.
