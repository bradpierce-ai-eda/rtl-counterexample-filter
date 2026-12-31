# RTL Counterexample Filter

A proposed Go tool for finding concrete differences between reference and candidate RTL under a short resource budget.

It is an opportunistic bug filter. One legal input sequence that produces a required-output mismatch is enough. When the budget expires without a confirmed witness, the result is **no conclusion**.

The initial target is native macOS on Apple silicon with 8 GB of memory. The first runnable version must start **at least two separate worker processes** and demonstrate overlapping work. More workers remain configurable; a rented VM is not a prerequisite.

## Start here

- [Woven implementation and testing plan](docs/plan.md) (authoritative current state and next action)
- [Comparison and witness contract](docs/contract.md)
- [Test and benchmark design](docs/testing.md)
- [Mac setup and resource plan](docs/macos.md)
- [Tool choices, source evidence, and licenses](docs/toolchain.md)
- [Plan review and repair record](docs/review.md)

The initial repository contains the plan and project conventions. Runnable code, install commands, and benchmark results will be added as their milestones are completed. Consult the plan's current-state block for progress.

## Intended operation

The coordinator dispatches reference/candidate comparisons to two Go worker processes. Each worker runs existing verification tools as child processes. A candidate counterexample is replayed using the original RTL in a separate simulator invocation before it can become a confirmed mismatch. Timeouts, crashes, unsupported constructs, and unsuccessful replay produce no conclusion, with a reason.

The first backend will use bounded search through Yosys/SBY and ABC. ABC's newer `&sim4` search is an experimental follow-on, subject to a source-build and witness-export gate. EBMC is a later comparison backend with a different frontend. These are implementation choices to test, not performance claims.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Small reproducible counterexample cases and macOS resource measurements will be particularly useful once the executable exists. Do not submit proprietary RTL.

Original repository code and documentation are licensed under [Apache-2.0](LICENSE). External tools retain their own licenses; invoking them does not relicense them.
