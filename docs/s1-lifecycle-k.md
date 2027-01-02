# S1k: concurrent native lifecycle and cancellation receiving corrections

Status: local S1 HOLD, no S2. S1j assembled results are retained as failed
or incomplete evidence, not retroactively accepted. These are two separately
qualified receiving corrections, not a new assembled qualification, adapter
selection, hosted acceptance or normal physical-host resource qualification.

## Failure analysis

The bounded S1j repeat separated two defects. The wrong-identity and
store-failure cases stopped on actual historical-only exit RSS; flood saw
membership change during the bracket; the independent private normal
consumer saw BSD-positive followed by sysctl-absent. Cleanup succeeded,
but current-resource coverage was not established. No accepted evidence
or publication in those failed trials. Cancellation also stopped without
a valid cancelled_done even though outer resource observations and direct
reaps succeeded: the coordinator had not consumed original physical job
write completions before attempting cancellation. The existing overlapping
IPC refusal was correct. Ownership obligations remained unsettled.

## Concurrent lifecycle proof

The previous three distinctions (current positive task RSS, independently
positive zombie, measured historical-only exit RSS) remain. The previous
ordinary dual-absence replacement is unchanged; it remains a bounded
fresh-set proof rather than proof of continuous original membership.
Replace the S1i independent bracket with one bounded fresh monotonic
proof when an independently observed zombie/exiting member or an exact
typed removal hint is encountered. The hint is positive exact BSD
exiting/zombie identity followed by explicit independent per-PID absence,
consistent with any earlier positively observed identity. It is not ESRCH,
current RSS, a definitive zombie, or a cleanup fact. Reverse ordering,
ordinary live state, wrong group/birth, denied/malformed reads, unresolved
state disagreement and contradictions during an existing proof fail closed.

* Use one optional, close-on-exec kqueue per owned root, with at most the
  existing member cap of exact live birth registrations (independent
  BSD and KERN_PROC_PID checks before and after registration). Match the
  PID and non-reused registration token. Cached notification is advisory;
  no wait, signal, cleanup, identity or RSS authority is derived from it.
  One optional event read for the exact exiting candidate uses at most
  2 ms of the existing 5 ms disappearance envelope, not a new budget.
  No event polling or retry, and no missed or stale notification can
  permit dropping a member or using historical RSS as current.
* Three matching fresh anchored censuses, each with libproc and independent
  KERN_PROC_PGRP membership; exact valid identities, no additions or
  unexplained loss, no changed survivor birth/exit state. Only an
  individually established exiting/zombie identity (or the typed hint)
  is eligible to disappear. Neither an event nor an enumeration alone
  proves absence: both independent per-PID sources must explicitly
  establish absence before and after the fresh survivor proof.
* Two complete intervening survivor measurements establish exact birth
  and either current positive task RSS or independent positive zombie.
  Previously exiting or zombie identities cannot resurrect. Current
  membership/state must agree across the fresh proof. The owned unreaped
  anchor is required; its direct waitid exit fact remains independent.
* Keep the larger whole **current** survivor aggregate. Preserve earlier
  measured partial and historical mixed subtotals separately and enforce
  their resource caps too (never sum independently measured maxima or
  turn old historical RSS into current). A failed proof is unknown and
  retains positive charges; no retry inside or after that failed proof.
  Unresolved historical-only survivor never permits known coverage.
* Existing sampling, RSS, pressure, output, ownership, TERM/KILL, waitid,
  pipe EOF, final reaping, and owner-reuse gates remain. New counts record
  successful monotonic proofs/removals and matching advisory event
  observations, separately from known current coverage.

A separate managed native exploratory probe of eight two-leaf groups had
16/16 independently registered non-parent exit events and subsequent
matching two-source zombie observations with independent reaps. This
supports advisory availability on the managed Darwin host, not guaranteed
event/RSS timing on any host and not physical pressure or containment proof.

## Cancellation completion order

Within the existing four-second barrier context, consume and bind both
original physical search-write completions before sending Cancel. Retain
the wire's in-flight refusal, original write cutoff and all existing
deadlines. Missing, duplicated, mismatched, unexpected, faulted or late
events refuse. The target stays held; the healthy sibling is released.
Matched cancel observation is separate from candidate content. Require
actual direct-child terminated/reaped receipt, exact binding, both EOF,
known positive resources within limits, no signal/output fault, zero
unknown, and matching cancelled_done with context-cutoff/cancelled,
exit -1; normal success still demands actual exit zero. Require
independent outer group containment/cleanup. Finish the real disk
permit, release the search reader lease, then check wire-slot release.
A missing proof leaves obligations held. Acceptance of the controlled
cancel case requires the sibling's actual healthy success, both worker
reaps and every required settlement; no accepted result. A race-build
fixture uses the existing GORACE atexit_sleep_ms=0 convention (race
instrumentation remains active), not a product timeout increase.

## Qualification boundary

An isolated actual one-worker cancellation with a held child exercised the
real wire, coordinator, worker, root and storage ownership protocols, with
ordinary and race positive stopped-child and closure evidence. This does
not independently establish two-worker cancellation or sibling success.

Actual observer tests cover held zombies, same-birth departure, real
BSD-positive/sysctl-absent across a direct-parent reap, advisory event
delivery and token binding, rapidly concurrent exit, retained partial
and historical charges, managed aggregate cap and cleanup. A failed
affirmative acquisition is not a pass even if no unsafe acceptance occurs.
The full affected-scope receipts, precise coverage gaps, test fixture
limitations, exact source closure and separate dispositions are recorded
in the local S1k restart/evidence record. No revision number is published
here. Do not infer current physical-host pressure, safe fallback, final
S1 qualification, or S2 authority. Do not repeat assembled S1 until the
maintainer reviews the affected-scope evidence and authorizes execution.

### Local affected-scope results (2027-01-01 Pacific)

The bounded independent event probe passed, as did 142 named deterministic
observer tests/subtests in each build. Actual early polling fixture:
ordinary 1/4 historical-before-removal acquisitions, race 0/4 (explicit
coverage failure despite all four actual held-zombie departures qualifying).
Replace its polling release with a separately owned inherited anonymous
pipe: the leaf is ready at a bounded gate, the second leaf remains held
after its owner's WNOWAIT, and the observer releases one byte before the
same fixed 128-read maximum. Its mandatory synchronized variant passed
4/4 acquisitions in each build, with retained positive historical charges,
matching exact advisory event, fresh two-source membership/absence and
current measurements, independent parent reaps. The original experiment
is retained as opt-in, not a default duplicate of the improved test.
No runtime retry or time/resource bound increased.

Seven affected packages in the combined ordinary sweep passed (557 named
passes); the race sweep had 556 named passes and one aggregate test
failure: separate calibration did not bound the actual next individual
race process below its cap. Actual aggregate over-cap stop, known
coverage and cleanup succeeded; an aggregate-only breach was not
established. Correct the *test fixture*, not production: fixed 40 MiB
anonymous mapping with identical touched pages instead of Go heap/GC
allocation, explicit existing GOMAXPROCS=2 for both descendants, same
independent calibration formula, independent sibling heartbeat and cap
assertions. The two affected aggregate controls passed in both subsequent
bounded modes; cap, largest actual member and aggregate respectively
74,194,944 / 47,595,520 / 101,023,744 bytes ordinary and
109,142,016 / 65,077,248 / 153,780,224 bytes race. Independent sibling
progress and controlled pressure-loss/cleanup passed. Keep the failed
original race receipt; the complete combined suite was not rerun after
these test-only corrections. Every production Go file matched the
combined ordinary/race source closure; final build, vet and formatting
passed. Positive normal physical-pressure admission remains unavailable
on the managed host (operation not permitted).

Combined actual one-worker cancellation passed ordinary/race, with
checked positive child RSS, zero unknown, matched cancelled_done,
all three ownership settlements, root/worker/child reaped, no proposal
or publication; actual outer intervals 29.701 and 30.029 ms. The
separate receipt checks now require positive live RSS for the held
cancel target and exact healthy sibling proposal without fault. Outer
cleanup remains an independent final qualification gate, not a
direct-stage settlement prerequisite. No two-worker sibling completion
or integrated native S1 disposition is inferred. All original gaps in
S1j remain unaccepted until a separately authorized bounded assembly
and review of the exact hosted/physical evidence. No S2.
