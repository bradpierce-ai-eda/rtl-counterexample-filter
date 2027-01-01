# Direct Python-free sequential path: rehearsal and native Step N

**Status (2026-12-31 Pacific):** independent Linux rehearsal completed at the scope below. Native Neo direct qualification **NOT_RUN**. PY-01/02 still pending native receipt; PY-03/04 are later actual Go/runtime work. No change to the accepted S0/M2 facts, comparison contract, selected tool pins, or S1 stop boundary. No project implementation, no EQY install, no profiling claim.

## Source and command review

- Exact [SBY core at 11fd202f](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/sbysrc/sby_core.py) (blob `7a67cd38245bc4152a09a9d2cad1d718daac12b6`, lines 1098–1134, 1256–1278) and [ABC engine](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/sbysrc/sby_engine_abc.py) (blob `42dbd0a02c2e1bd5cde1c2b5c5fb80a0f64f9885`, lines 65–150) inspected. SBY prepares RTLIL, lowers formal/clock/init semantics, maps to AIGER with `-zinit`, folds constraints, calls ABC bmc3 and writes a raw trace. No need to replicate the supervisor. Historical T4 scripts/logs and semantic prefix are recorded in [Step K/L](macos.md#step-k-sequential-original-replay-and-abc-witness-export-probe-prepared-not-yet-executed); the complete historical generated native scripts were not collected here.
- [Pinned Yosys AIGER source](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/backends/aiger/aiger.cc), [formalff](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/passes/sat/formalff.cc), [async2sync](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/passes/sat/async2sync.cc), [converter](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/backends/smt2/witness.py) inspected at relevant code. `formalff -clk2ff` assumes one clock; **do not use it to infer that assumption**. Source has formal-check lowering and explicit init-only map entries; `-zinit` does not mean force original RTL initial state. The narrow direct candidate uses built-in `aigmap`, rather than invoking a second ABC for mapping. It excludes general memories, async/multiple clocks, unsupported init/auxiliary signals, uncontrolled unknowns and general assertions unless separately reviewed/qualified. Trusted fixture harness assertions/assumptions only. Separate original elaboration; the monitor is not a substitute for original replay.
- Both [bundled ABC fold implementation](https://github.com/YosysHQ/abc/blob/1c5ed1ce378cc04beac30bb31abc4c37c8467042/src/aig/saig/saigConstr2.c) (blob `79f557616eb6a563d0a78f8e0d6a3092d9f309cc`) and [standalone ABC fold](https://github.com/berkeley-abc/abc/blob/f53b0162cdf382f6e504949431fb3a4b3503427e/src/aig/saig/saigConstr2.c#L947) inspected. The relevant functions match: create original CIs in order, OR constraint violations, OR into an added sticky FF, gate bad output with inverse of current-or-prior violation. `fold -s` disables sequential cleanup, unlike historical SBY default; it keeps the added latch and avoids avoidable state-removal ambiguity in this first profile. Inspect actual pre/post dimensions and native export; never drop constraints. `write_cex -a` writes raw bits and `# DONE` ([source](https://github.com/berkeley-abc/abc/blob/f53b0162cdf382f6e504949431fb3a4b3503427e/src/base/io/io.c)). ABC may exit zero even without a trace. No output asserted is not proof credit.
- Candidate: a separate original RTLIL checkpoint per side, compose by renaming tops and reading a trusted monitor, lower/map/write AIGER in a single Yosys invocation, direct standalone pinned ABC search. This reuses existing native installations and only a bounded subset of passes, not a general reproduction of SBY. Source review plus actual older-binary rehearsal is not exact target qualification.

## Actual independent observations

Linux x86-64 rehearsal with Yosys **0.52** (fee39a3284c90249e1d9684cf6944ffbbcbb8f90), Icarus **12.0** and exact standalone ABC **f53b0162cdf382f6e504949431fb3a4b3503427e** already built in earlier rehearsal; no new package or source changes. Executable SHA-256 Yosys `0e2b5c8f3ba616fa9ac5b05830e86181577ebf60d99401c10993885ff656e3ab`, Icarus `99633b21371b5fc6ddc3156c9402c10e2915a94feb99ddc5eb01ba8f02758462`, vvp `dc287630d71c187dcf258a9d3c7d4aa77d2c3c2c4c7515debe91d000ea40c1df`, ABC `be2199e20f091382bd86c3bcd6bde36dbf7b4102e43b7204fe3310cc9b927ced`. Source identities for ABC and Yosys 0.59.1 read from clean staged trees. Older Yosys and Icarus are intentionally not the pinned Mac binaries. Exact portable body below was run successfully with absolute Linux executables, Linux Icarus resource-path flags, `env -i` without oracle PATH, GNU time, and 25s per-stage timeout. 29 direct command invocations, displayed stage wall times summed 1.57 s, max reported direct RSS 18,932 KiB; workspace 528 KiB. Not end-to-end runtime, not aggregate memory, not speedup, not native.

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

## Decoder boundary and efficiency dispositions

Use the exact qualified ABC native raw variant: one all-zero initialization line, complete binary primary-input rows and `# DONE`, one output, expected frame count/width, no multiple traces, unknown or missing bits, trailing records or permissive header guessing. Bind original AIG header/map, pinned generator and engine transform identity; count the one extra fold latch when constrained, verify pre/post counts, do not use init-only data as stimulus. Map by exact input index and path/offset, verify completeness/nonduplication and original RTL binding, distinguish clock schedule from raw clock values, and reject unsupported seq/init mappings unless qualified by original-reset independence. Flat named input bits only initially. Ambiguous/wrong widths, missing/truncated terminator, map/hash mismatch, unsupported auxiliaries, arbitrary initialization or two clocks must not propagate a proposal. Fixture-specific shell checks are intentionally not the production decoder. Current v1 witness format unchanged. PY-03 will test actual owned Go decoder and independent fixed raw and mutated negative fixtures plus upstream differential oracle; no generic parser written here.

- EF-01: separately prepared `proc; flatten; opt_clean` checkpoints reused unchanged (four private trial loads). Exploratory additional `opt_expr` before checkpoint on both T4 originals retained the observed legal witness, but no meaningful measured savings or broad sequential/init/constraint metadata equivalence; keep existing checkpoint until receiving qualification, rather than blindly choose deeper mapping.
- EF-02: fused compose/lower/map/export works in one Yosys invocation, without external mapping ABC. Keep independent original prep and private model contexts; raw search remains separate ABC. Tiny fixture launch-count improvement only; qualify actual front-end namespace/macro independence and failure boundary before adoption. No persistent process.
- EF-03/RC-13: new fixed trusted observer accepts two exact-width binary plusargs; one separate Icarus compile per original, fresh vvp for both prefixes, hashes unchanged after both, observations identical to independent expected values. This is a concrete interface for further qualification, not a claim of cross-job compile-cache readiness. Keep current fresh baseline until RC-13 and RP qualification; no persistent interpreter.
- Alternative: preliminary direct Yosys SAT `sat -seq 3 -set-assumes -prove-asserts -show-inputs -show-ports -dump_json witness.json` on separately composed legal pair also found the legal primary-input sequence with arbitrary initial q values (not replay inputs). Not selected as fallback; not checked on full controls or native, retain as bounded alternative if ABC cannot pass. No proof credit.
- FP-04: CONTINUE to bounded native Step N only. Evidence enough for the next qualification probe, not enough for S1, two workers, general adapter, performance benefit, or Python-free release.

## Step N: native direct search, replay and separate oracle (prepared, not executed)

Copy **the entire single Bash block below**, from `/bin/bash` to the final `RTLCF_N` line, into a fresh Mac Terminal. No preamble, download, reinstall, repo clone, or dependency change. It checks the already installed binaries and clean pinned source, creates a private temporary directory and runs serially. Overall stage budget 180 seconds, individual maximum 25 seconds plus 1 second kill grace, per-command file-size limit, stage times/RSS and process snapshots. Stop if any check fails; report entire receipt or last error; do not retry automatically. Stop with Control-C if host becomes unresponsive or shows sustained yellow/red memory pressure. An unexpected difference in map/trace (even a potentially valid witness) deliberately stops this narrow receipt rather than guessing. The independent oracle is invoked only after the direct search and replay. Native wrapper/oracle commands syntax-checked but not executed; Linux portable portion rehearsed. S0 acceptance remains pending independent review of the actual returned maps, dimensions, legal prefix and every control. Process snapshots aren't hard containment. Do not start S1.

```bash
/bin/bash <<'RTLCF_N'
set -euo pipefail
umask 077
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
find reference candidate control rare -name '*.sv' -print | sort | while IFS= read -r f; do hash "$f"; done
hash monitor.sv illegal-monitor.sv trusted_tb.sv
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
    monitor=monitor; side=candidate; depth=4
    case "$trial" in illegal) monitor=illegal-monitor;; matching) side=control;; shallow) depth=2;; esac
    direct prepare "$y" -Q -T -p "read_rtlil ../reference/model.il; rename dut gold; read_rtlil ../$side/model.il; rename dut gate; read_verilog -formal ../$monitor.sv; $lower; formalff -assume; $map; write_aiger -I -B -zinit -no-startoffset -map model.aim -ywmap model.ywa model.aig"
    printf '\n== %s map and header ==\n' "$trial"
    hash model.aig model.aim model.ywa
    awk 'NR==1 {print; if ($2<=0 || $3!=5 || $4<=0 || $5!=0 || $7!=1 || $8<=0) exit 1; exit}' model.aig
    cat model.aim model.ywa
    direct search "$abc" -c "read_aiger model.aig; print_stats; fold -s; print_stats; strash; bmc3 -F $depth -v; write_cex -a trace.aiw"
    cat search.out
    if test "$trial" = legal; then
      grep -q 'asserted in frame 2' search.out
      test -s trace.aiw; hash trace.aiw; cat trace.aiw
      # Fixture-specific signature, NOT a general map decoder. Inspect the
      # printed raw map/header in the receipt before accepting this result.
      grep -Fq '"input": 1, "offset": 0, "path": ["\\d"]' model.ywa
      grep -Fq '"input": 2, "offset": 0, "path": ["\\rst"]' model.ywa
      grep -Fq '"edge": "posedge", "input": 0' model.ywa
      latches=$(awk 'NR==1 {print $4; exit}' model.aig)
      grep -Fq "\"latch_count\": $latches," model.ywa
      grep -Fq '"input_count": 5,' model.ywa
      awk -v expected="$((latches+1))" 'NR==1 {if ($0 !~ /^0+$/ || length($0)!=expected) exit 1} NR==2 {if ($0 !~ /^001[01][01]$/) exit 1} NR==3 {if ($0 !~ /^010[01][01]$/) exit 1} NR==4 {if ($0 !~ /^000[01][01]$/) exit 1} NR==5 {if ($0!="# DONE") exit 1} END {if (NR!=5) exit 1}' trace.aiw
    else
      grep -q 'No output asserted in' search.out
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
      direct "replay-$d" "$vvp" ${ivl_run[@]+"${ivl_run[@]}"} sim.vvp +s0=10 "+s1=0$d"
      cat "replay-$d.out"; cmp "expected-$d" "replay-$d.out"
    done
    hash sim.vvp | cmp - compiled.sha
  )
done
(
  cd rare
  direct prepare "$y" -Q -T -p "read_rtlil reference/model.il; rename dut gold; read_rtlil candidate/model.il; rename dut gate; read_verilog -formal monitor.sv; $lower; $map; write_aiger -miter -zinit -no-startoffset -map model.aim -ywmap model.ywa model.aig"
  hash model.aig model.aim model.ywa
  cat model.aim model.ywa
  direct search "$abc" -c 'read_aiger model.aig; print_stats; strash; bmc3 -F 4 -v; write_cex -a trace.aiw'
  cat search.out; grep -q 'asserted in frame 3' search.out
  hash trace.aiw; cat trace.aiw
  printf '%s\n' 00000 00000000000001 01100111001010 01001001110100 00000000000000 '# DONE' > expected-trace
  cmp expected-trace trace.aiw
  # Exact directly observed bit indices for this fixture; fail closed on drift.
  grep -Fq '"edge": "posedge", "input": 0' model.ywa
  grep -Fq '"input": 13, "offset": 0, "path": ["\\rst"]' model.ywa
  i=1
  while test "$i" -le 12; do
    grep -Fq "\"input\": $i, \"offset\": $((i-1)), \"path\": [\"\\\\d\"]" model.ywa
    i=$((i+1))
  done
  for side in reference candidate; do
    (
      cd "$side"
      direct compile "$iverilog" ${ivl_compile[@]+"${ivl_compile[@]}"} -g2012 -s trusted_tb -o sim.vvp dut.sv ../trusted_tb.sv
      direct replay "$vvp" ${ivl_run[@]+"${ivl_run[@]}"} sim.vvp +s0=1000000000000 +s1=0101001110011 +s2=0010111001001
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
  grep -Fq 'connect \CLK \clk' model.il
  grep -Fq 'connect \CLK \clk2' model.il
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
      grep -Fq '#1 d[11:0] = 101001110011' oracle-display.out
      grep -Fq '#2 d[11:0] = 010111001001' oracle-display.out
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
  grep -Fq '#0 rst[0] = 1' oracle-display.out
  grep -Fq '#1 d[0] = 1' oracle-display.out
  grep -Fq '#1 rst[0] = 0' oracle-display.out
)
check_identity
check_remaining
/usr/bin/memory_pressure -Q
du -sk .
printf 'Total probe elapsed (shell seconds): %s\n' "$SECONDS"
printf 'Probe files retained at %s\n' "$probe"
echo 'Step N finished; stop and report full receipt, not product qualification.'
RTLCF_N

```
