# Native 8 GB Mac setup and resource plan

**Current status (2027-01-01 Pacific):** S0 native upstream feasibility PASSED (see [receipt](../benchmarks/results/s0-2026-12-31-neo/README.md) and [tool lock](../tools/versions.lock)). Steps A–L below preserve the original prepared instructions and their actual scoped observations, not a to-do list to rerun. No rerun is needed for the original S0 receipt. The separate preimplementation supplement PASSED at native upstream scope ([actual M1/M2 evidence](../benchmarks/results/s0-sim4-2026-12-31-neo/README.md)). Steps M1 and M2 below are historical executed receipts and reproducible recipes, not a to-do list. The [direct sequential supplement](plan.md#s0-supplement-python-free-direct-sequential-path) PASSED at its narrow native upstream scope ([completed revised Step N](direct-sequential.md#native-step-n-r042-completed-receipt-2027-01-01-pacific) and [completed negative-only N2](direct-sequential.md#native-step-n2-r043-completed-receipt-2027-01-01-pacific) following the historical r0.41 map-order guard stop). PY-01 and PY-02 scoped PASS; [r0.44 reviewed acceptance](review.md#revision-044-accepted-native-direct-sequential-supplement) records FP-04 CONTINUE to S1 only after separate explicit S1 authority. Both procedures below are historical executed records, not further native actions. No S1 or further native execution authorized; no repeat of Step N/N2 positive or refusal probes. No repeat of A–M2, no new install or removal of SBY/Python; retain their isolated comparison role. Clean native setup, real components, two workers, deadlines/cleanup and resource qualification belong to receiving slices; see [plan](plan.md). No project application is implemented yet.


D0 resolution: the exact supported initial choices, mechanisms, test designs and empirical prerequisites are in [architecture](architecture.md), [specification](spec.md), [v1 identity/schema profile](json-formats.md#frozen-v1-wire-and-identity-profile) and [D0 evidence](d0-evidence.md). This brief retains the design obligations and alternatives; do not mistake an unselected option for an initial dependency or a design choice for qualification. The [plan](plan.md) owns authority.

This is a setup plan and receipt log, not a blanket installation claim. The current project state is in [plan.md](plan.md). For a host handoff copy only the explicitly labeled shell command block in the current step; examples/observations are not commands. New steps must work in a fresh Terminal, declare any retained input directory explicitly and have one unambiguous terminal-command block.

The target is a MacBook Neo with Apple A18 Pro and 8 GB unified memory. Use native Darwin/ARM64 tools. No GPU workload or VM rental is required for the initial counterexample-filter prototype. Docker/Linux guests are optional future compatibility work and add overhead; they are not the starting dependency.

[Retargetability is required in D0](interfaces.md#retargetability-and-initial-platform-scope): keep core policy/contracts OS-neutral and Mac mechanisms behind adapters. This document supplies the initial host recipe and configurable resource profile; it is not a universal hardware assumption. Linux x86-64 is now a primary native target under the [platform continuation](s1-platform-continuation.md); all other OS/CPU targets require separate native qualification before support is claimed. This Mac recipe is not a Linux recipe. Same-contract ports preserve common tests/callers unchanged and add platform-specific setup/native checks; the initial prototype does not need a second OS implementation.

Free hosted CI adds early portable checks on macOS ARM64 and Linux x86-64 and later justified native coverage ([testing design](testing.md#hosted-ci-and-native-qualification)). The physical Neo is intentionally our runtime resource discipline: acceptance of two-worker overlap, pressure/cleanup, prepared-cache/store costs and performance on the initial target must use that actual 8 GB A18 Pro host. Do not relax admission or budgets on the basis of hosted results, even from a similar ARM64 Mac; reduce supported workload/bounds rather than silently dropping a worker. Keep hosted test/resource evidence labeled and separate.

D0 may first perform only the plan's bounded upstream-tool feasibility preflight under execution authorization, recording actual Mac facts or explicit reviewed hypotheses. Project implementation/harness/build automation still waits for the reviewed D0 pass. S0 then binds/rechecks selected native prerequisites, reusing applicable preflight evidence; application components and assembly follow the card workflows in S1/S2. Discoveries changing behavior/boundaries reopen affected review before code and synchronize this recipe/tests. Include FP-04 bounded direct upstream stage-cost probes; do not infer complete-filter cost without actual S2 evidence. Preserve the 8 GB profile and do not execute project harnesses before the gate.

The SQLite driver/library, migration mechanism and journal/durability policy are selected in D0 and checked on the native target in S0/S1. Keep working databases and sidecars in a local ignored data directory (for example `.local/`); share consistent backups/exports with required artifacts. Bound connection/cache/batch resources and account for database, journal/checkpoint and disk costs within the existing two-worker envelope. No database server, VM, ORM or second mutable catalog is a starting requirement.

[Prepared references](reference-cache.md) use that same indexed store and immutable artifact policy. D0 selects the candidate-independent checkpoint/key and shared-build/retention rules; S2 qualifies real preparation/readback and both-worker reuse before enabling it. One cold build serves interested jobs through existing admission; no unaccounted third heavy producer. Each worker loads its own working model, so shared disk preparation can still cost memory twice. Include validation/load/copy/I/O/wait and prewarming in the measured envelope. Demonstrate warm real-job overlap separately from cold shared-build waiting; do not reduce the default worker count.

[JSON schemas and exact values](json-formats.md) add bounded parsing/validation/encoding and schema compile/reuse costs to the same envelope. D0 reviews actual schemas/examples and fixes data/version/value rules plus selected Go facilities; S1 qualifies real strict codecs/offline validator/framing before the two-worker application, and S2/S3 qualify native RTL mapping. Keep large traces/models in bounded referenced files, schema dependencies local/pinned and caches finite. S5 measures both workers' allocations, copies, frame/file I/O and diagnostics; no serialization-speed or memory-fit claim follows from choosing JSON.

## First native gate

[Make is the planned developer entry point](go-packages.md#make-entry-point-and-task-recipes). D0 fixes the Task pin and bootstrap/forwarding contract; S0 records the actual Mac Make/shell/Go prerequisites, and S1 qualifies the shim/Task recipes after D0. Use an explicit qualified Task path, including when Go's install directory is absent from PATH. Test failed/repeated bootstrap and Make multi-goal/Task concurrency without multiplying heavy builds or normal two-worker runs. S6 verifies the clean-clone `make` workflow; this amendment installs no tool and creates no executable automation.

Keep imported modules/vendor/copied source and native tool source read-only under [the ownership policy](../CONTRIBUTING.md#owned-code-dependencies-and-generated-output), using D0's selected versions/build recipes and source-integrity checks. Put writable build/generated/run artifacts in the declared output locations; an upstream build does not authorize local source patches. Style/format commands select our authored files only. Regenerate our project outputs from reviewed inputs with pinned tools in a disposable check tree, then compare and qualify them; do not run a blanket rewrite across dependency or generated source. Source-integrity/command-scope negative tests use isolated fixtures, not alterations to the user's installed dependencies or shared module cache.

After D0, standalone component unit/contract/caller harnesses may use the helper processes their checks require. Qualify the actual runner/monitor/store and later search/replay components before application wiring, within the host budget. These isolated tests are distinct from the first normal filter assembly, which still starts two real workers and proves overlap/isolation/cleanup. An eventual system pass cannot replace missing prior component readiness. Follow the [four-level/readiness policy](testing.md#four-required-testing-levels) and requalify changed components before retrying an integration-driven boundary amendment.

Resolve [Go package/build choices](go-packages.md) in D0 before this gate. S0 records the actual minimum Go/compiler/cgo and selected-release prerequisites; S1–S3 run project package integration through the two-worker path. Source builds must document any selected driver's C-compiler requirement separately from running a prepared binary. Pin development/generator tools and keep their regeneration/build costs separate from runtime costs. The telemetry adapter must expose missing samples and metric units; gopsutil snapshots do not prove complete child discovery, and native SQLite allocations are not capped by Go heap settings. Bound integration-test concurrency so testscript/parallel tests do not multiply active two-worker runs beyond the host budget. See the GP-* designs in [testing.md](testing.md#go-package-qualification-test-designs-required-in-d0).

1. Check actual macOS version, ARM64 architecture, available memory and developer tools. Record Go and C/C++ compiler versions and binary paths.
2. Verify current upstream installation/build instructions for Icarus Verilog, Yosys, SBY and ABC. Check which ABC executable Yosys/SBY actually selects; bundled and standalone versions can differ.
3. Install/build one component at a time with a conservative build-job count. Record versions/commits in `tools/versions.lock`. Do not publish an untried combined Homebrew command as the tested recipe.
4. Run tiny native compile/simulate/search/export/replay probes. Verify binary architecture and port/bit/cycle mapping. SBY needs Python for its own runner; the project coordinator and adapters remain Go.
5. In S1, qualify the core and initial leaf/diagnostic components independently before connecting the two-worker supervisor; prove overlap using a barrier. In S2, qualify search/replay and extensions before integration, then repeat with two real small comparisons.

ABC `&sim4` requires a separate pinned source candidate because the installed ABC lacks it. The preimplementation investigation is mandatory; enabling an adapter/default remains evidence-dependent. See Step M. EBMC is a later optional independent frontend; upstream provides a Mac Homebrew formula, but A18/native installation and export still require a local smoke test.

## Starting execution profile

These are initial Mac profile values, not constants in shared-core correctness or universal settings. Another host needs explicit configuration and qualified units/measurement/limit behavior, while normal execution retains at least two workers.

| Knob | Proposed starting point | Evidence needed to retain it |
| --- | --- | --- |
| Worker processes | 2, required for the first runnable slice | Distinct PIDs and overlapping useful work |
| Jobs per worker | 1 | Bounded descendant/thread count and clean shutdown |
| Engine parallelism | 1 thread where supported | Actual tool thread behavior recorded |
| Aggregate monitored RSS threshold | About 3 GiB for the entire filter process tree | Actual pressure/peak observations on the 8 GB host; adjust visibly |
| Active-job memory allowance | About 1 GiB each, with reserve for coordinator/frontends | Observed aggregate fit; engine-specific caps where available |
| Comparison time budget | 30 seconds through reportable readiness, including required file publication and acknowledged commit; start with roughly 5 seconds reserved for replay/finalization | Record replay/readiness/terminal handoff/cleanup separately; full batch wall time includes final handoff/cleanup and observed overruns; tune reserve visibly |
| Initial designs | Tiny combinational and short bounded single-clock fixtures | Sound lowering, quick replay, controllable memory |
| SQLite resources | Small schema; bounded connections/cache/witness and measurement batches, resolved in D0 | Native driver/version/settings, commit/query/checkpoint overhead and aggregate host pressure measured in S1/S5 |
| Prepared-reference resources | One admitted producer per key, immutable bounded disk cache, two private loads | RC-* fresh/read-back, invalidation, cancellation and reader-safe cleanup qualification; S5 actual cold/warm/fresh costs, two-worker overlap and memory/pressure |
| Builds during tests | No concurrent heavyweight builds | Reproducible measurements and useful headroom |

The job deadline determines on-time reportable confirmation; overall run/lifecycle limits also bound result handoff and cleanup. A filesystem/SQL operation may overrun or have uncertain completion: withhold an on-time confirmation, reconcile durable state and record the overrun rather than assume rollback or a hard instantaneous cutoff. Default fixed benchmarks use an identified frozen witness bank independently of reference-cache warmth; reset arms/replicates and record bank preparation/update and publication/commit costs under the evaluation protocol. Required durable pre-output intent acknowledgment is also inside readiness. Apply the same offered-arrival clock and arrival/backpressure policy in comparison arms; preserve all unadmitted/pending dispositions. The initial native pilot uses trusted inspected fixtures and qualified independent source contexts/observations. Private folders/process-group cleanup cannot establish arbitrary-untrusted-RTL containment; no such support is claimed. Qualify the caller’s independent wait, termination and safe fallback behavior even if the coordinator hangs or dies (DL-06); decline further unsafe work if host pressure or cleanup is unresolved. No extra permanent supervisor or hard isolation claim. DL-07 tests independent process ownership/cleanup across native launch and pre-registration death; no safe-cleanup claim from exiting registered PIDs or sampled discovery alone.

RSS thresholds are monitored stop policies, not an OS-enforced aggregate hard limit. macOS may compress memory and sampling may miss spikes. `GOMEMLIMIT`, if used, affects Go's managed memory behavior and does not cap external solver/frontend processes. Avoid calling a configured budget a guarantee that the host cannot run out of memory. Use EV-05 several pre-bound small budget points with actual reserve/cleanup costs and feasible differential/LEC comparators; 30 seconds is only a starting hypothesis, not a speed target.

If two admitted jobs exceed the measured envelope, reduce their size/depth/engine allowance and rerun with two. If a particular case cannot fit, return no conclusion for it. Do not silently convert the normal profile to one worker. A later request for larger models can be evaluated separately from proving the small two-worker prototype.

## Proposed user workflow once implemented

`doctor` reports host/tool availability and capability gaps. `run` accepts a comparison manifest and uses two workers by default. `replay` checks a saved witness against its exact original sources. `bench` records reproducible correctness/resource measurements. Exact command lines belong here after the corresponding implementation and clean-clone test; none of these commands exists in the initial plan-only repository.

## Test the installation early

S0 records native prerequisites; S1 tests documented setup from a clean checkout/environment on the initial Mac, including missing/wrong versions, isolated configuration and cold local work/cache state. Repair unclear commands and actionable diagnostics, recheck changed dependency paths, and repeat at S6. See [early qualification](testing.md#early-installation-and-user-facing-qualification). No extra Mac, VM, reinstall or AI subscription is required; report actual prerequisites and untested independent-user status.

## S0 first native handoff (prepared, not run)

This is a bounded S0 execution checkpoint, not a new product design or a tested installation recipe. The [plan](plan.md) owns progress. All host-dependent entries remain NOT_RUN until observed on the actual target. A similar hosted ARM64 machine would be useful for troubleshooting, not for accepting the physical target. No implementation, paid machine, or CI workflow is needed for this step.

### Step A: one read-only inventory

Run the following block in Terminal on the actual Mac. It does not install anything, change shell startup files, alter existing tools, or build the project. It reports OS, CPU mode, installed memory, free disk, developer-tools presence, and command availability. Go is queried outside a project with automatic toolchain switching disabled. A missing command is useful information, not a reason to install it yet. Personal path components may be redacted before sharing the output; don't publish raw local paths or machine identifiers.

```sh
(
  cd /tmp || exit 1
  printf '\n== Host ==\n'
  sw_vers -productVersion
  uname -m
  sysctl -n hw.memsize
  sysctl -n hw.ncpu
  df -h .
  printf '\n== Developer tools ==\n'
  if xcode-select -p >/dev/null 2>&1; then
    xcode-select -p
    clang --version | head -n 1
    git --version
    make --version | head -n 1
  else
    printf '%s\n' 'Apple developer tools not selected; not invoking compiler or git.'
  fi
  printf '\n== Available commands ==\n'
  for tool in brew go task python3 bison flex gperf autoconf gawk pkg-config gtimeout yosys yosys-abc yosys-witness sby iverilog vvp eqy; do
    if command -v "$tool" >/dev/null 2>&1; then
      printf '%s: %s\n' "$tool" "$(command -v "$tool")"
    else
      printf '%s: absent from PATH\n' "$tool"
    fi
  done
  if [ -x /opt/homebrew/bin/brew ]; then
    printf '%s\n' 'Native Homebrew entry exists at /opt/homebrew/bin/brew'
  fi
  if command -v go >/dev/null 2>&1; then
    GOTOOLCHAIN=local go version
    GOTOOLCHAIN=local go env GOOS GOARCH CGO_ENABLED
  fi
)
```

Paste the output into the working conversation; no need to open a GitHub issue, give remote access, install all the tools, or run additional commands independently. The maintainer will reconcile the output with H1/H7, document only sanitized host facts, then provide a host-specific next block. If Terminal is running translated x86-64 code, stop before installation and resolve native ARM64. An absent developer-tools selection needs a separate user-facing Apple installation step; don't invoke it through a hidden installer.



### Step B: initial prerequisites on the physical Mac (prepared, not yet executed)

**Sanitized Step A observation, 2026-12-31:** actual initial MacBook Neo, macOS 26.7.5, native ARM64, 8,589,934,592 bytes installed RAM (8 GiB), six logical CPUs, 62 GiB reported available disk at inventory time. Apple Command Line Tools selected, Apple clang 21.0.0 (clang-2100.1.1.101), Apple Git 2.50.1 (Apple Git-155), GNU Make 3.81; system Python 3, Bison, Flex and gperf present (versions not yet bound). Homebrew not on PATH and native Homebrew executable not detected by Step A; Go, Task, autoconf, gawk, pkg-config, gtimeout, Icarus/vvp, Yosys/ABC/witness, SBY and EQY absent from PATH. Host identity/resource starting conditions met, not H1/H7 tool closure, pressure or S0 exit acceptance. No reinstall of Apple tools, VM, Rosetta, paid service or global Go.

**1. Install Homebrew** using its [official installation command](https://brew.sh/) ([installation documentation](https://docs.brew.sh/Installation)).

```sh
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

Review and confirm the official installer's actions; it installs at the standard ARM64 prefix `/opt/homebrew` and may ask for your Mac administrator password locally. Do not share the password. Do not follow optional shell-profile instructions for this project; we use the explicit native path. Stop if installation fails.

**2. Install the missing base utilities, official exact Go archive and pinned Task.** Homebrew prerequisite versions are actual as-installed evidence, not substitutes for reviewed EDA pins. Serial formula installation with a conservative one-job build setting; no general upgrades. GNU Make is `gmake`, coreutils supplies `gtimeout`, pkgconf supplies `pkg-config`; modern Bison/Flex avoid the old Apple Bison issue. Defer optional feature libraries, SBY Python environment/Click and exact EDA source builds until the receipt. This is upstream installation only, not project build automation.

```sh
/bin/bash <<'S0_PREREQUISITES'
set -euo pipefail
test "$(uname -m)" = arm64
brew=/opt/homebrew/bin/brew
test -x "$brew"
export HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_INSTALL_UPGRADE=1
export HOMEBREW_NO_INSTALL_CLEANUP=1 HOMEBREW_MAKE_JOBS=1
"$brew" --version
for formula in make bison flex autoconf gawk pkgconf coreutils; do
  "$brew" install --formula "$formula"
done

root="$HOME/.local/rtl-counterexample-filter"
mkdir -p "$root/bin"
go_dir="$root/go1.27.5"
if [ -e "$go_dir" ] || [ -e "$root/bin/task" ]; then
  printf '%s\n' 'Existing Go or Task prefix detected; stop rather than overwrite. Report this.'
  exit 1
fi
tmp="$(mktemp -d "$root/.go-download.XXXXXX")"
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
archive=go1.27.5.darwin-arm64.tar.gz
curl --fail --location --retry 2 --max-time 300 \
  "https://go.dev/dl/$archive" -o "$archive"
printf '%s  %s\n' \
  fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0 \
  "$archive" | /usr/bin/shasum -a 256 -c -
/usr/bin/tar -xzf "$archive"
mv go "$go_dir"
cd "$root"

export PATH="$go_dir/bin:/opt/homebrew/opt/bison/bin:/opt/homebrew/opt/flex/bin:/opt/homebrew/bin:$PATH"
export GOTOOLCHAIN=local GOENV=off GOWORK=off GOFLAGS=
export GOPATH="$root/gopath" GOCACHE="$root/gocache"
export GOMODCACHE="$root/gopath/pkg/mod" GOBIN="$root/bin"
export GOMAXPROCS=2 CGO_ENABLED=1
export GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
export GOPRIVATE= GONOSUMDB= GONOPROXY=
go version
go env GOOS GOARCH CGO_ENABLED
go install -p=1 github.com/go-task/task/v3/cmd/task@v3.45.5

printf '\n== S0 base prerequisite receipt ==\n'
"$brew" list --versions make bison flex autoconf gawk pkgconf coreutils
gmake --version | sed -n '1p'
bison --version | sed -n '1p'
flex --version
autoconf --version | sed -n '1p'
gawk --version | sed -n '1p'
pkg-config --version
gtimeout --version | sed -n '1p'
python3 --version
gperf --version | sed -n '1p'
/usr/bin/file "$go_dir/bin/go" "$GOBIN/task"
go version
go env GOOS GOARCH CGO_ENABLED
"$GOBIN/task" --version
go version -m "$GOBIN/task"
printf '\n== Disk after prerequisites ==\n'
df -h "$root"
S0_PREREQUISITES
```

On failure, report the failing command and error. Do not rerun blindly or delete pre-existing prefixes. On success, paste the output beginning at the archive SHA-256 verification and including the final receipt. Redact personal paths; never paste passwords. Official [Go release table](https://go.dev/dl/) reconfirmed the selected ARM64 digest. Use the [official Task source-install method](https://taskfile.dev/docs/installation) at the reviewed exact version, never latest. The shell-local settings prevent automatic Go toolchain substitution and keep new Go and Task in the local project tool prefix. Source-level candidate Yosys CLI configuration may disable optional Tcl, plugins and interactive readline via its pinned Makefile; require scoped review and direct capability probes, including actual ABC flags, before relying on it. Do not install floating Homebrew Yosys, unreviewed patched Icarus bottles, or unpinned SBY/ABC as substitutes. This is the original prepared Step B recipe; actual receipt and separately reviewed Icarus build selection follow in Step C. No S0 acceptance or project implementation yet.

### Step C: pinned Icarus binary installation (prepared, not yet executed)

Step B's actual receipt (2026-12-31): Homebrew native utilities installed: autoconf 2.73, bison 3.8.2, coreutils 9.13, flex 2.7.29, gawk 5.4.2, make 4.4.1, pkgconf 3.0.11. Official Go archive checksum verification returned OK; Go reports go1.27.5 darwin/arm64. Task reports 3.45.5 and its native build metadata gives Go 1.27.5, module github.com/go-task/task/v3 v3.45.5, h1:yRBbHYnhviveUFuMiNkF99tyHha6QvhNbDEUrQlST1M=, CGO_ENABLED=1, GOOS=darwin, GOARCH=arm64, GOARM64=v8.0. Go/Task installed at the project-local prefix. Earlier combined paste returned to the shell before Go/Task were installed; completing that portion separately succeeded. Keep future blocks small and avoid assuming input delivery succeeded. Full physical tool/binary/dependency inventory, disk/pressure and EDA qualification still pending. No project executable run.

**Scoped dependency amendment:** the exact v13_0 source calls the Apple executable-path API without its header. The [upstream fix](https://github.com/steveicarus/iverilog/commit/f20865a5ea4ea7f5cdcbb6d19b0751a9390a8978) adds only the conditional header include, not new RTL semantics. The [official Homebrew formula at a fixed commit](https://github.com/Homebrew/homebrew-core/blob/21f55144655ba7cd5622d0782006e5a80d73883a/Formula/i/icarus-verilog.rb) contains just that backport on v13_0 (base commit dfeee909ed9f20b4870dd93423156c0170c0e1ff); source archive SHA-256 c897bbfa9848688982c6d5c30529fc29d68df0b9ff22ffa73bad89db73a7ce49, upstream patch SHA-256 a56837d524f2a7f6bc05435601d7951cd1bdb94fb7ce3c0d43aa774475da6d52, formula blob f385ade7a28e21fb097aaf0da44f4fbe3f982a86. Homebrew 13.0 revision 0, bottle rebuild 1; arm64_tahoe SHA-256 0c26b4d54f2a1264a7b9105345192f303ffaa79e7e164cf705baa3c2df275871. Bottle manifest SHA-256 31cceb01d66d5ce7f919ed7d64584878b017e07caeaef342b9124d16e6411ad6. GPL-2.0-or-later and LGPL-2.1-or-later, separately installed; no copying or local patching. Select this precise external build for initial Mac rather than a source build. The source examination is not runtime validation; all replay/eligibility/contract probes remain unchanged. Other platforms require their own qualified binary identity.

Run only this small block in native Terminal. Verify the current formula matches the reviewed formula data and the actual downloaded native bottle bytes before installing. Brew's own download checks are additional. Stop if a different bottle is selected, if Icarus is already installed, or if any command fails; report the output, do not substitute latest. No upgrades, shell startup edits or source build.

```sh
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  brew=/opt/homebrew/bin/brew
  export HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_INSTALL_UPGRADE=1
  export HOMEBREW_NO_INSTALL_CLEANUP=1 HOMEBREW_MAKE_JOBS=1
  if "$brew" list --versions icarus-verilog; then
    if [ -d /opt/homebrew/Cellar/icarus-verilog ]; then
      echo "Icarus already present; stop and report."
      exit 1
    fi
  fi
  "$brew" info --json=v2 icarus-verilog | /usr/bin/python3 -c '
import json, sys
f = json.load(sys.stdin)["formulae"][0]
b = f["bottle"]["stable"]
assert f["versions"]["stable"] == "13.0"
assert f["revision"] == 0 and b["rebuild"] == 1
assert b["files"]["arm64_tahoe"]["sha256"] == "0c26b4d54f2a1264a7b9105345192f303ffaa79e7e164cf705baa3c2df275871"
print("Reviewed Icarus formula and bottle identity matched.")
'
  "$brew" fetch --force-bottle icarus-verilog
  bottle="$("$brew" --cache --force-bottle icarus-verilog)"
  printf '%s  %s\n' \
    0c26b4d54f2a1264a7b9105345192f303ffaa79e7e164cf705baa3c2df275871 \
    "$bottle" | /usr/bin/shasum -a 256 -c -
  "$brew" install --force-bottle icarus-verilog
  "$brew" list --versions icarus-verilog
  eda=/opt/homebrew/opt/icarus-verilog
  /usr/bin/file "$eda/bin/iverilog" "$eda/bin/vvp"
  /usr/bin/shasum -a 256 "$eda/bin/iverilog" "$eda/bin/vvp"
  "$eda/bin/iverilog" -V 2>&1 | sed -n '1,3p'
  "$eda/bin/vvp" -V 2>&1 | sed -n '1,3p'
  "$brew" info --json=v2 icarus-verilog | /usr/bin/python3 -c '
import json, sys
f = json.load(sys.stdin)["formulae"][0]
for i in f["installed"]:
    print("Installed:", i["version"], "poured_from_bottle:", i["poured_from_bottle"])
assert any(i["version"] == "13.0" and i["poured_from_bottle"] for i in f["installed"])
'
)
```

Paste the installation receipt (redact personal paths). An installation is not a replay pass. Next separately run the tiny T2 original-source independent compile/replay probe; no other EDA installations or project code yet.

### Step D: tiny independent Icarus replay probe (prepared, not yet executed)

**Actual Step C observation (2026-12-31):** reviewed formula and bottle metadata matched; Homebrew verified the bottle manifest; independently checked arm64_tahoe rebuild 1 bottle SHA-256 returned OK. Homebrew poured that bottle, installed version 13.0 (54 files, 6.9 MB), and reported `poured_from_bottle: True`. Both executables were identified as Mach-O 64-bit ARM64 and report 13.0 (stable), v13_0. Recorded executable SHA-256:
- `/opt/homebrew/opt/icarus-verilog/bin/iverilog`: `9ef7463c91ae7045fe1a1f93e9a9a57c37bde96b9501ed962e4acad5a923011a`
- `/opt/homebrew/opt/icarus-verilog/bin/vvp`: `b5887b691e5ddacedeb05719e07803b853a8ed98328f540f066179021ec20e6d`

Installation and version execution observed on the physical Mac. This does not establish actual RTL compilation/replay, semantic eligibility, or native runtime resource qualification.

Run the following native direct-tool probe (T2/H4 early smoke; partial H5 stage timing). It makes a new temporary directory, writes only the inspected complete tiny sources and fixed observer/oracles below, and compiles the two identically named original modules in separate processes and separate working directories. No search, netlist, miter or project code. The former testbench inputs 0, 1, 7 and 14 all agree; the extra vector 15 must produce reference y=1 and candidate y=0. The comparison against independently written expected output includes the completion sentinel. An external timeout bounds each individual compile/simulation attempt to 28 seconds plus two seconds of kill grace; first exercise timeout on a simple sleep. These are small trusted fixtures, not containment of arbitrary RTL. Raw Darwin `time -l` stage observations are not whole-process-tree peak measurements; the final process listing is a point-in-time observation, not process ownership/cleanup qualification. Stop and report failures, unexpected processes or pressure; no next installation until reconciled. The temporary directory is intentionally retained for inspection and may later be removed explicitly. This is not the complete T2/RP-01/05/06 check, evidence of an engine-generated witness, or an S0 pass.

```sh
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  eda=/opt/homebrew/opt/icarus-verilog
  timeout=/opt/homebrew/bin/gtimeout
  printf '%s  %s\n' \
    9ef7463c91ae7045fe1a1f93e9a9a57c37bde96b9501ed962e4acad5a923011a "$eda/bin/iverilog" \
    b5887b691e5ddacedeb05719e07803b853a8ed98328f540f066179021ec20e6d "$eda/bin/vvp" |
    /usr/bin/shasum -a 256 -c -
  "$timeout" --version | sed -n '1p'
  timeout_rc=0
  "$timeout" --kill-after=1s 0.2s /bin/sleep 2 || timeout_rc=$?
  test "$timeout_rc" -eq 124
  printf 'Timeout smoke check returned %s\n' "$timeout_rc"

  probe="$(mktemp -d "${TMPDIR:-/tmp}/rtlcf-t2.XXXXXX")"
  cd "$probe"
  mkdir reference candidate
  printf '%s\n' \
    'module dut(input [3:0] a, output y); assign y = &a; endmodule' \
    > reference/dut.sv
  printf '%s\n' \
    "module dut(input [3:0] a, output y); assign y = 1'b0; endmodule" \
    > candidate/dut.sv
  printf '%s\n' \
    '`timescale 1ns/1ps' \
    'module trusted_tb;' \
    'reg [3:0] a; wire y;' \
    'dut d(a,y);' \
    'initial begin' \
    '  a=0;  #1; $display("a=%0d y=%b",a,y);' \
    '  a=1;  #1; $display("a=%0d y=%b",a,y);' \
    '  a=7;  #1; $display("a=%0d y=%b",a,y);' \
    '  a=14; #1; $display("a=%0d y=%b",a,y);' \
    '  a=15; #1; $display("a=%0d y=%b",a,y);' \
    '  $display("DONE");' \
    'end' \
    'endmodule' > trusted_tb.sv
  printf '%s\n' 'a=0 y=0' 'a=1 y=0' 'a=7 y=0' 'a=14 y=0' \
    'a=15 y=1' DONE > reference/expected.txt
  printf '%s\n' 'a=0 y=0' 'a=1 y=0' 'a=7 y=0' 'a=14 y=0' \
    'a=15 y=0' DONE > candidate/expected.txt
  /usr/bin/shasum -a 256 reference/dut.sv candidate/dut.sv trusted_tb.sv

  for side in reference candidate; do
    printf '\n== %s: compile ==\n' "$side"
    (
      cd "$side"
      "$timeout" --kill-after=2s 28s /usr/bin/time -l \
        "$eda/bin/iverilog" -g2012 -s trusted_tb -o sim.vvp dut.sv ../trusted_tb.sv
      printf '\n== %s: simulate ==\n' "$side"
      "$timeout" --kill-after=2s 28s /usr/bin/time -l \
        "$eda/bin/vvp" sim.vvp > observed.txt
      cat observed.txt
      cmp expected.txt observed.txt
    )
  done
  printf '\n== Remaining matching processes (snapshot) ==\n'
  ps -axo pid,ppid,pgid,comm | /usr/bin/awk \
    '$4 ~ /(^|\/)(iverilog|ivl|ivlpp|vvp|gtimeout)$/ { print }'
  printf '\n== Probe disk use (KiB) ==\n'
  du -sk .
  printf 'T2 fixed-vector observations matched both expected files.\n'
  printf 'Probe files retained at %s\n' "$probe"
)
```

Paste the output (personal paths may be redacted). A successful pair reports both expected sets of observations and the completion line. Check timing, remaining processes and disk usage before proceeding. Next: exact Yosys/ABC path preparation and its direct search/export probes; no project implementation until S0 acceptance.

### Step E: pin and stage Yosys/ABC sources (prepared, not yet executed)

**Actual Step D observation (2026-12-31): T2 fixed-vector smoke passed on the physical Mac.** Both pinned Icarus executable hashes rechecked OK. GNU timeout 9.13 returned 124 for the simple sleep smoke. The three actual fixture hashes match independently recalculated SHA-256 values for the exact printed source text:
- Reference: `114445e6e754adeedd20e16e0ee342cc06365273d7ea37004fba924a700e1c14`
- Candidate: `d7d74aad6b7260552bee8a7e48418d61cc317283ea41ad44986657a602d20f8d`
- Observer: `0bcb70c5bc80fe7615860097f7c82b0d4fffd509858784f6cd895a52b02276dc`

Both processes emitted all five observations and DONE, and both independent expected-file comparisons passed.

| Input (decimal) | Reference y | Candidate y |
| --- | --- | --- |
| 0 | 0 | 0 |
| 1 | 0 | 0 |
| 7 | 0 | 0 |
| 14 | 0 | 0 |
| 15 | 1 | 0 |

| Direct stage | Real seconds (reported precision) | Maximum RSS (bytes) | Peak memory footprint (raw Darwin report) |
| --- | --- | --- | --- |
| Reference compilation | 0.27 | 3801088 | 983352 |
| Reference simulation | 0.00 | 4882432 | 3424616 |
| Candidate compilation | 0.01 | 4079616 | 983352 |
| Candidate simulation | 0.00 | 4915200 | 3441000 |

Each stage reported zero swaps; the final matching-process snapshot was empty and probe directory disk use was 36 KiB. Source-based RSS unit: [Darwin getrusage](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/man/man2/getrusage.2). Raw 0.00 is rounded, not zero duration. Single-run stage timings are not matched cold/warm measurements; the slower first compile is unexplained by these data. These are direct command observations, not aggregate process-tree peak or independent ownership/cleanup evidence. No search-generated witness, sequential/reset/context-negative/unknown/race qualification, two-worker run, complete replay adapter or S0 exit claim. Preserve all remaining H/RP/EV checks.

**Scoped pin amendment:** prefer Yosys [v0.59.1](https://github.com/YosysHQ/yosys/releases/tag/v0.59.1) commit `26b51148a80ea546481cf4f0516be97e4ba251cc` to v0.59 (original commit 03eb2206d7b8a830dd32d0e1673986318111a4c3). Both releases were published 2025-11-11. The patch release includes a Liberty quoted-value parser memory-safety fix and a Pyosys build fix. The [complete comparison](https://github.com/YosysHQ/yosys/compare/v0.59...v0.59.1) changes only CHANGELOG, Makefile (development version bookkeeping), passes/techmap/libparse.cc and pyosys/generator.py; no changes to the selected RTL frontend/RTLIL/miter/SAT/ABC witness path in that delta. The native CLI subset uses neither Liberty input nor Pyosys, but knowingly installing the superseded patch level is unnecessary. The [ABC gitlink](https://github.com/YosysHQ/yosys/tree/26b51148a80ea546481cf4f0516be97e4ba251cc/abc) is unchanged at `1c5ed1ce378cc04beac30bb31abc4c37c8467042`; `libs/cxxopts` is pinned to `4bf61f08697b110d9e3991864650a405b3dd515d`. The release tag is annotated; check the resolved commit rather than just the tag or banner: this exact Git tree's Makefile says 0.59+0. SBY and EQY remain at their reviewed independent v0.59 versions; actual compatibility/export still requires the same native probes. No local changes to upstream code. See [scoped review](review.md#revision-026-yosys-patch-release-and-source-staging).

**Packaging decision:** current Homebrew Yosys formula is 0.72, not the reviewed source. A historical 0.59.1 bottle requires reconciling old linked dependencies with today's Homebrew, and a 2025-11-12 official OSS CAD Suite nightly archive is about 505.5 MB compressed and not established to have the exact selected three source identities. Yosys main also advanced beyond v0.59.1 before that nightly release; the date alone is not provenance. Do not silently substitute either distribution. Use a shallow exact official checkout with both verified gitlinks and a separate build directory, rather than a whole distribution or custom source patch. An upstream release tarball also exists (official v0.59.1 asset SHA-256 `5d442ed3b8ba90147be3939953f5104f019b46dfee6472a904d46b7143fcec1a`); Git checkout preferred because it independently verifies all submodule identities and clean source byte provenance. This choice trades a one-time potentially substantial compilation for exact source/build control. No checkout/build on an alternate host is target evidence.

For now stage only these exact sources and check the actual SDK and build tools. No heavy build, additional Homebrew dependency, system change or shell startup edit is required for this block. Do not delete or overwrite a partial/existing checkout if anything fails; report what happened. Before compiling, use actual prerequisite results to bind the [upstream documented Makefile](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/Makefile) configuration, with separate writable build/prefix, serial build initial job count, native clang, CLI ABC enabled, optional Tcl/plugin/readline/Pyosys disabled if supported, and recheck source/submodule integrity after build. No compilation-driven change to the two runtime worker requirement.

```sh
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  export PATH="/opt/homebrew/opt/bison/bin:/opt/homebrew/opt/flex/bin:/opt/homebrew/bin:$PATH"
  root="$HOME/.local/rtl-counterexample-filter"
  src="$root/src/yosys-0.59.1"
  mkdir -p "$root/src"
  if [ -e "$src" ]; then
    echo "Yosys source path already exists; stop and report."
    exit 1
  fi
  export GIT_TERMINAL_PROMPT=0
  git clone --depth 1 --branch v0.59.1 --single-branch \
    https://github.com/YosysHQ/yosys.git "$src"
  test "$(git -C "$src" rev-parse HEAD)" = 26b51148a80ea546481cf4f0516be97e4ba251cc
  git -C "$src" submodule update --init --recursive --depth 1 --jobs 1
  test "$(git -C "$src/abc" rev-parse HEAD)" = 1c5ed1ce378cc04beac30bb31abc4c37c8467042
  test "$(git -C "$src/libs/cxxopts" rev-parse HEAD)" = 4bf61f08697b110d9e3991864650a405b3dd515d
  test -z "$(git -C "$src" status --porcelain --untracked-files=all --ignore-submodules=none)"
  test -z "$(git -C "$src/abc" status --porcelain --untracked-files=all)"
  test -z "$(git -C "$src/libs/cxxopts" status --porcelain --untracked-files=all)"
  printf '\n== Verified Yosys source and submodules ==\n'
  git -C "$src" rev-parse HEAD
  git -C "$src" submodule status --recursive
  printf 'Verified all three exact commits and clean source trees.\n'
  printf '\n== Native build prerequisites ==\n'
  xcrun --show-sdk-path
  clang++ --version | sed -n '1p'
  gmake --version | sed -n '1p'
  bison --version | sed -n '1p'
  flex --version
  pkg-config --version
  python3 --version
  printf '\n== Free disk and source size ==\n'
  df -h "$root"
  du -sh "$src"
)
```

Paste the short source/prerequisite receipt. After reconciling it, prepare the bounded serial Yosys/ABC compilation and installation separately. This command stages dependencies only, not the project or a project harness.

### Step F: bounded native Yosys/ABC compilation and installation (prepared, not yet executed)

**Actual Step E observation (2026-12-31): exact source staging passed.** The physical Darwin/ARM64 Mac reported all three full commits in Step E and clean Git source trees; checkout size 94 MiB, 61 GiB free on the data volume. The annotated-tag warning and detached HEAD are expected because the tag resolves to the verified commit. Actual SDK was `/Library/Developer/CommandLineTools/SDKs/MacOSX.sdk`; Apple clang 21.0.0 (clang-2100.1.1.101), GNU Make 4.4.1, Bison 3.8.2, Flex 2.7.29, pkgconf 3.0.11 and Python 3.9.6. No build yet.

The [pinned Yosys Makefile](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/Makefile) derives its source directory from the Makefile path and builds ABC in a separate subdirectory using its [pinned Makefile](https://github.com/YosysHQ/abc/blob/1c5ed1ce378cc04beac30bb31abc4c37c8467042/Makefile). Pass CONFIG=clang directly instead of a configuration/clean target; select standalone ABC, CLI and compression/thread support, without optional Tcl, plugins, readline or Pyosys. Both upstream Makefiles can explicitly request libstdc++; use the ordinary command-line LIBS override for native libc++ and the selected system libraries, inherited by recursive make. A C++17/zlib link check must pass before heavy compilation. No source modification. The [witness launcher](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/backends/smt2/Makefile.inc) is a Python script; install and hash it here, but its Python dependencies and execution are a later qualification step.

**Before running:** connect power, keep the Mac awake, and avoid other heavy tasks. The build can take substantial time; one compile job is intentional on 8 GiB. The 2-hour build and 10-minute install limits are wall-clock bounds with 15-second kill grace, not hard memory containment. Monitor Activity Monitor's Memory Pressure; stop with Ctrl-C if sustained yellow/red or the host becomes unresponsive. Do not start another build if cleanup is uncertain. If any command fails, report the error and last visible lines; retain local build/logs, do not blindly rerun or delete them. No sudo, global installation, or new dependency. Serial compilation does not change the required two runtime workers.

```sh
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  export PATH="/opt/homebrew/opt/bison/bin:/opt/homebrew/opt/flex/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin"
  unset MAKEFLAGS MFLAGS GNUMAKEFLAGS MAKEOVERRIDES CC CXX CFLAGS CXXFLAGS CPPFLAGS LDFLAGS LINKFLAGS LIBS SDKROOT MACOSX_DEPLOYMENT_TARGET
  export SDKROOT="$(xcrun --show-sdk-path)"
  test "$SDKROOT" = /Library/Developer/CommandLineTools/SDKs/MacOSX.sdk
  root="$HOME/.local/rtl-counterexample-filter"
  src="$root/src/yosys-0.59.1"
  build="$root/build/yosys-0.59.1"
  prefix="$root/eda/yosys-0.59.1"
  limiter=/opt/homebrew/bin/gtimeout
  verify_sources() {
    test "$(git -C "$src" rev-parse HEAD)" = 26b51148a80ea546481cf4f0516be97e4ba251cc || return 1
    test "$(git -C "$src/abc" rev-parse HEAD)" = 1c5ed1ce378cc04beac30bb31abc4c37c8467042 || return 1
    test "$(git -C "$src/libs/cxxopts" rev-parse HEAD)" = 4bf61f08697b110d9e3991864650a405b3dd515d || return 1
    test -z "$(git -C "$src" status --porcelain --untracked-files=all --ignored --ignore-submodules=none)" || return 1
    test -z "$(git -C "$src/abc" status --porcelain --untracked-files=all --ignored)" || return 1
    test -z "$(git -C "$src/libs/cxxopts" status --porcelain --untracked-files=all --ignored)" || return 1
  }
  verify_sources
  if [ -e "$build" ] || [ -L "$build" ] || [ -e "$prefix" ] || [ -L "$prefix" ]; then
    echo "Build directory or install prefix already exists; stop and report."
    exit 1
  fi
  mkdir -p "$root/build" "$root/eda"
  mkdir "$build"
  cd "$build"
  printf '%s\n' '#include <string>' '#include <zlib.h>' 'int main() { return std::string(zlibVersion()).empty(); }' > link-check.cc
  "$limiter" --kill-after=2s 30s /usr/bin/clang++ -std=c++17 link-check.cc -o link-check -lc++ -lm -ldl -lpthread -lz
  "$limiter" --kill-after=2s 10s ./link-check
  echo "Native C++17/zlib link check passed."
  run_make() {
    "$limiter" --kill-after=15s "$1" /usr/bin/time -l /opt/homebrew/bin/gmake \
      -j1 -f "$src/Makefile" CONFIG=clang CXX=/usr/bin/clang++ \
      ENABLE_TCL=0 ENABLE_PLUGINS=0 ENABLE_READLINE=0 ENABLE_EDITLINE=0 \
      ENABLE_PYOSYS=0 ENABLE_LIBYOSYS=0 ENABLE_ABC=1 LINK_ABC=0 \
      ENABLE_ZLIB=1 ENABLE_THREADS=1 ENABLE_LTO=0 \
      PYTHON_EXECUTABLE=/usr/bin/python3 'LIBS=-lc++ -lm -ldl -lpthread -lz' \
      "PREFIX=$prefix" DESTDIR= INSTALL_SUDO= "$2"
  }
  run_make 2h all 2>&1 | tee "$build/build.log"
  verify_sources
  run_make 10m install 2>&1 | tee "$build/install.log"
  verify_sources
  printf '\n== Build receipt ==\n'
  printf 'All three commits still match; no tracked, untracked or ignored source changes.\n'
  git -C "$src" rev-parse HEAD
  git -C "$src" submodule status --recursive
  file "$prefix/bin/yosys" "$prefix/bin/yosys-abc" "$prefix/bin/yosys-witness"
  shasum -a 256 "$prefix/bin/yosys" "$prefix/bin/yosys-abc" "$prefix/bin/yosys-witness"
  otool -L "$prefix/bin/yosys" "$prefix/bin/yosys-abc"
  "$limiter" --kill-after=2s 10s "$prefix/bin/yosys" -V
  "$limiter" --kill-after=2s 10s "$prefix/bin/yosys-abc" -c 'version'
  printf '\n== Build and install measurement tails ==\n'
  tail -n 22 "$build/build.log"
  tail -n 22 "$build/install.log"
  printf '\n== Disk use ==\n'
  df -h "$root"
  du -sh "$build" "$prefix"
)
```

Paste only the output from `== Build receipt ==` onward on success, or the last relevant error if stopped. The local logs retain build measurements; `time -l` is not whole-tree peak or filter-runtime evidence. These are tool installation checks only, not a successful witness search. Verify Mach-O architecture and linked libraries against the native target, actual version/hash and source integrity before deciding the next probe.

### Step G: first direct Yosys checkpoint and SAT witness probe (prepared, not yet executed)

**Actual Step F observation (2026-12-31): native build and install passed.** Exact Yosys/ABC/cxxopts commits and all three clean source trees reverified (including ignored files). Installed Yosys and ABC are native Mach-O ARM64, witness launcher an executable ASCII Python script. Yosys banner: `0.59+0 (git sha1 26b51148a, clang++ 21.0.0 -fPIC -O3)`; ABC 1.01 compiled Dec 31 2026 18:15:06. Both native binaries link only the listed system libraries: libc++.1.dylib (2100.43.0), libSystem.B.dylib (1356.0.0), libz.1.dylib (1.2.12). Actual installed SHA-256:

| Executable | SHA-256 |
| --- | --- |
| yosys | `2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4` |
| yosys-abc | `b6f773cf04587df9ccf7862e551463ed552e21885a844810f69f663b4f8b14b8` |
| yosys-witness | `7ae2a7eb64ff9e0cd0fd18640e79c6e1de50b5c78343284eb23f9adec433b229` |

| Stage | Elapsed seconds | User/system seconds | Reported maximum resident set (bytes) | Reported peak memory footprint (bytes) | Reported swaps |
| --- | ---: | ---: | ---: | ---: | ---: |
| Serial build | 934.23 | 813.97 / 53.03 | 1100513280 | 8749440 | 0 |
| Install | 1.92 | 1.08 / 0.49 | 251740160 | 26542464 | 0 |

Build output 1.2 GiB (as reported by du -sh), private installation 47 MiB, 59 GiB free. Native compile/install succeeded with about 1.03 GiB reported build maximum RSS; neither that measurement nor zero reported swaps establishes whole-tree peak, host pressure throughout, two-worker fit or search performance. The native Yosys and ABC executables ran their version commands. SBY and witness launcher dependencies/execution remain unqualified.

Next test the inexpensive direct path in H2/H3, before adding another installed tool. The [pinned SAT pass source](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/passes/sat/sat.cc) advertises `-show-inputs`, `-show-outputs`, `-timeout` and `-dump_json`; the last writes model JSON on a SAT result. It is a tool-specific witness format, not the project's JSON format. The exact printed reference bytes match Step D's independent original RTL. The simple T2 handwritten mismatch miter is an inspected feasibility fixture, not yet an automatic comparison of independently prepared designs. Query the known input 15 and adjacent input 14 in both fresh and loaded designs, inspect RTLIL port/range metadata, then request only a satisfying mismatch vector without a proof objective. The expected model is a=1111, mismatch=1; Step D already independently observed y_ref=1 and y_cand=0 at exactly that input. The AND-versus-identical-AND control must return no model, not a filter proof verdict. The distinct evaluation, raw export and reference replay evidence are not interchangeable. A later probe must compose actual independently elaborated sources and qualify general mapping and replay.

Use only the tiny fixed fixtures and actual selected Yosys binary. Each direct invocation has a 28s external limit plus 2s kill grace; each SAT search also has an internal timeout. Retain full logs locally; the displayed model lines, timing, RTLIL and JSON are only a short receipt. Process matching is a conservative snapshot, not a proof of descendant cleanup. Stop if there is unexpected pressure, output, process residue or failure. No native project harness, parallel application runtime, solver dependency or SBY installation in this step.

```sh
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  root="$HOME/.local/rtl-counterexample-filter"
  yosys="$root/eda/yosys-0.59.1/bin/yosys"
  limiter=/opt/homebrew/bin/gtimeout
  printf '%s  %s\n' \
    2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4 "$yosys" \
    | /usr/bin/shasum -a 256 -c -
  probe="$(mktemp -d "${TMPDIR:-/tmp}/rtlcf-t2-yosys.XXXXXX")"
  cd "$probe"
  printf 'Probe files retained at %s\n' "$probe"
  printf '%s\n' 'module dut(input [3:0] a, output y); assign y = &a; endmodule' > dut.sv
  printf '%s\n' "module miter(input [3:0] a, output mismatch); assign mismatch = (&a) ^ 1'b0; endmodule" > miter.sv
  printf '%s\n' 'module control(input [3:0] a, output mismatch); assign mismatch = (&a) ^ (&a); endmodule' > control.sv
  printf '%s  %s\n' 114445e6e754adeedd20e16e0ee342cc06365273d7ea37004fba924a700e1c14 dut.sv | /usr/bin/shasum -a 256 -c -
  /usr/bin/shasum -a 256 dut.sv miter.sv control.sv

  check_remaining() {
    remaining="$(ps -axo pid,ppid,pgid,comm | /usr/bin/awk '$4 ~ /(^|\/)(yosys|yosys-abc|gtimeout)$/ {print}')"
    if [ -n "$remaining" ]; then
      printf 'Remaining matching processes; stop and inspect:\n%s\n' "$remaining"
      return 1
    fi
  }
  check_remaining
  run_yosys() {
    name="$1"
    script="$2"
    printf '\n== %s ==\n' "$name"
    if "$limiter" --kill-after=2s 28s /usr/bin/time -l "$yosys" -Q -p "$script" > "$name.log" 2>&1; then
      grep -A 9 'SAT solving finished' "$name.log" || :
      grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' "$name.log"
    else
      rc=$?
      tail -n 45 "$name.log"
      printf 'Command exited %s; stop and inspect.\n' "$rc"
      return "$rc"
    fi
    check_remaining
  }

  run_yosys fresh 'read_verilog -sv dut.sv; hierarchy -check -top dut; proc; flatten; opt_clean; write_rtlil ref.il; sat -timeout 10 -show-inputs -show-outputs -set a 15; sat -timeout 10 -show-inputs -show-outputs -set a 14'
  test "$(grep -c 'SAT solving finished - model found:' fresh.log)" = 2
  printf '\n== Reference checkpoint contents ==\n'
  /usr/bin/shasum -a 256 ref.il
  cat ref.il
  run_yosys loaded 'read_rtlil ref.il; dump dut; stat; sat -timeout 10 -show-inputs -show-outputs -set a 15; sat -timeout 10 -show-inputs -show-outputs -set a 14'
  test "$(grep -c 'SAT solving finished - model found:' loaded.log)" = 2
  run_yosys mismatch 'read_verilog -formal miter.sv; prep -top miter; sat -timeout 25 -set mismatch 1 -show a -show mismatch -dump_json witness.json'
  printf '\n== Raw SAT witness (not a verdict) ==\n'
  grep -qF 'SAT solving finished - model found:' mismatch.log
  test -s witness.json
  /usr/bin/shasum -a 256 witness.json
  cat witness.json
  run_yosys control 'read_verilog -formal control.sv; prep -top control; sat -timeout 25 -set mismatch 1 -show a -show mismatch -dump_json control-witness.json'
  grep -qF 'SAT solving finished - no model found.' control.log
  test ! -e control-witness.json
  printf '\n== Remaining processes and probe disk use ==\n'
  check_remaining
  du -sk .
  printf 'Direct commands finished; inspect actual models and control.\n'
  printf 'Probe files retained at %s\n' "$probe"
)
```

Paste the result, including model tables, checkpoint and raw JSON, or the last relevant error. We will check the displayed model values against the independent oracle, not treat a successful command exit or an absent JSON file as correctness. This is partial H2/H3 evidence, not a qualified cache or production engine.

### Step H: separately prepared original RTL pair and reused reference (prepared, not yet executed)

**Actual Step G observation (2026-12-31): first direct Yosys SAT witness/checkpoint smoke passed.** Executable and original reference SHA-256 rechecked OK. The handwritten mismatch and identical-control fixture hashes independently recomputed from the printed text match the receipt. Reference RTLIL shows top `dut`, width-4 input port 1 `a` with default unsigned descending range, output port 2 `y` of width 1, `$reduce_and` A_WIDTH=4/Y_WIDTH=1/A_SIGNED=0, connections to the declared ports. Fresh and separately loaded evaluation both give a=1111 (15), y=1; a=1110 (14), y=0. This establishes a tiny round trip, not general range/sign or cache qualification.

| Artifact | Actual SHA-256 |
| --- | --- |
| dut.sv | `114445e6e754adeedd20e16e0ee342cc06365273d7ea37004fba924a700e1c14` |
| miter.sv | `2018770d2e6ce6be346d6a51c939e21aadf03bd6d8653e2f1f86a59db7ce6fc2` |
| control.sv | `5425dbdc2856f448b92bd879a8fde683250ada15dad7b9552fa09f22514d800e` |
| ref.il | `0752ebd1f6add0fcdd37bd288ea0ae2d38a2feb7fc62164580df669429b46608` |
| witness.json | `b3f4f6da04aca7dca46bad95df021ceb22228357f92876231d822ac9b72af540` |

The SAT model gives a=1111, mismatch=1. Raw WaveJSON observations (not terminal commands): mismatch wave "14", a wave "=4" with data ["1111", ""], hscale 1.00. Trailing wave symbols and empty data are tool encoding, not extra input steps or the portable v1 witness.

The actual identical-control output is “SAT solving finished - no model found.” The command sequence's no-control-witness file check also passed. The earlier separate original Icarus observations at this same vector match the oracle (reference y=1, candidate y=0). This was a handwritten inspected miter, not yet a miter built from both originals, independent replay driven by exported evidence, or a product verdict.

| Direct invocation | Displayed elapsed seconds | Reported maximum RSS (bytes) | Reported peak memory footprint (bytes) | Swaps |
| --- | ---: | ---: | ---: | ---: |
| Fresh prepare/evaluate | 0.00 | 11304960 | 3064192 | 0 |
| Loaded evaluate | 0.00 | 10059776 | 2802048 | 0 |
| Handwritten miter SAT | 0.00 | 11763712 | 3129728 | 0 |
| Identical control SAT | 0.00 | 11796480 | 3129728 | 0 |

48 KiB disposable disk; no matching remaining process reported by the snapshots. Elapsed 0.00 is at display resolution, not zero latency; RSS is not group peak. No speedup, comparison to EQY, capacity for two runtime workers or broad RTL support established.

**Next** exercise separate Yosys compilation units using the exact same-named original reference/candidate from Step D, plus separately prepared same-source control. Prepare reference once and reuse its verified immutable RTLIL twice. The [pinned miter pass](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/passes/sat/miter.cc) checks name, widths and directions and supports `-equiv -make_outputs -flatten`; neither that check nor its generated port names proves general range/sign/X/schedule semantics. For these inspected unsigned two-state combinational fixtures, the explicit trusted binding is original a[3:0] to `in_a[3:0]`, original y to `gold_y` and `gate_y`, mismatch to `trigger`. The [rename pass](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/passes/cmds/rename.cc) allows distinct top module names before loading the other identical-name checkpoint. No cutpoints, X masking, assumptions, or proof goal. This builds the comparison from both actual lowered originals rather than restating their predicted expressions. The candidate differs exactly at 1111, required outputs 1 versus 0; the identical control has no mismatch. The reference bytes are rechecked against the previous observed generated hash, and the new control independently lowers the same exact source. Stop and inspect any different hash (do not assume semantically equivalent bytes).

Same resource limits and snapshot caveats as Step G; one invocation at a time, no extra tools. The pre-existing Step D reference/candidate observations independently label the only possible vector for this fixture; this block deliberately does not parse unreviewed witness output into a simulation command or implement the project harness. Subsequent direct replay/export, nontrivial range mapping and actual reference reuse by two workers remain later checks.

```sh
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  root="$HOME/.local/rtl-counterexample-filter"
  yosys="$root/eda/yosys-0.59.1/bin/yosys"
  limiter=/opt/homebrew/bin/gtimeout
  printf '%s  %s\n' \
    2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4 "$yosys" \
    | /usr/bin/shasum -a 256 -c -
  probe="$(mktemp -d "${TMPDIR:-/tmp}/rtlcf-t2-pair.XXXXXX")"
  cd "$probe"
  printf 'Probe files retained at %s\n' "$probe"
  mkdir reference candidate control
  printf '%s\n' 'module dut(input [3:0] a, output y); assign y = &a; endmodule' > reference/dut.sv
  printf '%s\n' "module dut(input [3:0] a, output y); assign y = 1'b0; endmodule" > candidate/dut.sv
  cp reference/dut.sv control/dut.sv
  printf '%s  %s\n' \
    114445e6e754adeedd20e16e0ee342cc06365273d7ea37004fba924a700e1c14 reference/dut.sv \
    d7d74aad6b7260552bee8a7e48418d61cc317283ea41ad44986657a602d20f8d candidate/dut.sv \
    114445e6e754adeedd20e16e0ee342cc06365273d7ea37004fba924a700e1c14 control/dut.sv \
    | /usr/bin/shasum -a 256 -c -
  /usr/bin/shasum -a 256 reference/dut.sv candidate/dut.sv control/dut.sv

  check_remaining() {
    remaining="$(ps -axo pid,ppid,pgid,comm | /usr/bin/awk '$4 ~ /(^|\/)(yosys|yosys-abc|gtimeout)$/ {print}')"
    if [ -n "$remaining" ]; then
      printf 'Remaining matching processes; stop and inspect:\n%s\n' "$remaining"
      return 1
    fi
  }
  check_remaining
  run_yosys() {
    name="$1"
    workdir="$2"
    script="$3"
    printf '\n== %s ==\n' "$name"
    if (cd "$workdir" && "$limiter" --kill-after=2s 28s /usr/bin/time -l "$yosys" -Q -p "$script") > "$probe/$name.log" 2>&1; then
      grep -A 11 'SAT solving finished' "$probe/$name.log" || :
      grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' "$probe/$name.log"
    else
      rc=$?
      tail -n 45 "$probe/$name.log"
      printf 'Command exited %s; stop and inspect.\n' "$rc"
      return "$rc"
    fi
    check_remaining
  }

  for side in reference candidate control; do
    run_yosys "prepare-$side" "$side" 'read_verilog -sv dut.sv; hierarchy -check -top dut; proc; flatten; opt_clean; write_rtlil model.il'
  done
  printf '\n== Prepared model hashes ==\n'
  /usr/bin/shasum -a 256 reference/model.il candidate/model.il control/model.il
  printf '%s  %s\n' \
    0752ebd1f6add0fcdd37bd288ea0ae2d38a2feb7fc62164580df669429b46608 reference/model.il \
    | /usr/bin/shasum -a 256 -c -
  cmp reference/model.il control/model.il

  run_yosys mismatch . 'read_rtlil reference/model.il; rename dut ref_dut; read_rtlil candidate/model.il; rename dut cand_dut; miter -equiv -make_outputs -flatten ref_dut cand_dut compare; hierarchy -check -top compare; opt_clean; write_rtlil mismatch-miter.il; sat -timeout 25 -set trigger 1 -show in_a -show gold_y -show gate_y -show trigger -dump_json mismatch-witness.json'
  grep -qF 'SAT solving finished - model found:' mismatch.log
  test -s mismatch-witness.json
  printf '\n== Composed miter and raw witness ==\n'
  /usr/bin/shasum -a 256 mismatch-miter.il mismatch-witness.json
  cat mismatch-miter.il mismatch-witness.json

  run_yosys identical . 'read_rtlil reference/model.il; rename dut ref_dut; read_rtlil control/model.il; rename dut cand_dut; miter -equiv -make_outputs -flatten ref_dut cand_dut compare; hierarchy -check -top compare; opt_clean; write_rtlil control-miter.il; sat -timeout 25 -set trigger 1 -show in_a -show gold_y -show gate_y -show trigger -dump_json control-witness.json'
  grep -qF 'SAT solving finished - no model found.' identical.log
  test ! -e control-witness.json
  printf '\n== Prepared reference unchanged after both loads ==\n'
  printf '%s  %s\n' \
    0752ebd1f6add0fcdd37bd288ea0ae2d38a2feb7fc62164580df669429b46608 reference/model.il \
    | /usr/bin/shasum -a 256 -c -
  check_remaining
  printf '\n== Probe disk use (KiB) ==\n'
  du -sk .
  printf 'Direct separate-source miter commands finished; inspect actual models and witness.\n'
  printf 'Probe files retained at %s\n' "$probe"
)
```

Paste the receipt including actual model tables, composed RTLIL and WaveJSON. On any failure or stopped command, retain the local files and report the error before trying again.

### Step I: replay the composed witness and stage SBY (prepared, not yet executed)

**Actual Step H observation (2026-12-31): separate-original composition and repeated reference loading passed.** The three original RTL hashes matched, including the independently compiled identical control. The newly prepared reference checkpoint reproduced the Step G hash exactly; separately elaborated control checkpoint was byte-identical. Reference was checked unchanged after two independent comparison processes. The miter RTLIL has a 4-bit input `in_a` and scalar outputs `trigger`, `gold_y`, `gate_y`; both flattened inputs connect to `in_a`. Reference reduction AND drives `gold_y`, candidate constant 0 drives `gate_y`; the one-bit eqx comparison and inversion drive `trigger`. The raw model is in_a=1111, gold_y=1, gate_y=0, trigger=1. Identical control reports no model and no witness artifact. These are actual tiny separate-original comparisons, not a handwritten prediction of them, but not yet general miter/port/replay/cache qualification.

| Artifact | Actual SHA-256 |
| --- | --- |
| reference and control original dut.sv | `114445e6e754adeedd20e16e0ee342cc06365273d7ea37004fba924a700e1c14` |
| candidate original dut.sv | `d7d74aad6b7260552bee8a7e48418d61cc317283ea41ad44986657a602d20f8d` |
| reference and independently prepared control model.il | `0752ebd1f6add0fcdd37bd288ea0ae2d38a2feb7fc62164580df669429b46608` |
| candidate/model.il | `13a8a71059d710ab08f12ca6153348f6d935ce9013881ed52cb991270214467d` |
| mismatch-miter.il | `ba2fef7e25971915f1dbbc011e14d1bfedade4177f254e00be174481133f2082` |
| mismatch-witness.json | `a0c9bb746d1d0a76be79c8f52c0d2927d179a1660293f0f1bf7dd2d78fdcc031` |

Raw output observations (not commands): WaveJSON signals trigger wave "14", in_a wave "=4" data ["1111", ""], gold_y wave "14", gate_y wave "04", hscale 1.00. The inspected input binding for this exact combinational fixture is in_a[3:0] to original a[3:0]. No extra primary-input step is inferred.

| Invocation | Displayed elapsed seconds | Maximum RSS (bytes) | Peak memory footprint (bytes) | Swaps |
| --- | ---: | ---: | ---: | ---: |
| Prepare reference | 0.02 | 10878976 | 2916736 | 0 |
| Prepare candidate | 0.00 | 10715136 | 2916736 | 0 |
| Prepare identical control | 0.00 | 10895360 | 2933120 | 0 |
| Composed mismatch | 0.00 | 10764288 | 3096960 | 0 |
| Composed identical | 0.00 | 10682368 | 3064192 | 0 |

56 KiB probe disk; no matching residual processes reported. No measurable comparative speedup or aggregate resource guarantee from these tiny observations. Reference byte equality and sequential private loads on this fixture are encouraging feasibility evidence, not a qualified shared cache or two-worker runtime.

Next verify the actual retained Step H witness/associated miter/checkpoint hashes and copy only the original inspected RTL to a new disposable replay directory. The primary input 1111 was manually read and checked from that actual raw witness, not inferred from the solver's trigger or a guessed internal state. Apply it with the same trusted observer to each original in a separate Icarus compilation and fresh simulation; require reference/control 1 and candidate 0. The hex/binary mapping is already reviewed for this one simple fixture. No general parser, dispatcher, or production verdict. Each command uses a 28s external bound plus 2s kill grace. Even if these observations succeed, T4/T5/T6/T7/T8, general mapping and actual publisher/runtime checks remain.

Then inspect Python (read-only) and stage exact SBY v0.59 source independently. The [pinned SBY Makefile](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/Makefile), [launcher](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/sbysrc/sby.py) and [installed witness script source](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/backends/smt2/witness.py) show that Click is needed; inspect actual Python/SQLite, isolated Click availability, venv/ensurepip before choosing a pinned isolated dependency install. No global Python change or SBY installation now. Stop on existing checkout or any failure, preserve the receipts.

#### Step I terminal commands

**Copy only the shell block below (starts with an opening parenthesis).** It is self-contained in a new Terminal. At the prompt, paste the full retained Step H probe directory printed in your previous receipt (or set RTL_CF_STEP_H_DIR beforehand). Do not paste the raw model/output examples. No executable commands need to be copied from another step.

```sh
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  root="$HOME/.local/rtl-counterexample-filter"
  pair="${RTL_CF_STEP_H_DIR:-}"
  if [ -z "$pair" ]; then
    printf 'Paste the retained Step H probe directory, then press Return: '
    IFS= read -r pair
  fi
  test -d "$pair"
  icarus=/opt/homebrew/opt/icarus-verilog/bin
  limiter=/opt/homebrew/bin/gtimeout
  printf '%s  %s\n' \
    9ef7463c91ae7045fe1a1f93e9a9a57c37bde96b9501ed962e4acad5a923011a "$icarus/iverilog" \
    b5887b691e5ddacedeb05719e07803b853a8ed98328f540f066179021ec20e6d "$icarus/vvp" \
    | /usr/bin/shasum -a 256 -c -
  printf '%s  %s\n' \
    a0c9bb746d1d0a76be79c8f52c0d2927d179a1660293f0f1bf7dd2d78fdcc031 "$pair/mismatch-witness.json" \
    ba2fef7e25971915f1dbbc011e14d1bfedade4177f254e00be174481133f2082 "$pair/mismatch-miter.il" \
    0752ebd1f6add0fcdd37bd288ea0ae2d38a2feb7fc62164580df669429b46608 "$pair/reference/model.il" \
    | /usr/bin/shasum -a 256 -c -
  probe="$(mktemp -d "${TMPDIR:-/tmp}/rtlcf-t2-replay.XXXXXX")"
  cd "$probe"
  printf 'Replay files retained at %s\n' "$probe"
  for side in reference candidate control; do
    mkdir "$side"
    cp "$pair/$side/dut.sv" "$side/dut.sv"
  done
  printf '%s  %s\n' \
    114445e6e754adeedd20e16e0ee342cc06365273d7ea37004fba924a700e1c14 reference/dut.sv \
    d7d74aad6b7260552bee8a7e48418d61cc317283ea41ad44986657a602d20f8d candidate/dut.sv \
    114445e6e754adeedd20e16e0ee342cc06365273d7ea37004fba924a700e1c14 control/dut.sv \
    | /usr/bin/shasum -a 256 -c -
  printf '%s\n' \
    '`timescale 1ns/1ps' \
    'module trusted_tb;' \
    '  reg [3:0] a; wire y;' \
    '  dut d(.a(a), .y(y));' \
    '  initial begin' \
    "    a=4'b1111; #1;" \
    '    $display("a=%b y=%b", a, y);' \
    '    $display("DONE");' \
    '  end' \
    'endmodule' > trusted_tb.sv
  /usr/bin/shasum -a 256 trusted_tb.sv
  printf '%s\n' 'a=1111 y=1' DONE > reference/expected.txt
  printf '%s\n' 'a=1111 y=0' DONE > candidate/expected.txt
  cp reference/expected.txt control/expected.txt

  check_remaining() {
    remaining="$(ps -axo pid,ppid,pgid,comm | /usr/bin/awk '$4 ~ /(^|\/)(iverilog|ivl|ivlpp|vvp|yosys|yosys-abc|gtimeout)$/ {print}')"
    if [ -n "$remaining" ]; then
      printf 'Remaining matching processes; stop and inspect:\n%s\n' "$remaining"
      return 1
    fi
  }
  check_remaining
  run_replay() {
    stage="$1"
    shift
    printf '\n== %s ==\n' "$stage"
    if "$limiter" --kill-after=2s 28s /usr/bin/time -l "$@" > "$stage.out" 2> "$stage.log"; then
      grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' "$stage.log"
    else
      rc=$?
      cat "$stage.out"
      tail -n 45 "$stage.log"
      printf 'Command exited %s; stop and inspect.\n' "$rc"
      return "$rc"
    fi
    check_remaining
  }
  for side in reference candidate control; do
    printf '\n== Original %s ==\n' "$side"
    (
      cd "$side"
      run_replay compile "$icarus/iverilog" -g2012 -s trusted_tb -o sim.vvp dut.sv ../trusted_tb.sv
      run_replay simulate "$icarus/vvp" sim.vvp
      cat simulate.out
      cmp expected.txt simulate.out
    )
  done
  printf '\nAll three original-source replays matched the independent expected files.\n'
  check_remaining
  du -sk .

  printf '\n== Python prerequisites (read-only) ==\n'
  /usr/bin/python3 -I -B -c 'import sys, platform, sqlite3, importlib.util; print("Python:", sys.version.split()[0], platform.machine()); print("SQLite:", sqlite3.sqlite_version); print("click present in isolated environment:", importlib.util.find_spec("click") is not None); print("venv available:", importlib.util.find_spec("venv") is not None); print("ensurepip available:", importlib.util.find_spec("ensurepip") is not None)'

  printf '\n== Stage exact SBY source (no install) ==\n'
  sby_src="$root/src/sby-0.59"
  if [ -e "$sby_src" ] || [ -L "$sby_src" ]; then
    echo "SBY source path already exists; stop and report."
    exit 1
  fi
  mkdir -p "$root/src"
  export GIT_TERMINAL_PROMPT=0
  git clone --depth 1 --branch v0.59 --single-branch https://github.com/YosysHQ/sby.git "$sby_src"
  test "$(git -C "$sby_src" rev-parse HEAD)" = 11fd202f4cb09dad1d83840d0da584abbd3d7324
  test -z "$(git -C "$sby_src" status --porcelain --untracked-files=all --ignored)"
  git -C "$sby_src" rev-parse HEAD
  du -sh "$sby_src"
  printf 'Verified exact SBY source and clean tree; no SBY installation yet.\n'
  printf 'Replay files retained at %s\n' "$probe"
)
```

Send the replay outputs, Python diagnostic and exact SBY source receipt, or the last relevant error. If the old temporary directory is no longer present, report that fact; do not silently substitute newly generated witness bytes.

### Step J: isolated SBY install and first ABC witness-export probe (prepared, not yet executed)

**Actual Step I observation (2026-12-31): independent original replay passed.** All retained Step H witness/miter/reference-checkpoint and three original source SHA-256 checks passed; both Icarus executable hashes matched. The same trusted observer (SHA-256 `d6e13615f72dfe14fc73956f5e1baa229b35de11b5fb49f0995149b4892906c1`) applied the previously inspected actual witness, original primary input `a=1111`, after a fresh separate compilation for each original. All three expected output files matched: reference `y=1`, candidate `y=0`, identical control `y=1`, all with DONE. This independently confirms the T2 reference mismatch on the actual exported input, within the inspected single-fixture scope. No application verdict, generic mapping/eligibility/cache qualification or aggregate resource guarantee.

| Invocation | Displayed elapsed seconds | Maximum RSS (bytes) | Peak memory footprint (bytes) | Swaps |
| --- | ---: | ---: | ---: | ---: |
| Reference compile | 0.07 | 3686400 | 983352 | 0 |
| Reference simulate | 0.01 | 4882432 | 3424616 | 0 |
| Candidate compile | 0.00 | 3981312 | 983352 | 0 |
| Candidate simulate | 0.00 | 4882432 | 3424640 | 0 |
| Control compile | 0.00 | 3719168 | 983352 | 0 |
| Control simulate | 0.00 | 4866048 | 3424640 | 0 |

Replay disk 76 KiB; cleanup check completed with no matching processes reported. Observed native Apple Python 3.9.6 arm64, SQLite 3.51.0, Click absent in isolated interpreter, venv and ensurepip available. SBY v0.59 checked out at exact `11fd202f4cb09dad1d83840d0da584abbd3d7324`, clean (including ignored paths), 1.7 MiB, not installed. Annotated-tag warning and detached HEAD are consistent with the verified target commit.

**Scoped source review before Step J:** native Python 3.9.6 is suitable only for this bounded trusted-fixture probe if the actual SBY invocation works; it is not a production Python support or security qualification. Click 8.1.8 is selected for that interpreter: [exact upstream metadata](https://github.com/pallets/click/blob/934813e4d421071a1b3db3973c02fe2721359a6e/pyproject.toml) requires Python >=3.7, with no additional dependencies on this platform/version; [PyPI wheel and SHA-256](https://pypi.org/project/click/8.1.8/#files) bind the actual wheel. Review note: [CVE-2026-7246](https://www.cve.org/CVERecord?id=CVE-2026-7246) is disputed by the project and concerns Click's editor-launch API with uncontrolled filenames; this tiny inspected probe uses fixed trusted paths, not that editor API, and no untrusted RTL. Do not extend this temporary selection to an arbitrary-input service; review supported Python and dependency versions before broader use. The selected upstream make install target only copies or generates installed Python/launcher files under PREFIX. Use its official rule, no source patch, and a dedicated venv on PATH for both `#!/usr/bin/env python3` launchers. Check actual source cleanliness afterward.

Per the existing [SBY witness finding](#important-sby-witness-export-finding), use the pinned `abc bmc3` profile and direct witnessed conversion with `vcd_sim on`, no SMT conversion. Explicit executable flags are supported by the [pinned command-line parser](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/sbysrc/sby_cmdline.py). Expected SBY property-failure process status is 2; the [pinned core](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/sbysrc/sby_core.py) uses separate descendant process groups, so its internal 25s timeout and external 28s+2s bound plus process snapshot are **not** proof of hard whole-tree containment. If unexpected status, timeout, incomplete trace or suspicious residual process occurs, stop and inspect; do not dispatch another probe. Status 2 and trace existence do not establish a valid input, which must be inspected and independently replayed. Combinational support of this exact ABC path is still an empirical question. No automatic engine fallback. Private install/download steps have separate bounded timeouts. No system Python changes, no expensive compilation, no project code or harness.

#### Step J terminal commands

**Copy only this complete shell block (starts with an opening parenthesis).** No retained temporary directory or earlier shell variables are required. If any step fails, send the error rather than rerun over partially installed files.

```sh
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  root="$HOME/.local/rtl-counterexample-filter"
  prefix="$root/eda/yosys-0.59.1"
  src="$root/src/sby-0.59"
  venv="$root/venvs/sby-0.59"
  limiter=/opt/homebrew/bin/gtimeout
  makebin=/opt/homebrew/bin/gmake
  test -x "$makebin"
  test -x "$limiter"
  test "$(git -C "$src" rev-parse HEAD)" = 11fd202f4cb09dad1d83840d0da584abbd3d7324
  test -z "$(git -C "$src" status --porcelain --untracked-files=all --ignored)"
  printf '%s  %s\n' \
    2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4 "$prefix/bin/yosys" \
    b6f773cf04587df9ccf7862e551463ed552e21885a844810f69f663b4f8b14b8 "$prefix/bin/yosys-abc" \
    7ae2a7eb64ff9e0cd0fd18640e79c6e1de50b5c78343284eb23f9adec433b229 "$prefix/bin/yosys-witness" \
    | /usr/bin/shasum -a 256 -c -
  if [ -e "$venv" ] || [ -L "$venv" ] || [ -e "$prefix/bin/sby" ] || [ -L "$prefix/bin/sby" ]; then
    echo "Existing SBY installation or venv; stop and inspect."
    exit 1
  fi
  probe="$(mktemp -d "${TMPDIR:-/tmp}/rtlcf-t2-sby.XXXXXX")"
  cd "$probe"
  printf 'Probe files retained at %s\n' "$probe"
  unset PYTHONPATH PYTHONHOME VIRTUAL_ENV
  export PYTHONNOUSERSITE=1 PYTHONDONTWRITEBYTECODE=1
  export PIP_CONFIG_FILE=/dev/null
  check_remaining() {
    remaining="$(ps -axo pid,ppid,pgid,comm,args | /usr/bin/awk -v root="$root" '$4 !~ /(^|\/)(awk|ps)$/ && ($4 ~ /(^|\/)(yosys|yosys-abc|sby|yosys-witness|gtimeout)$/ || (index($0, root) && $0 ~ /\/(sby|yosys-witness|yosys-abc|yosys)( |$)/)) {print}')"
    if [ -n "$remaining" ]; then
      printf 'Remaining matching processes; stop and inspect:\n%s\n' "$remaining"
      return 1
    fi
  }
  check_remaining
  printf '\n== Isolated Python and Click ==\n'
  mkdir -p "$root/venvs"
  "$limiter" --kill-after=2s 118s /usr/bin/python3 -m venv "$venv"
  export PATH="$venv/bin:$prefix/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin"
  printf '%s\n' 'click==8.1.8 --hash=sha256:63c132bbbed01578a06712a2d1f497bb62d9c1c0d329b7903a866228027263b2' > click-requirements.txt
  "$limiter" --kill-after=2s 118s "$venv/bin/python3" -m pip --isolated install --disable-pip-version-check --no-cache-dir --no-deps --only-binary=:all: --require-hashes --index-url https://pypi.org/simple -r click-requirements.txt
  "$venv/bin/python3" -I -B -c 'import sys, platform, sqlite3, click, importlib.metadata as m; assert m.version("click") == "8.1.8"; print(sys.version.split()[0], platform.machine(), "SQLite", sqlite3.sqlite_version, "Click", m.version("click")); print(click.__file__)'
  "$venv/bin/python3" -m pip --isolated check

  printf '\n== Install pinned SBY (unchanged upstream) ==\n'
  "$limiter" --kill-after=2s 28s "$makebin" -C "$src" -j1 PREFIX="$prefix" install
  test "$(git -C "$src" rev-parse HEAD)" = 11fd202f4cb09dad1d83840d0da584abbd3d7324
  test -z "$(git -C "$src" status --porcelain --untracked-files=all --ignored)"
  /usr/bin/shasum -a 256 "$prefix/bin/sby" "$prefix/bin/yosys-witness"
  "$limiter" --kill-after=2s 28s "$prefix/bin/sby" --version
  "$limiter" --kill-after=2s 28s "$prefix/bin/yosys-witness" --help
  check_remaining

  printf '\n== Prepare tiny ABC witness probe ==\n'
  printf '%s\n' \
    'module miter(input [3:0] a, output mismatch);' \
    "  assign mismatch = (&a) ^ 1'b0;" \
    '  always @* assert (!mismatch);' \
    'endmodule' > miter.sv
  printf '%s\n' \
    '[options]' 'mode bmc' 'depth 1' 'timeout 25' 'append 0' 'vcd on' 'vcd_sim on' 'aigsmt none' \
    '[engines]' 'abc bmc3' \
    '[script]' 'read_verilog -formal miter.sv' 'prep -top miter' \
    '[files]' 'miter.sv' > t2.sby
  /usr/bin/shasum -a 256 miter.sv t2.sby
  cat miter.sv t2.sby

  printf '\n== Run bounded SBY/ABC ==\n'
  rc=0
  "$limiter" --kill-after=2s 28s /usr/bin/time -l "$prefix/bin/sby" -j 1 \
    --yosys "$prefix/bin/yosys" --abc "$prefix/bin/yosys-abc" \
    --witness "$prefix/bin/yosys-witness" -d run t2.sby > sby.out 2> sby.time || rc=$?
  tail -n 100 sby.out
  grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' sby.time || true
  printf 'SBY external exit status: %s\n' "$rc"
  check_remaining
  if [ "$rc" -ne 2 ]; then
    echo "Expected SBY property-failure status 2; stop and report."
    exit 1
  fi
  cat run/status
  grep -q '^FAIL 2 ' run/status
  for f in run/engine_0/trace.aiw run/model/design_aiger.ywa run/engine_0/trace.yw run/engine_0/trace.vcd; do
    test -s "$f"
    /usr/bin/shasum -a 256 "$f"
  done
  printf '\n== Raw witness and converter display (not a verdict) ==\n'
  cat run/engine_0/trace.aiw run/model/design_aiger.ywa run/engine_0/trace.yw
  "$limiter" --kill-after=2s 28s "$prefix/bin/yosys-witness" display run/engine_0/trace.yw
  check_remaining
  du -sk .
  printf 'Probe files retained at %s\n' "$probe"
)
```

Send the actual install, executable identity, SBY status, witness artifacts and displayed values (or last relevant error); no success is inferred in advance. Static shell syntax checked using Bash on the authoring host, not an actual Mac invocation.

### Step K: sequential original replay and ABC witness-export probe (prepared, not yet executed)

**Actual Step J observation (2026-12-31): installation passed; combinational ABC bmc3 probe failed as an unsupported network type.** The three existing executable hashes passed. Private venv installed hash-pinned Click 8.1.8, confirmed native Python 3.9.6 arm64/SQLite 3.51.0, package import from private venv, pip check reported no broken requirements. Upstream make install succeeded in the same private prefix with exact clean SBY v0.59 source; SBY banner and yosys-witness help succeeded, installed witness hash unchanged. Installed SBY launcher SHA-256 `b958c8c8ce668e233ded55035c4a1b6e9f004ae0aca154db9d334eeac5fa6547`. T2 miter SHA-256 `26dd151a054654072edd893daa9a09df45dd2dd24e40cfe23814c895ca781c3d`; config SHA-256 `348c502a82ce14474efb69d0206d32f07961c62a44ced8b215daade17f26bea8`. All three Yosys base/prep/AIG phases returned 0; ABC invoked explicit pinned binary with `read_aiger model/design_aiger.aig; fold; strash; bmc3 -F 1 -v; write_cex -a engine_0/trace.aiw`. ABC explicitly reported that combinational networks are unsupported, no counterexample available, even though ABC's child process returned 0. SBY correctly reported ERROR/no traces, external rc=16; terminal stopped. Direct invocation elapsed 0.14 s, maximum RSS 23937024 bytes, footprint 19202336 bytes, 0 swaps; post-run process snapshot passed. Not a timeout, not a proof, not an invalid candidate, and not an independently replayable witness. No general or aggregate resource claim.

Resolve the previously conditional combinational search choice: direct bounded Yosys SAT on composed miter is the simpler established T2 candidate, not SBY ABC bmc3 on a combinational network. Keep SBY/ABC as sequential-only candidate pending actual T4 trace export/replay. No artificial state in original designs, no tool source patch, no new dependency, no change to shared domain semantics or common tests. [Scoped review](review.md#revision-032-combinational-engine-limitation-and-mode-specific-search) and [architecture](architecture.md) reflect the observed limitation. Engine error must never become a confirmation even if a child exits zero.

**Next bounded probe:** use the predeclared T4 original pair (synchronous active-high reset and zero-latency required sampled q). Verify the two originals separately under exact proposed legal prefix: step 0 rst=1,d=0 -> q=0 on both; step 1 rst=0,d=1 -> q=1 versus 0. Repeat with all-zero d control (both q=0). The trusted observer follows 0,+2,+3,+5 ns and 10,+2,+3,+5 ns (i.e. 0/2/3/5 and 10/12/13/15), separate same-named original compilation units and fresh simulation process each prefix. This is fixed expected-prefix replay, not automatic ingestion. Then test the inspected standalone sequential miter formal harness with initialized phase monitor (only the trusted harness, not original DUT), one clock, phase 0 reset assumption, phase 1 deasserted reset, phase 2 assertion on state after two edges. Phase-2 inputs are constrained for the extra formal observation; they do not become an invented third replay edge. The mismatch must follow the full reset/data prefix rather than arbitrary initial state. BMC depth 4, internal 25s/external 28+2s, direct AIGER-to-Yosys witness path with vcd_sim; inspect actual raw trace, bit mapping/clock and sampled state before binding any observed prefix. If raw input is incomplete, timing/mapping ambiguous or different from the independently observed prefix, do not claim replay; separately establish the exact legal prefix or review the simpler direct sequential SAT alternative. No automatic fallback, no proof credit. The phase monitor and standalone miter are probe-only; actual generic sequential composition and mapping qualification remain S3.

#### Step K terminal commands

**Copy only the complete shell block below.** It needs no earlier variables or temporary paths. Do not reinstall SBY; check the existing executable identities. Stop and report any unexpected status or mismatch. Display the witness through a redirected file to avoid an interactive pager.

```sh
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  root="$HOME/.local/rtl-counterexample-filter"
  prefix="$root/eda/yosys-0.59.1"
  venv="$root/venvs/sby-0.59"
  icarus=/opt/homebrew/opt/icarus-verilog/bin
  limiter=/opt/homebrew/bin/gtimeout
  unset PYTHONPATH PYTHONHOME VIRTUAL_ENV
  export PYTHONNOUSERSITE=1 PYTHONDONTWRITEBYTECODE=1
  export PATH="$venv/bin:$prefix/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin"
  printf '%s  %s\n' \
    2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4 "$prefix/bin/yosys" \
    b6f773cf04587df9ccf7862e551463ed552e21885a844810f69f663b4f8b14b8 "$prefix/bin/yosys-abc" \
    7ae2a7eb64ff9e0cd0fd18640e79c6e1de50b5c78343284eb23f9adec433b229 "$prefix/bin/yosys-witness" \
    b958c8c8ce668e233ded55035c4a1b6e9f004ae0aca154db9d334eeac5fa6547 "$prefix/bin/sby" \
    9ef7463c91ae7045fe1a1f93e9a9a57c37bde96b9501ed962e4acad5a923011a "$icarus/iverilog" \
    b5887b691e5ddacedeb05719e07803b853a8ed98328f540f066179021ec20e6d "$icarus/vvp" \
    | /usr/bin/shasum -a 256 -c -
  "$venv/bin/python3" -I -B -c 'import importlib.metadata as m; assert m.version("click") == "8.1.8"'
  check_remaining() {
    remaining="$(ps -axo pid,ppid,pgid,comm,args | /usr/bin/awk -v root="$root" '$4 !~ /(^|\/)(awk|ps)$/ && ($4 ~ /(^|\/)(yosys|yosys-abc|sby|yosys-witness|iverilog|ivl|ivlpp|vvp|gtimeout)$/ || (index($0, root) && $0 ~ /\/(sby|yosys-witness|yosys-abc|yosys)( |$)/)) {print}')"
    if [ -n "$remaining" ]; then
      printf 'Remaining matching processes; stop and inspect:\n%s\n' "$remaining"
      return 1
    fi
  }
  check_remaining
  probe="$(mktemp -d "${TMPDIR:-/tmp}/rtlcf-t4-seq.XXXXXX")"
  cd "$probe"
  printf 'Probe files retained at %s\n' "$probe"
  mkdir reference candidate
  printf '%s\n' \
    'module dut(input clk, rst, input d, output reg q);' \
    '  always @(posedge clk) if (rst) q<=0; else q<=d;' \
    'endmodule' > reference/dut.sv
  printf '%s\n' \
    'module dut(input clk, rst, input d, output reg q);' \
    '  always @(posedge clk) if (rst) q<=0; else q<=0;' \
    'endmodule' > candidate/dut.sv
  cat > trusted_tb.sv <<'EOF'
`timescale 1ns/1ps
module trusted_tb;
  reg clk, rst, d;
  wire q;
  dut u(.clk(clk), .rst(rst), .d(d), .q(q));
  initial begin
    clk=0; rst=1; d=0;
    #2 clk=1; #1;
    $display("step=0 rst=%b d=%b q=%b",rst,d,q);
    #2 clk=0; #5;
    rst=0; d=$test$plusargs("one");
    #2 clk=1; #1;
    $display("step=1 rst=%b d=%b q=%b",rst,d,q);
    #2 clk=0;
    $display("DONE");
  end
endmodule
EOF
  /usr/bin/shasum -a 256 reference/dut.sv candidate/dut.sv trusted_tb.sv
  cat reference/dut.sv candidate/dut.sv trusted_tb.sv
  run_stage() {
    label="$1"
    shift
    printf '\n== %s ==\n' "$label"
    if "$limiter" --kill-after=2s 28s /usr/bin/time -l "$@" > "$label.out" 2> "$label.time"; then
      grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' "$label.time"
    else
      rc=$?
      tail -n 50 "$label.out" "$label.time"
      return "$rc"
    fi
    check_remaining
  }
  printf '\n== Independent original T4 replay and zero control ==\n'
  for side in reference candidate; do
    (
      cd "$side"
      run_stage compile "$icarus/iverilog" -g2012 -s trusted_tb -o sim.vvp dut.sv ../trusted_tb.sv
      run_stage one "$icarus/vvp" sim.vvp +one
      run_stage zero "$icarus/vvp" sim.vvp
      cat one.out zero.out
      if [ "$side" = reference ]; then
        expected=1
      else
        expected=0
      fi
      printf '%s\n' 'step=0 rst=1 d=0 q=0' "step=1 rst=0 d=1 q=$expected" DONE > expected-one.txt
      printf '%s\n' 'step=0 rst=1 d=0 q=0' 'step=1 rst=0 d=0 q=0' DONE > expected-zero.txt
      cmp expected-one.txt one.out
      cmp expected-zero.txt zero.out
    )
  done
  printf 'Both original fixed-prefix simulations and all-zero controls matched.\n'

  printf '\n== Sequential SBY/ABC witness probe ==\n'
  cat > miter.sv <<'EOF'
module miter(input clk, rst, d, output mismatch);
  reg gold_q, gate_q;
  reg [1:0] phase = 2'd0;
  assign mismatch = gold_q ^ gate_q;
  always @(posedge clk) begin
    if (rst) begin gold_q <= 0; gate_q <= 0; end
    else begin gold_q <= d; gate_q <= 0; end
    if (phase < 2) phase <= phase + 2'd1;
  end
  always @* begin
    if (phase == 0) begin assume(rst); assume(!d); end
    else if (phase == 1) assume(!rst);
    else begin
      assume(!rst); assume(!d);
      assert(!mismatch);
    end
  end
endmodule
EOF
  printf '%s\n' \
    '[options]' 'mode bmc' 'depth 4' 'timeout 25' 'append 0' 'vcd on' 'vcd_sim on' 'aigsmt none' \
    '[engines]' 'abc bmc3' \
    '[script]' 'read_verilog -formal miter.sv' 'prep -top miter' \
    '[files]' 'miter.sv' > t4.sby
  /usr/bin/shasum -a 256 miter.sv t4.sby
  cat miter.sv t4.sby

  rc=0
  "$limiter" --kill-after=2s 28s /usr/bin/time -l "$prefix/bin/sby" -j 1 \
    --yosys "$prefix/bin/yosys" --abc "$prefix/bin/yosys-abc" \
    --witness "$prefix/bin/yosys-witness" -d run t4.sby > sby.out 2> sby.time || rc=$?
  tail -n 100 sby.out
  tail -n 35 sby.time
  printf 'SBY external exit status: %s\n' "$rc"
  check_remaining
  if [ "$rc" -ne 2 ]; then
    echo "Expected SBY property-failure status 2; stop and report."
    exit 1
  fi
  cat run/status
  grep -q '^FAIL 2 ' run/status
  for f in run/engine_0/trace.aiw run/model/design_aiger.ywa run/engine_0/trace.yw run/engine_0/trace.vcd; do
    test -s "$f"
    /usr/bin/shasum -a 256 "$f"
  done
  printf '\n== Raw witness and converter display (not a verdict) ==\n'
  cat run/engine_0/trace.aiw run/model/design_aiger.ywa run/engine_0/trace.yw
  "$limiter" --kill-after=2s 28s "$prefix/bin/yosys-witness" display run/engine_0/trace.yw > witness-display.txt
  cat witness-display.txt
  cat run/engine_0/trace.vcd
  check_remaining
  du -sk .
  printf 'Probe files retained at %s\n' "$probe"
)
```

Send the complete result or last relevant error. Static Bash syntax checked on authoring host only; not executed here.

### Step L: remaining native feasibility and prerequisite checks (prepared, not yet executed)

**Actual Step K observation (2026-12-31): sequential raw witness export and independently observed matching legal prefix.** All six installed executable checksums passed. Inspected original T4 reference/candidate and trusted observer SHA-256 respectively `bbb64da2baef52a0cc9e3b86679630c32842a34bc5cb8eaf2b80a6895bfd4b61`, `04a7500c2bdba559ef7330215adda8b165dd1b41100702e113b81468e46c49d4`, `25ffb4fa01656552b991cb0dbf9e7a639313372ac604d7c34ebc0250d9b13ea6`. Separate compile/run of each original, both fixed-prefix observations and all-zero controls matched exactly: reset edge q=0 on both; second edge (rst=0,d=1) reference q=1, candidate q=0; all-zero d control q=0 both. Compile times 0.02/0.00 s at displayed precision, simulations 0.00 s, maximum direct RSS 4,980,736 bytes, zero reported swaps.

The standalone sequential miter and SBY config hashes were `4e16e0df71b9e63d26edb6c2cfe013e7ed70eb2c6f605d47f8e6388805b6b1a8` and `c4cfe1955d773024dae11548cee9dfb6b797a577a4dabcc322c9ee4f59558505`. SBY invoked ABC bmc3 depth 4; ABC reported output 0 asserted in frame 2, returned 0; SBY FAIL rc=2 and status file `FAIL 2 0`. Converter produced three formal time steps, Yosys trace simulation reported the expected assertion failure, no SMT solver was invoked. Observed hashes:

| Artifact | SHA-256 |
| --- | --- |
| trace.aiw | `101dd2ba83d118ff63fb866e42445aa48952d1fec99471cd11c5c7341fb1fb41` |
| design_aiger.ywa | `f640271ad94e523c6ecc3ed48696643c28cf1bc2946f1b5a3583a929194e3e92` |
| trace.yw | `f1b26f1cb7548654732999c0c5556fd8fcc3234d1000bb55ab5280b36831bf99` |
| trace.vcd | `80e9b90e8ed75f514e34a1547451568d60ef5079fe00d0cd44e35511626e3cca` |

Independent inspection of the converter's named input mapping, posedge clock declaration, phase monitor and VCD:

| Formal frame | rst | d | Observed meaning |
| --- | --- | --- | --- |
| 0 | 1 | 0 | Input for first reset edge; init-only values in raw trace NOT forced into original DUT |
| 1 | 0 | 1 | Input for second data edge; original q differs at the post-edge sample |
| 2 | 0 | 0 | Formal observation of mismatch from the preceding edge, NOT a third original replay edge |

The independently predeclared and already executed Icarus prefix agrees exactly with the two input steps in the actual exported trace; independent expected and actual original q values establish this toy discrepancy after reset regardless of arbitrary pre-reset q. VCD shows phase 2, gold_q=1, gate_q=0 and mismatch=1 at its formal observation; raw clk value does not encode physical replay clock transitions, which come from explicit clock/schedule metadata. No generic decoder, separate-original sequential composition, state forcing, automatic replay binding, core verdict or full semantic qualification. SBY 0.23 s direct elapsed, 23,953,408 bytes maximum RSS, 19,218,720 bytes footprint, 0 swaps, whole disposable probe 300 KiB; process snapshot check completed with no matches. Direct command accounting is not an aggregate resource guarantee. No tool change; sequential candidate retains successful tiny upstream evidence, unlike combinational ABC bmc3. See [scoped evidence review](review.md#revision-033-sequential-witness-and-remaining-native-checks).

**Next:** combine remaining tiny supported and unsupported-scope probes in one fresh Terminal block: T1 raw easy SAT proposal, T5 range/sign/bit significance readback (expected y=10 at 1001 and y=01 at 0010 in each declared variant; inspect RTLIL attributes rather than assume source numbering), T6 hidden-X observation (explicit a transition triggers the predeclared uninitialized-control pattern), T7 race with two process-declaration orders (unsupported even if observed outputs coincide), T8 separate same-name include contexts, fixed T2 differential baseline at four total invocation budgets including both original compilations. No claim that this limited T2 baseline covers all variants or is an all-budget accepted-confirmation comparison. Existing T2/T4 actual direct-stage timing remains the preliminary headroom evidence; optional EQY comparator not installed in the selected environment, so no comparative LEC claim; optional ABC help-only check does not qualify a profile; retain fresh independent original compilation (RC-13 deferred). Finally check native Go/cgo/compiler/Task and download metadata for the exact three selected library pins and their graph in a disposable metadata-only module via official Go proxy/checksum DB. No Go package build, executable project files or integration; final effective project build list, actual package/cgo/SQLite/schema API tests belong to S1. Download cache is user-local; no shell profile edits, sudo or additional EDA installations. Each tiny native stage is serial and externally bounded; baseline caps apply to both compilations/simulations together, with separately bounded cleanup grace. An unexpected result stops the block and must be reviewed. Step L static shell checks are authoring-only; not executed yet.

#### Step L terminal commands

**Copy only this entire shell block.** It is self-contained in a fresh Terminal; all results are retained in a new temporary directory. Send the complete output or last relevant error. If an unexpected status stops the block, don't rerun blindly.

```sh
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  root="$HOME/.local/rtl-counterexample-filter"
  prefix="$root/eda/yosys-0.59.1"
  venv="$root/venvs/sby-0.59"
  icarus=/opt/homebrew/opt/icarus-verilog/bin
  limiter=/opt/homebrew/bin/gtimeout
  unset PYTHONPATH PYTHONHOME VIRTUAL_ENV
  export PYTHONNOUSERSITE=1 PYTHONDONTWRITEBYTECODE=1
  export PATH="$venv/bin:$prefix/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin"
  printf '%s  %s\n' \
    2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4 "$prefix/bin/yosys" \
    b6f773cf04587df9ccf7862e551463ed552e21885a844810f69f663b4f8b14b8 "$prefix/bin/yosys-abc" \
    7ae2a7eb64ff9e0cd0fd18640e79c6e1de50b5c78343284eb23f9adec433b229 "$prefix/bin/yosys-witness" \
    b958c8c8ce668e233ded55035c4a1b6e9f004ae0aca154db9d334eeac5fa6547 "$prefix/bin/sby" \
    9ef7463c91ae7045fe1a1f93e9a9a57c37bde96b9501ed962e4acad5a923011a "$icarus/iverilog" \
    b5887b691e5ddacedeb05719e07803b853a8ed98328f540f066179021ec20e6d "$icarus/vvp" \
    | /usr/bin/shasum -a 256 -c -
  "$venv/bin/python3" -I -B -c 'import importlib.metadata as m; assert m.version("click") == "8.1.8"'
  check_remaining() {
    remaining="$(ps -axo pid,ppid,pgid,comm,args | /usr/bin/awk -v root="$root" '$4 !~ /(^|\/)(awk|ps)$/ && ($4 ~ /(^|\/)(yosys|yosys-abc|sby|yosys-witness|iverilog|ivl|ivlpp|vvp|gtimeout)$/ || (index($0, root) && $0 ~ /\/(sby|yosys-witness|yosys-abc|yosys)( |$)/)) {print}')"
    if [ -n "$remaining" ]; then
      printf 'Remaining matching processes; stop and inspect:\n%s\n' "$remaining"
      return 1
    fi
  }
  check_remaining
  probe="$(mktemp -d "${TMPDIR:-/tmp}/rtlcf-s0-final.XXXXXX")"
  cd "$probe"
  printf 'Probe files retained at %s\n' "$probe"
  run_stage() {
    label="$1"
    shift
    printf '\n== %s ==\n' "$label"
    if "$limiter" --kill-after=2s 28s /usr/bin/time -l "$@" > "$label.out" 2> "$label.time"; then
      grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' "$label.time"
    else
      rc=$?
      tail -n 50 "$label.out" "$label.time"
      return "$rc"
    fi
    check_remaining
  }
  printf '\n== T1 easy mismatch, separate preparation ==\n'
  mkdir t1
  (
    cd t1
    printf '%s\n' 'module dut(input [3:0] a, output y); assign y=a[0]; endmodule' > ref.sv
    printf '%s\n' 'module dut(input [3:0] a, output y); assign y=~a[0]; endmodule' > cand.sv
    run_stage prepare-ref "$prefix/bin/yosys" -p 'read_verilog -sv ref.sv; hierarchy -check -top dut; proc; flatten; opt_clean; write_rtlil ref.il'
    run_stage prepare-cand "$prefix/bin/yosys" -p 'read_verilog -sv cand.sv; hierarchy -check -top dut; proc; flatten; opt_clean; write_rtlil cand.il'
    run_stage easy-search "$prefix/bin/yosys" -p 'read_rtlil ref.il; rename dut gold; read_rtlil cand.il; rename dut gate; miter -equiv -make_outputs -flatten gold gate compare; hierarchy -check -top compare; opt_clean; sat -timeout 25 -set trigger 1 -show in_a -show gold_y -show gate_y -show trigger -dump_json easy.json'
    grep -qF 'SAT solving finished - model found:' easy-search.out
    cat easy.json
    /usr/bin/shasum -a 256 ref.sv cand.sv ref.il cand.il easy.json
  )

  printf '\n== T5 ascending/descending signed range and mapping ==\n'
  mkdir t5
  (
    cd t5
    printf '%s\n' 'module dut(input signed [0:3] a, output [1:0] y); assign y={a[3],a[2]}; endmodule' > ascending.sv
    printf '%s\n' 'module dut(input signed [3:0] a, output [1:0] y); assign y={a[0],a[1]}; endmodule' > descending.sv
    for variant in ascending descending; do
      run_stage "$variant-prepare" "$prefix/bin/yosys" -p "read_verilog -sv $variant.sv; hierarchy -check -top dut; proc; flatten; opt_clean; write_rtlil $variant.il"
      run_stage "$variant-load" "$prefix/bin/yosys" -p "read_rtlil $variant.il; dump dut; sat -set a 4'b1001 -show a -show y; sat -set a 4'b0010 -show a -show y"
      cat "$variant.il"
      grep -A 7 'SAT solving finished - model found:' "$variant-load.out"
    done
    /usr/bin/shasum -a 256 ascending.sv descending.sv ascending.il descending.il
  )

  printf '\n== T6 hidden-X observation (not eligible) ==\n'
  mkdir t6
  (
    cd t6
    cat > hidden.sv <<'EOF'
module dut(input a, output reg y);
  reg q;
  always @* begin
    if (!a) y=0;
    else if(q) y=1;
    else if(!q) y=1;
    else y=0;
  end
endmodule
module trusted_tb;
  reg a; wire y;
  dut u(a,y);
  initial begin
    a=0; #2; a=1; #2;
    $display("a=%b hidden_q=%b y=%b",a,u.q,y);
    $display("DONE");
  end
endmodule
EOF
    run_stage compile "$icarus/iverilog" -g2012 -s trusted_tb -o sim.vvp hidden.sv
    run_stage simulate "$icarus/vvp" sim.vvp
    cat simulate.out
    printf '%s\n' 'a=1 hidden_q=x y=0' DONE > expected.txt
    cmp expected.txt simulate.out
    /usr/bin/shasum -a 256 hidden.sv
  )

  printf '\n== T7 same-edge race, both declaration orders (unsupported) ==\n'
  mkdir t7
  (
    cd t7
    for variant in writer-first reader-first; do
      printf '%s\n' 'module dut(input clk,d, output reg y); reg q=0;' > "$variant.sv"
      if [ "$variant" = writer-first ]; then
        printf '%s\n' 'always @(posedge clk) q=d;' 'always @(posedge clk) y=q;' >> "$variant.sv"
      else
        printf '%s\n' 'always @(posedge clk) y=q;' 'always @(posedge clk) q=d;' >> "$variant.sv"
      fi
      printf '%s\n' 'endmodule' >> "$variant.sv"
    done
    cat > trusted_tb.sv <<'EOF'
module trusted_tb;
  reg clk,d; wire y;
  dut u(clk,d,y);
  initial begin
    clk=0; d=1; #2; clk=1; #2;
    $display("d=%b q=%b y=%b",d,u.q,y);
    $display("DONE");
  end
endmodule
EOF
    for variant in writer-first reader-first; do
      run_stage "$variant-compile" "$icarus/iverilog" -g2012 -s trusted_tb -o "$variant.vvp" "$variant.sv" trusted_tb.sv
      run_stage "$variant-simulate" "$icarus/vvp" "$variant.vvp"
      cat "$variant-simulate.out"
      grep -qx DONE "$variant-simulate.out"
    done
    /usr/bin/shasum -a 256 writer-first.sv reader-first.sv trusted_tb.sv
  )

  printf '\n== T8 same-name original contexts, separate include directories ==\n'
  mkdir -p t8/reference/inc t8/candidate/inc
  (
    cd t8
    for side in reference candidate; do
      printf '%s\n' '`include "defs.vh"' 'module dut(input [3:0] a, output y); assign y=(&a) & `VAL; endmodule' > "$side/dut.sv"
    done
    printf '%s\n' "\`define VAL 1'b1" > reference/inc/defs.vh
    printf '%s\n' "\`define VAL 1'b0" > candidate/inc/defs.vh
    cat > trusted_tb.sv <<'EOF'
module trusted_tb;
  reg [3:0] a; wire y;
  dut u(a,y);
  initial begin
    a=15; #2; $display("a=%b y=%b",a,y);
    $display("DONE");
  end
endmodule
EOF
    for side in reference candidate; do
      (
        cd "$side"
        run_stage compile "$icarus/iverilog" -g2012 -I inc -s trusted_tb -o sim.vvp dut.sv ../trusted_tb.sv
        run_stage simulate "$icarus/vvp" sim.vvp
        cat simulate.out
        if [ "$side" = reference ]; then expected=1; else expected=0; fi
        printf '%s\n' "a=1111 y=$expected" DONE > expected.txt
        cmp expected.txt simulate.out
      )
    done
    /usr/bin/shasum -a 256 reference/dut.sv candidate/dut.sv reference/inc/defs.vh candidate/inc/defs.vh trusted_tb.sv
  )

  printf '\n== T2 direct differential simulation baseline, four whole-invocation budgets ==\n'
  mkdir -p t2/reference t2/candidate
  (
    cd t2
    printf '%s\n' 'module dut(input [3:0] a, output y); assign y=&a; endmodule' > reference/dut.sv
    printf '%s\n' "module dut(input [3:0] a, output y); assign y=1'b0; endmodule" > candidate/dut.sv
    cat > trusted_tb.sv <<'EOF'
module trusted_tb;
  reg [3:0] a; wire y;
  dut u(a,y);
  initial begin
    a=0; #2; $display("a=%0d y=%b",a,y);
    a=1; #2; $display("a=%0d y=%b",a,y);
    a=7; #2; $display("a=%0d y=%b",a,y);
    a=14; #2; $display("a=%0d y=%b",a,y);
    $display("DONE");
  end
endmodule
EOF
    printf '%s\n' 'a=0 y=0' 'a=1 y=0' 'a=7 y=0' 'a=14 y=0' DONE > expected.txt
    for budget in 0.25 1 5 30; do
      mkdir "budget-$budget"
      (
        cd "budget-$budget"
        rc=0
        "$limiter" --kill-after=2s "${budget}s" /usr/bin/time -l /bin/sh -c '
          set -e
          for side in reference candidate; do
            "$1" -g2012 -s trusted_tb -o "$side.vvp" "../$side/dut.sv" ../trusted_tb.sv
            "$2" "$side.vvp" > "$side.out"
            cmp ../expected.txt "$side.out"
          done
          cmp reference.out candidate.out
        ' probe "$icarus/iverilog" "$icarus/vvp" > baseline.out 2> baseline.time || rc=$?
        printf 'Budget %ss: external status %s\n' "$budget" "$rc"
        grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' baseline.time || true
        if [ "$rc" -eq 0 ]; then cat reference.out candidate.out; elif [ "$rc" -ne 124 ]; then cat baseline.out baseline.time; exit "$rc"; fi
        check_remaining
      )
    done
    /usr/bin/shasum -a 256 reference/dut.sv candidate/dut.sv trusted_tb.sv
  )

  printf '\n== Native Go prerequisite and exact module-graph metadata ==\n'
  go_dir="$root/go1.27.5"
  export PATH="$go_dir/bin:$root/bin:/opt/homebrew/opt/bison/bin:/opt/homebrew/opt/flex/bin:$PATH"
  export GOTOOLCHAIN=local GOENV=off GOWORK=off GOFLAGS=
  export GOPATH="$root/gopath" GOCACHE="$root/gocache" GOMODCACHE="$root/gopath/pkg/mod" GOBIN="$root/bin"
  export GOMAXPROCS=2 CGO_ENABLED=1 GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
  unset GOPRIVATE GONOPROXY GONOSUMDB GOOS GOARCH CC CXX CGO_CFLAGS CGO_CPPFLAGS CGO_CXXFLAGS CGO_LDFLAGS
  "$go_dir/bin/go" version
  "$go_dir/bin/go" env GOOS GOARCH CGO_ENABLED CC CXX GOTOOLCHAIN
  "$root/bin/task" --version
  test "$("$go_dir/bin/go" env GOOS)" = darwin
  test "$("$go_dir/bin/go" env GOARCH)" = arm64
  test "$("$go_dir/bin/go" env CGO_ENABLED)" = 1
  printf '%s\n' '#include <stdint.h>' '#include <pthread.h>' 'int main(void) { return 0; }' | /usr/bin/clang -x c -fsyntax-only -
  mkdir go-metadata
  (
    cd go-metadata
    cat > go.mod <<'EOF'
module example.invalid/rtlcf-s0-metadata

go 1.27.5

require (
    github.com/mattn/go-sqlite3 v1.14.32
    github.com/santhosh-tekuri/jsonschema/v6 v6.0.2
    github.com/gowebpki/jcs v1.0.1
)
EOF
    run_stage download "$go_dir/bin/go" mod download all
    run_stage graph "$go_dir/bin/go" list -m -f '{{.Path}} {{.Version}} {{.GoVersion}}' all
    cat graph.out go.mod go.sum
  )
  printf '\n== Optional experiment availability, no install ==\n'
  rc=0
  "$limiter" --kill-after=2s 5s "$prefix/bin/yosys-abc" -c '&sim4 -h' > abc-sim4.out 2>&1 || rc=$?
  printf 'Optional ABC &sim4 help status %s\n' "$rc"
  cat abc-sim4.out
  if command -v eqy; then printf 'EQY discovered; not run or assumed pinned.\n'; else printf 'EQY comparator absent; no comparative LEC claim.\n'; fi
  check_remaining
  printf '\n== Final disk and probe size ==\n'
  df -h /System/Volumes/Data
  du -sk .
  printf 'Probe files retained at %s\n' "$probe"
)
```

### Actual Step L observation and S0 closeout (2026-12-31)

All six executable hashes and private Click version passed. T1 raw SAT easy mismatch input 0000 (gold 0, gate 1); T5 signed range metadata read-back preserved width, ascending `upto` and both expected bit outputs (1001 -> 10, 0010 -> 01). T6 a=1 hidden_q=x y=0, T7 source-declaration-order change yielded y=0 versus y=1, both ineligible; T8 separate same-name include contexts y=1 versus 0 at a=1111 matched expected. T2 direct simulation baseline including both original compile/run stages completed under all four pre-bound caps 0.25/1/5/30 s at 0.03 s reported elapsed each, both agreeing on 0/1/7/14 and missing the known a=15 mismatch. Go1.27.5 darwin/arm64, cgo enabled, clang/clang++, Task 3.45.5, C syntax check and all exact pinned module graph downloads/listing succeeded. Optional ABC `&sim4 -h` status 0 but unknown-command diagnostic, EQY absent, no comparative LEC claim. Post-command snapshots completed without matches; 59 GiB free and 340 KiB disposable probe at end. Detailed hashes/measurements, source/license checks, graph checksum snapshot and all exit dispositions are in [S0 receipt](../benchmarks/results/s0-2026-12-31-neo/README.md); [version lock](../tools/versions.lock) records observed native pins/limits. No S1 code or runtime tests yet.

### Source checks completed before host access

The release identities below are the accepted D0 pins, not the newest package-manager versions. On 2026-12-31 the official [Go downloads table](https://go.dev/dl/) listed go1.27.5 as the stable featured version; its Darwin ARM64 archive is `go1.27.5.darwin-arm64.tar.gz`, SHA-256 `fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0`. Recheck availability/security and the published exact checksum before fetching. An isolated user-local archive install avoids overwriting an existing Go installation or requiring sudo. Record actual checksum, executable architecture and effective version; a checksum copied from the release page is not a download verification.

| Item | Reviewed source identity / build constraint | S0 disposition |
| --- | --- | --- |
| Yosys v0.59.1 and ABC | [Yosys exact README](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/README.md), [Makefile](https://github.com/YosysHQ/yosys/blob/26b51148a80ea546481cf4f0516be97e4ba251cc/Makefile); reviewed patch-release amendment in Step E supersedes v0.59; ABC gitlink 1c5ed1ce378cc04beac30bb31abc4c37c8467042. Requires C++17, GNU parser/build tools; Darwin Makefile detects Homebrew/MacPorts. Supports separate build directory with clean source. | Use a private prefix and serial build (`-j1`), exact checkout + submodule, separate output directory. Prefer verified existing matching binary/source provenance when available. Check actual linked dependencies, gitlink and selected `yosys-abc`/witness utilities; don't substitute floating ABC. |
| Icarus v13_0 | [Exact README](https://github.com/steveicarus/iverilog/blob/dfeee909ed9f20b4870dd93423156c0170c0e1ff/README.md) describes autoconf for git checkout, Bison/Flex/gperf and `configure --prefix`; specifically warns about old macOS Bison. | Original source-build approach superseded on the Mac by the exact upstream-backport bottle reviewed in Step C. Do not create a local patch. |
| SBY v0.59 | [Exact Makefile](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/Makefile) installs Python files and launcher under PREFIX. [Engine source](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/sbysrc/sby_engine_abc.py) invokes selected ABC and writes an AIGER witness. | Use same private Yosys prefix, actual Python and SBY dependencies recorded. Verify no unexpected external ABC. |
| Go, Task and selected libraries | go1.27.5, Task v3.45.5 and exact reviewed [package pins](architecture.md#f-tool-pins-and-developerci-choices). | Verify compiler/cgo, Task's Go module identity, dependency closure and checksums; no Go project build before S1. |
| EQY v0.59 | [Exact source](https://github.com/YosysHQ/eqy/tree/91b2178dc5b141aba3794d1d088740f9d1a48a54) only for bounded conventional comparison. | Defer to S4 comparative preparation; separately qualify compatible plugin-enabled Yosys and EQY, or explicitly report unavailable. No production EQY dependency and no change to the selected baseline. |

Installation ordering after the inventory: reconcile Apple developer tools and ARM64 package-manager prerequisites; verify existing exact versions before installing missing support. Use only needed build prerequisites, one install/build at a time; no global upgrades or automated shell-profile changes. Clone/check out the exact reviewed commits and verify gitlinks. Step F binds the exact GNU Make binary, native compiler/linked library configuration, separate build/prefix and serial compilation/install to the observed inventory, without invoking a clean/configuration target on imported source. For the Mac, Step C supersedes the proposed Icarus source build; SBY's upstream make install uses the private Yosys prefix. If a tool cannot build without changes to pinned tracked source, stop and select/review a supported alternative rather than patch it. No simultaneous heavy build, no runtime performance measures during builds. This is source-derived ordering, not a command block to run unreviewed.

### Important SBY witness-export finding

The pinned [option reference](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/docs/source/reference.rst), [ABC engine](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/sbysrc/sby_engine_abc.py#L130-L152) and [AIGER conversion](https://github.com/YosysHQ/sby/blob/11fd202f4cb09dad1d83840d0da584abbd3d7324/sbysrc/sby_engine_aiger.py#L162-L200) establish a consequential configuration detail. With ordinary default VCD output, ABC's failed property can trigger SMT-based trace conversion (default solver Yices). Installing ABC alone would not establish the earlier illustrative SBY configuration's full export path. With `vcd_sim on` and no appended steps, the code instead invokes the AIGER-to-Yosys-witness converter and uses Yosys simulation for VCD. Test this intended witness-first profile before adding a solver; it is an upstream feasibility probe, not a change to the approved product semantics or a proven equivalent export. Never turn a missing witness/trace into a rejection.

For historical H3/EV-08 context, the inspected T2 miter and explicit initial candidate configuration below were executed in Step J and rejected by ABC bmc3 as unsupported combinational networks. Use direct bounded SAT for T2 instead; no need to rerun this failed combination:

```systemverilog
module miter(input [3:0] a, output mismatch);
  assign mismatch = (&a) ^ 1'b0;
  always @* assert (!mismatch);
endmodule
```

```ini
[options]
mode bmc
depth 1
timeout 25
append 0
vcd on
vcd_sim on
aigsmt none

[engines]
abc bmc3

[script]
read_verilog -formal miter.sv
prep -top miter

[files]
miter.sv
```

Use one private run directory, explicit qualified executable paths, record SBY actual commands, status, `trace.aiw`, `design_aiger.ywa`, converted `trace.yw` and available VCD. Confirm primary a=1111 independently in separate original Icarus simulations. If export lacks full primary inputs or depends on unqualified state/SMT reconstruction, record blocker, consider ordinary bounded Yosys SAT with `-dump_json` (source advertises it) and review dependent design if the selected path changes. EQY and optional ABC `&sim4` are not required to pass the selected search path; their unavailable comparator/experiment scope remains explicit.

### Native probes staged after prerequisites

The existing [H1–H7 and T1–T8](d0-evidence.md#bounded-s0-probes-not-executed-hypotheses-for-receiving-slices) own the independent oracles, applicability, and short-budget comparison criteria. Before invoking a tool, bind exact inspected fixture files and commands in a disposable local directory. Record actual hashes and original file contents, invocation path, status including timeout, elapsed time, RSS units and observed descendants/cleanup. Use one direct probe at a time; target 30s maximum, 1 GiB observed per group, 256 MiB disposable disk, one engine thread where supported. Require a working external timeout (for example qualified GNU `gtimeout --kill-after=2s 30s` plus actual cleanup observation, not SBY timeout alone); `/usr/bin/time -l` measures one command, not a proven whole-tree peak. Check elapsed exit and clean-up separately. If descendants, pressure, disk, or limits cannot be accounted for, stop; do not proceed on the assumption a timed-out parent implies safe cleanup. Enforce separately bound 0.25/1/5/30s comparator trials, without hiding overhead or extrapolating 30s results. No automated project harness in S0.

| Order | Observed fact sought / independent expected result |
| --- | --- |
| 1 | H1/H7 native toolchain and support libraries; record native architectures, exact hashes, Go/compiler/cgo settings, SBY/ABC/witness paths, source/ABI/configuration and pinned dependency closure. |
| 2 | H2 T2 original reference is `module dut(input [3:0] a, output y); assign y=&a; endmodule`. Prepare with the approved hierarchy/proc/flatten/opt_clean recipe and read back RTLIL. Fresh and loaded evaluation yields y=1 at 15, y=0 at 14; check T5 bit/range/sign separately. |
| 3 | H3 T2 direct SAT with composed miter, actual a=15; combinational SBY/ABC bmc3 unsupported. T3 identical control observed no model (not proof). T4 sequential raw trace binds to actual independently observed reset/data prefix; easy T1 and further mapping checks staged in Step L. |
| 4 | H4 isolated original Icarus compile/run: same-named `dut` modules in separate roots with trusted identical observer, separate macro/include paths. T2 testbench 0/1/7/14 misses; a=15 actually distinguishes. T8 context differences, T6 hidden X and T7 race demonstrate scope/refusal reasons, not supported counterexamples. |
| 5 | H5 time actual direct stages, comparison and baseline under matched budgets on the fixed varied set; record raw versus independently replayed witness, time/memory unknowns, absent comparators and missing future Go/IPC/store costs. H6 optional independent compiled-reference reuse only if justified; otherwise fresh compile. |
| 6 | Decide FP-04 continue/review/stop from observed support and cost reserve, record exact verified pins in `tools/versions.lock` and sanitized bounded receipts under `benchmarks/results/<run-id>/`. Do not write a lock file with intended-only/unverified effective versions or claim all 8 GB/two-worker tests ran. |

Steps A–L are now recorded in the S0 evidence and closeout above. Mode-specific bounded candidates remain direct Yosys SAT for combinational search and SBY/ABC bmc3 for sequential search. No project CLI, generic witness mapping or full native resource/semantic qualification yet. No change to the approved 61 requirements, 99 named test designs or S0–S6 acceptance checks.

## Step M: separate ABC sim4 preimplementation qualification (planned)

**Historical planning outline; not a Terminal command block.** The independent Linux rehearsal is now recorded, and the physical Neo M1/M2 scope has now passed; the ordered outline is preserved. The original S0 acceptance and its A–L results remain valid at their scope. The source-reviewed candidate and native pass/stop criteria are in the [plan supplement](plan.md#s0-supplement-preimplementation-sim4-qualification) and [toolchain](toolchain.md#preimplementation-sim4-source-investigation). When authorized, prepare a fresh-Terminal self-contained reviewed command block per bounded stage, without relying on live shell variables or ambiguous copied output. No project harness or implementation. Stop at the receipt for review.

- Stage exact standalone Berkeley ABC commit `f53b0162cdf382f6e504949431fb3a4b3503427e` as a new source directory (e.g. `$root/src/abc-f53b0162`), separate build directory and private executable under `$root/eda/abc-f53b0162/bin/abc`. Choose/review exact compiler and Make options after checking the pinned build recipe; never repoint `yosys-abc`, modify source, alter the SBY prefix, add experimental binary to the global PATH or change global settings. Record baseline hashes against the observed lock before and after, check clean exact source and matching native architecture, version/linkage/build provenance, and rerun baseline tiny T2/T4 controls.
- Review a serial build (one job) with explicit bounded external timeout, disk headroom/pressure checks, process cleanup and stop on repeated fault/unsupported source. Separate build/setup from per-job costs; no simultaneous heavy work. Use exact selected paths, current host inventory and practical limits, no blind retry.
- Verify actual help (not merely rc=0), native search status and exported artifact. Use reviewed inspected fixtures from T1/T2/T4 as applicable plus a small rare legal sequential mismatch with independent expected observations and bounded matching/unsupported controls. Predeclare exact parameters, seed/budget, AIG legality and mapping and expected result classes. Use direct Yosys AIGER export/map and standalone ABC only where compatible, independent witness conversion/readback and separate original Icarus replays. Include complete legal reset/data prefix and known output observations, no forced initial state. Unsupported assertions/constraints cannot be deleted to make the profile succeed. No stale artifacts (fresh private directory per invocation); record actual trace presence, status, wall/RSS, memory pressure/descendant snapshots and external cutoff; no proof or whole-process-tree guarantee from snapshots.
- Record measured setup/stage costs, controls and original replay and review the thin boundaries, exact witnessed scope and limitations; no claim about held-out yield/relative speed or actual two-worker fit. Report PASS or explicit blocker before S1; no automatic implementation or backend activation. Keep new observed tool facts separate in the lock from the preserved baseline. EQY remains uninstalled in this stage; prepare it only for S4 comparative evaluation.

### Step M1: bounded native standalone ABC build (prepared, not executed)

**HISTORICAL: M1 executed successfully, do not rerun.** This fresh-Terminal block checks the existing exact baseline, builds only a new standalone binary, and stops for review. Allow up to 45 minutes for the serial build; stop with Control-C if Activity Monitor reports sustained yellow/red memory pressure, the machine becomes unresponsive, or free space approaches 5 GiB. No other heavy builds. The build timeout is a wall bound, not a memory sandbox. If the block stops, retain the logs and report; do not blindly retry or delete existing files.

```bash
/bin/bash <<'RTLCF_M1'
set -euo pipefail
umask 077
root="$HOME/.local/rtl-counterexample-filter"
base="$root/eda/yosys-0.59.1/bin"
ivl=/opt/homebrew/opt/icarus-verilog/bin
src="$root/src/abc-f53b0162"
build="$root/build/abc-f53b0162"
dest="$root/eda/abc-f53b0162/bin"
commit=f53b0162cdf382f6e504949431fb3a4b3503427e
make=/opt/homebrew/bin/gmake
timeout=/opt/homebrew/bin/gtimeout
export PATH=/usr/bin:/bin:/usr/sbin:/sbin:/opt/homebrew/bin
export LC_ALL=C
unset MAKEFLAGS MFLAGS
test "$(uname -m)" = arm64
test "$(sysctl -n hw.memsize)" = 8589934592
test -x "$make"
test -x "$timeout"
"$make" --version | sed -n '1p'
/usr/bin/clang --version | sed -n '1p'
check_source() {
  test "$(git -C "$1" rev-parse HEAD)" = "$2"
  test -z "$(git -C "$1" status --porcelain --untracked-files=all --ignored=matching)"
}
check_baseline() {
  printf '%s  %s\n' \
    2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4 "$base/yosys" \
    b6f773cf04587df9ccf7862e551463ed552e21885a844810f69f663b4f8b14b8 "$base/yosys-abc" \
    7ae2a7eb64ff9e0cd0fd18640e79c6e1de50b5c78343284eb23f9adec433b229 "$base/yosys-witness" \
    b958c8c8ce668e233ded55035c4a1b6e9f004ae0aca154db9d334eeac5fa6547 "$base/sby" \
    9ef7463c91ae7045fe1a1f93e9a9a57c37bde96b9501ed962e4acad5a923011a "$ivl/iverilog" \
    b5887b691e5ddacedeb05719e07803b853a8ed98328f540f066179021ec20e6d "$ivl/vvp" |
    /usr/bin/shasum -a 256 -c -
  check_source "$root/src/yosys-0.59.1" 26b51148a80ea546481cf4f0516be97e4ba251cc
  check_source "$root/src/yosys-0.59.1/abc" 1c5ed1ce378cc04beac30bb31abc4c37c8467042
  check_source "$root/src/yosys-0.59.1/libs/cxxopts" 4bf61f08697b110d9e3991864650a405b3dd515d
  check_source "$root/src/sby-0.59" 11fd202f4cb09dad1d83840d0da584abbd3d7324
}
check_space() {
  df -Pk "$root"
  test "$(df -Pk "$root" | awk 'NR==2 {print $4}')" -ge 5242880
}
printf '\n== Baseline before experiment ==\n'
check_baseline
check_space
/usr/bin/memory_pressure -Q
for p in "$src" "$build" "$dest"; do
  test ! -e "$p" && test ! -L "$p" || { echo "Existing candidate path; stop: $p"; exit 1; }
done
mkdir -p "$src" "$build"
git -C "$src" init -q
git -C "$src" remote add origin https://github.com/berkeley-abc/abc.git
"$timeout" --kill-after=5s 180s git -C "$src" fetch --depth 1 origin "$commit"
git -C "$src" checkout --detach FETCH_HEAD
check_source "$src" "$commit"
printf '\n== Standalone build (serial, log in build directory) ==\n'
printf '%s\n' "$build"
cd "$build"
if /usr/bin/time -l "$timeout" --kill-after=15s 2700s "$make" -f "$src/Makefile" \
  ABCSRC="$src" -j1 CC=/usr/bin/clang CXX=/usr/bin/clang++ \
  ABC_USE_STDINT_H=1 ABC_USE_NO_READLINE=1 ABC_USE_SLANG=0 \
  ABC_MAKE_NO_DEPS=1 OPTFLAGS=-O1 abc >build.log 2>build.time; then
  status=0
else
  status=$?
fi
tail -12 build.log
tail -40 build.time
printf '\n== Baseline after build ==\n'
check_baseline
check_source "$src" "$commit"
check_space
/usr/bin/memory_pressure -Q
printf '\n== Matching process snapshot (inspect before installing) ==\n'
remaining=$(ps -axo pid,ppid,rss,command | grep -F "$src" | grep -v '[g]rep -F' || :)
printf '%s\n' "$remaining"
test -z "$remaining" || { echo "Unresolved process snapshot; stop."; exit 1; }
test "$status" -eq 0 || { echo "Build did not finish successfully (status $status); stop."; exit 1; }
test -x abc
file abc
file abc | grep -q 'Mach-O.*arm64'
mkdir -p "$dest"
cp abc "$dest/abc"
/usr/bin/shasum -a 256 abc "$dest/abc"
otool -L "$dest/abc"
"$timeout" --kill-after=1s 5s "$dest/abc" -c 'version'
set +e
"$timeout" --kill-after=1s 5s "$dest/abc" -c '&sim4 -h' >sim4-help.log 2>&1
help_status=$?
set -e
cat sim4-help.log
printf 'Help status: %s\n' "$help_status"
grep -q -- '-B' sim4-help.log
grep -q -- '-M' sim4-help.log
grep -q -- '-R' sim4-help.log
if grep -qi 'unknown command' sim4-help.log; then
  echo "Unexpected command absence; stop."
  exit 1
fi
test "$help_status" -le 1
check_baseline
du -sh "$src" "$build" "$dest"
echo 'M1 build and help completed; stop and report the entire receipt, not native qualification.'
RTLCF_M1
```


**Actual M1 receipt (2026-12-31 Pacific): PASS, native standalone build and actual help only.** The operator reported successful serial build from clean exact upstream commit `f53b0162cdf382f6e504949431fb3a4b3503427e` with GNU Make 4.4.1 and Apple clang 21.0.0 (clang-2100.1.1.101), `OPTFLAGS=-O1` and the reviewed build options above. Standalone Mach-O arm64 ABC 1.01 (compiled Dec 31 2026 22:39:00); SHA-256 `305db6376ed5bd8d43c3540dd0c3ccf59b7bf1be3e91d66975cb73f29ffa7163` for both built and installed copies. Linkage: libSystem.B 1356.0.0 and libc++.1 2100.43.0. No global PATH or baseline change. All six original executable checksums matched before build, after build and after help; exact clean sources checked, no matching build processes in pre-install snapshot. Upstream compiler emitted unused-variable warnings, not source edits or build errors.

| Observation | Actual M1 result |
| --- | --- |
| Serial build elapsed / user / system | 295.95 / 259.26 / 27.48 seconds |
| Maximum reported direct RSS | 971,685,888 bytes (~927 MiB); no reported swaps |
| System-wide memory free percentage, snapshots | 55% before; 49% after |
| Available disk, KiB | 62,324,152 before; 62,171,804 after |
| Source / build / installed executable directory | 76 / 97 / 36 MiB, displayed rounded |
| Actual standalone `&sim4 -h` | rc=0; rarity simulation with bounded search from reachable states; returns SAT with replayed trace or undecided |

Native help exposes `-T 60 -F 128 -W 64 -B 16 -C 1000 -M 512 -N 1 -R 0` defaults, CaDiCaL by default, gate/rare-state/relation targets and symbolic input pattern reuse enabled, progress and suppression toggles. This is actual feature availability, not actual witness export, legal original replay, or resource qualification for two workers. No comparative EQY, project code, or production adapter selection.

### Step M2: native search, export, replay and baseline controls

**HISTORICAL: M2 executed successfully; do not rerun now.** [Actual native receipt](../benchmarks/results/s0-sim4-2026-12-31-neo/README.md). For an explicitly authorized repeat, **copy only the entire single Bash block below (from `/bin/bash` through the final `RTLCF_M2` line).** It works in a fresh Terminal, uses the exact observed standalone binary plus preserved baseline, and creates fresh small temporary directories. No installation, source edits, or persistent configuration changes. Each search/preparation/replay command is individually externally bounded (normally 5+2s, baseline SBY 28+2s); run serially. Allow a few minutes if necessary. If the block stops, return the output and do not blind-retry. Stop with Control-C on sustained yellow/red memory pressure or unresponsiveness. Direct RSS and process snapshots are not aggregate hard containment. The inline Python is a disposable fixture-specific cross-check of named raw bits, input-map completeness, zero initial AIG state and converter display, not part of the user-facing Go product.

The original expected pure easy mismatch is a=1111; matching and fixed easy/rare misses must not report a mismatch. Rare legal prefix: reset/d=0, then d=a73, then d=5c9 with reset low (reference q=1, candidate q=0 after the third edge); a fourth raw frame observes the mismatch, with no extra replay edge. Both combined seeds and ordinary bmc3 are predeclared expected hits for this tiny trial; rare pure may be a hit or undecided. The checked actual AIG constraint must be explicitly refused, not stripped. Actual witnesses are replayed in separate original-source contexts and checked against predeclared output observations. Finally smoke the prior baseline T2 direct SAT/matching control and T4 real sequential SBY/ABC witness/export and fixed independent original replay. These are deliberately tiny capability checks, not matched end-to-end comparative performance or proof. At preparation M2 was NOT_RUN; actual native execution has now passed (see receipt). The portable subset of this block (fixture preparation, all seven search trials, strict trace checks, original replay and T2 SAT) was rerun successfully with the independent Linux rehearsal binaries, not native ones; M2's complete Bash syntax checked, Mac-specific identity/process/timing gates and historical T4 probe were then awaiting physical execution; actual operator receipt now records completion.

```bash
/bin/bash <<'RTLCF_M2'
set -euo pipefail
umask 077
root="$HOME/.local/rtl-counterexample-filter"
prefix="$root/eda/yosys-0.59.1"
base="$prefix/bin"
venv="$root/venvs/sby-0.59"
abc="$root/eda/abc-f53b0162/bin/abc"
ivl=/opt/homebrew/opt/icarus-verilog/bin
limiter=/opt/homebrew/bin/gtimeout
unset PYTHONPATH PYTHONHOME VIRTUAL_ENV
export PYTHONNOUSERSITE=1 PYTHONDONTWRITEBYTECODE=1 LC_ALL=C
export PATH="$venv/bin:$base:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin"
test "$(uname -m)" = arm64
test "$(sysctl -n hw.memsize)" = 8589934592
test -x "$limiter"
"$venv/bin/python3" -I -B -c 'import importlib.metadata as m; assert m.version("click") == "8.1.8"'
check_source() {
  test "$(git -C "$1" rev-parse HEAD)" = "$2"
  test -z "$(git -C "$1" status --porcelain --untracked-files=all --ignored=matching)"
}
check_baseline() {
  printf '%s  %s\n' \
    2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4 "$base/yosys" \
    b6f773cf04587df9ccf7862e551463ed552e21885a844810f69f663b4f8b14b8 "$base/yosys-abc" \
    7ae2a7eb64ff9e0cd0fd18640e79c6e1de50b5c78343284eb23f9adec433b229 "$base/yosys-witness" \
    b958c8c8ce668e233ded55035c4a1b6e9f004ae0aca154db9d334eeac5fa6547 "$base/sby" \
    9ef7463c91ae7045fe1a1f93e9a9a57c37bde96b9501ed962e4acad5a923011a "$ivl/iverilog" \
    b5887b691e5ddacedeb05719e07803b853a8ed98328f540f066179021ec20e6d "$ivl/vvp" |
    /usr/bin/shasum -a 256 -c -
  check_source "$root/src/yosys-0.59.1" 26b51148a80ea546481cf4f0516be97e4ba251cc
  check_source "$root/src/yosys-0.59.1/abc" 1c5ed1ce378cc04beac30bb31abc4c37c8467042
  check_source "$root/src/yosys-0.59.1/libs/cxxopts" 4bf61f08697b110d9e3991864650a405b3dd515d
  check_source "$root/src/sby-0.59" 11fd202f4cb09dad1d83840d0da584abbd3d7324
}
check_space() {
  df -Pk "$root"
  test "$(df -Pk "$root" | awk 'NR==2 {print $4}')" -ge 5242880
}
check_identity() {
  check_baseline
  check_source "$root/src/abc-f53b0162" f53b0162cdf382f6e504949431fb3a4b3503427e
  printf '%s  %s\n' 305db6376ed5bd8d43c3540dd0c3ccf59b7bf1be3e91d66975cb73f29ffa7163 "$abc" |
    /usr/bin/shasum -a 256 -c -
}
check_remaining() {
  local remaining
  remaining="$(ps -axo pid,ppid,pgid,comm,args | awk -v root="$root" '$4 !~ /(^|\/)(awk|ps)$/ && ($4 ~ /(^|\/)(abc|yosys|yosys-abc|sby|yosys-witness|iverilog|ivl|ivlpp|vvp|gtimeout)$/ || (index($0,root) && $0 ~ /\/(sby|yosys-witness|yosys-abc|yosys|abc)( |$)/)) {print}')"
  test -z "$remaining" || { printf 'Remaining matching processes; stop:\n%s\n' "$remaining"; return 1; }
}
check_identity
check_space
/usr/bin/memory_pressure -Q
check_remaining
probe="$(mktemp -d "${TMPDIR:-/tmp}/rtlcf-m2.XXXXXX")"
cd "$probe"
printf 'Probe files retained at %s\n' "$probe"
run_stage() {
  local label="$1" bound="$2" expected="$3" rc=0
  shift 3
  printf '\n== %s ==\n' "$label"
  "$limiter" --kill-after=2s "$bound" /usr/bin/time -l "$@" >"$label.out" 2>"$label.time" || rc=$?
  printf 'External exit status: %s\n' "$rc"
  grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' "$label.time" || :
  case ",$expected," in
    *,"$rc",*) ;;
    *) tail -40 "$label.out" "$label.time"; return 1 ;;
  esac
  check_remaining
}
run_stage standalone-version 5s 0 "$abc" -c version
cat standalone-version.out
run_stage standalone-help 5s 0 "$abc" -c '&sim4 -h'
cat standalone-help.out
grep -q 'rarity simulation with bounded search' standalone-help.out
mkdir -p easy/{reference,candidate} match/{reference,candidate} rare/{reference,candidate} constraint
cat > easy/reference/dut.sv <<'RTL'
module dut(input [3:0] a, output y);
  assign y = &a;
endmodule
RTL
cat > easy/candidate/dut.sv <<'RTL'
module dut(input [3:0] a, output y);
  assign y = 1'b0;
endmodule
RTL
cat > easy/trusted_tb.sv <<'RTL'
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
RTL
cat > match/reference/dut.sv <<'RTL'
module dut(input [3:0] a, output y);
  assign y = &a;
endmodule
RTL
cat > match/candidate/dut.sv <<'RTL'
module dut(input [3:0] a, output y);
  assign y = &a;
endmodule
RTL
cat > match/trusted_tb.sv <<'RTL'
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
    $finish;
  end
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
cat > constraint/constraint.sv <<'RTL'
module conflict(input a);
  always @* begin
    assume (!a);
    assert (!a);
  end
endmodule
RTL
cat > fixtures.sha256 <<'HASHES'
9f86bbe7fef2113feb49b6f3f73329d47ac0be32fcdd14e35c0dd8a90b88ee7b  easy/reference/dut.sv
39d1ce066d73026c8a162997176e08d8384fbb89b50ba0c480875d252bb8e735  easy/candidate/dut.sv
fcbc9bfc854f56ee28e24e9126309b7279e2bf2392d19c124e3b595ebc032043  easy/trusted_tb.sv
9f86bbe7fef2113feb49b6f3f73329d47ac0be32fcdd14e35c0dd8a90b88ee7b  match/reference/dut.sv
9f86bbe7fef2113feb49b6f3f73329d47ac0be32fcdd14e35c0dd8a90b88ee7b  match/candidate/dut.sv
fcbc9bfc854f56ee28e24e9126309b7279e2bf2392d19c124e3b595ebc032043  match/trusted_tb.sv
3108199a992c33a43d00f0928e9cd864d1bb798215784ef7e9b54f0bbd2c2de2  rare/reference/dut.sv
c8e0068f6dfbcfacf399a94cec67309fe865cc7fde098e790d2ccfe1f2a98f5c  rare/candidate/dut.sv
bf353d205c08ec3bc661e65dbeca6ee9b3e021c259c83295032488ad5ad8ac8a  rare/trusted_tb.sv
eb2398efc31b2f11205a1fcfeb28135047ddc15a56a39c2e8011d45a3eead0da  rare/monitor.sv
6d975776de774aefcb03b0f225fa50f1417ac2e0c11a4e94304df0dc34ba4fda  constraint/constraint.sv
HASHES
# A tiny fixture-specific independent map/trace check, not the proposed Go decoder.
cat > check.py <<'PY'
import json, re, sys
from pathlib import Path
kind, action = sys.argv[1:]
m = json.loads(Path("model.ywa").read_text())
assert m["version"] == "Yosys Witness Aiger map"
assert not m["seqs"] and not m["inits"]
expected = {
    "easy": (4,0,1,0,0), "match": (4,0,1,0,0),
    "rare": (14,5,1,0,0), "constraint": (1,0,0,1,1),
}[kind]
n,l,o,b,c = expected
assert (m["input_count"],m["latch_count"]) == (n,l)
bits = {(tuple(x["path"]),x["offset"]): x["input"] for x in m["inputs"]}
assert len(bits) == len(m["inputs"]) == n
assert sorted(bits.values()) == list(range(n))
def key(name, i=0):
    return (("\\"+name,),i)
keys = ([key("clk"),key("rst")]+[key("d",i) for i in range(12)] if kind == "rare"
        else [key("a")] if kind == "constraint" else [key("in_a",i) for i in range(4)])
assert set(bits) == set(keys)
assert m["clocks"] == ([{"edge":"posedge","input":bits[key("clk")],"offset":0,"path":["\\clk"]}] if kind == "rare" else [])
assert (len(m["asserts"]),len(m["assumes"])) == (b,c)
if action == "model":
    for name, magic in [("model.aig",b"aig"),("model.aag",b"aag")]:
        with open(name,"rb") as f:
            header=f.readline().split()
            assert header[0] == magic
            dims=list(map(int,header[1:]))
            assert 5 <= len(dims) <= 9
            dims += [0]*(9-len(dims))
            _,ni,nl,no,_,nb,nc,nj,nf=dims
            assert (ni,nl,no,nb,nc,nj,nf)==(n,l,o,b,c,0,0)
            if magic==b"aag":
                for _ in range(n): f.readline()
            for _ in range(l):
                row=f.readline().split()
                width=2 if magic==b"aag" else 1
                assert len(row)==width or (len(row)==width+1 and row[-1]==b"0")
            print(name, b" ".join(header).decode())
    print("Checked complete named AIG input map and initialization.")
else:
    assert kind in ("easy","rare")
    raw=Path("trace.aiw").read_bytes()
    rows=raw.decode("ascii").split("\n")
    assert rows[-2:]==["# DONE",""]
    assert rows[0]=="0"*l
    frames=rows[1:-2]
    assert len(frames)==(4 if kind=="rare" else 1)
    assert all(len(r)==n and set(r)<=set("01") for r in frames)
    observed={}
    for match in re.finditer(r"^\s+#(\d+) (\w+)\[([0-9:]+)\] = ([01]+)$",Path("display.out").read_text(),re.M):
        step,name,indices,value=match.groups()
        label=(int(step),name,indices)
        assert label not in observed
        observed[label]=value
    want={}
    stimulus=[]
    for t,row in enumerate(frames):
        value=lambda name,width: "".join(row[bits[key(name,i)]] for i in reversed(range(width)))
        if kind=="easy":
            a=value("in_a",4)
            want[t,"in_a","3:0"]=a
            stimulus.append(a)
        else:
            clk,rst,d=value("clk",1),value("rst",1),value("d",12)
            want[t,"clk","0"]=clk
            want[t,"rst","0"]=rst
            want[t,"d","11:0"]=d
            if t<3: stimulus.append(rst+d)
    assert observed==want
    if kind=="easy":
        assert stimulus==["1111"]
    else:
        assert stimulus==["1000000000000","0101001110011","0010111001001"]
        assert "posedge clk[0]" in Path("display.out").read_text()
    Path("stimulus.txt").write_text("\n".join(stimulus)+"\n")
    print("Checked complete exported trace against named converter output:",stimulus)
PY
printf '\n== Fixture hashes ==\n'
/usr/bin/shasum -a 256 -c fixtures.sha256
prep='hierarchy -check -top dut; proc; flatten; opt_clean'
aig='opt; techmap; opt; dffunmap; aigmap; opt_clean; check -assert; write_rtlil pre-aig.il; write_aiger -zinit -symbols -map model.map -ywmap model.ywa model.aig; write_aiger -zinit -ascii -symbols model.aag'
for kind in easy match rare; do
  (
    cd "$kind"
    for side in reference candidate; do
      (
        cd "$side"
        if [ "$side" = reference ]; then name=gold; else name=gate; fi
        run_stage prepare 5s 0 "$base/yosys" -Q -T -p "read_verilog -sv dut.sv; $prep; rename dut $name; write_rtlil model.il"
      )
    done
    load='read_rtlil reference/model.il; read_rtlil candidate/model.il'
    if [ "$kind" = rare ]; then
      compose='read_verilog -sv monitor.sv; hierarchy -check -top search_top; proc; flatten'
    else
      compose='miter -equiv -flatten gold gate search_top; hierarchy -check -top search_top'
    fi
    run_stage export 5s 0 "$base/yosys" -Q -T -p "$load; $compose; $aig"
    "$venv/bin/python3" -I -B ../check.py "$kind" model
    /usr/bin/shasum -a 256 reference/model.il candidate/model.il model.aig model.aag model.ywa model.map
    cat model.ywa
  )
done
(
  cd constraint
  run_stage export 5s 0 "$base/yosys" -Q -T -p 'read_verilog -formal constraint.sv; prep -top conflict; chformal -lower; techmap; aigmap; opt_clean; write_aiger -zinit -symbols -ywmap model.ywa model.aig; write_aiger -zinit -ascii -symbols model.aag'
  "$venv/bin/python3" -I -B ../check.py constraint model
  /usr/bin/shasum -a 256 model.aig model.aag model.ywa
  cat model.ywa
)
# Replay each original in a fresh separate compilation directory.
replay() {
  local kind="$1" tag="$2" input="$3" side expected case_dir="$probe/$1"
  shift 3
  for side in reference candidate; do
    (
      mkdir "$tag-$side"
      cd "$tag-$side"
      cp "$case_dir/$side/dut.sv" "$case_dir/trusted_tb.sv" .
      run_stage compile 5s 0 "$ivl/iverilog" -g2012 -s trusted_tb -o replay.vvp dut.sv trusted_tb.sv
      if [ "$kind" = rare ]; then
        local s0 s1 s2 q
        s0=$(sed -n '1p' "$input"); s1=$(sed -n '2p' "$input"); s2=$(sed -n '3p' "$input")
        q=0
        if [ "$side" = reference ] && [ "$s2" = 0010111001001 ]; then q=1; fi
        printf '%s\n' "step=0 rst=${s0:0:1} d=${s0:1} q=0" "step=1 rst=${s1:0:1} d=${s1:1} q=0" "step=2 rst=${s2:0:1} d=${s2:1} q=$q" DONE > expected.txt
        run_stage simulate 5s 0 "$ivl/vvp" replay.vvp "+s0=$s0" "+s1=$s1" "+s2=$s2"
      else
        local a
        a=$(cat "$input")
        expected=0
        if [ "$a" = 1111 ] && { [ "$side" = reference ] || [ "$kind" = match ]; }; then expected=1; fi
        printf '%s\n' "a=$a y=$expected" DONE > expected.txt
        run_stage simulate 5s 0 "$ivl/vvp" replay.vvp "+a=$a"
      fi
      cat simulate.out
      # Icarus may print its own $finish location; no other extra output accepted.
      sed -E '/^trusted_tb\.sv:[0-9]+: \$finish called at [0-9]+ \([^)]*\)$/d' simulate.out > observed.txt
      cmp expected.txt observed.txt
      test -z "$(cat simulate.time | grep -Ei 'error|fatal|warning' || :)"
    )
  done
}
printf '1110\n' > "$probe/easy-miss.txt"
printf '1111\n' > "$probe/match-input.txt"
printf '%s\n' 1000000000000 0101001110011 0010111001000 > "$probe/rare-miss.txt"
replay easy fixed-easy-miss "$probe/easy-miss.txt"
replay match fixed-match "$probe/match-input.txt"
replay rare fixed-rare-miss "$probe/rare-miss.txt"
profile() {
  local name="$1" kind="$2" expect="$3" command="$4"
  (
    mkdir "$name"; cd "$name"
    cp "$probe/$kind/model.aig" "$probe/$kind/model.ywa" .
    /usr/bin/shasum -a 256 model.aig model.ywa > input.sha256
    printf '\n== Profile %s ==\n%s\n' "$name" "$command"
    local engine_rc=0
    if [ "$expect" = refused ]; then engine_rc=0,1; fi
    run_stage engine 5s "$engine_rc" "$abc" -c "$command"
    cat engine.out
    /usr/bin/shasum -a 256 -c input.sha256
    if [ "$expect" = refused ]; then
      grep -q 'c=1' engine.out
      grep -qF 'requires a plain AIG with zero initial states and no constraints or boxes' engine.out engine.time
      test ! -e trace.aiw
    elif [ "$expect" = undecided ] || { [ "$expect" = optional ] && [ ! -e trace.aiw ]; }; then
      grep -q 'is UNDECIDED' engine.out
      test ! -e trace.aiw
      echo 'No witness; undecided, NOT equivalent.'
    else
      if [ "$expect" = bmc3 ]; then
        grep -q 'was asserted in frame 3' engine.out
      else
        grep -q 'is SATISFIABLE (solved by sim4)' engine.out
      fi
      test -s trace.aiw
      /usr/bin/shasum -a 256 trace.aiw
      cat trace.aiw
      run_stage convert 5s 0 "$base/yosys-witness" aiw2yw trace.aiw model.ywa trace.yw
      run_stage display 5s 0 "$base/yosys-witness" display trace.yw
      /usr/bin/shasum -a 256 trace.yw
      cat display.out
      "$venv/bin/python3" -I -B "$probe/check.py" "$kind" witness
      replay "$kind" witness "$PWD/stimulus.txt"
      echo 'Complete original-RTL replay confirmed mismatch.'
    fi
    du -sk .
  )
}
load='read_aiger model.aig; print_stats; &get; &ps;'
pure='&sim4 -T 2 -F 4 -W 1 -B 0 -C 100 -M 32 -N 7 -R 1 -v; write_cex -a trace.aiw'
combined='&sim4 -T 3 -F 4 -W 1 -B 8 -C 100 -M 32'
profile easy-pure easy hit "$load $pure"
profile rare-pure rare optional "$load $pure"
profile rare-combined rare hit "$load $combined -N 7 -R 2 -v; write_cex -a trace.aiw"
profile rare-combined-seed19 rare hit "$load $combined -N 19 -R 2 -v; write_cex -a trace.aiw"
profile match-combined match undecided "$load &sim4 -T 2 -F 4 -W 1 -B 8 -C 100 -M 32 -N 7 -R 1 -v; write_cex -a trace.aiw"
profile constraint-refused constraint refused '&read model.aig; &ps; &sim4 -T 2 -F 4 -W 1 -B 8 -C 100 -M 32 -N 7 -R 1 -v; write_cex -a trace.aiw'
profile rare-bmc3 rare bmc3 'read_aiger model.aig; print_stats; bmc3 -F 4 -v; write_cex -a trace.aiw'
printf '\n== Preserved baseline direct SAT (T2) ==\n'
for kind in easy match; do
  (
    cd "$kind"
    run_stage baseline-sat 5s 0 "$base/yosys" -Q -T -p 'read_rtlil reference/model.il; read_rtlil candidate/model.il; miter -equiv -flatten gold gate compare; hierarchy -check -top compare; opt_clean; sat -timeout 3 -set trigger 1 -show in_a -dump_json sat.json'
    tail -25 baseline-sat.out
    if [ "$kind" = easy ]; then
      grep -qF 'SAT solving finished - model found:' baseline-sat.out
      cat sat.json
      "$venv/bin/python3" -I -B -c 'import json; s=json.load(open("sat.json"))["signal"]; assert len(s)==1 and s[0]["name"]=="in_a" and s[0]["data"]==["1111",""]; print("Baseline T2 input matches independently replayed witness.")'
    else
      grep -qF 'SAT solving finished - no model found.' baseline-sat.out
      test ! -e sat.json
    fi
  )
done
printf '\n== Preserved baseline SBY/ABC T4 ==\n'
(
  set -e
  set -o pipefail
  test "$(uname -m)" = arm64
  root="$HOME/.local/rtl-counterexample-filter"
  prefix="$root/eda/yosys-0.59.1"
  venv="$root/venvs/sby-0.59"
  icarus=/opt/homebrew/opt/icarus-verilog/bin
  limiter=/opt/homebrew/bin/gtimeout
  unset PYTHONPATH PYTHONHOME VIRTUAL_ENV
  export PYTHONNOUSERSITE=1 PYTHONDONTWRITEBYTECODE=1
  export PATH="$venv/bin:$prefix/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin"
  printf '%s  %s\n' \
    2e643a79eea3292dd0a432ca5af97ddc7ffb6e4e72985bba71ccbf8607f8e6f4 "$prefix/bin/yosys" \
    b6f773cf04587df9ccf7862e551463ed552e21885a844810f69f663b4f8b14b8 "$prefix/bin/yosys-abc" \
    7ae2a7eb64ff9e0cd0fd18640e79c6e1de50b5c78343284eb23f9adec433b229 "$prefix/bin/yosys-witness" \
    b958c8c8ce668e233ded55035c4a1b6e9f004ae0aca154db9d334eeac5fa6547 "$prefix/bin/sby" \
    9ef7463c91ae7045fe1a1f93e9a9a57c37bde96b9501ed962e4acad5a923011a "$icarus/iverilog" \
    b5887b691e5ddacedeb05719e07803b853a8ed98328f540f066179021ec20e6d "$icarus/vvp" \
    | /usr/bin/shasum -a 256 -c -
  "$venv/bin/python3" -I -B -c 'import importlib.metadata as m; assert m.version("click") == "8.1.8"'
  check_remaining() {
    remaining="$(ps -axo pid,ppid,pgid,comm,args | /usr/bin/awk -v root="$root" '$4 !~ /(^|\/)(awk|ps)$/ && ($4 ~ /(^|\/)(yosys|yosys-abc|sby|yosys-witness|iverilog|ivl|ivlpp|vvp|gtimeout)$/ || (index($0, root) && $0 ~ /\/(sby|yosys-witness|yosys-abc|yosys)( |$)/)) {print}')"
    if [ -n "$remaining" ]; then
      printf 'Remaining matching processes; stop and inspect:\n%s\n' "$remaining"
      return 1
    fi
  }
  check_remaining
  probe="$probe/baseline-t4"
  mkdir "$probe"
  cd "$probe"
  printf 'Probe files retained at %s\n' "$probe"
  mkdir reference candidate
  printf '%s\n' \
    'module dut(input clk, rst, input d, output reg q);' \
    '  always @(posedge clk) if (rst) q<=0; else q<=d;' \
    'endmodule' > reference/dut.sv
  printf '%s\n' \
    'module dut(input clk, rst, input d, output reg q);' \
    '  always @(posedge clk) if (rst) q<=0; else q<=0;' \
    'endmodule' > candidate/dut.sv
  cat > trusted_tb.sv <<'EOF'
`timescale 1ns/1ps
module trusted_tb;
  reg clk, rst, d;
  wire q;
  dut u(.clk(clk), .rst(rst), .d(d), .q(q));
  initial begin
    clk=0; rst=1; d=0;
    #2 clk=1; #1;
    $display("step=0 rst=%b d=%b q=%b",rst,d,q);
    #2 clk=0; #5;
    rst=0; d=$test$plusargs("one");
    #2 clk=1; #1;
    $display("step=1 rst=%b d=%b q=%b",rst,d,q);
    #2 clk=0;
    $display("DONE");
  end
endmodule
EOF
  /usr/bin/shasum -a 256 reference/dut.sv candidate/dut.sv trusted_tb.sv
  cat reference/dut.sv candidate/dut.sv trusted_tb.sv
  run_stage() {
    label="$1"
    shift
    printf '\n== %s ==\n' "$label"
    if "$limiter" --kill-after=2s 28s /usr/bin/time -l "$@" > "$label.out" 2> "$label.time"; then
      grep -E '(^[[:space:]]*[0-9.]+ real|maximum resident set size|peak memory footprint|[[:space:]]swaps$)' "$label.time"
    else
      rc=$?
      tail -n 50 "$label.out" "$label.time"
      return "$rc"
    fi
    check_remaining
  }
  printf '\n== Independent original T4 replay and zero control ==\n'
  for side in reference candidate; do
    (
      cd "$side"
      run_stage compile "$icarus/iverilog" -g2012 -s trusted_tb -o sim.vvp dut.sv ../trusted_tb.sv
      run_stage one "$icarus/vvp" sim.vvp +one
      run_stage zero "$icarus/vvp" sim.vvp
      cat one.out zero.out
      if [ "$side" = reference ]; then
        expected=1
      else
        expected=0
      fi
      printf '%s\n' 'step=0 rst=1 d=0 q=0' "step=1 rst=0 d=1 q=$expected" DONE > expected-one.txt
      printf '%s\n' 'step=0 rst=1 d=0 q=0' 'step=1 rst=0 d=0 q=0' DONE > expected-zero.txt
      cmp expected-one.txt one.out
      cmp expected-zero.txt zero.out
    )
  done
  printf 'Both original fixed-prefix simulations and all-zero controls matched.\n'

  printf '\n== Sequential SBY/ABC witness probe ==\n'
  cat > miter.sv <<'EOF'
module miter(input clk, rst, d, output mismatch);
  reg gold_q, gate_q;
  reg [1:0] phase = 2'd0;
  assign mismatch = gold_q ^ gate_q;
  always @(posedge clk) begin
    if (rst) begin gold_q <= 0; gate_q <= 0; end
    else begin gold_q <= d; gate_q <= 0; end
    if (phase < 2) phase <= phase + 2'd1;
  end
  always @* begin
    if (phase == 0) begin assume(rst); assume(!d); end
    else if (phase == 1) assume(!rst);
    else begin
      assume(!rst); assume(!d);
      assert(!mismatch);
    end
  end
endmodule
EOF
  printf '%s\n' \
    '[options]' 'mode bmc' 'depth 4' 'timeout 25' 'append 0' 'vcd on' 'vcd_sim on' 'aigsmt none' \
    '[engines]' 'abc bmc3' \
    '[script]' 'read_verilog -formal miter.sv' 'prep -top miter' \
    '[files]' 'miter.sv' > t4.sby
  /usr/bin/shasum -a 256 miter.sv t4.sby
  cat miter.sv t4.sby

  rc=0
  "$limiter" --kill-after=2s 28s /usr/bin/time -l "$prefix/bin/sby" -j 1 \
    --yosys "$prefix/bin/yosys" --abc "$prefix/bin/yosys-abc" \
    --witness "$prefix/bin/yosys-witness" -d run t4.sby > sby.out 2> sby.time || rc=$?
  tail -n 100 sby.out
  tail -n 35 sby.time
  printf 'SBY external exit status: %s\n' "$rc"
  check_remaining
  if [ "$rc" -ne 2 ]; then
    echo "Expected SBY property-failure status 2; stop and report."
    exit 1
  fi
  cat run/status
  grep -q '^FAIL 2 ' run/status
  for f in run/engine_0/trace.aiw run/model/design_aiger.ywa run/engine_0/trace.yw run/engine_0/trace.vcd; do
    test -s "$f"
    /usr/bin/shasum -a 256 "$f"
  done
  printf '\n== Raw witness and converter display (not a verdict) ==\n'
  cat run/engine_0/trace.aiw run/model/design_aiger.ywa run/engine_0/trace.yw
  "$limiter" --kill-after=2s 28s "$prefix/bin/yosys-witness" display run/engine_0/trace.yw > witness-display.txt
  cat witness-display.txt
  grep -Fq '#0 rst[0] = 1' witness-display.txt
  grep -Fq '#0 d[0] = 0' witness-display.txt
  grep -Fq '#1 rst[0] = 0' witness-display.txt
  grep -Fq '#1 d[0] = 1' witness-display.txt
  grep -Fq '#2 rst[0] = 0' witness-display.txt
  grep -Fq '#2 d[0] = 0' witness-display.txt
  grep -Fq 'posedge clk[0]' witness-display.txt
  cat run/engine_0/trace.vcd
  check_remaining
  du -sk .
  printf 'Probe files retained at %s\n' "$probe"
)
cd "$probe"
printf '\n== Final identity, source integrity and resource snapshot ==\n'
check_identity
check_remaining
check_space
/usr/bin/memory_pressure -Q
/usr/bin/shasum -a 256 -c fixtures.sha256
du -sk .
printf 'Probe files retained at %s\n' "$probe"
echo 'M2 commands completed; stop and report the receipt for review, not S1.'
RTLCF_M2
```

Send the entire receipt, including any stopping error. No S1 implementation or EQY install follows automatically.

**Actual Step M2 observation (2026-12-31 Pacific): PASS.** See [native receipt](../benchmarks/results/s0-sim4-2026-12-31-neo/README.md) for AIG/model/map hashes, complete raw traces, actual original-source observations, stage timings and controls. Every check completed: pure easy, combined rare seeds 7/19 and standalone ordinary bmc3 each yielded a real complete independently replayed legal mismatch; rare pure and matching returned undecided without artifacts, constrained AIG explicitly refused with rc=0 and no trace. Baseline T2 witness and T4 property-failure export/replay succeeded; T4 artifact hashes matched prior S0. All seven executable identities and clean sources passed before/after. System-wide memory-free snapshot 59% each; no reported command swaps or unresolved matching process in snapshots. Largest direct RSS 23,805,952 bytes (T4 SBY), whole probe 1,384 KiB. Physical M2 accepted only at tiny upstream scope, not aggregate containment or two-worker qualification. No rerun now; stop before separately authorized S1.

### Step N: direct Python-free sequential path (revised native procedure completed)

Independent rehearsal/source review are complete; the native r0.41 attempt stopped after legal raw search before replay. [Read the completed native r0.42 receipt](direct-sequential.md#native-step-n-r042-completed-receipt-2027-01-01-pacific); the revised r0.42 command block is preserved in [historical Step N](direct-sequential.md#step-n-revised-native-direct-search-replay-and-separate-oracle-awaiting-authorization), not a to-do list. Verified completion supports a scoped PY-01 PASS; the remaining PY-02 refusal cases were subsequently addressed by [completed Step N2](direct-sequential.md#native-step-n2-r043-completed-receipt-2027-01-01-pacific).

<a id="step-n2-negative-only-qualification-supplement-prepared-not-executed"></a>
### Step N2: negative-only qualification supplement (completed)

[Read the actual completed N2 receipt](direct-sequential.md#native-step-n2-r043-completed-receipt-2027-01-01-pacific), limited to unsupported arbitrary initialization, output-dependent constraint and ambiguous map refusals plus companion constraint-map custody refusal. The [exact historical N2 procedure](direct-sequential.md#step-n2-negative-only-native-qualification-supplement-prepared-not-executed) is preserved for provenance, not a to-do list; no repeat or reinstall. Both completed Step N/N2 receipts are retained separately, including fresh N2 identity and resource checks. [r0.44 accepted disposition](review.md#revision-044-accepted-native-direct-sequential-supplement): PY-01 and PY-02 scoped PASS, FP-04 CONTINUE to S1 only after separate explicit S1 authority. Publication and reporting are authorized, not further native execution or S1 work. No general adapter, runtime, containment or two-worker qualification; see [plan](plan.md#current-authority-and-state).
