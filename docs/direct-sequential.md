# Direct Python-free sequential path: rehearsal and native Step N

**Status (2026-12-31 Pacific, r0.42):** independent Linux rehearsal completed at the scope below. Native Neo Step N r0.41 **ATTEMPTED, STOPPED at a fixture map-order guard; qualification INCOMPLETE**. The revised procedure below is document-review-only and awaits explicit renewed native execution authority. PY-01/02 remain pending a complete native receipt; PY-03/04 are later actual Go/runtime work. Accepted S0/M2 facts, comparison contract, tool pins and S1 stop boundary are unchanged. No project implementation, no EQY install, no profiling claim.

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

Separate pinned-source `witness.py aiw2yw` and display executed after the direct runs on the actual raw legal/rare artifacts, with installed Linux Click 8.4.2 (not native Click 8.1.8); both agree with independent named steps. Converter 0.21/0.13 s elapsed on two preliminary runs, not a comparative benchmark. Source/runtime closure: direct Yosys native passes only (no `abc` pass), explicit compiled ABC, Icarus compile and explicit vvp, separately declared oracle-only Python. Linux `strace` attempt failed before executing child (ptrace permission denied); no claim of complete process tracing or Python-absent system. Native separate closed-path oracle comparison and local process/resource receipts still needed; SBY not installed/executed here. No system Python removal. Review actual command/linkage and available child observations, retain full PY-04 negative-dependency/child checks for actual runtime. No hard containment claim.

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
- FP-04: r0.41 CONTINUE authorized the bounded native Step N attempt only. It stopped at a fixture guard. r0.42 disposition: REVIEW/HOLD pending explicit user authority to execute the revised complete probe; evidence is insufficient for PY-01/02 acceptance, S1, two workers, general adapter, performance benefit or Python-free release.

## Step N: revised native direct search, replay and separate oracle (awaiting authorization)

**HOLD:** r0.41 was attempted and stopped. This revised r0.42 block is prepared and adversarially reviewed, not executed; it is not authority to retry. Only after the user explicitly authorizes the corrected native Step N, copy **the entire single Bash block below**, from `/bin/bash` to the final `RTLCF_N` line, into a fresh Mac Terminal. Do not resume in the retained partial directory. No preamble, download, reinstall, repo clone, dependency change, or repeat M1/M2. It checks the existing pinned binaries/clean source and creates a new private directory; the old receipt stays intact. Serial stages share the 180-second budget, at most 25 seconds plus 1-second kill grace per external command, file-size limits, stage times/RSS and process snapshots. Stop if any check fails; report the full receipt or error and do not retry automatically. Stop with Control-C on unresponsiveness or sustained yellow/red memory pressure. The revised fixture guards compare validated actual AIM/YWA mappings and named RTL stimuli rather than presumed port ordering; unexpected or ambiguous map, width, frame, constraint or named prefix still deliberately stops the receipt. The raw zero clock bits and exact final zero observation row (including the unconstrained rare observation inputs) are deliberately narrow receipt signatures carried forward from r0.41; another potentially legal signature stops for review, not an automatic rejection or claim of invalidity. The checks are specific to the two inspected fixtures and pinned map formatting, not a general JSON-validity checker or production decoder. The separate pinned converter must still parse each complete positive-witness map. Replays use the mapped actual driven edges; the extra observation frame is not driven. Separate upstream oracle is invoked only after direct search and replay, and may confirm mappings but cannot substitute for independent original replay. Native PY-01/02 acceptance remains pending review of actual returned maps, dimensions, named prefix, controls and final receipt. No product implementation, hard containment claim, or S1.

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
