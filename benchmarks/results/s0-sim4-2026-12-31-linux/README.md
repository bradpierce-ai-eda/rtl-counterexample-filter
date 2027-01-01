# S0 supplement: independent Linux/x86-64 sim4 rehearsal

Date: 2026-12-31 (Pacific). Starting main: `dc2555cb291885930912dbbf7ac9269ed0ea08ed`. Upstream-only, inspected synthetic fixtures. This is **not** native Neo qualification, product implementation, general semantic qualification, whole-tree containment, or comparative performance evidence. The prior native S0 receipt remains unchanged. No paid VM, EQY installation, or project Go/harness/CI code.

## Identity and setup

Candidate: upstream Berkeley ABC exact commit [f53b0162cdf382f6e504949431fb3a4b3503427e](https://github.com/berkeley-abc/abc/tree/f53b0162cdf382f6e504949431fb3a4b3503427e), permissive upstream copyright.txt. Separate checkout and build; no edits to upstream source. Linux rehearsal host Debian 13 (trixie), x86-64, GCC 14.2.0, GNU Make 4.4.1, observed 9 logical CPUs and about 9.7 GiB total RAM. Build in writable private sibling directory using three jobs for authoring-host speed, `-O1` for bounded setup, not a performance-optimized comparison. Native target remains serial Apple clang build and original qualified baseline.

Exact build command (from the empty build directory; `src` is the verified absolute checkout path):

```sh
timeout --kill-after=10s 1200s /usr/bin/make -f "$src/Makefile" \
  ABCSRC="$src" -j3 CC=/usr/bin/gcc CXX=/usr/bin/g++ \
  ABC_USE_STDINT_H=1 ABC_USE_NO_READLINE=1 ABC_USE_SLANG=0 \
  ABC_MAKE_NO_DEPS=1 OPTFLAGS=-O1 abc
```

An initial timing-wrapper invocation failed before build because GNU time was absent; used shell `time -p`, not a blind retry of a partial build. Downloaded privately and extracted the following exact Debian packages after APT verified its configured signed 2026-12-21 snapshot; SHA-256 matched package index. No system installation. Older preparer/simulator versions are an explicit Linux rehearsal limitation, not a revision of the native lock.

| Package | Version | SHA-256 |
| --- | --- | --- |
| yosys | 0.52-2 | c950e58a1f554546a91602e5124eb05019a92040e57b0aaa43cf33b032ee9c40 |
| iverilog | 12.0-2+b1 | febe027d2d3f5a7e570844d55758339ab5490acc09f404f214a8719d89d07056 |
| time | 1.9-0.2 | 10257c6fe888e6578550b1f20705d282dd630b76f8df0c006aec3031fefe5e23 |

Yosys banner 0.52 git sha1 fee39a3284c90249e1d9684cf6944ffbbcbb8f90. Exact **v0.59.1** Yosys source checkout (26b51148a80ea546481cf4f0516be97e4ba251cc) supplies its unmodified witness converter `backends/smt2/witness.py` (SHA-256 9b7895d8dc9d9b4a781bbf5545a697de51ae97e9c69eec5e2a7c76d0c089822d) and `ywio.py` (17757e9409fb18d0250e1f283b756d2c96d07772f0259cabab7aa36555bf03fe), via Python with Click 8.4.2 and bytecode suppressed. Pinned converter successfully decoded synthetic complete known input traces first; those traces are **only converter sanity**, not ABC evidence. Source-level converter accepts some incomplete traces with a warning; therefore require strict full dimensions, binary values, terminator, exact map and original replay, not merely converter exit status.

## Predeclared oracles and preparation

- Easy combinational case: only a=1111 distinguishes original outputs 1 and 0; a=1110 gives 0 and 0. Matching control is the reference on both sides, a=1111 gives 1 and 1. Fixed stimulus 1110 misses the easy bug. Each source has top `dut` and is elaborated in its own source directory.
- Rare reachable case: exactly the three transition inputs reset=1,d=0; reset=0,d=a73; reset=0,d=5c9. Reference q after those edges is 0,0,1, candidate q=0,0,0. Adjacent control d=5c8 on final edge gives both 0. State is initialized by the original RTL, no forced state; the legal reset edge is mandatory. Phase monitor guards bad only on that legal three-edge prefix; the fourth formal frame is an observation after the third transition, not a fourth physical edge. Clock schedule comes from the trusted observer and mapped posedge, not a guessed level in AIG input rows. The two 12-bit pattern checks make the rare case a different bounded-search challenge from the easy case; not a theorem about the relative algorithms' speed.
- Separate real formal constraint control must be refused without constraint removal. An initial ordinary-output-plus-assume export with Yosys 0.52 threw std::out_of_range; retained as failed preparation and replaced by inspected explicit assume/assert fixture. Replacement export has one actual AIGER constraint and one bad property, not a stripped graph.

### Original fixtures (verbatim)


`easy/reference/dut.sv` (SHA-256 `9f86bbe7fef2113feb49b6f3f73329d47ac0be32fcdd14e35c0dd8a90b88ee7b`)

```systemverilog
module dut(input [3:0] a, output y);
  assign y = &a;
endmodule
```

`easy/candidate/dut.sv` (SHA-256 `39d1ce066d73026c8a162997176e08d8384fbb89b50ba0c480875d252bb8e735`)

```systemverilog
module dut(input [3:0] a, output y);
  assign y = 1'b0;
endmodule
```

`easy/trusted_tb.sv` (SHA-256 `fcbc9bfc854f56ee28e24e9126309b7279e2bf2392d19c124e3b595ebc032043`)

```systemverilog
`timescale 1ns/1ps
module trusted_tb;
  reg [3:0] a;
  wire y;
  dut u(.a(a), .y(y));
  initial begin
    if (!$value$plusargs("a=%b",a)) $fatal(1,"missing stimulus");
    #2;
    $display("a=%b y=%b",a,y);
    $display("DONE");
    $finish;
  end
endmodule
```

`rare/reference/dut.sv` (SHA-256 `3108199a992c33a43d00f0928e9cd864d1bb798215784ef7e9b54f0bbd2c2de2`)

```systemverilog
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
```

`rare/candidate/dut.sv` (SHA-256 `c8e0068f6dfbcfacf399a94cec67309fe865cc7fde098e790d2ccfe1f2a98f5c`)

```systemverilog
module dut(input clk, rst, input [11:0] d, output reg q = 1'b0);
  always @(posedge clk) q <= 1'b0;
endmodule
```

`rare/monitor.sv` (SHA-256 `eb2398efc31b2f11205a1fcfeb28135047ddc15a56a39c2e8011d45a3eead0da`)

```systemverilog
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
```

`rare/trusted_tb.sv` (SHA-256 `bf353d205c08ec3bc661e65dbeca6ee9b3e021c259c83295032488ad5ad8ac8a`)

```systemverilog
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
    $finish;
  end
endmodule
```

`constraint-formal/constraint.sv` (SHA-256 `6d975776de774aefcb03b0f225fa50f1417ac2e0c11a4e94304df0dc34ba4fda`)

```systemverilog
module conflict(input a);
  always @* begin
    assume (!a);
    assert (!a);
  end
endmodule
```

Matching control has two exact copies of easy/reference/dut.sv and the same observer. In each side's private directory the original preparer command is:

```sh
yosys -p 'read_verilog -sv dut.sv; hierarchy -check -top dut; proc; flatten; opt_clean; rename dut gold; write_rtlil model.il'
```

For candidate, replace `gold` with `gate`. Compose separately prepared originals (easy/match) with `read_rtlil reference/model.il; read_rtlil candidate/model.il; miter -equiv -flatten gold gate search_top; hierarchy -check -top search_top`. For rare, prefix is `read_rtlil reference/model.il; read_rtlil candidate/model.il; read_verilog -sv monitor.sv; hierarchy -check -top search_top; proc; flatten`. Append to each:

```text
opt; techmap; opt; dffunmap; aigmap; opt_clean; check -assert;
write_rtlil pre-aig.il;
write_aiger -zinit -symbols -map model.map -ywmap model.ywa model.aig;
write_aiger -zinit -ascii -symbols model.aag
```

First export without `-zinit` was explicitly refused because `-ywmap` requires it. Retried after checking original explicit zero initialization and verified no additional unknown-initial-state inputs or synthetic init bits: `inits: []`, `seqs: []` in all positive maps; rare pre-AIG state q/seen/phase is explicitly 0/0/000; one mapped posedge, 14 named PIs, 5 zero-initialized latches and one bad output. No nonzero states were forced. Easy AIG header `aag 7 4 0 1 3`; match `aag 4 4 0 1 0`; rare `aag 88 14 5 1 69`. Easy/match map has four in_a bits in ascending original index; rare map has clk at PI 0, d[0] through d[11] at PI 1–12 and rst at PI 13. The constraint control used `read_verilog -formal constraint.sv; prep -top conflict; chformal -lower; techmap; aigmap; opt_clean; write_aiger -zinit -symbols -ywmap model.ywa model.aig; write_aiger -zinit -ascii -symbols model.aag`; actual header `aag 3 1 0 0 2 1 1 0 0`. Never use `&get` to drop constraint metadata on the negative case.

## Actual build, executable and runs

Build completed successfully (1583 object files, elapsed 522.44 s, user 1410.57 s, system 147.08 s; shell time does not measure build peak memory). Both imported source trees clean after build/test. ELF x86-64, dynamically linked to libstdc++, libm, libgcc_s, libc, loader; BuildID f542d19e9bc22e152f56ba7bfca08d57e4434bc1; unstripped 37 MiB executable, SHA-256 `be2199e20f091382bd86c3bcd6bde36dbf7b4102e43b7204fe3310cc9b927ced`. Banner UC Berkeley ABC 1.01 (compiled Dec 31 2026 22:18:56). Scratch build 110 MiB and ABC source 77 MiB. After runs available memory 8.1 GiB, disk 17 GiB; no matching executable processes in post-run snapshot. Not aggregate or in-flight pressure measurements. The actual native Mac installation was not accessible or touched.

Actual `&sim4 -h` exit 0, advertised rarity simulation with bounded search from reachable states. Defaults T=60, F=128, W=64, B=16, C=1000, M=512, N=1, R=0; CaDiCaL default, lighthouse and saved-pattern targets enabled. External cutoff for every run: `timeout -k 1s 5s time -f 'elapsed_seconds=%e maxrss_kib=%M status=%x' -o engine.time /absolute/private/abc -c '<commands>'` (GNU time from extracted package). Fresh directory per invocation, verified input hashes unchanged. Actual commands use `read_aiger model.aig; print_stats; &get; &ps; &sim4 <options>; write_cex -a trace.aiw` except the constraint control uses `&read model.aig; &ps; &sim4 <options>; write_cex -a trace.aiw` to retain actual constraint metadata. Bmc3 comparison uses `read_aiger model.aig; print_stats; bmc3 -F 4 -v; write_cex -a trace.aiw`.

| Run | Exact sim4 options | Engine result / artifact | Wall s | Max RSS KiB |
| --- | --- | --- | ---: | ---: |
| Easy pure | `-T 2 -F 4 -W 1 -B 0 -C 100 -M 32 -N 7 -R 1 -v` | SATISFIABLE, actual trace | 0.01 | 12312 |
| Rare pure | same | UNDECIDED; no trace (0 BMC calls, 1 round) | 0.03 | 12192 |
| Rare combined | `-T 3 -F 4 -W 1 -B 8 -C 100 -M 32 -N 7 -R 2 -v` | SATISFIABLE, actual trace (BMC 0.002 s) | 0.01 | 14156 |
| Rare combined seed19 | same except `-N 19` | SATISFIABLE, same actual trace (BMC 0.003 s) | 0.01 | 14176 |
| Matching combined | `-T 2 -F 4 -W 1 -B 8 -C 100 -M 32 -N 7 -R 1 -v` | UNDECIDED; no trace | 0.01 | 13368 |
| Constraint refusal | same as matching; `&read` | explicit error requires plain AIG, zero init, no constraints or boxes; actual c=1; no trace | 0.02 | 10700 |
| Ordinary bounded bmc3 (same **new ABC** binary) | `bmc3 -F 4 -v` | output 0 asserted frame 3, same actual trace | 0.05 | 14528 |

Every command exited 0, even the unsupported-constraint error. Therefore command exit alone cannot authorize a proposal or decision. Inputs verified before and after. For rare ordinary AIG read and GIA conversion reported 14 PI, 1 PO, 5 latches, 60 ANDs (AIGER file header counts 69 with exported redundancies). Map count/order and independent replay checked; no assumption of generic preservation. No external timeout fired in these tiny runs; no actual kill-tree claim. Engine's 32 MiB estimate does not cap the host.

### Raw actual traces and exact maps


`easy-pure/model.ywa` (SHA-256 `8d983de430501f21062c9d0a19e7ac06f40ba6c8e56a01a8331b831d3e6c8024`)

```json
{
  "version": "Yosys Witness Aiger map",
  "gennerator": "Yosys 0.52 (git sha1 fee39a3284c90249e1d9684cf6944ffbbcbb8f90)",
  "latch_count": 0,
  "input_count": 4,
  "clocks": [],
  "inputs": [
    {"input": 0, "offset": 0, "path": ["\\in_a"]},
    {"input": 1, "offset": 1, "path": ["\\in_a"]},
    {"input": 2, "offset": 2, "path": ["\\in_a"]},
    {"input": 3, "offset": 3, "path": ["\\in_a"]}
  ],
  "seqs": [],
  "inits": [],
  "asserts": [],
  "assumes": []
}
```

`easy-pure/trace.aiw` (SHA-256 `82e2d7ada62791bd20bd91f2592b402413befa0d7235dcc9c4b3ed05ea6f09dc`)

```text

1111
# DONE
```

`easy-pure/trace.yw` (SHA-256 `04403a81fa010ea5267beed9394c72dbc9a472356ca1501c37da5027ece501e3`)

```json
{
  "format": "Yosys Witness Trace",
  "generator": "yosys-witness aiw2yw",
  "clocks": [],
  "signals": [
    {"path": ["\\in_a"], "width": 4, "offset": 0, "init_only": false}
  ],
  "steps": [
    {"bits": "1111"}
  ]
}
```

AIG SHA-256: `31dcf16bbf8f09072766b7dcf17d2ce35a8963dd811044221553f51c1bdf4163`.

Named converter display:

```text
Reading Yosys witness trace 'trace.yw'...
*** RTLIL bit-order below may differ from source level declarations ***
=== Initial State ===
  #0 in_a[3:0] = 1111

```

Fresh separate original replay observations (diagnostic simulator finish line omitted):

`reference`

```text
a=1111 y=1
DONE
```
`candidate`

```text
a=1111 y=0
DONE
```

`rare-combined/model.ywa` (SHA-256 `56a2bcce6c4639d58c383747132d56f0728d514e5fdcad6583dec45df0d77d68`)

```json
{
  "version": "Yosys Witness Aiger map",
  "gennerator": "Yosys 0.52 (git sha1 fee39a3284c90249e1d9684cf6944ffbbcbb8f90)",
  "latch_count": 5,
  "input_count": 14,
  "clocks": [
    {"edge": "posedge", "input": 0, "offset": 0, "path": ["\\clk"]}
  ],
  "inputs": [
    {"input": 0, "offset": 0, "path": ["\\clk"]},
    {"input": 1, "offset": 0, "path": ["\\d"]},
    {"input": 2, "offset": 1, "path": ["\\d"]},
    {"input": 3, "offset": 2, "path": ["\\d"]},
    {"input": 4, "offset": 3, "path": ["\\d"]},
    {"input": 5, "offset": 4, "path": ["\\d"]},
    {"input": 6, "offset": 5, "path": ["\\d"]},
    {"input": 7, "offset": 6, "path": ["\\d"]},
    {"input": 8, "offset": 7, "path": ["\\d"]},
    {"input": 9, "offset": 8, "path": ["\\d"]},
    {"input": 10, "offset": 9, "path": ["\\d"]},
    {"input": 11, "offset": 10, "path": ["\\d"]},
    {"input": 12, "offset": 11, "path": ["\\d"]},
    {"input": 13, "offset": 0, "path": ["\\rst"]}
  ],
  "seqs": [],
  "inits": [],
  "asserts": [],
  "assumes": []
}
```

`rare-combined/trace.aiw` (SHA-256 `d86a33781313b879a294d23376323c06b373fe4ebb11b91227f3aa01ec9b52af`)

```text
00000
00000000000001
01100111001010
01001001110100
00000000000000
# DONE
```

`rare-combined/trace.yw` (SHA-256 `b21795e522c28e435db46014386d041bb081099366e21ee3093c3e9fbf3a0e81`)

```json
{
  "format": "Yosys Witness Trace",
  "generator": "yosys-witness aiw2yw",
  "clocks": [
    {"path": ["\\clk"], "edge": "posedge", "offset": 0}
  ],
  "signals": [
    {"path": ["\\clk"], "width": 1, "offset": 0, "init_only": false},
    {"path": ["\\d"], "width": 12, "offset": 0, "init_only": false},
    {"path": ["\\rst"], "width": 1, "offset": 0, "init_only": false}
  ],
  "steps": [
    {"bits": "10000000000000"},
    {"bits": "01010011100110"},
    {"bits": "00101110010010"},
    {"bits": "00000000000000"}
  ]
}
```

AIG SHA-256: `a02eb27d096259c5cfe8c10d46060bd69a2c64a735e1887862e49f6f1b9bc09a`.

Named converter display:

```text
Reading Yosys witness trace 'trace.yw'...
*** RTLIL bit-order below may differ from source level declarations ***
=== Clock Signals ===
  posedge clk[0]
=== Initial State ===
  #0 clk[0] = 0
  #0 d[11:0] = 000000000000
  #0 rst[0] = 1
=== Step 1 ===
  #1 clk[0] = 0
  #1 d[11:0] = 101001110011
  #1 rst[0] = 0
=== Step 2 ===
  #2 clk[0] = 0
  #2 d[11:0] = 010111001001
  #2 rst[0] = 0
=== Step 3 ===
  #3 clk[0] = 0
  #3 d[11:0] = 000000000000
  #3 rst[0] = 0

```

Fresh separate original replay observations (diagnostic simulator finish line omitted):

`reference`

```text
step=0 rst=1 d=000000000000 q=0
step=1 rst=0 d=101001110011 q=0
step=2 rst=0 d=010111001001 q=1
DONE
```
`candidate`

```text
step=0 rst=1 d=000000000000 q=0
step=1 rst=0 d=101001110011 q=0
step=2 rst=0 d=010111001001 q=0
DONE
```

`rare-combined-seed19`: raw trace byte-identical to rare-combined. Converter and both fresh original replays independently repeated; observations match above.

`rare-bmc3`: raw trace byte-identical to rare-combined. Converter and both fresh original replays independently repeated; observations match above.

`rare-pure`: no trace file, AIG SHA-256 `a02eb27d096259c5cfe8c10d46060bd69a2c64a735e1887862e49f6f1b9bc09a`, map SHA-256 `56a2bcce6c4639d58c383747132d56f0728d514e5fdcad6583dec45df0d77d68`.

`match-combined`: no trace file, AIG SHA-256 `02b956dc5c95498e55543dc769ec71852cb6288bdb2cc031f6a6f16543a2107c`, map SHA-256 `8d983de430501f21062c9d0a19e7ac06f40ba6c8e56a01a8331b831d3e6c8024`.

`constraint-refused`: no trace file, AIG SHA-256 `bba742e580a3cf8fef22cf53714c5bf9c987a6d444dec8b1b8a84d3457e9ddb7`, map SHA-256 `249b98f2329ec4c603438172a2fe8a0c0ee738ce4b06a8920d3f11533171e6e4`.

Raw positives checked for exact initial row (empty/5 zeros), full row dimensions (1 x 4 / 4 x 14), concrete binary values, exact named map, no additional init/unmapped bits, full `# DONE` marker and final newline. Converter invocation: `PYTHONDONTWRITEBYTECODE=1 python3 -B /exact/yosys/backends/smt2/witness.py aiw2yw trace.aiw model.ywa trace.yw`, then same program `display trace.yw`. Independently read map and raw input rows; checked converter named values matched. For rare, the fourth row is preserved as observation only. Each actual export independently replayed, including both seed values and bmc3; fresh same-named original sources and observer in private compilation directories, each using `iverilog -B /extracted/ivl -g2012 -s trusted_tb -o replay.vvp dut.sv trusted_tb.sv` then `vvp -M /extracted/ivl replay.vvp +a=1111` or `+s0=1000000000000 +s1=0101001110011 +s2=0010111001001` as actually decoded. The expected outputs were established independently by predeclared fixed-vector simulation, not by accepting ABC's internal result. No generic parser, harness, adapter or proof semantics introduced.

### Stage-cost observations (seconds, individual command peak RSS KiB)

Repeat preparation from fresh separate sources gave byte-identical checkpoints, exported AIG and map for both cases. The repeat uses the identical preparer/composition commands above, not retrospective estimates. Direct bounded SAT (same rehearsal Yosys) independently yielded easy a=1111, matching no model, rare named reset/data pattern at four formal frames. Easy direct SAT 0.05 s / 13580 KiB, match 0.04 s / 13936 KiB, rare 0.08 s / 15268 KiB. Rare SAT used `sat -timeout 3 -seq 4 -set-at 4 bad 1 -show rst -show d -show bad -dump_json sat.json` on composed graph; fourth observation inputs don't add an edge. Easy/match used bounded `sat -timeout 3 -set trigger 1 -show in_a -dump_json sat.json`. These are exploratory direct solve commands, not the complete selected Mac SAT/SBY flow or cost-normalized benchmark.

| Stage | Easy | Rare |
| --- | --- | --- |
| Reference preparation | 0.04 / 13404 | 0.01 / 13340 |
| Candidate preparation | 0.01 / 12968 | 0.01 / 13448 |
| Compose + map + export | 0.06 / 16488 | 0.07 / 16792 |
| Positive engine + export | 0.01 / 12312 | 0.01 / 14156 |
| Witness conversion | 0.10 / 13312 | 0.11 / 13312 |
| Reference compile | 0.03 / 4908 | 0.03 / 4972 |
| Reference simulate | 0.03 / 5544 | 0.01 / 5680 |
| Candidate compile | 0.01 / 5296 | 0.00 / 4972 |
| Candidate simulate | 0.00 / 5600 | 0.00 / 5652 |

Conversion display and manual binding/review not included in converter timing. Replay excludes future Go/IPC/cache/storage/result-delivery costs. Timer has hundredth-second granularity; 0.00 is rounded, not zero. A simple fixed legal differential miss was also independently measured (fresh compile + one simulation each side): easy a=1110 both 0, each stage rounded 0.00 s, 4972/5600/5256/5580 KiB; rare final d=5c8 both q=0, reference/candidate compile 0.01 s each, sim 0.00 each, 4960/5652/4948/5680 KiB. This deliberately weak fixed control does not estimate differential search yield. No comparative conclusion: all graphs tiny, no held-out corpus; existing SBY baseline was not rerun on Linux, bmc3 tested within candidate executable only. No end-to-end speed comparison or matched-budget conventional comparator has been established. Measured conversion startup dominates these toy search times; later measure actual end-to-end costs before deciding on a backend or converter strategy.

## Disposition and next action

**Independent rehearsal: positive at this narrow scope. Native supplement: PENDING.** Real export and independent original replay worked for pure combinational and rare combined sequential profiles; pure rare and matching no-witness are correctly inconclusive, constrained input explicitly refused; all returned exit 0. Plain zero-initialized AIG-only limit and exact trace/schedule guard remain. This is sufficient to prepare a bounded serial standalone native build and repeat the upstream probes on the actual Neo with selected Yosys 0.59.1, Icarus 13, existing SBY/ABC baseline preserved and T2/T4 smoke after experiment. See [Step M1](../../../docs/macos.md#step-m1-bounded-native-standalone-abc-build-prepared-not-executed). M2 will bind actual native binary identity/hash and native map before execution. Stop on incompatible native build/export, unresolved cleanup or failed negative/independent replay controls; no S1 entry until native gate passes or user accepts reviewed negative disposition, then separate S1 authorization. Existing contracts, portable seams, test baseline, two-worker architecture, original native lock and EQY comparative-only deferral remain.
