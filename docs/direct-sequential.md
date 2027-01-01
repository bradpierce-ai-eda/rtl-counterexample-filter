# Direct Python-free sequential path: rehearsal and native Step N

**Status (2027-01-01 Pacific, r0.44):** r0.41 partial attempt, [r0.42 completed Step N](#native-step-n-r042-completed-receipt-2027-01-01-pacific), and [r0.43 completed Step N2](#native-step-n2-r043-completed-receipt-2027-01-01-pacific) are retained separately. PY-01 and PY-02 scoped PASS for native upstream feasibility, including the reviewed negative refusals. FP-04 CONTINUE to S1 as the next gated stage; S1 remains NOT_RUN and requires separate explicit user authorization. The narrow direct Yosys/ABC path is the selected initial sequential implementation candidate, not a qualified product runtime or general decoder. PY-03/04 later actual Go/runtime work. Accepted S0/M2 evidence, comparison contract, pins and S1 stop boundary unchanged.

## Source and command review

- Exact [SBY core at 11fd202f](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/sbysrc/sby_core.py) (blob `7a67cd38245bc4152a09a9d2cad1d718daac12b6`, lines 1098–1134, 1256–1278) and [ABC engine](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/sbysrc/sby_engine_abc.py) (blob `42dbd0a02c2e1bd5cde1c2b5c5fb80a0f64f9885`, lines 65–150) inspected. SBY prepares RTLIL, lowers formal/clock/init semantics, maps to AIGER with `-zinit`, folds constraints, calls ABC bmc3 and writes a raw trace. No need to replicate the supervisor. Historical T4 scripts/logs and semantic prefix are recorded in [Step K/L](macos.md#step-k-sequential-original-replay-and-abc-witness-export-probe-prepared-not-yet-executed); the complete historical generated native scripts were not collected here.
- [Pinned Yosys AIGER source](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/backends/aiger/aiger.cc), [formalff](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/passes/sat/formalff.cc), [async2sync](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/passes/sat/async2sync.cc), [converter](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/backends/smt2/witness.py) inspected at relevant code. `formalff -clk2ff` assumes one clock; **do not use it to infer that assumption**. Source has formal-check lowering and explicit init-only map entries; `-zinit` does not mean force original RTL initial state. The narrow direct candidate uses built-in `aigmap`, rather than invoking a second ABC for mapping. It excludes general memories, async/multiple clocks, unsupported init/auxiliary signals, uncontrolled unknowns and general assertions unless separately reviewed/qualified. Trusted fixture harness assertions/assumptions only. Separate original elaboration; the monitor is not a substitute for original replay.
- Both [bundled ABC fold implementation](https://github.com/YosysHQ/abc/blob/1c5ed1ce378cc04beac30bb31abc4c37c8467042/src/aig/saig/saigConstr2.c) (blob `79f557616eb6a563d0a78f8e0d6a3092d9f309cc`) and [standalone ABC fold](https://github.com/berkeley-abc/abc/blob/f53b0162cdf382f6e504949431fb3a4b3503427e/src/aig/saig/saigConstr2.c#L947) inspected. The relevant functions match: create original CIs in order, OR constraint violations, OR into an added sticky FF, gate bad output with inverse of current-or-prior violation. `fold -s` disables sequential cleanup, unlike historical SBY default; it keeps the added latch and avoids avoidable state-removal ambiguity in this first profile. Inspect actual pre/post dimensions and native export; never drop constraints. `write_cex -a` writes raw bits and `# DONE` ([source](https://github.com/berkeley-abc/abc/blob/f53b0162cdf382f6e504949431fb3a4b3503427e/src/base/io/io.c)). ABC may exit zero even without a trace. No output asserted is not proof credit.
- Candidate: a separate original RTLIL checkpoint per side, compose by renaming tops and reading a trusted monitor, lower/map/write AIGER in a single Yosys invocation, direct standalone pinned ABC search. This reuses existing native installations and only a bounded subset of passes, not a general reproduction of SBY. Source review plus actual older-binary rehearsal is not exact target qualification.

## Actual independent observations

Linux x86-64 rehearsal with Yosys **0.52** (fee39a3284c90249e1d9684cf6944ffbbcbb8f90), Icarus **12.0** and exact standalone ABC **f53b0162cdf382f6e504949431fb3a4b3503427e** already built in earlier rehearsal; no new package or source changes. Executable SHA-256 Yosys `0e2b5c8f3ba616fa9ac5b05830e86181577ebf60d99401c10993885ff656e3ab`, Icarus `99633b21371b5fc6ddc3156c9402c10e2915a94feb99ddc5eb01ba8f02758462`, vvp `dc287630d71c187dcf258a9d3c7d4aa77d2c3c2c4c7515debe91d000ea40c1df`, ABC `be2199e20f091382bd86c3bcd6bde36dbf7b4102e43b7204fe3310cc9b927ced`. Source identities for ABC and Yosys 0.59.1 read from clean staged trees. Older Yosys and Icarus are intentionally not the pinned Mac binaries. The predecessor r0.41 portable body (not the corrected guard below) was run successfully with absolute Linux executables, Linux Icarus resource-path flags, `env -i` without oracle PATH, GNU time, and 25s per-stage timeout. 29 direct command invocations, displayed stage wall times summed 1.57 s, max reported direct RSS 18,932 KiB; workspace 528 KiB. Not end-to-end runtime, not aggregate memory, not speedup, not native.

| Trial | Independently expected and observed |
| --- | --- |
| T4 legal | Both original q uninitialized before reset; reset/rst=1,d=0 -> 0/0; rst=0,d=1 -> 1/0. AIG has one bad and six constraints including clock; ABC folded 5 latches to 6, kept five primary input positions, found frame 2; original separate Icarus observations match. |
| Illegal-only | Exactly same pair, only added phase-1 assumption d=0. Only legal second edge data is 0, both q=0; d=1 is the tempting illegal mismatch from legal trial. Seven constraints, no witness within four frames. This is a meaningful negative, not a test with no potential discrepancy. |
| Matching | Independently prepared identical-source control, no witness in four frames; separate original observations match reference. |
| Shallow | Same actual legal AIG and map, depth 2, no witness; the expected discrepancy is at frame 2 (third formal frame). |
| Rare initialized | First reset, then 0xa73, then 0x5c9 with reset low, reference q 0,0,1 versus candidate 0,0,0. ABC frame 3 (fourth formal frame), actual raw input and independent separate replay match. |
| Unsupported | Inspected fresh RTLIL shows two different clocks on two DFFs; refused by declared single-clock scope before formalff/export. No automatic eligibility classifier. |

Independent finite expectation for T4: after reset, previous q is irrelevant for both initial bits; possible legal second-edge d values 0 and 1 are exhaustively covered in each original, d=0 agrees, d=1 differs. In restricted legal domain only d=0. Phase-2 extra frame only observes the prior edge, it is not a third clock tick. In rare case, after reset, the unique two-data sequence for q=1 is a73 then 5c9; equal-output other sequences aren't assumed from tool result. Compare exact named output observations; solver/model is not the oracle.

Raw legal AIG header `aig 46 5 5 0 36 1 6 0 0`; map input positions 0 clk (posedge metadata), 1 d, 2 rst, init-only positions 3 g.q and 4 c.q; original latches 5 (folded 6). Raw trace:
```text
000000
00100
01000
00000
# DONE
```
Named legal steps (rst,d) = (1,0),(0,1),(0,0). **Only first two are driven edges.** The leading six zeros are folded AIG initial-state bits, not original initial conditions. The two additional input positions are init-only and are never used as original primary inputs. Raw rare trace:
```text
00000
00000000000001
01100111001010
01001001110100
00000000000000
# DONE
```
Map positions 0 clk, 1–12 d offsets 0–11, 13 rst; no init-only inputs; 5 latches. Reversing each d slice for source MSB-first gives 000, a73, 5c9, 000. Replay first three edges, not the fourth observation frame.

| Artifact | SHA-256 |
| --- | --- |
| legal model.aig | a7f070d58ad8b2e26cec4223bee423bed23623ea10b6f7296099930d3b99a6c7 |
| legal model.ywa | 79886da1ad33b94bea1bd27e017a7d7f320e2863bea4233fe08bc01ea89ff25e |
| legal trace.aiw | 721031f4f9f528127821bfc93f0e5ece1686eecc842cbd7298eff3f80e61a094 |
| illegal model.aig | 7b0bf64c07aa644011bf5eaa3f9d355f725df2716364070e73990c71937be61d |
| illegal model.ywa | 0f29baccd9f2056afc586ae6d6cc32ec57fefa8055c1ce5caf29f75975702a87 |
| matching model.aig | 39b8d93596b270e127ebe958fe2b2f79d1c459bd0bab6c7f3b69494d016cb1b1 |
| matching model.ywa | 79886da1ad33b94bea1bd27e017a7d7f320e2863bea4233fe08bc01ea89ff25e |
| rare model.aig | 99b2001a3254cdc17cfed0f2f3df127d7e53cd4c2de80d804611622b32d5a222 |
| rare model.ywa | 56a2bcce6c4639d58c383747132d56f0728d514e5fdcad6583dec45df0d77d68 |
| rare trace.aiw | d86a33781313b879a294d23376323c06b373fe4ebb11b91227f3aa01ec9b52af |

Separate pinned-source `witness.py aiw2yw` and display executed after the direct runs on the actual raw legal/rare artifacts, with installed Linux Click 8.4.2 (not native Click 8.1.8); both agree with independent named steps. Converter 0.21/0.13 s elapsed on two preliminary runs, not a comparative benchmark. Source/runtime closure: direct Yosys native passes only (no `abc` pass), explicit compiled ABC, Icarus compile and explicit vvp, separately declared oracle-only Python. Linux `strace` attempt failed before executing child (ptrace permission denied); no claim of complete process tracing or Python-absent system. At rehearsal time, native separate closed-path oracle comparison and local process/resource receipts were still needed; SBY was not installed/executed here. The subsequent bounded native receipts are below. No system Python removal. Review actual command/linkage and available child observations, retain full PY-04 negative-dependency/child checks for actual runtime. No hard containment claim.

## Native Step N r0.41 partial receipt (2026-12-31 Pacific)

The physical Darwin/ARM64 Neo attempt from main `a574611332cfe6c0e9574697b7194f0b10c88b19` completed the initial tool identity checks (all seven executable SHA-256 checks OK, clean pinned source checks passed), resource preflight (~62 GB free, 45% memory free), five independent original preparations, and the legal constrained compose/lower/map and standalone ABC search. The actual native Yosys is the pinned 0.59+0 source `26b51148a`; standalone ABC `f53b0162`. The user-returned terminal receipt and retained probe corroborate the following limited observations. All files from the stopped attempt are retained locally; no private machine paths are published.

| Observed native artifact | SHA-256 |
| --- | --- |
| reference model.il | 418387211bb830ebbbdce2232ed0782885827be34e18a8e8328731da8252fc2e |
| legal model.aig | c1456e5cac1132b04f9e31672664c713111f34882b8167a8da4635f3ed5fd18a |
| legal model.aim | f76570bb287cb92d827a5118eb37d06bb9ab1509ae3783e0cbba7f92ceff06f0 |
| legal model.ywa | eb87b8a8a632ed14c5016c9b58183f5a597d83a29164ce0ccf973d6488f5da73 |
| legal trace.aiw | 101dd2ba83d118ff63fb866e42445aa48952d1fec99471cd11c5c7341fb1fb41 |

Actual header `aig 46 5 5 0 36 1 6 0 0`. AIM and YWA agree on clk at index 0 (posedge), rst at 1, d at 2; init-only entries g.q/c.q at 3/4. ABC statistics: five inputs, one bad plus six constraints, five latches; after `fold -s`, five inputs, one output, six latches. Native ABC returned status 0, asserted output 0 in frame 2 (0.02 s external wall, 15,548,416-byte maximum RSS, no swaps). The raw trace was:

```text
000000
01000
00100
00000
# DONE
```

Mapped named stimulus (rst,d) = (1,0), (0,1), (0,0), consistent with the independent expected prefix and the Linux named semantics. The first fixture-specific check after printing this trace required d at input 1; the actual map reports d at input 2. That exact old guard was confirmed to return status 1 against the retained map. The r0.41 shell failed closed before replay. The ordering difference is not evidence of a design mismatch or an ABC/search failure. Neither a native confirmed witness nor native equivalence is established.

**Not executed:** legal original replay, illegal/matching/shallow searches, rare model export/search and replay, unsupported-case refusal, separate converters/SBY oracle, final identity/resource/cleanup receipt. The qualified native toolchain and accepted M1/M2 facts remain unchanged. No acceptance, qualifying performance claim or retry. See [r0.42 review](review.md#revision-042-stopped-native-step-n-and-revised-fixture-checks).

## Decoder boundary and efficiency dispositions

Use the exact qualified ABC native raw variant: one all-zero initialization line, complete binary primary-input rows and `# DONE`, one output, expected frame count/width, no multiple traces, unknown or missing bits, trailing records or permissive header guessing. Bind original AIG header/map, pinned generator and engine transform identity; count the one extra fold latch when constrained, verify pre/post counts, do not use init-only data as stimulus. Map by exact input index and path/offset, verify completeness/nonduplication and original RTL binding, distinguish clock schedule from raw clock values, and reject unsupported seq/init mappings unless qualified by original-reset independence. Flat named input bits only initially. Ambiguous/wrong widths, missing/truncated terminator, map/hash mismatch, unsupported auxiliaries, arbitrary initialization or two clocks must not propagate a proposal. Fixture-specific shell checks are intentionally not the production decoder. Current v1 witness format unchanged. PY-03 will test actual owned Go decoder and independent fixed raw and mutated negative fixtures plus upstream differential oracle; no generic parser written here.

- EF-01: separately prepared `proc; flatten; opt_clean` checkpoints reused unchanged (four private trial loads). Exploratory additional `opt_expr` before checkpoint on both T4 originals retained the observed legal witness, but no meaningful measured savings or broad sequential/init/constraint metadata equivalence; keep existing checkpoint until receiving qualification, rather than blindly choose deeper mapping.
- EF-02: fused compose/lower/map/export works in one Yosys invocation, without external mapping ABC. Keep independent original prep and private model contexts; raw search remains separate ABC. Tiny fixture launch-count improvement only; qualify actual front-end namespace/macro independence and failure boundary before adoption. No persistent process.
- EF-03/RC-13: new fixed trusted observer accepts two exact-width binary plusargs; one separate Icarus compile per original, fresh vvp for both prefixes, hashes unchanged after both, observations identical to independent expected values. This is a concrete interface for further qualification, not a claim of cross-job compile-cache readiness. Keep current fresh baseline until RC-13 and RP qualification; no persistent interpreter.
- Alternative: preliminary direct Yosys SAT `sat -seq 3 -set-assumes -prove-asserts -show-inputs -show-ports -dump_json witness.json` on separately composed legal pair also found the legal primary-input sequence with arbitrary initial q values (not replay inputs). Not selected as fallback; not checked on full controls or native, retain as bounded alternative if ABC cannot pass. No proof credit.
- Historical FP-04 (r0.41/42): r0.41 CONTINUE authorized the bounded native Step N attempt only. It stopped at a fixture guard. r0.42 disposition: REVIEW/HOLD pending explicit user authority to execute the revised complete probe; evidence is insufficient for PY-01/02 acceptance, S1, two workers, general adapter, performance benefit or Python-free release.

<a id="step-n-revised-native-direct-search-replay-and-separate-oracle-awaiting-authorization"></a>
## Step N: revised native direct search, replay and separate oracle (historical executed r0.42)

**Historical executed procedure, do not repeat.** r0.41 was attempted and stopped; r0.42 was later explicitly authorized and completed. The exact executed block is preserved below for provenance, not further execution authority. See the completed receipt after the block. Do not resume in the retained partial directory. No preamble, download, reinstall, repo clone, dependency change, or repeat M1/M2. It checks the existing pinned binaries/clean source and creates a new private directory; the old receipt stays intact. Serial stages share the 180-second budget, at most 25 seconds plus 1-second kill grace per external command, file-size limits, stage times/RSS and process snapshots. Stop if any check fails; report the full receipt or error and do not retry automatically. Stop with Control-C on unresponsiveness or sustained yellow/red memory pressure. The revised fixture guards compare validated actual AIM/YWA mappings and named RTL stimuli rather than presumed port ordering; unexpected or ambiguous map, width, frame, constraint or named prefix still deliberately stops the receipt. The raw zero clock bits and exact final zero observation row (including the unconstrained rare observation inputs) are deliberately narrow receipt signatures carried forward from r0.41; another potentially legal signature stops for review, not an automatic rejection or claim of invalidity. The checks are specific to the two inspected fixtures and pinned map formatting, not a general JSON-validity checker or production decoder. The separate pinned converter must still parse each complete positive-witness map. Replays use the mapped actual driven edges; the extra observation frame is not driven. Separate upstream oracle is invoked only after direct search and replay, and may confirm mappings but cannot substitute for independent original replay. The historical acceptance criteria required review of actual returned maps, dimensions, named prefix, controls and final receipt. No product implementation, hard containment claim, or S1.

```bash
/bin/bash <<'RTLCF_N'
set -Eeuo pipefail
umask 077
probe=not-created
trap 'rc=$?; printf "STOP Step N (status %s, line %s): %s\nRetained probe: %s\n" "$rc" "$LINENO" "$BASH_COMMAND" "$probe" >&2; exit "$rc"' ERR
root="$HOME/.local/rtl-counterexample-filter"
prefix="$root/eda/yosys-0.59.1"
base="$prefix/bin"
venv="$root/venvs/sby-0.59"
abc="$root/eda/abc-f53b0162/bin/abc"
ivl=/opt/homebrew/opt/icarus-verilog/bin
y="$base/yosys"
iverilog="$ivl/iverilog"
vvp="$ivl/vvp"
ivl_compile=()
ivl_run=()
limiter=/opt/homebrew/bin/gtimeout
export PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C
unset PYTHONPATH PYTHONHOME VIRTUAL_ENV
test "$(uname -m)" = arm64
test "$(sysctl -n hw.memsize)" = 8589934592
test -x "$limiter"
check_source() {
  test "$(git -C "$1" rev-parse HEAD)" = "$2"
  test -z "$(git -C "$1" status --porcelain --untracked-files=all --ignored=matching)"
}
check_identity() {
  printf '%s  %s\n' \
    2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4 "$y" \
    b6f773cf04587df9ccf7862e551463ed552e21885a844810f69f663b4f8b14b8 "$base/yosys-abc" \
    7ae2a7eb64ff9e0cd0fd18640e79c6e1de50b5c78343284eb23f9adec433b229 "$base/yosys-witness" \
    b958c8c8ce668e233ded55035c4a1b6e9f004ae0aca154db9d334eeac5fa6547 "$base/sby" \
    9ef7463c91ae7045fe1a1f93e9a9a57c37bde96b9501ed962e4acad5a923011a "$iverilog" \
    b5887b691e5ddacedeb05719e07803b853a8ed98328f540f066179021ec20e6d "$vvp" \
    305db6376ed5bd8d43c3540dd0c3ccf59b7bf1be3e91d66975cb73f29ffa7163 "$abc" |
    /usr/bin/shasum -a 256 -c -
  check_source "$root/src/yosys-0.59.1" 26b51148a80ea546481cf4f0516be97e4ba251cc
  check_source "$root/src/yosys-0.59.1/abc" 1c5ed1ce378cc04beac30bb31abc4c37c8467042
  check_source "$root/src/yosys-0.59.1/libs/cxxopts" 4bf61f08697b110d9e3991864650a405b3dd515d
  check_source "$root/src/sby-0.59" 11fd202f4cb09dad1d83840d0da584abbd3d7324
  check_source "$root/src/abc-f53b0162" f53b0162cdf382f6e504949431fb3a4b3503427e
}
check_remaining() {
  local remaining
  remaining="$(ps -axo pid,ppid,pgid,comm,args | awk -v root="$root" '$4 !~ /(^|\/)(awk|ps)$/ && ($4 ~ /(^|\/)(abc|yosys|yosys-abc|sby|yosys-witness|iverilog|ivl|ivlpp|vvp|gtimeout)$/ || (index($0,root) && $0 ~ /\/(sby|yosys-witness|yosys-abc|yosys|abc)( |$)/)) {print}')"
  test -z "$remaining" || { printf 'Remaining matching processes; stop:\n%s\n' "$remaining"; return 1; }
}
hash(){ /usr/bin/shasum -a 256 "$@"; }
check_identity
check_remaining
df -Pk "$root"
test "$(df -Pk "$root" | awk 'NR==2 {print $4}')" -ge 5242880
/usr/bin/memory_pressure -Q
probe="$(mktemp -d "${TMPDIR:-/tmp}/rtlcf-direct-seq.XXXXXX")"
cd "$probe"
echo "Probe files retained at $probe"
SECONDS=0
run_stage() {
  local expected="$1" name="$2" rc=0 bound
  shift 2
  bound=$((180 - SECONDS))
  test "$bound" -gt 2 || { echo 'Overall stage budget exhausted.'; return 1; }
  bound=$((bound-2))
  test "$bound" -le 25 || bound=25
  printf '\n== %s: ' "$name"; printf '%q ' "$@"; printf '\n'
  (ulimit -f 16384; "$limiter" --kill-after=1s "${bound}s" /usr/bin/time -l "$@") >"$name.out" 2>"$name.time" || rc=$?
  printf 'External exit status: %s\n' "$rc"
  grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' "$name.time" || :
  if test "$rc" -ne "$expected"; then tail -40 "$name.out" "$name.time"; return 1; fi
  check_remaining
}
direct() {
  local name="$1"; shift
  run_stage 0 "$name" /usr/bin/env -i HOME="$probe" PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C "$@"
}
# Narrow fixture checks, not a parser for arbitrary maps or witnesses.
# AIG header and the engine dimensions must agree, including constraint fold.
check_header() {
  local inputs="$1" constraints="$2" mode="$3"
  awk -v I="$inputs" -v C="$constraints" -v mode="$mode" '
    NR==1 {
      if ($1!="aig" || NF!=(mode=="miter"?7:10)) exit 1
      for (j=2;j<=NF;j++) if ($j !~ /^(0|[1-9][0-9]*)$/) exit 1
      if ($2!=$3+$4+$6 || $3!=I || $4<=0 || $5!=0 || $6<=0 || $7!=1) exit 1
      if (mode!="miter" && ($8!=C || $9!=0 || $10!=0)) exit 1
      print $4; ok=1; exit
    }
    END {if (!ok) exit 1}
  ' model.aig
}
check_search_dimensions() {
  local inputs="$1" latches="$2" constraints="$3" depth="$4" post="$2"
  # Whitespace is insignificant in the pinned ABC diagnostics.
  sed 's/[[:space:]]//g' search.out > search.compact
  if test "$constraints" -gt 0; then
    test "$(grep -Fc "i/o=$inputs/$((1+constraints))(c=$constraints)lat=${latches}and=" search.compact)" = 1
    post=$((latches+1))
  fi
  test "$(grep -Fc "i/o=$inputs/1lat=${post}and=" search.compact)" = 1
  test "$(grep -Fc "PI/PO/Reg=$inputs/1/$post.And=" search.compact)" = 1
  test "$(grep -Fc "FramesMax=$depth." search.compact)" = 1
}
# AIM is a simple index/offset/name table. Cross-check its complete ordinary
# input set against the pinned YWA arrays and distinguish init-only entries.
# Output positions are clk, rst, then d MSB-first, all zero-based.
fixture_map() {
  local width="$1" inputs="$2" latches="$3" ninit="$4" asserted="$5" assumed="$6"
  awk -v W="$width" -v I="$inputs" -v L="$latches" -v NI="$ninit" -v A="$asserted" -v C="$assumed" '
    function die(msg) { print "fixture map: " msg > "/dev/stderr"; failed=1; exit 1 }
    function uint(s) { return s ~ /^(0|[1-9][0-9]*)$/ }
    function path(s) { return q bs bs s q }
    function rec(i,o,p) { return "{\"input\": " i ", \"offset\": " o ", \"path\": [" p "]}" }
    function expect(sec,row) { wanted[sec SUBSEP row]=1 }
    function section_start(sec,empty) {
      if (seen_sec[sec]++) die("duplicate section " sec)
      section=empty ? "" : sec
    }
    BEGIN { q=sprintf("%c",34); bs=sprintf("%c",92) }
    FILENAME==ARGV[1] {
      if ($1=="input") {
        if (NF!=4 || !uint($2) || !uint($3) || $2>=I) die("bad AIM input row")
        i=$2+0; o=$3+0; n=$4
        if (!((n=="clk" || n=="rst") && o==0) && !(n=="d" && o<W)) die("unexpected source bit")
        key=n SUBSEP o
        if ((key in bit) || (i in used)) die("duplicate ordinary bit or index")
        bit[key]=i; used[i]=1; ordinary++
        expect("inputs",rec(i,o,path(n)))
      } else if ($1=="init") {
        if (NI!=2 || NF!=4 || !uint($2) || $2>=I || $3!="0") die("unexpected AIM init row")
        i=$2+0; n=$4
        if (n=="g.q" || n=="gold_q") k="g"
        else if (n=="c.q" || n=="gate_q") k="c"
        else die("unknown init alias")
        if (n in alias) die("duplicate init alias")
        alias[n]=1
        if (k in init) { if (init[k]!=i) die("conflicting init alias") }
        else { init[k]=i; nactual++ }
      } else if ($1=="output") {
        if (A!=0 || $0!="output 0 0 bad" || outputs++) die("unexpected AIM output")
      } else if ($1!="latch" && $1!="invlatch" && $1!="ninitff") die("unexpected AIM record")
      # Internal latch/alias records are not primary stimulus.
      next
    }
    FILENAME==ARGV[2] {
      if (!aim_checked) {
        if (ordinary!=W+2 || !(("clk" SUBSEP 0) in bit) || !(("rst" SUBSEP 0) in bit)) die("incomplete ordinary inputs")
        for (o=0;o<W;o++) if (!(("d" SUBSEP o) in bit)) die("missing d offset")
        if (nactual!=NI) die("incorrect init count")
        if (outputs+0!=(A==0?1:0)) die("incorrect AIM output count")
        if (NI==2) {
          if (!("g" in init) || !("c" in init) || !("g.q" in alias) || !("c.q" in alias)) die("missing named initialization")
          for (k in init) {
            i=init[k]
            if (i in used) die("init overlaps another index")
            used[i]=1
            expect("inits",rec(i,0,path(k) ", " path("q")))
          }
        }
        for (i=0;i<I;i++) if (!(i in used)) die("unmapped input index")
        expect("clocks","{\"edge\": \"posedge\", \"input\": " bit["clk",0] ", \"offset\": 0, \"path\": [" path("clk") "]}")
        aim_checked=1
      }
      line=$0; sub(/^[[:space:]]+/,"",line); sub(/[[:space:]]+$/,"",line)
      if (section!="") {
        if (line=="]," || line=="]") { section=""; next }
        sub(/,$/,"",line)
        if (section=="asserts" || section=="assumes") {
          if (line !~ /^\[".*"\]$/) die("unexpected property path")
          key=section SUBSEP line
          if (key in observed) die("duplicate property path")
          observed[key]=1; properties[section]++
          next
        }
        key=section SUBSEP line
        if (!(key in wanted) || (key in observed)) die("unexpected/duplicate " section " record: " line)
        observed[key]=1; next
      }
      sub(/,$/,"",line)
      if (line=="{") { if (opened++) die("duplicate map object"); next }
      if (line=="}") { if (closed++ || !opened) die("unexpected map end"); next }
      if (!opened || closed) die("record outside object")
      if (line=="\"version\": \"Yosys Witness Aiger map\"") { if (version++) die("duplicate version"); next }
      if (line ~ /^"gennerator": "Yosys 0\.59\+0 \(git sha1 26b51148a,.*\)"$/) { if (generator++) die("duplicate generator"); next }
      if (line=="\"latch_count\": " L) { if (lc++) die("duplicate latch count"); next }
      if (line=="\"input_count\": " I) { if (ic++) die("duplicate input count"); next }
      split("clocks inputs seqs inits asserts assumes",names," ")
      for (k=1;k<=6;k++) {
        sec=names[k]
        if (line==q sec q ": [") { if (sec=="seqs") die("unsupported sequential auxiliary"); section_start(sec,0); next }
        if (line==q sec q ": []") { section_start(sec,1); next }
      }
      die("unexpected map field: " line)
    }
    END {
      if (failed) exit 1
      if (!aim_checked || opened!=1 || closed!=1 || section!="" || version!=1 || generator!=1 || lc!=1 || ic!=1) die("missing/incomplete map")
      for (k in wanted) if (!(k in observed)) die("missing mapped record")
      split("clocks inputs seqs inits asserts assumes",names," ")
      for (k=1;k<=6;k++) if (seen_sec[names[k]]!=1) die("missing section")
      if (properties["asserts"]+0!=A || properties["assumes"]+0!=C) die("property map count mismatch")
      printf "%d %d",bit["clk",0],bit["rst",0]
      for (o=W-1;o>=0;o--) printf " %d",bit["d",o]
      printf "\n"
    }
  ' model.aim model.ywa > named.positions
  cat named.positions
}
# Decode ALL formal frames and the exact terminating record. The folded
# initialization row is not original state. Raw clock bits are not a schedule.
decode_fixture_trace() {
  local inputs="$1" folded_latches="$2" frames="$3"
  awk -v I="$inputs" -v L="$folded_latches" -v F="$frames" '
    function die(msg) { print "fixture trace: " msg > "/dev/stderr"; failed=1; exit 1 }
    FILENAME==ARGV[1] { if (FNR!=1 || NF<3) die("bad positions"); for (j=1;j<=NF;j++) pos[j]=$j+1; n=NF; next }
    FNR==1 { if ($0 !~ /^0+$/ || length($0)!=L) die("bad folded init row"); next }
    FNR>=2 && FNR<=F+1 {
      if (!n || length($0)!=I || $0 !~ /^[01]+$/) die("incomplete/nonbinary input row")
      if (substr($0,pos[1],1)!="0") die("unexpected raw clock bit")
      for (j=2;j<=n;j++) printf "%s",substr($0,pos[j],1)
      printf "\n"; rows++; next
    }
    FNR==F+2 { if ($0!="# DONE") die("missing exact terminator"); done=1; next }
    { die("unexpected trailing record") }
    END { if (failed || rows!=F || !done) exit 1 }
  ' named.positions trace.aiw > named.trace
  cat named.trace
}
echo '== Direct path: no SBY/conversion input or oracle PATH =='
otool -L "$y" "$abc" "$iverilog" "$vvp"
# Fixtures: trusted original inputs, not generated or unreviewed RTL.
mkdir -p reference candidate control rare/reference rare/candidate
cat > reference/dut.sv <<'RTL'
module dut(input clk, rst, input d, output reg q);
  always @(posedge clk) if (rst) q<=0; else q<=d;
endmodule
RTL
cat > candidate/dut.sv <<'RTL'
module dut(input clk, rst, input d, output reg q);
  always @(posedge clk) if (rst) q<=0; else q<=0;
endmodule
RTL
cp reference/dut.sv control/dut.sv
cat > monitor.sv <<'RTL'
module search_top(input clk, rst, d);
  wire gold_q, gate_q;
  gold g(.clk(clk),.rst(rst),.d(d),.q(gold_q));
  gate c(.clk(clk),.rst(rst),.d(d),.q(gate_q));
  reg [1:0] phase = 0;
  always @(posedge clk) if (phase < 2) phase <= phase + 1;
  always @* begin
    if (phase == 0) begin assume(rst); assume(!d); end
    else if (phase == 1) begin assume(!rst); end
    else begin assume(!rst); assume(!d); assert(gold_q == gate_q); end
  end
endmodule
RTL
sed 's/else if (phase == 1) begin assume(!rst); end/else if (phase == 1) begin assume(!rst); assume(!d); end/' monitor.sv > illegal-monitor.sv
cat > trusted_tb.sv <<'RTL'
`timescale 1ns/1ps
module trusted_tb;
  reg clk=0, rst, d;
  reg [1:0] x0,x1;
  wire q;
  dut u(.clk(clk),.rst(rst),.d(d),.q(q));
  task tick(input integer i, input [1:0] stimulus);
    begin
      {rst,d}=stimulus; #2 clk=1; #1;
      $display("step=%0d rst=%b d=%b q=%b",i,rst,d,q);
      #2 clk=0; #5;
    end
  endtask
  initial begin
    if (!$value$plusargs("s0=%b",x0) || !$value$plusargs("s1=%b",x1)) $fatal(1,"missing stimulus");
    tick(0,x0); tick(1,x1); $display("DONE");
  end
endmodule
RTL
cat > rare/reference/dut.sv <<'RTL'
module dut(input clk, rst, input [11:0] d, output reg q = 1'b0);
  reg seen = 1'b0;
  always @(posedge clk) begin
    if (rst) begin
      seen <= 1'b0;
      q <= 1'b0;
    end else begin
      seen <= (d == 12'ha73);
      q <= seen && (d == 12'h5c9);
    end
  end
endmodule
RTL
cat > rare/candidate/dut.sv <<'RTL'
module dut(input clk, rst, input [11:0] d, output reg q = 1'b0);
  always @(posedge clk) q <= 1'b0;
endmodule
RTL
cat > rare/monitor.sv <<'RTL'
module search_top(input clk, rst, input [11:0] d, output bad);
  wire ref_q, cand_q;
  gold g(.clk(clk), .rst(rst), .d(d), .q(ref_q));
  gate c(.clk(clk), .rst(rst), .d(d), .q(cand_q));
  reg [2:0] phase = 3'd0;
  always @(posedge clk)
    case (phase)
      0: phase <= (rst && d == 0) ? 3'd1 : 3'd4;
      1: phase <= !rst ? 3'd2 : 3'd4;
      2: phase <= !rst ? 3'd3 : 3'd4;
      default: phase <= 3'd4;
    endcase
  assign bad = (phase == 3'd3) && (ref_q ^ cand_q);
endmodule
RTL
cat > rare/trusted_tb.sv <<'RTL'
`timescale 1ns/1ps
module trusted_tb;
  reg clk = 0, rst;
  reg [11:0] d;
  reg [12:0] x0,x1,x2;
  wire q;
  dut u(.clk(clk), .rst(rst), .d(d), .q(q));
  task tick(input integer i, input [12:0] stimulus);
    begin
      {rst,d}=stimulus;
      #2 clk=1; #1;
      $display("step=%0d rst=%b d=%b q=%b",i,rst,d,q);
      #2 clk=0; #5;
    end
  endtask
  initial begin
    if (!$value$plusargs("s0=%b",x0)) $fatal(1,"missing s0");
    if (!$value$plusargs("s1=%b",x1)) $fatal(1,"missing s1");
    if (!$value$plusargs("s2=%b",x2)) $fatal(1,"missing s2");
    tick(0,x0); tick(1,x1); tick(2,x2);
    $display("DONE");
  end
endmodule
RTL
find reference candidate control rare -name '*.sv' -print | sort | while IFS= read -r f; do hash "$f"; done > fixtures.sha
hash monitor.sv illegal-monitor.sv trusted_tb.sv >> fixtures.sha
cat fixtures.sha
cmp reference/dut.sv control/dut.sv
prep='read_verilog -sv dut.sv; hierarchy -check -top dut; proc; flatten; opt_clean; write_rtlil model.il'
lower='hierarchy -check -top search_top; proc; flatten; async2sync; opt_clean; formalff -setundef -clk2ff -ff2anyinit -hierarchy; opt_clean; check -assert'
map='opt -full; techmap; opt -fast; formalff -clk2ff -ff2anyinit; simplemap; dffunmap; aigmap; opt_clean'
for side in reference candidate control rare/reference rare/candidate; do
  (cd "$side"; direct prep "$y" -Q -T -p "$prep"; hash model.il)
done
hash reference/model.il > reference.sha
for trial in legal illegal matching shallow; do
  mkdir "$trial"
  (
    cd "$trial"
    monitor=monitor; side=candidate; depth=4; constraints=6
    case "$trial" in illegal) monitor=illegal-monitor; constraints=7;; matching) side=control;; shallow) depth=2;; esac
    if test "$trial" = shallow; then
      # Exactly the legal artifacts, changing ONLY the search depth.
      for f in model.aig model.aim model.ywa; do cp "../legal/$f" "$f"; cmp "../legal/$f" "$f"; done
    else
      direct prepare "$y" -Q -T -p "read_rtlil ../reference/model.il; rename dut gold; read_rtlil ../$side/model.il; rename dut gate; read_verilog -formal ../$monitor.sv; $lower; formalff -assume; $map; write_aiger -I -B -zinit -no-startoffset -map model.aim -ywmap model.ywa model.aig"
    fi
    printf '\n== %s map and header ==\n' "$trial"
    hash model.aig model.aim model.ywa
    latches=$(check_header 5 "$constraints" formal)
    head -n 1 model.aig
    cat model.aim model.ywa
    fixture_map 1 5 "$latches" 2 1 "$constraints"
    direct search "$abc" -c "read_aiger model.aig; print_stats; fold -s; print_stats; strash; bmc3 -F $depth -v; write_cex -a trace.aiw"
    cat search.out
    check_search_dimensions 5 "$latches" "$constraints" "$depth"
    if test "$trial" = legal; then
      grep -Eq 'Output 0 .* asserted in frame 2\.' search.out
      test -s trace.aiw; hash trace.aiw; cat trace.aiw
      decode_fixture_trace 5 "$((latches+1))" 3
      printf '%s\n' 10 01 00 > expected-named
      cmp expected-named named.trace
    else
      grep -Fq "No output asserted in $depth frames." search.out
      grep -q 'Counter-example is not available' search.out
      test ! -e trace.aiw
    fi
  )
done
hash reference/model.il | cmp - reference.sha
# Independently expected legal T4: after reset d=0 -> q=0, d=1 -> 1/0.
# Extra formal observation frame never adds an original clock edge.
for side in reference candidate control; do
  (
    cd "$side"
    direct compile "$iverilog" ${ivl_compile[@]+"${ivl_compile[@]}"} -g2012 -s trusted_tb -o sim.vvp dut.sv ../trusted_tb.sv
    hash sim.vvp > compiled.sha
    for d in 0 1; do
      expected="$d"; test "$side" != candidate || expected=0
      printf '%s\n' 'step=0 rst=1 d=0 q=0' "step=1 rst=0 d=$d q=$expected" DONE > "expected-$d"
      s0=10; s1=00
      if test "$d" = 1; then
        s0=$(sed -n '1p' ../legal/named.trace); s1=$(sed -n '2p' ../legal/named.trace)
      fi
      direct "replay-$d" "$vvp" ${ivl_run[@]+"${ivl_run[@]}"} sim.vvp "+s0=$s0" "+s1=$s1"
      cat "replay-$d.out"; cmp "expected-$d" "replay-$d.out"
    done
    hash sim.vvp | cmp - compiled.sha
  )
done
(
  cd rare
  direct prepare "$y" -Q -T -p "read_rtlil reference/model.il; rename dut gold; read_rtlil candidate/model.il; rename dut gate; read_verilog -formal monitor.sv; $lower; $map; write_aiger -miter -zinit -no-startoffset -map model.aim -ywmap model.ywa model.aig"
  hash model.aig model.aim model.ywa
  latches=$(check_header 14 0 miter)
  head -n 1 model.aig
  cat model.aim model.ywa
  fixture_map 12 14 "$latches" 0 0 0
  direct search "$abc" -c 'read_aiger model.aig; print_stats; strash; bmc3 -F 4 -v; write_cex -a trace.aiw'
  cat search.out; grep -Eq 'Output 0 .* asserted in frame 3\.' search.out
  check_search_dimensions 14 "$latches" 0 4
  test -s trace.aiw; hash trace.aiw; cat trace.aiw
  decode_fixture_trace 14 "$latches" 4
  printf '%s\n' 1000000000000 0101001110011 0010111001001 0000000000000 > expected-named
  cmp expected-named named.trace
  s0=$(sed -n '1p' named.trace); s1=$(sed -n '2p' named.trace); s2=$(sed -n '3p' named.trace)
  for side in reference candidate; do
    (
      cd "$side"
      direct compile "$iverilog" ${ivl_compile[@]+"${ivl_compile[@]}"} -g2012 -s trusted_tb -o sim.vvp dut.sv ../trusted_tb.sv
      direct replay "$vvp" ${ivl_run[@]+"${ivl_run[@]}"} sim.vvp "+s0=$s0" "+s1=$s1" "+s2=$s2"
      expected=0; test "$side" != reference || expected=1
      printf '%s\n' 'step=0 rst=1 d=000000000000 q=0' 'step=1 rst=0 d=101001110011 q=0' "step=2 rst=0 d=010111001001 q=$expected" DONE > expected
      cat replay.out; cmp expected replay.out
    )
  done
)
echo 'Direct fixture observations complete; no general decoder or verdict.'
mkdir unsupported
(
  cd unsupported
  cat > dut.sv <<'RTL'
module dut(input clk, clk2, d, output reg q, other);
  always @(posedge clk) q <= d;
  always @(posedge clk2) other <= q;
endmodule
RTL
  direct prep "$y" -Q -T -p 'read_verilog -sv dut.sv; hierarchy -check -top dut; proc; write_rtlil model.il'
  cat model.il
  awk '$1=="connect" && $2=="\\CLK" && NF==3 {
    if ($3=="\\clk") c1=1
    if ($3=="\\clk2") c2=1
  } END {if (!c1 || !c2) exit 1}' model.il
  echo 'REFUSED by reviewed single-clock fixture scope; no formalff, no trace, no verdict.'
  test ! -e trace.aiw
)
# The following is a separate Python-using oracle phase, NOT the direct path.
# All direct raw inputs/observations precede it.
echo '== Separate comparison-only oracles =='
export PATH="$venv/bin:$base:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin"
export PYTHONNOUSERSITE=1 PYTHONDONTWRITEBYTECODE=1
for trial in legal rare; do
  (
    cd "$trial"
    run_stage 0 oracle-convert "$base/yosys-witness" aiw2yw trace.aiw model.ywa oracle.yw
    run_stage 0 oracle-display "$base/yosys-witness" display oracle.yw
    cat oracle.yw oracle-display.out
    grep -Fq 'posedge clk[0]' oracle-display.out
    grep -Fq '#0 rst[0] = 1' oracle-display.out
    if test "$trial" = legal; then
      grep -Fq '#0 d[0] = 0' oracle-display.out
      grep -Fq '#1 d[0] = 1' oracle-display.out
      grep -Fq '#1 rst[0] = 0' oracle-display.out
      grep -Fq '#2 d[0] = 0' oracle-display.out
      grep -Fq '#2 rst[0] = 0' oracle-display.out
    else
      grep -Fq '#0 d[11:0] = 000000000000' oracle-display.out
      grep -Fq '#1 d[11:0] = 101001110011' oracle-display.out
      grep -Fq '#1 rst[0] = 0' oracle-display.out
      grep -Fq '#2 d[11:0] = 010111001001' oracle-display.out
      grep -Fq '#2 rst[0] = 0' oracle-display.out
      grep -Fq '#3 d[11:0] = 000000000000' oracle-display.out
      grep -Fq '#3 rst[0] = 0' oracle-display.out
    fi
  )
done
mkdir sby-oracle
(
  cd sby-oracle
  cp ../reference/dut.sv gold.sv
  cp ../candidate/dut.sv gate.sv
  cp ../monitor.sv .
  cat > oracle.sby <<'SBY'
[options]
mode bmc
depth 4
timeout 20
append 0
vcd on
vcd_sim on
aigsmt none
[engines]
abc bmc3
[script]
read_verilog -sv gold.sv
rename dut gold
read_verilog -sv gate.sv
rename dut gate
read_verilog -formal monitor.sv
prep -top search_top
[files]
gold.sv
gate.sv
monitor.sv
SBY
  run_stage 2 oracle-sby "$base/sby" -j 1 --yosys "$y" --abc "$base/yosys-abc" --witness "$base/yosys-witness" -d run oracle.sby
  cat oracle-sby.out
  grep -q '^FAIL 2 ' run/status
  hash run/model/design_aiger.ywa run/engine_0/trace.aiw run/engine_0/trace.yw
  cat run/model/design_aiger.ywa run/engine_0/trace.aiw run/engine_0/trace.yw
  run_stage 0 oracle-display "$base/yosys-witness" display run/engine_0/trace.yw
  cat oracle-display.out
  grep -Fq 'posedge clk[0]' oracle-display.out
  grep -Fq '#0 rst[0] = 1' oracle-display.out
  grep -Fq '#0 d[0] = 0' oracle-display.out
  grep -Fq '#1 d[0] = 1' oracle-display.out
  grep -Fq '#1 rst[0] = 0' oracle-display.out
  grep -Fq '#2 d[0] = 0' oracle-display.out
  grep -Fq '#2 rst[0] = 0' oracle-display.out
)
/usr/bin/shasum -a 256 -c fixtures.sha
check_identity
check_remaining
/usr/bin/memory_pressure -Q
du -sk .
printf 'Total probe elapsed (shell seconds): %s\n' "$SECONDS"
printf 'Probe files retained at %s\n' "$probe"
echo 'Step N finished; stop and report full receipt, not product qualification.'
RTLCF_N

```
## Native Step N r0.42 completed receipt (2027-01-01 Pacific)

**Executed successfully at the declared tiny native upstream scope.** The user ran the exact reviewed r0.42 block on the physical 8 GiB arm64 Neo after the managed shell could not perform its host/process preflight. The first attempt and second complete probe are retained separately. Starting main `6ef7a2113422a5223b4b7fb9fb00ed1d66320354` (PR #41). Saved exact block SHA-256 `54a295e2bff7a84b229473cc21f89374b097342b52192efd36e46603a14eb391`; local complete 916-line Terminal receipt SHA-256 `55c363d576f6bb5cc9430426cd19e1795996f3ccdf78921e8250083fff1463e7`. Private paths and full machine receipt stay local. The final completion marker, tool/source/fixture identities and retained evidence agree.

| Trial | Actual native result |
| --- | --- |
| T4 constrained legal | Header `aig 46 5 5 0 36 1 6 0 0`; clk=0, rst=1, d=2, init-only g.q/c.q=3/4; 5 latches to 6 after constraint fold, 5 inputs preserved, 7 outputs to one. ABC frame 2; raw init `000000`, rows `01000`, `00100`, `00000`, `# DONE`. Named rst,d `10,01,00`; only first two driven. Independent original reference/control q=0,1, candidate=0,0. Replaying d=0 gives q=0,0 for all three originals. |
| Illegal-only | Same pair and only extra phase-1 `assume(!d)`; header `aig 47 5 5 0 37 1 7 0 0`; no witness within four frames. |
| Matching and shallow | Independently prepared identical-source control, no witness within four frames; shallow trial with byte-identical legal model and maps, no witness within two frames. No proof claim. |
| Rare initialized | Header `aig 88 14 5 0 69 1`; clk=0, rst=1, d offsets 0–11 at 2–13. ABC frame 3; raw init `00000`, rows `01000000000000`, `00110011100101`, `00100100111010`, `00000000000000`, `# DONE`. First three named driven edges reset, d=0xa73, d=0x5c9, fourth observation only. Independent original reference q=0,0,1, candidate=0,0,0. |
| Unsupported clock | Fresh prepared RTLIL exposes both clk and clk2, explicitly refused before formalff/export; no solver. |
| Separate comparison | Pinned independent converter and display agree on all named steps of legal and rare traces, SBY comparison independently produced expected `FAIL 2 0` (exit 2); legal raw trace and YW match byte-for-byte. No SBY or converter dependency in the direct command inputs. |

All 28 direct and 6 comparison-only external stages returned expected statuses (33 zero, one expected SBY 2). Eight independent original replay outputs compared equal to their independently declared expected outputs. All ten fixture hashes rechecked; five exact clean source identities and seven executable hashes verified at both ends. No remaining process matching the scoped snapshot; no swaps or timeouts; system-wide memory free 61% at start and end, approximately 58 GiB disk available, private probe 804 KiB. External reported direct stage wall times summed 0.26 s, maximum individual 0.07 s; highest individual direct RSS 18,759,680 bytes. Comparison-only wall times summed 0.43 s, maximum individual RSS 23,855,104 bytes. Shell stopwatch 2 whole seconds. These are rounded tiny-fixture observations, not aggregate RSS/process-tree containment, end-to-end product cost, measured speedup or a complete Python-free runtime dependency check.

| Retained artifact (completed probe) | SHA-256 |
| --- | --- |
| reference/model.il | 418387211bb830ebbbdce2232ed0782885827be34e18a8e8328731da8252fc2e |
| candidate/model.il | 22296f3807d7e6d5188fe92579fc8f418a0b87fa938b46c7096edf520a07ab90 |
| monitor.sv (legal) | c8a981d2b35da8b240495001f999148275f71a1a7a5f1a026b6f3d2b879d6626 |
| legal/model.aig | c1456e5cac1132b04f9e31672664c713111f34882b8167a8da4635f3ed5fd18a |
| legal/model.aim | f76570bb287cb92d827a5118eb37d06bb9ab1509ae3783e0cbba7f92ceff06f0 |
| legal/model.ywa | eb87b8a8a632ed14c5016c9b58183f5a597d83a29164ce0ccf973d6488f5da73 |
| legal/trace.aiw | 101dd2ba83d118ff63fb866e42445aa48952d1fec99471cd11c5c7341fb1fb41 |
| legal/named.trace | 43d8e7ea45395cfef3c50dbbcc1148e7ad499e4cd35e7a3d5235ebb04bd3f31a |
| legal/oracle.yw | 991b3da13f56b7999a45a677792f81f4bba00d0fc172325b369fc18511037591 |
| illegal/model.aig | b6dac135bbd6cef9d4f52fdae26c71c0592ccc75a7453dcc3456c72ef2b835d5 |
| matching/model.aig | 4d4d3a316a09f873debfdce3dd77423b5511f3f2bd3322fe8532cc25746dd501 |
| rare/model.aig | 582d8f884b6f5725ad95d27a1d6a05f10c02cd4a9e901640285df8f816901022 |
| rare/model.aim | ef6b94d08d41ce200c7deddbbe787bbc4a0e23becc818c758fd5ec1976f5ac63 |
| rare/model.ywa | 9003cfa05a551231164d4f6dcff14b3d70da22fd33a62d622f0c13472f0785d2 |
| rare/trace.aiw | d23daf2afe0239b3838957e814e719da2aeffad757257f9042e505286807e412 |
| rare/named.trace | 9a2d57a4e8b46f097e642b20851c371b140d60e5470b48251b3f2e2d3bc1389a |
| rare/oracle.yw | b21795e522c28e435db46014386d041bb081099366e21ee3093c3e9fbf3a0e81 |
| unsupported/model.il | 717bdbe721349607afd5e9a1227b1e00a675ae162c9f05979bb6ef7888b83deb |
| fixtures.sha | 9a2e2b687573458c1ea8f741f9c7872c3ec11e64329f673dd74cc5682c7b9151 |

**Historical r0.42 disposition:** Step N r0.42 PASSED as executed. PY-01 scoped PASS; PY-02 HOLD, not FAIL: the accepted test design also requires distinct unsupported initialization, unsupported constraint and ambiguous-map refusals, not covered by the existing two-clock refusal. The earlier legal reordered map was never ambiguous. Existing positive, illegal-only, matching, shallow, two-clock and comparison-only evidence stays accepted. No weakening of criteria. FP-04 conditional CONTINUE to the negative-only supplement after explicit authorization, not S1; no benefit/production claims. PY-03/04 remain NOT_RUN. The then-open negative requirements were subsequently met by the reviewed [r0.43 Step N2 receipt](#native-step-n2-r043-completed-receipt-2027-01-01-pacific) below.

<a id="step-n2-negative-only-native-qualification-supplement-prepared-not-executed"></a>
## Step N2: negative-only native qualification supplement (historical executed r0.43)

**Historical executed procedure, do not repeat.** The user explicitly authorized the r0.43 supplement; it completed in Terminal and was independently reviewed. The exact published block is preserved below for provenance, not further execution authority. See the [completed receipt](#native-step-n2-r043-completed-receipt-2027-01-01-pacific) after the block. No new positive runs, no build, install, new dependency, ABC, SBY, Icarus, witness conversion, formal lowering or AIG export were permitted. Two pinned Yosys RTLIL inspections and two isolated deliberate rejection calls on copied actual artifacts; user-reviewed fixture-specific refusal, not an implemented eligibility classifier. Both prior private probes remain untouched.

| Required negative | Independent expectation and acceptance evidence |
| --- | --- |
| Unsupported arbitrary initialization | `q <= q ^ d` has no reset or initializer. For any finite known input prefix, q retains arbitrary q0 dependence (q equals q0 XOR parity of the prefix). Inspect fresh RTLIL clock, feedback and absence of init; reject before formal transformation, AIG export or search, rather than choosing an initial state. This is not the earlier T4 case, where reset removes initial-state dependence before observation. |
| Unsupported constraint | Use hash-bound legal prepared originals and add only an observation-phase assumption of equality of gold_q and gate_q to the previously legal monitor. It excludes the already independently observed legal mismatch and is not candidate-independent causal legality. Inspect actual RTLIL assumption and assertion connectivity, including observation enable; refuse before transformation/export, not a misleading no-witness result. |
| Ambiguous map | Copy actual legal AIG; mutate both AIM and YWA so rst and d share input index 1. Both maps consistently claim the same index for different bits. The exact r0.42 fixture guard must reject for duplicate ordinary bit/index, not order or cross-format disagreement. Require status 1, exact diagnostic, no named positions/stimulus/proposal. |
| Constraint map custody (companion negative) | Copy legal AIG/AIM and omit exactly one real assumption row from otherwise unchanged YWA. Header still requires six constraints. Exact guard must reject for property map count mismatch, status 1 and no named positions/stimulus/proposal. This does not replace the semantic unsupported-constraint refusal. |

Historical execution conditions: the complete following block was saved as a plain file (`step-n-negative-r043.sh`) and called via `/bin/bash` with two **absolute** arguments: the exact saved r0.42 block file and the retained successfully completed Step N probe directory, not the r0.41 partial probe. The r0.42 executed block and all reused input artifacts are hash-checked before and after. Only its two exact guard definitions are extracted, hash-checked and sourced in isolated child Bash processes. Missing or changed expected inputs must stop; no reconstruction or automatic rerun. Full Terminal output with the final completion marker or error and the fresh private directory are retained. Serial stages have a 60-second shared stage budget, at most 15 seconds plus 1-second kill grace per external stage, file-size limit and scoped before/after process/resource observations; unexpected status, diagnostic, unresponsiveness or sustained yellow/red memory pressure requires a stop. All controls require review against actual raw output, changes and refusal reason before any PY-02 acceptance or S1 request; a successful script is not automatically an acceptance. A different valid RTLIL formatting/alias may stop the fixture guard, not prove the semantics invalid. No automatic fallback, general parser/classifier, aggregate RSS/hard containment claim, or S1 execution.

Exact saved Step N2 block SHA-256: `146df982a43135d5ec0b044a9ff5a63f5cf644f7d3d56c4526706b2a0d361749`.

```bash
/bin/bash -s -- "$@" <<'RTLCF_N2'
set -Eeuo pipefail
umask 077
probe=not-created
trap 'rc=$?; printf "STOP Step N2 (status %s, line %s): %s\nRetained probe: %s\n" "$rc" "$LINENO" "$BASH_COMMAND" "$probe" >&2; exit "$rc"' ERR
test "$#" -eq 2
case "$1" in /*) ;; *) echo 'Need absolute path to saved r0.42 block.' >&2; exit 1;; esac
case "$2" in /*) ;; *) echo 'Need absolute path to retained completed Step N directory.' >&2; exit 1;; esac
old_script="$1"
prior="$(cd "$2" && pwd -P)"
root="$HOME/.local/rtl-counterexample-filter"
y="$root/eda/yosys-0.59.1/bin/yosys"
limiter=/opt/homebrew/bin/gtimeout
export PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C
unset PYTHONPATH PYTHONHOME VIRTUAL_ENV
test "$(uname -m)" = arm64
test "$(sysctl -n hw.memsize)" = 8589934592
test -x "$limiter"
check_hash() { printf '%s  %s\n' "$1" "$2" | /usr/bin/shasum -a 256 -c -; }
check_identity() {
  local status
  check_hash 2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4 "$y"
  test "$(git -C "$root/src/yosys-0.59.1" rev-parse HEAD)" = 26b51148a80ea546481cf4f0516be97e4ba251cc
  status="$(git -C "$root/src/yosys-0.59.1" status --porcelain --untracked-files=all --ignored=matching)"
  test -z "$status"
  check_hash 54a295e2bff7a84b229473cc21f89374b097342b52192efd36e46603a14eb391 "$old_script"
  check_hash 418387211bb830ebbbdce2232ed0782885827be34e18a8e8328731da8252fc2e "$prior/reference/model.il"
  check_hash 22296f3807d7e6d5188fe92579fc8f418a0b87fa938b46c7096edf520a07ab90 "$prior/candidate/model.il"
  check_hash c8a981d2b35da8b240495001f999148275f71a1a7a5f1a026b6f3d2b879d6626 "$prior/monitor.sv"
  check_hash c1456e5cac1132b04f9e31672664c713111f34882b8167a8da4635f3ed5fd18a "$prior/legal/model.aig"
  check_hash f76570bb287cb92d827a5118eb37d06bb9ab1509ae3783e0cbba7f92ceff06f0 "$prior/legal/model.aim"
  check_hash eb87b8a8a632ed14c5016c9b58183f5a597d83a29164ce0ccf973d6488f5da73 "$prior/legal/model.ywa"
  check_hash 101dd2ba83d118ff63fb866e42445aa48952d1fec99471cd11c5c7341fb1fb41 "$prior/legal/trace.aiw"
}
check_remaining() {
  local remaining
  remaining="$(ps -axo pid,ppid,pgid,comm,args | awk -v root="$root" '$4 !~ /(^|\/)(awk|ps)$/ && ($4 ~ /(^|\/)(abc|yosys|yosys-abc|sby|yosys-witness|iverilog|ivl|ivlpp|vvp|gtimeout)$/ || (index($0,root) && $0 ~ /\/(sby|yosys-witness|yosys-abc|yosys|abc)( |$)/)) {print}')"
  test -z "$remaining" || { printf 'Remaining matching processes; stop:\n%s\n' "$remaining"; return 1; }
}
check_identity
check_remaining
df -Pk "$root"
test "$(df -Pk "$root" | awk 'NR==2 {print $4}')" -ge 5242880
/usr/bin/memory_pressure -Q
probe="$(mktemp -d "${TMPDIR:-/tmp}/rtlcf-direct-seq-negatives.XXXXXX")"
cd "$probe"
echo "Supplement probe files retained at $probe"
SECONDS=0
mkdir init constraint ambiguous-map constraint-map
# Exact reviewed r0.42 guards, not a new validator or a whole rerun.
{ sed -n '78,90p' "$old_script"; sed -n '106,207p' "$old_script"; } > guards.sh
check_hash 97899d452ca2038dcafe9fe1535670cfc43904b5258d1e74c2e20c03ed655796 guards.sh
run_stage() {
  local expected="$1" name="$2" rc=0 bound
  shift 2
  bound=$((60 - SECONDS - 2))
  test "$bound" -gt 0 || { echo 'Overall stage budget exhausted.'; return 1; }
  test "$bound" -le 15 || bound=15
  printf '\n== %s: ' "$name"; printf '%q ' "$@"; printf '\n'
  (ulimit -f 16384; "$limiter" --kill-after=1s "${bound}s" /usr/bin/time -l /usr/bin/env -i HOME="$probe" PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C "$@") >"$name.out" 2>"$name.time" || rc=$?
  printf 'External exit status: %s\n' "$rc"
  grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' "$name.time" || :
  if test "$rc" -ne "$expected"; then tail -40 "$name.out" "$name.time"; return 1; fi
  check_remaining
}
show_diff() {
  local rc=0
  diff -u "$1" "$2" || rc=$?
  test "$rc" -eq 1
}
# 1. No finite value-independent input prefix can remove the arbitrary q0.
(
  cd init
  cat > dut.sv <<'RTL'
module dut(input clk, d, output reg q);
  always @(posedge clk) q <= q ^ d;
endmodule
RTL
  run_stage 0 inspect "$y" -Q -T -p 'read_verilog -sv dut.sv; hierarchy -check -top dut; proc; opt_clean; write_rtlil model.il'
  cat dut.sv model.il
  /usr/bin/shasum -a 256 dut.sv model.il
  # Fixture-specific inspection: one positive-edge DFF and one XOR with q,d.
  awk '
    $1=="attribute" && $2=="\\init" {bad=1}
    $1=="cell" {t=$2; cells++}
    t!="" && $1=="parameter" && $2=="\\WIDTH" {w=$3}
    t!="" && $1=="parameter" && $2=="\\CLK_POLARITY" {pol=$3}
    t!="" && $1=="connect" {s[$2]=$3}
    t!="" && $1=="end" {
      if (t=="$dff") {
        ff++; if (w!=1 || pol!="1\0471" || s["\\CLK"]!="\\clk" || s["\\Q"]!="\\q" || s["\\D"]=="") bad=1
        ff_d=s["\\D"]
      } else if (t=="$xor") {
        xx++; if (!((s["\\A"]=="\\q" && s["\\B"]=="\\d") || (s["\\A"]=="\\d" && s["\\B"]=="\\q")) || s["\\Y"]=="") bad=1
        xor_y=s["\\Y"]
      } else bad=1
      for (k in s) delete s[k]; t=w=pol=""
    }
    END {if (bad || cells!=2 || ff!=1 || xx!=1 || ff_d!=xor_y) exit 1}
  ' model.il
  echo 'REFUSED unsupported initialization: q after any prefix retains dependence on q0; no export, search or replay.'
)
# 2. An output-dependent assumption can mask the already observed mismatch.
(
  cd constraint
  mkdir reference candidate
  cp "$prior/reference/model.il" reference/model.il
  cp "$prior/candidate/model.il" candidate/model.il
  cmp "$prior/reference/model.il" reference/model.il
  cmp "$prior/candidate/model.il" candidate/model.il
  awk '
    /else begin assume\(!rst\); assume\(!d\); assert\(gold_q == gate_q\); end/ {
      n++; sub(/assert\(gold_q == gate_q\)/,"assume(gold_q == gate_q); assert(gold_q == gate_q)")
    }
    {print}
    END {if (n!=1) exit 1}
  ' "$prior/monitor.sv" > monitor.sv
  show_diff "$prior/monitor.sv" monitor.sv
  run_stage 0 inspect "$y" -Q -T -p 'read_rtlil reference/model.il; rename dut gold; read_rtlil candidate/model.il; rename dut gate; read_verilog -formal monitor.sv; hierarchy -check -top search_top; proc; opt_merge; opt_clean; write_rtlil model.il'
  cat monitor.sv model.il
  /usr/bin/shasum -a 256 reference/model.il candidate/model.il monitor.sv model.il
  # Inspect the actual equality and assumption/assertion in the monitor module.
  # Also review observation EN connectivity in the printed RTLIL before acceptance.
  awk '
    $1=="module" {monitor=($2=="\\search_top")}
    monitor && $1=="cell" {t=$2; name=$3}
    monitor && t!="" && $1=="parameter" && $2=="\\FLAVOR" {fl=$3}
    monitor && t!="" && $1=="connect" {s[$2]=$3}
    monitor && t!="" && $1=="end" {
      if (t=="$eq" && ((s["\\A"]=="\\gold_q" && s["\\B"]=="\\gate_q") || (s["\\A"]=="\\gate_q" && s["\\B"]=="\\gold_q"))) {
        if (s["\\Y"]=="") bad=1; else eq[s["\\Y"]]=1
      }
      if (t=="$check") {
        if (fl=="\"assume\"") na++; else if (fl=="\"assert\"") nb++; else bad=1
        pred[name]=s["\\A"]; en[name]=s["\\EN"]; kind[name]=fl
      }
      if (t=="\\gold" || t=="\\gate") {
        if (s["\\clk"]!="\\clk" || s["\\rst"]!="\\rst" || s["\\d"]!="\\d") bad=1
        if (t=="\\gold" && s["\\q"]=="\\gold_q") g++
        if (t=="\\gate" && s["\\q"]=="\\gate_q") c++
      }
      for (k in s) delete s[k]; t=name=fl=""
    }
    END {
      for (n in pred) if (pred[n] in eq) {
        if (en[n]=="" || en[n] ~ /^[0-9]+\047/) bad=1
        if (kind[n]=="\"assume\"") {a++; a_en=en[n]} else {b++; b_en=en[n]}
      }
      if (bad || na!=6 || nb!=1 || a!=1 || b!=1 || a_en!=b_en || g!=1 || c!=1) exit 1
    }
  ' model.il
  echo 'REFUSED unsupported constraint: equality of candidate and reference outputs is not independent primary-input legality; no export, search or replay.'
)
# 3. Consistent duplicate index in both maps, with unchanged actual AIG.
(
  cd ambiguous-map
  cp "$prior/legal/model.aig" model.aig
  awk '$0=="input 2 0 d" {n++; $0="input 1 0 d"} {print} END {if(n!=1) exit 1}' "$prior/legal/model.aim" > model.aim
  awk '$0=="    {\"input\": 2, \"offset\": 0, \"path\": [\"\\\\d\"]}" {n++; sub(/"input": 2,/, "\"input\": 1,")} {print} END {if(n!=1) exit 1}' "$prior/legal/model.ywa" > model.ywa
  show_diff "$prior/legal/model.aim" model.aim
  show_diff "$prior/legal/model.ywa" model.ywa
)
# Companion constraint custody negative: omit one real assumption record only.
(
  cd constraint-map
  cp "$prior/legal/model.aig" model.aig
  cp "$prior/legal/model.aim" model.aim
  awk '$0=="    [\"$assume$../monitor.sv:10$17\"]," {n++; next} {print} END {if(n!=1) exit 1}' "$prior/legal/model.ywa" > model.ywa
  show_diff "$prior/legal/model.ywa" model.ywa
  cmp "$prior/legal/model.aim" model.aim
)
reject_map() (
  cd "$1"
  cmp "$prior/legal/model.aig" model.aig
  /usr/bin/shasum -a 256 model.aig model.aim model.ywa
  # Fresh -e shell: do NOT wrap fixture_map in if/||; that disables errexit.
  run_stage 1 check /bin/bash -euo pipefail -c '
    exec 2>check.err
    source "$1"
    header="$(check_header 5 6 formal)"
    test "$header" = 5
    fixture_map 1 5 5 2 1 6
    echo ACCEPTED
  ' _ "$probe/guards.sh"
  printf 'fixture map: %s\n' "$2" > expected.err
  cmp expected.err check.err
  test ! -s check.out
  test -f named.positions
  test ! -s named.positions
  cat check.err
  echo 'REFUSED before named stimulus or proposal.'
)
reject_map ambiguous-map 'duplicate ordinary bit or index'
reject_map constraint-map 'property map count mismatch'
# No AIG or trace for semantic refusals; no trace in either map trial.
unexpected="$(find init constraint -type f \( -name '*.aig' -o -name '*.aiw' -o -name '*.yw' -o -name 'named.positions' \) -print)"
test -z "$unexpected"
unexpected="$(find ambiguous-map constraint-map -type f \( -name '*.aiw' -o -name '*.yw' -o -name 'named.trace' \) -print)"
test -z "$unexpected"
cmp "$prior/reference/model.il" constraint/reference/model.il
cmp "$prior/candidate/model.il" constraint/candidate/model.il
check_identity
check_hash 97899d452ca2038dcafe9fe1535670cfc43904b5258d1e74c2e20c03ed655796 guards.sh
check_remaining
/usr/bin/memory_pressure -Q
du -sk .
printf 'Total supplement elapsed (shell seconds): %s\n' "$SECONDS"
printf 'Supplement probe files retained at %s\n' "$probe"
echo 'Step N2 finished; stop and report full receipt for review. No S1.'
RTLCF_N2
```

## Native Step N2 r0.43 completed receipt (2027-01-01 Pacific)

**Executed successfully at the declared negative-only native scope.** The user ran the exact published r0.43 supplement on the physical 8 GiB ARM64 Neo after explicit authorization, starting from main `076d10d9510420059a956bb0630b1caf3b856917` (PR #42). The initial managed-shell attempt stopped at the host memory preflight before creating a probe or running a tool stage. The subsequently completed Terminal run is the evidence here. Saved exact block SHA-256 `146df982a43135d5ec0b044a9ff5a63f5cf644f7d3d56c4526706b2a0d361749`; local complete 503-line Terminal receipt SHA-256 `01fe909d68e88da094d208547dc9b638c3a356dee9c095bc2f30107564df0603`; prior completed Step N receipt SHA-256 `55c363d576f6bb5cc9430426cd19e1795996f3ccdf78921e8250083fff1463e7`. Separate private probe directories and full logs stay local; no private machine paths are published.

| Negative control | Actual native evidence and reviewed disposition |
| --- | --- |
| Unsupported arbitrary initialization | Pinned Yosys RTLIL inspection status 0. Exactly one 1-bit positive-edge DFF on clk, Q=q, D driven by a 1-bit XOR with q,d as its inputs; no init/reset. For every finite common binary prefix, q equals q0 XOR the prefix parity, so opposite initial q values remain opposite; unlike T4, reset independence is absent. Refused before formal lowering, export, search or replay. PASS. |
| Unsupported constraint | Pinned Yosys RTLIL inspection status 0. Hash-bound legal original models reused; exactly one monitor change adds `assume(gold_q == gate_q)` in the observation branch. Actual instances bind identical clk,rst,d to both originals and separate q outputs; six assume checks and one assert. The added assumption and assertion share the actual equality predicate and nonconstant enable. Independent connectivity review traces that enable to phase != 0 and phase != 1; phase starts at 0 and advances once per driven edge until 2, so both checks are enabled at observation phase 2. The prior independently replayed legal two-edge reset/d=1 prefix yields reference q=1 and candidate q=0; the extra undriven observation row remains rst=0,d=0. The added equality assumption excludes precisely this legal mismatch, not independent causal primary-input legality. Refused before formal lowering/export/search/replay, without claiming a favorable no-witness result. PASS. |
| Ambiguous map | Unchanged actual legal AIG; AIM and YWA each change only the ordinary d index 2 to 1, colliding with rst. This is a mutually consistent ambiguous mapping in the two formats, not mere ordering or cross-format disagreement. Exact r0.42 `fixture_map` guard status 1, diagnostic `fixture map: duplicate ordinary bit or index`, empty stdout and empty `named.positions`. Refused before named stimulus or proposal. PASS. |
| Constraint map custody (companion negative) | Unchanged actual legal AIG and AIM; only one real assumption record removed from YWA, leaving five instead of six required by the actual header. Exact r0.42 guard status 1, diagnostic `fixture map: property map count mismatch`, empty stdout and empty `named.positions`. Refused before named stimulus or proposal. Distinct from the semantic constraint refusal. PASS. |

Independent read-only artifact and semantic reviews confirmed literal source/map changes, actual RTLIL feedback and observation enable connectivity, exact identity hashes and expected refusal diagnostics. The two original r0.42 guard definitions extracted for the check are byte-identical and hash-bound (`97899d452ca2038dcafe9fe1535670cfc43904b5258d1e74c2e20c03ed655796`). Reused legal model/monitor/map/trace hashes agree with the preceding r0.42 receipt; the retained semantic-inspection folders contain no exported AIG or trace, and the map-negative folders contain no trace or usable named stimulus. The pinned Yosys executable SHA-256 and clean pinned source identity, exact saved r0.42 block and reused artifacts were checked before and after. No scoped matching process remained at completion. All four external stages returned expected statuses (0, 0, 1, 1), displayed individual wall times 0.01, 0.00, 0.00, 0.00 s, maximum individual reported RSS 11,649,024 bytes, zero swaps; system-wide free memory 52% at both ends, 61,011,732 KiB free disk, private probe 104 KiB, whole-second shell timer 1 s. Final completion marker present. No ABC, simulator, converter, SBY, positive rerun or automatic fallback. These tiny-fixture observations do not establish hard containment, aggregate RSS, product performance, or two-worker resource fit.

| Retained artifact | SHA-256 |
| --- | --- |
| init/dut.sv | b1dd7f97022ab544d03e0926b9557e04b3ff166c15ea1171a963f467869661a9 |
| init/model.il | 3b72a992d936b40083cf41c268ef9d6b2875ddb8c22729adf79b945088800764 |
| constraint/reference/model.il | 418387211bb830ebbbdce2232ed0782885827be34e18a8e8328731da8252fc2e |
| constraint/candidate/model.il | 22296f3807d7e6d5188fe92579fc8f418a0b87fa938b46c7096edf520a07ab90 |
| constraint/monitor.sv | 290abd40af6d5218fe125428aefe8826b8fede79e751717736d9a5b0326499d4 |
| constraint/model.il | 438bd5f7612f795cb5cbc62c7e4de35c4061a290da9257dc7fbc0fdc62aa25bf |
| Both copied legal model.aig | c1456e5cac1132b04f9e31672664c713111f34882b8167a8da4635f3ed5fd18a |
| ambiguous-map/model.aim | c3fac7305582f9cfd0fa8b3b7238cc2e2aebb503c4984308accffd061c92bffa |
| ambiguous-map/model.ywa | 463d541d08ab2a1ca44f6802d9e0070c592c8e3cab3eaa2afd3431a4f9c1180a |
| constraint-map/model.aim (unchanged legal AIM) | f76570bb287cb92d827a5118eb37d06bb9ab1509ae3783e0cbba7f92ceff06f0 |
| constraint-map/model.ywa | c680685908dfc83a90730e9d719dc57670b64c74e7843660ee4e4a0c0815cffb |

**r0.44 reviewed acceptance:** Step N2 PASS at fixture-specific scope; the prior r0.42 controls remain accepted. Jointly, PY-01 and PY-02 scoped PASS for native upstream feasibility, including the previously missing distinct refusals. Select the narrow direct Yosys/ABC path as the initial sequential implementation candidate, with independently replayed original RTL confirmation and exact map/legality/refusal boundaries. FP-04 CONTINUE to S1 only subject to separate explicit user authorization; S1 remains NOT_RUN. PY-03/04, a production eligibility classifier and Go decoder, general supported RTL subset, full Python-free released runtime, L1–L4, two-worker operation, product and benchmark claims remain unqualified. No additional native tool run or implementation occurred during the receipt review or acceptance update. This acceptance does not authorize a new native execution, weaken a refusal boundary, or grant proof credit.
