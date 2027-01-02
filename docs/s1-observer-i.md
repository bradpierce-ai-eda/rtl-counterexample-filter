# S1i: three-state native group observer (local qualification checkpoint)

Status: assembled S1 HOLD. This is an affected lower-component correction,
not an acceptance or an increase in the sampling, wait, termination, or
resource budgets. Do not run the assembled qualification under this
checkpoint alone; obtain maintainer authorization. No S2 authority.

The previous S1g observations and failures remain evidence, not superseded
passes. The S1h independent native exploration established that a still-listed
PID whose ordinary libproc task/identity call returns ESRCH can be a
corroborated zombie, an exiting non-zombie, or ambiguous. Absence, failed
measurements, or P_WEXIT alone never establish completion.

## Review and resource semantics

XNU source review (public tag xnu-12377.121.6, not an exact identity match to
the installed kernel): [exit preparation](https://github.com/apple-oss-distributions/xnu/blob/xnu-12377.121.6/bsd/kern/kern_exit.c#L1752),
[exit rusage publication](https://github.com/apple-oss-distributions/xnu/blob/xnu-12377.121.6/bsd/kern/kern_exit.c#L2207),
[resource retrieval](https://github.com/apple-oss-distributions/xnu/blob/xnu-12377.121.6/bsd/kern/kern_resource.c#L3466),
[task and rusage RSS](https://github.com/apple-oss-distributions/xnu/blob/xnu-12377.121.6/osfmk/kern/bsd_kern.c#L1181).
The exit rusage measurement can be cached before task termination. A positive
snapshot with a valid monotonic exit timestamp provides historical measured
RSS, not a current measurement or a proved conservative upper bound through
teardown. A managed-host read-only Mach task-name probe failed to obtain a
task name even for live owned children; no alternative current RSS was
established. Neither empirical equality nor elapsed-time proximity changes
the measurement contract.

The revised observer uses typed, exact-size native observations. Three
positive classifications:

1. Current live task measurement: exact group and birth from ordinary
   BSD/taskall with positive RSS (unchanged current-measurement path).
2. Positive zombie: matching birth, PID, group and SZOMB from independent
   KERN_PROC_PID and zombie-inclusive PROC_PIDTBSDINFO. A fresh full-group
   bracket proves identity/state and anchored membership. Zero live RSS is
   permitted only for positive zombie/owned nonreaping root exit facts.
3. Exiting non-zombie: both state sources confirm the exact same identity
   and exit state, with positive immutable terminal rusage measurements and
   same opaque birth/exit stamps, independently bracketed before and after;
   report measured historical RSS, not current live RSS. Still live for
   cleanup. If unresolved at the end of the full bracket, mark the sample
   unknown and stop; no fallback or owner reuse. If the same exact exiting
   member becomes positively corroborated zombie in the bracket, a fixed
   further complete observation confirms it a second time, with unchanged
   anchored membership and all other identity/state evidence stable. No
   extra retry or accepted disappearance in that proof. Retain historical
   mixed/partial charges separately; only the complete current group
   observation may make the sample known.

No malformed, denied, one-source absence, inconsistent or unmeasured
observation is a positive state. Explicit dual native absence is merely
eligible for the previous bounded non-anchor disappearance proof, with the
same wait limit and full replacement; no authority to assume a listed PID
is gone. Specifically, the prior immediate-absence path accepts a fresh
bounded group set (which may differ from the original beyond the missing
member), then requires exact fresh membership and identity across its full
replacement proof. If polling is needed, only removal of the missing ID
may alter the original set. The independent review identified this existing
distinction; it is unchanged, not newly relaxed or asserted to prove
continuous original membership. Direct-child observer and signaling changed neither
ownership nor authority; group sampling continues to require the unreaped
owned anchor, containment, independent waitid, both pipe EOFs and reaping.
Original sample interval bound, cap, pressure and output limits still apply.
Every positively retained partial or historical mixed subtotal participates in
the cap check and owner-reuse gate independently of current PeakRSSBytes.
Observed current aggregate RSS remains sampled, not a hard memory limit.
Managed fixtures cannot establish actual physical-host pressure, safe fallback,
or full S1 fit.

## Tests and disposition

Record local actual lower controls and exact qualification receipts in the
S1i restart/evidence record. Injected tests cover success and refusal in the
typed native boundary, group membership/identity continuity and partial and
historical accounting. Actual native independent fixtures hold concurrent
same-birth zombies with parent waitid WNOWAIT followed by reaping, release
simultaneous rapid exiting members, and exercise managed aggregate bound and
cleanup. Unknown observations remain permissible refusal, not positive
current resource qualification. Assembled repetition, hosted exact-source
CI and normal physical-host qualifications are separately gated.

Local affected-scope ordinary and race tests both passed after adversarial
review, including the final redundant exit-stamp-order check; repository-wide
vet, build and formatting passed. Actual 12-pair rapid control per build
observed 141/182 historical exit RSS reads, 124/142 charged mixed group
samples and 9/17 refused ambiguous group observations. Separate held
same-birth concurrent zombie controls and current aggregate managed root
controls passed, with independent reaps. Fresh calibrated above-cap
aggregates independently stopped and cleaned up without owner reuse.
Managed held-zombie root positives had no actual historical-only root
samples; the historical-only resource stop is established by lower native
state observations and injected controls, not a root historical-stop
receipt. Actual physical pressure probe denied admission in the managed
environment. No physical-fit or normal repeatability conclusion, no
assembled run, no publication or S2. See S1i restart/evidence record.
