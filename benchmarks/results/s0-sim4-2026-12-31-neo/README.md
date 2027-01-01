# S0 supplement: native standalone ABC sim4 qualification

**PASS, bounded upstream feasibility only** (2026-12-31 Pacific). Physical MacBook Neo A18 Pro, native Darwin arm64, 8 GiB. The operator executed the reviewed, exact [M1 build commands](../../../docs/macos.md#step-m1-bounded-native-standalone-abc-build-prepared-not-executed) and [M2 command block](../../../docs/macos.md#step-m2-native-search-export-replay-and-baseline-controls) and returned their actual terminal receipts. M2 was run against repository revision 0.37, main `a79d8c50bf6540e2c614033ef398cd9405fd5b15`. The original [S0 acceptance](../s0-2026-12-31-neo/README.md) is not replaced. The [Linux rehearsal](../s0-sim4-2026-12-31-linux/README.md) is a separate history with older support tools, not native evidence. Reviewed by the same maintainer working from the operator receipt, not an independently audited native qualification. The evidence below transcribes observations and reported artifact hashes; private host paths and shell history are omitted.

## Identity and resource scope

Separate standalone Berkeley ABC upstream commit `f53b0162cdf382f6e504949431fb3a4b3503427e`, executable SHA-256 `305db6376ed5bd8d43c3540dd0c3ccf59b7bf1be3e91d66975cb73f29ffa7163`, Mach-O arm64, ABC 1.01 (compiled Dec 31 2026 22:39:00). Build: Apple clang 21.0.0, GNU Make 4.4.1, -O1, one build job, out-of-source. M1 actual help, command options and build recipe in macos.md; elapsed 295.95s, maximum reported RSS 971,685,888 bytes, zero reported swaps. M2 verified the exact private candidate SHA-256 and all six original executable checksums before and after, clean exact source checkouts, and no unresolved matching processes at the checked snapshots. Yosys 0.59.1 source revision 26b51148a80ea546481cf4f0516be97e4ba251cc, its existing Yosys ABC and SBY unchanged, Icarus 13.0, pinned Yosys witness converter; see [lock](../../../tools/versions.lock). No global update or imported source modifications. Direct stages serial, external 5s + 2s grace normally; baseline SBY 28s + 2s, with its internal 25s bound.

M2 system-wide memory-free snapshot percentage was 59% both before and after. Available disk: 62,125,156 to 62,122,576 KiB; probe 1,384 KiB including 300 KiB T4. Largest individually reported command RSS was 23,805,952 bytes (baseline SBY), not a peak for the whole tree. All reported command swap counts zero. No measured two-worker overlap, hard aggregate resource containment, live descendant census, or whole-caller timing yet.

## Fixtures and AIG export

Exact original RTL, trusted observer, fixture checksums, preparer/composer, parameter strings, and fixture-specific validation are in the version-bound [M2 block](../../../docs/macos.md#step-m2-native-search-export-replay-and-baseline-controls); the original `dut` modules are separate. All eleven fixture hashes and all four named map/header/initialization checks passed. These are four tiny pre-bound fixtures, not a held-out benchmark. The prepared reference checkpoint is separately elaborated and loaded into each composition as specified in the block. No claim of a product cache or generic mapping.

| Fixture | Actual binary AIGER header (ASCII header shape checked too) | Input-map interpretation |
| --- | --- | --- |
| Easy | `aig 7 4 0 1 3` | PI indices 0–3 = in_a offsets 0–3 |
| Match | `aig 4 4 0 1 0` | Same input mapping, constant false mismatch |
| Rare | `aig 88 14 5 1 69` | PI 0 clk, PI 1 rst, PI 2–13 d offsets 0–11; posedge clk; five zero-initialized AIG latches |
| Constraint | `aig 3 1 0 0 2 1 1 0 0` | PI a, one bad property and one actual constraint; no constraint stripping |

In the earlier Linux rehearsal, PI 0 was clk, PI 1–12 were d offsets 0–11, and PI 13 was rst. The native writer's different order is directly observed. Same named legal stimulus, different raw bit rows. This makes map-derived bit/cycle validation and provenance binding essential; hard-coding PI order from one build is invalid. Keep normalization below the existing adapter and legality/replay policy in core. No new format or contract is required.

Actual SHA-256 observations (all hashes reported by the native probe; AIG/RTLIL/map files not downloaded or independently rehashed here):

**easy**

| Artifact | SHA-256 |
| --- | --- |
| `reference/model.il` | `0f28ac26a06279b948d571756959597c77712686015048d7ccb9e48b3f989641` |
| `candidate/model.il` | `ab836ee8f5dabf515da269f78f017a6532bc87aed6303a8b71b5b133727cf19c` |
| `model.aig` | `3a66f9a90455cc2e3a3d70e73fd5b1e807b26710ef87a44d56a96803699f5bc9` |
| `model.aag` | `22321d79e350fc80e5e68c5c29aa81565e00ff3fadf089a691973535b0d14797` |
| `model.ywa` | `eb6ddf7fb3dff07a8021b283e422a8887f2ff76bbc4e841fcd1a05557e200121` |
| `model.map` | `50f76506801946d88c4fd410672f8083e172ca74ed7a70f882ac11c88ebaa40f` |

**match**

| Artifact | SHA-256 |
| --- | --- |
| `reference/model.il` | `0f28ac26a06279b948d571756959597c77712686015048d7ccb9e48b3f989641` |
| `candidate/model.il` | `2d08ef85fc4d9e589af41ab1e6c5f28895bd62d7482cecf7e0c23324e529d943` |
| `model.aig` | `3bd84233c3fa50e5a79308ff72a56d37bc3628af42ff8ae2cb6b02305329c709` |
| `model.aag` | `09ad49214857cf3c5c18dd333f48ba390c5b63b6bc46c1556be8bd066a7e8a59` |
| `model.ywa` | `eb6ddf7fb3dff07a8021b283e422a8887f2ff76bbc4e841fcd1a05557e200121` |
| `model.map` | `2ae62be7bf6a75d2aa91089f091baf863aa55b33668abc35f27f6b3ba8717104` |

**rare**

| Artifact | SHA-256 |
| --- | --- |
| `reference/model.il` | `140b7760d13ca70f5ff1605812d05d94540cae68a9ccfe9cdeaaaba377b2cac2` |
| `candidate/model.il` | `fae7ccd4d63889bcf3b4a714858831e156eb1795086dcebc770187c5ccce6cc4` |
| `model.aig` | `f6b8f20c12d954f1cba8a423b756fa2a046df4fca12a23387a33f594c890e3c1` |
| `model.aag` | `99fc4224b5351ee332a29f8d546eb3e9b0406b2a59f29b7f4bd33f93fc342253` |
| `model.ywa` | `9003cfa05a551231164d4f6dcff14b3d70da22fd33a62d622f0c13472f0785d2` |
| `model.map` | `ef6b94d08d41ce200c7deddbbe787bbc4a0e23becc818c758fd5ec1976f5ac63` |

**constraint**

| Artifact | SHA-256 |
| --- | --- |
| `model.aig` | `45fd5ed61faad68b7fd7d7c8b9c38ea5711ee388de1e5365ecb193f6afda97e2` |
| `model.aag` | `d6740c22a827df5e1910dbd2c20803293eb16e57d55c24b6a42e34ded3d66714` |
| `model.ywa` | `17fe8058b7895f12004f7701934dc25188d16f1a63578f2fb773f4faf416a40c` |

## Search outcomes and direct costs

Every engine returned process status 0, including the explicitly refused constraint case. Outcome and validated evidence, not exit status, distinguish proposals, no conclusion and unsupported. Pure rarity simulation on the rare case exhausted its round bound undecided, as predeclared acceptable; neither that nor the matching case is proof.

All parameters below are the actual invoked ones. Time is the directly reported elapsed wall-clock seconds at displayed precision (0.00 is not zero work); RSS is reported bytes for the individual command. `compile/simulate R,C` denotes each original's separate compile and simulation, not a shared context. The separate witness display is a probe-only inspection stage, not a required second converter in a future adapter.

| Profile | Engine result | Wall seconds | Direct maximum RSS bytes | Convert/display seconds | Compile/simulate R; C seconds |
| --- | --- | ---: | ---: | --- | --- |
| easy-pure | Replayed mismatch | 0.00 | 12,009,472 | 0.04 / 0.03 | 0.00 / 0.00; 0.00 / 0.00 |
| rare-pure | Undecided; no trace | 0.00 | 12,091,392 | n/a | n/a |
| rare-combined | Replayed mismatch | 0.00 | 13,254,656 | 0.03 / 0.03 | 0.01 / 0.00; 0.00 / 0.00 |
| rare-combined-seed19 | Replayed mismatch | 0.00 | 13,271,040 | 0.03 / 0.03 | 0.00 / 0.00; 0.00 / 0.00 |
| match-combined | Undecided; no trace | 0.00 | 12,615,680 | n/a | n/a |
| constraint-refused | Refused; no trace | 0.00 | 10,797,056 | n/a | n/a |
| rare-bmc3 | Replayed mismatch | 0.01 | 15,302,656 | 0.03 / 0.03 | 0.00 / 0.00; 0.00 / 0.00 |

Actual search commands, as transcribed:

```text
easy-pure: read_aiger model.aig; print_stats; &get; &ps; &sim4 -T 2 -F 4 -W 1 -B 0 -C 100 -M 32 -N 7 -R 1 -v; write_cex -a trace.aiw
rare-pure: read_aiger model.aig; print_stats; &get; &ps; &sim4 -T 2 -F 4 -W 1 -B 0 -C 100 -M 32 -N 7 -R 1 -v; write_cex -a trace.aiw
rare-combined: read_aiger model.aig; print_stats; &get; &ps; &sim4 -T 3 -F 4 -W 1 -B 8 -C 100 -M 32 -N 7 -R 2 -v; write_cex -a trace.aiw
rare-combined-seed19: read_aiger model.aig; print_stats; &get; &ps; &sim4 -T 3 -F 4 -W 1 -B 8 -C 100 -M 32 -N 19 -R 2 -v; write_cex -a trace.aiw
match-combined: read_aiger model.aig; print_stats; &get; &ps; &sim4 -T 2 -F 4 -W 1 -B 8 -C 100 -M 32 -N 7 -R 1 -v; write_cex -a trace.aiw
constraint-refused: &read model.aig; &ps; &sim4 -T 2 -F 4 -W 1 -B 8 -C 100 -M 32 -N 7 -R 1 -v; write_cex -a trace.aiw
rare-bmc3: read_aiger model.aig; print_stats; bmc3 -F 4 -v; write_cex -a trace.aiw
```

Separately measured preparation: easy reference/candidate 0.00/0.00s, miter/AIG export 0.01s (14,483,456 bytes); match same displayed times and export RSS; rare reference/candidate 0.00/0.00s, export 0.01s (16,007,168 bytes); constraint export 0.01s (14,761,984 bytes). Fixed easy miss compile 0.05s on first original, then 0.00s for the other and all fixed-control simulations (matching and rare fixed miss separate compiles also 0.00s at displayed precision). The converter and inspection each cost roughly 0.03s–0.04s on these toys, materially beyond the displayed 0.00s engine timings; do not optimize engine timing in isolation. Internal ABC reported 0.000131s easy pure, 0.000087s rare pure, 0.001588s rare combined seed 7, 0.001163s seed 19, 0.000164s matching. Ordinary bmc3 reached frame 3 in its displayed 0.01s, with the same complete rare witness. Tiny one-off timings and two seeds establish feasibility and observations only, not superiority, speedup, throughput, coverage or incremental bug yield on meaningful workloads. Repeated standalone startup and all publication/store/caller costs still need the later matched-budget common-endpoint evaluation.

## Actual raw witnesses and independent replay

The transcript includes full AIGER ASCII witnesses and converter displays. For the four positives, reconstituting the raw ASCII rows (including the empty first latch row for easy, LF line ends and final terminator) reproduces the reported SHA-256 exactly. This is a transcript-level byte check of the raw trace, not access to the Mac files or a re-execution of the converter. The native fixture checker validated the complete named map, input bits, frames and converter agreement before fresh separate original simulations.

### Easy pure

Raw trace (first line empty):

```text

1111
# DONE
```

- trace.aiw: `82e2d7ada62791bd20bd91f2592b402413befa0d7235dcc9c4b3ed05ea6f09dc`
- trace.yw: `04403a81fa010ea5267beed9394c72dbc9a472356ca1501c37da5027ece501e3`
- Converter: frame 0 in_a[3:0]=1111. Original reference: a=1111 y=1; candidate: a=1111 y=0. Both emitted DONE; fixed a=1110 gave y=0 on both. Matching original pair at a=1111 both produced y=1.

### Rare combined seed 7, seed 19, and standalone ordinary bmc3

All three reported the same raw and converted hashes. Raw trace:

```text
00000
01000000000000
00110011100101
00100100111010
00000000000000
# DONE
```

- trace.aiw: `d23daf2afe0239b3838957e814e719da2aeffad757257f9042e505286807e412`
- trace.yw: `b21795e522c28e435db46014386d041bb081099366e21ee3093c3e9fbf3a0e81`

| Raw formal frame | Named rst | Named d (binary) | Original q reference/candidate | Meaning |
| ---: | ---: | --- | --- | --- |
| 0 | 1 | 000000000000 | 0 / 0 | Reset edge |
| 1 | 0 | 101001110011 | 0 / 0 | First pattern edge |
| 2 | 0 | 010111001001 | 1 / 0 | Second pattern edge, post-edge mismatch |
| 3 | 0 | 000000000000 | n/a | Observation of prior edge, not an extra replay edge |

All named clock raw levels were zero; posedge schedule comes from the trusted observer and clock map, not these levels. The first five raw bits describe initialized AIG latches, not original internal state to force. Each of the three real positives independently replayed the same legal prefix and produced the expected original reference/candidate sequences and DONE. The fixed nearby last input 010111001000 (5c8) produced q=0 on both, as expected; no claim that those tiny fixed vectors approximate effective randomized simulation.

### Negative controls

- Rare pure: actual UNDECIDED, no trace; does not show that there is no mismatch.
- Matching combined: actual UNDECIDED, no trace; independent matching original control passes; not an equivalence result.
- Constraint: AIG header includes B=1, C=1, map contains an assert and assume, ABC reported c=1 and explicit refusal: `Error: &sim4 requires a plain AIG with zero initial states and no constraints or boxes.` rc=0; no trace. No removed assumptions, no forced internal state, no automatic fallback.
- Every invocation used a fresh path, rechecked input artifacts and expected trace presence/absence. No general unsupported-X/state/mapping qualification inferred.

## Preserved baseline T2 / T4 smoke after experiment

T2 original direct SAT on composed separate originals returned actual `in_a=1111` and matched the independently replayed original witness above. Matching control returned no model/no witness. Both direct SAT calls displayed 0.00s (RSS 10,567,680 and 10,600,448 bytes). T4 original SBY/ABC bmc3 returned explicit property failure, rc=2, status `FAIL 2 0`, mismatch at formal frame 2. Direct SBY elapsed 0.21s, maximum reported RSS 23,805,952 bytes. Both separately compiled originals matched known reset and one-data/zero-data controls. Exact observed T4 artifacts matched the original S0 receipt:

| Artifact | SHA-256 |
| --- | --- |
| trace.aiw | `101dd2ba83d118ff63fb866e42445aa48952d1fec99471cd11c5c7341fb1fb41` |
| design_aiger.ywa | `f640271ad94e523c6ecc3ed48696643c28cf1bc2946f1b5a3583a929194e3e92` |
| trace.yw | `f1b26f1cb7548654732999c0c5556fd8fcc3234d1000bb55ab5280b36831bf99` |
| trace.vcd | `80e9b90e8ed75f514e34a1547451568d60ef5079fe00d0cd44e35511626e3cca` |

Named T4 prefix rst/d=1/0 then 0/1, final observation 0/0; after two true edges q=1 versus q=0. The all-zero second edge produced 0/0. Init-only values in the T4 trace were not forced into original simulation. The T4 existing constrained formal path is a separate, preserved mode, not a newly supported sim4 capability. Final identities/source checks, process snapshot, fixture hashes and disk checks completed. The actual final message was `M2 commands completed; stop and report the receipt for review, not S1.`

## Disposition

Native preimplementation supplement PASS at its prescribed scoped acceptance. Existing thin adapter/capability contracts accommodate supported mode, initialization/constraint restrictions, map/provenance, bounds, export and no-conclusion/refusal statuses; shared core still requires legal full original replay and required publication. No normative contract or schema change needed. Retain original direct SAT and SBY bmc3 as the planned initial profiles; sim4 is a promising later experimental adapter, not enabled or required by this receipt. S4 qualification and measured incremental value still decide whether to include it; EQY deferred to S4 comparison only, not the package. No product code or Go build, worker/SQLite/cache/runner/adapter integration, L1–L4, true aggregate limits, portable CI, matched comparative speed or training benefit credited. See [acceptance review](../../../docs/review.md#revision-038-native-sim4-supplement-acceptance) and [current plan](../../../docs/plan.md). S1 entry is eligible following separate user authorization; not started.
