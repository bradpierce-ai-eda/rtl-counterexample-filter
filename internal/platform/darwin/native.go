//go:build darwin && arm64 && cgo

package darwin

/*
#include <errno.h>
#include <libproc.h>
#include <signal.h>
#include <stdint.h>
#include <sys/proc.h>
#include <sys/proc_info.h>
#include <sys/wait.h>
#include <sys/sysctl.h>
#include <unistd.h>

// Darwin memory-pressure level is independent of sampled process RSS.
// Return negative errno on absence/permission; exact known levels only.
static int pressure_level(void) {
    int level = 0;
    size_t size = sizeof(level);
    if (sysctlbyname("kern.memorystatus_vm_pressure_level", &level, &size, NULL, 0) != 0) return -errno;
    if (size != sizeof(level)) return -EIO;
    return level;
}

// Return 1 only upon a nonreaping exit observation, 0 for not-yet-exited,
// otherwise negative errno. A lost owned child must not confer signal authority.
static int observe_exit(int pid) {
	siginfo_t info = {0};
	if (waitid(P_PID, (id_t)pid, &info, WEXITED | WNOHANG | WNOWAIT) < 0) {
		return -errno;
	}
	if (info.si_pid == 0) return 0;
	if (info.si_pid != pid) return -EIO;
	if (info.si_code != CLD_EXITED && info.si_code != CLD_KILLED &&
		info.si_code != CLD_DUMPED) return -EIO;
	return 1;
}

static int group_ids(int group, int *ids, int size) {
	errno = 0;
	int n = proc_listpids(PROC_PGRP_ONLY, (uint32_t)group, ids,
		size * (int)sizeof(int));
	if (n <= 0) return -(errno ? errno : EIO);
	if (n % sizeof(int) != 0 || n >= size * (int)sizeof(int)) return -EOVERFLOW;
	return n / (int)sizeof(int);
}

struct observation {
	uint64_t rss;
	uint64_t start_sec;
	uint64_t start_usec;
	int zombie;
};

// Read native process identity/state explicitly. A zombie is observed exited;
// task info might no longer be available, so don't treat unreadable live
// processes as zero RSS.
static int observe_member(int pid, int group, struct observation *output) {
	struct proc_bsdinfo before = {0};
	errno = 0;
	int n = proc_pidinfo(pid, PROC_PIDTBSDINFO, 0, &before, sizeof(before));
	if (n != sizeof(before)) return -(errno ? errno : EIO);
	if (before.pbi_pid != pid || before.pbi_pgid != group) return -EIO;
	output->start_sec = before.pbi_start_tvsec;
	output->start_usec = before.pbi_start_tvusec;
	if (before.pbi_status == SZOMB) {
		output->zombie = 1;
		return 0;
	}
	struct proc_taskallinfo all = {0};
	errno = 0;
	n = proc_pidinfo(pid, PROC_PIDTASKALLINFO, 0, &all, sizeof(all));
	if (n != sizeof(all)) return -(errno ? errno : EIO);
	if (all.pbsd.pbi_pid != pid || all.pbsd.pbi_pgid != group ||
		all.pbsd.pbi_start_tvsec != before.pbi_start_tvsec ||
		all.pbsd.pbi_start_tvusec != before.pbi_start_tvusec) return -EIO;
	if (all.pbsd.pbi_status == SZOMB) {
		output->zombie = 1;
		return 0;
	}
	output->rss = all.ptinfo.pti_resident_size;
	return output->rss ? 0 : -EIO;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"math"
	"os"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

func observeExit(pid int) (bool, error) {
	switch n := C.observe_exit(C.int(pid)); n {
	case 0:
		return false, nil
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("nonreaping waitid: %w", syscall.Errno(-n))
	}
}

type groupSample struct {
	ids          []int
	live         int
	anchorExited bool
	rss          uint64
	largestRSS   uint64
	// Exiting members are still live for qualification, and their positive
	// retained exit RSS measurements are charged in rss, never inferred zero.
	exiting    int
	zombies    int
	exitRSS    uint64
	maxExitAge time.Duration
	// A prior pass containing retained exit measurements is a mixed-time
	// charge, not a complete current aggregate. Preserve separate maxima
	// across prior passes (never sum; they may be from different passes)
	// even if every exiting member subsequently becomes a proven zombie.
	priorExitMixedRSS uint64
	priorExitRSS      uint64
	priorExiting      int
	// A positively measured subtotal or nonaccepted pass, never a
	// complete current aggregate. Saturated at MaxUint64 on overflow.
	observedPartialRSS        uint64
	independent               bool
	reconciledDisappearance   bool
	reconciledPartialRSS      uint64
	reconciledMembershipWaits uint64
	monotonicProof            bool
	monotonicRemoved          int
	eventObserved             bool
	// Exact still-held direct children corroborated terminal with zero
	// current task RSS in the final successful broker observation pass.
	// Never populated for a failed proof or a prior positive RSS read.
	brokerTerminals   []int
	brokerHeld        []int // positive owner WNOWAIT, including measured live-before-terminal
	brokerTransitions []int // exact P1 task-absent, phase-incomplete nonterminal members
}

func groupIDs(group int) ([]int, error) {
	var buffer [runner.MaxGroupMembers + 1]C.int
	n := C.group_ids(C.int(group), &buffer[0], C.int(len(buffer)))
	if n < 0 {
		return nil, fmt.Errorf("libproc group list: %w", syscall.Errno(-n))
	}
	ids := make([]int, 0, int(n))
	seen := make(map[int]bool, int(n))
	for _, raw := range buffer[:int(n)] {
		pid := int(raw)
		if pid <= 0 || seen[pid] {
			return nil, fmt.Errorf("libproc returned invalid group member identity")
		}
		seen[pid] = true
		ids = append(ids, pid)
	}
	return ids, nil
}

func observeMember(pid, group int) (C.struct_observation, error) {
	var result C.struct_observation
	if n := C.observe_member(C.int(pid), C.int(group), &result); n < 0 {
		return result, fmt.Errorf("libproc member observation: %w", syscall.Errno(-n))
	}
	return result, nil
}

// probe checks that this host allows even the current process's native group
// and memory observations. It cannot prove completeness for the future child.
func probe() error {
	pid := os.Getpid()
	group, err := syscall.Getpgid(pid)
	if err != nil {
		return err
	}
	ids, err := groupIDs(group)
	if err != nil {
		return err
	}
	for _, current := range ids {
		if current == pid {
			_, err := observeMember(pid, group)
			return err
		}
	}
	return fmt.Errorf("libproc preflight omitted current process")
}

type memberSampleError struct {
	pid int
	err error
}

func (e *memberSampleError) Error() string { return fmt.Sprintf("member %d: %v", e.pid, e.err) }
func (e *memberSampleError) Unwrap() error { return e.err }

type sampledMember struct {
	birth  memberBirth
	zombie bool
	rss    uint64
	// Independent evidence requires a full bracketed group proof. A
	// positive exiting observation is NOT a positive zombie observation.
	exiting     bool
	independent bool
	opaqueStart uint64
	exitStamp   uint64
	exitAge     time.Duration
}

func sampleGroup(anchor int, anchorExit bool) (groupSample, error) {
	return sampleGroupNative(anchor, anchorExit, nil)
}

func sampleGroupNative(anchor int, anchorExit bool, watch *groupExitWatch) (groupSample, error) {
	return sampleGroupWithSources(anchor, anchorExit, func() ([]int, error) {
		return groupIDs(anchor)
	}, func(pid int) (sampledMember, error) {
		return observeGroupMember(pid, anchor)
	}, time.Now, time.Sleep, func() (map[int]nativeGroupIdentity, error) {
		return readGroupCensus(anchor)
	}, confirmGroupAbsent, watch)
}

// Validation at the aggregation boundary prevents new native provenance from
// silently changing whether a process counts live, or replacing missing RSS
// with zero. Independently observed zombies require an affirmative exact
// birth; exiting non-zombies require an exact immutable exit measurement.
func validateSampledMember(obs sampledMember) error {
	if obs.birth.sec == 0 || obs.birth.usec >= 1_000_000 {
		return fmt.Errorf("invalid group member birth")
	}
	if obs.exiting {
		if obs.zombie || !obs.independent || obs.rss == 0 ||
			obs.opaqueStart == 0 || obs.exitStamp < obs.opaqueStart || obs.exitAge < 0 {
			return fmt.Errorf("unverified exiting member or unmeasured exit RSS")
		}
		return nil
	}
	if obs.opaqueStart != 0 || obs.exitStamp != 0 || obs.exitAge != 0 {
		return fmt.Errorf("unexpected retained exit measurement metadata")
	}
	if obs.zombie {
		if obs.rss != 0 {
			return fmt.Errorf("zombie observation carries live RSS")
		}
		return nil
	}
	if obs.independent {
		return fmt.Errorf("unqualified independent non-exiting live observation")
	}
	if obs.rss == 0 {
		return fmt.Errorf("unmeasured live group member RSS")
	}
	return nil
}

// Require stable status and provenance during a bracketed proof. Ordinary
// positively measured live RSS can vary; a retained exit snapshot may not
// change its identity/stamp/value, and its age can only increase.
func sameMemberEvidence(old, now sampledMember) bool {
	return old.birth == now.birth &&
		old.zombie == now.zombie && old.exiting == now.exiting &&
		old.independent == now.independent &&
		old.opaqueStart == now.opaqueStart && old.exitStamp == now.exitStamp &&
		(!old.exiting || (old.rss == now.rss && now.exitAge >= old.exitAge))
}

func addSampledMember(sample *groupSample, anchor, pid int, obs sampledMember) error {
	if err := validateSampledMember(obs); err != nil {
		return err
	}
	if pid == anchor {
		sample.anchorExited = obs.zombie
	}
	sample.independent = sample.independent || obs.independent
	if obs.zombie {
		sample.zombies++
		return nil
	}
	if obs.rss > math.MaxUint64-sample.rss {
		// Preserve the representable lower bound for the failed pass.
		// No complete aggregate is available after arithmetic overflow.
		sample.observedPartialRSS = math.MaxUint64
		if obs.exiting {
			sample.exiting++
			sample.maxExitAge = max(sample.maxExitAge, obs.exitAge)
			if obs.rss > math.MaxUint64-sample.exitRSS {
				sample.exitRSS = math.MaxUint64
			} else {
				sample.exitRSS += obs.rss
			}
		}
		return fmt.Errorf("RSS aggregate overflow")
	}
	sample.live++
	sample.rss += obs.rss
	sample.largestRSS = max(sample.largestRSS, obs.rss)
	if obs.exiting {
		sample.exiting++
		sample.exitRSS += obs.rss // a subset of checked aggregate RSS
		sample.maxExitAge = max(sample.maxExitAge, obs.exitAge)
	}
	return nil
}

// sampleGroupWith permits one complete replacement sample on a specifically
// observed non-anchor exit race. The unreaped owned anchor continues to pin
// group identity. A missing observation is never counted as zero RSS: all
// partial observations are discarded for the complete aggregate, keeping the
// measured subtotal for bound checks; every member in a new complete, stable
// membership must be independently observed. All work is timed by
// the existing outer monitor; a late sample still fails closed.
func sampleGroupWith(anchor int, anchorExit bool, list func() ([]int, error), observe func(int) (sampledMember, error)) (groupSample, error) {
	return sampleGroupWithClock(anchor, anchorExit, list, observe, time.Now, time.Sleep)
}

func sampleGroupWithClock(anchor int, anchorExit bool, list func() ([]int, error), observe func(int) (sampledMember, error), now func() time.Time, pause func(time.Duration)) (groupSample, error) {
	return sampleGroupWithSources(anchor, anchorExit, list, observe, now, pause, nil, nil, nil)
}

// Lower proof seam. The native root supplies an advisory watch separately.
func sampleGroupWithIndependent(anchor int, anchorExit bool, list func() ([]int, error), observe func(int) (sampledMember, error), census func() (map[int]nativeGroupIdentity, error), absent func(int) error) (groupSample, error) {
	if census == nil || absent == nil {
		return groupSample{}, errors.New("independent group lifecycle sources required")
	}
	return sampleGroupWithSources(anchor, anchorExit, list, observe, time.Now, time.Sleep, census, absent, nil)
}

func sampleGroupWithSources(anchor int, anchorExit bool, list func() ([]int, error), observe func(int) (sampledMember, error), now func() time.Time, pause func(time.Duration), census func() (map[int]nativeGroupIdentity, error), absent func(int) error, watch *groupExitWatch) (groupSample, error) {
	ids, err := list()
	if err != nil {
		return groupSample{}, err
	}
	if !stableGroupSet(anchor, 0, ids, ids) {
		return groupSample{}, fmt.Errorf("invalid or unanchored group membership")
	}
	identities := make(map[int]sampledMember, len(ids))
	sample, err := sampleMembers(anchor, anchorExit, ids, list, observe, identities)
	if err == nil {
		if !sample.independent {
			if watch != nil {
				watch.arm(identities)
			}
			return sample, nil
		}
		// Replace the old independent bracket with one fresh monotonic
		// protocol; no extra proof started after a failed bracket.
		if census != nil {
			return proveMonotonicGroup(anchor, anchorExit, sample, identities, nil, list, observe, census, absent, now, watch)
		}
		return bracketGroupSample(anchor, 0, anchorExit, sample, identities, list, observe)
	}
	// Typed positive BSD exit identity followed by explicit sysctl
	// absence is eligible only for the separate full proof, not ESRCH.
	var memberErr *memberSampleError
	var hint *groupRemovalHint
	if census != nil && errors.As(err, &memberErr) && errors.As(memberErr.err, &hint) &&
		memberErr.pid != anchor && hint.id.pid == memberErr.pid {
		// Only an initial, not-yet-observed member can supply this hint.
		// A contradiction inside the existing exit-only recheck is final,
		// not permission to start another independent proof.
		if _, alreadyObserved := identities[memberErr.pid]; !alreadyObserved {
			return proveMonotonicGroup(anchor, anchorExit, sample, identities, hint, list, observe, census, absent, now, watch)
		}
	}
	if sample.independent {
		// No extra retry can repair an incomplete independent-state
		// proof (including its existing exit-only recheck). Preserve
		// the original absence retry only for ordinary partial samples.
		return incompleteGroupSample(sample), fmt.Errorf("independent group sample incomplete: %w", err)
	}
	var missing *memberSampleError
	if !errors.As(err, &missing) || missing.pid == anchor ||
		(!errors.Is(missing.err, syscall.ESRCH) && !errors.Is(missing.err, syscall.ENOENT)) {
		return incompleteGroupSample(sample), err
	}
	partial := sample
	fresh, waits, err := waitForGroupDisappearance(anchor, missing, ids, list, now, pause)
	if err != nil {
		return incompleteGroupSample(partial), err
	}
	identities = make(map[int]sampledMember, len(fresh))
	sample, err = sampleMembers(anchor, anchorExit, fresh, list, observe, identities)
	if err != nil {
		return incompleteGroupSample(partial, sample), fmt.Errorf("replacement group sample: %w", err)
	}
	sample, err = bracketGroupSample(anchor, missing.pid, anchorExit, sample, identities, list, observe)
	if err != nil {
		return incompleteGroupSample(partial, sample), fmt.Errorf("replacement bracket: %w", err)
	}
	sample.reconciledDisappearance = true
	sample.reconciledPartialRSS = max(partial.rss, partial.observedPartialRSS)
	sample.reconciledMembershipWaits = waits
	recordIncompletePass(&sample, partial)
	return sample, nil
}

// Require a second complete positive sample between exact anchored lists.
// No observation failure or state/membership change inside this proof can
// start a new disappearance or anchor retry. A historical exit RSS
// observation is separately exposed as a charge and age, not current RSS
// inferred from an exiting state.
func bracketGroupSample(anchor, missing int, anchorExit bool, first groupSample, identities map[int]sampledMember, list func() ([]int, error), observe func(int) (sampledMember, error)) (groupSample, error) {
	current, err := list()
	if err != nil {
		return incompleteGroupSample(first), fmt.Errorf("bracket membership recheck: %w", err)
	}
	if !stableGroupSet(anchor, missing, first.ids, current) {
		return incompleteGroupSample(first), fmt.Errorf("membership changed during bracketed sample")
	}
	// Only the new independent-state proof can monotonically observe an
	// exiting member become a proven same-identity zombie. The prior
	// absence-replacement proof retains its original strict state rule.
	second, secondIDs, transitioned, err := observeBracketPass(anchor, anchorExit, current, identities, missing == 0 && first.independent, observe)
	if err != nil {
		return incompleteGroupSample(first, second), err
	}
	final, err := list()
	if err != nil {
		return incompleteGroupSample(first, second), fmt.Errorf("bracket final membership: %w", err)
	}
	if !stableGroupSet(anchor, missing, first.ids, final) {
		return incompleteGroupSample(first, second), fmt.Errorf("membership changed during bracketed identity recheck")
	}
	if transitioned {
		// One required full post-transition observation, not a retry:
		// prove every transitioned zombie twice with matching identity
		// and provenance, preserve exit-only coverage and allow no
		// further transitions or membership changes.
		third, _, _, err := observeBracketPass(anchor, anchorExit, final, secondIDs, false, observe)
		if err != nil {
			return incompleteGroupSample(first, second, third), fmt.Errorf("post-transition proof: %w", err)
		}
		last, err := list()
		if err != nil {
			return incompleteGroupSample(first, second, third), fmt.Errorf("post-transition final membership: %w", err)
		}
		if !stableGroupSet(anchor, missing, first.ids, last) {
			return incompleteGroupSample(first, second, third), fmt.Errorf("membership changed during post-transition identity recheck")
		}
		// If both post-transition passes are complete current samples,
		// keep the larger one. If any exiting member still remains, the
		// final pass is a mixed-time observed charge and the earlier
		// charge is retained separately.
		age := max(first.maxExitAge, second.maxExitAge, third.maxExitAge)
		if second.exiting == 0 && third.rss < second.rss {
			third = second
		} else {
			recordPriorExitCharge(&third, second)
		}
		recordPriorExitCharge(&third, first)
		third.maxExitAge = age
		return third, nil
	}
	age := max(first.maxExitAge, second.maxExitAge)
	if first.exiting != 0 {
		// Never prefer a larger prior mixed-time charge over the final
		// observed membership/state/RSS sample. Retain the charge and
		// its historical measured subset separately, not as current RSS.
		recordPriorExitCharge(&second, first)
		second.maxExitAge = age
		return second, nil
	}
	// Both complete observed samples have positively measured live RSS.
	// Preserve the larger whole aggregate, never per-member maxima.
	if second.rss > first.rss {
		first = second
	}
	first.maxExitAge = age
	return first, nil
}

func recordPriorExitCharge(result *groupSample, prior groupSample) {
	// Saturation can arise only on an incomplete overflow path. The
	// measured exit subset and count remain diagnostic, not current RSS.
	charge := prior.rss
	if prior.observedPartialRSS == math.MaxUint64 {
		charge = math.MaxUint64
	}
	// These are separate observed maxima across passes, not values
	// necessarily from the same pass and never quantities to add.
	if prior.exiting != 0 {
		result.priorExitMixedRSS = max(result.priorExitMixedRSS, charge)
		result.priorExitRSS = max(result.priorExitRSS, prior.exitRSS)
		result.priorExiting = max(result.priorExiting, prior.exiting)
	}
	result.priorExitMixedRSS = max(result.priorExitMixedRSS, prior.priorExitMixedRSS)
	result.priorExitRSS = max(result.priorExitRSS, prior.priorExitRSS)
	result.priorExiting = max(result.priorExiting, prior.priorExiting)
}

func recordIncompletePass(result *groupSample, prior groupSample) {
	result.observedPartialRSS = max(result.observedPartialRSS, prior.rss, prior.observedPartialRSS)
	result.maxExitAge = max(result.maxExitAge, prior.maxExitAge)
	recordPriorExitCharge(result, prior)
}

// Do not publish any failed proof as a complete live/zombie/RSS sample,
// but never discard its positively measured subtotals or exit evidence.
// These separate charges still apply to the owner's resource checks.
func incompleteGroupSample(passes ...groupSample) groupSample {
	var result groupSample
	for _, pass := range passes {
		recordIncompletePass(&result, pass)
	}
	return result
}

func observeBracketPass(anchor int, anchorExit bool, ids []int, previous map[int]sampledMember, allowTransition bool, observe func(int) (sampledMember, error)) (groupSample, map[int]sampledMember, bool, error) {
	sample := groupSample{ids: ids}
	identities := make(map[int]sampledMember, len(ids))
	transitioned := false
	for _, pid := range ids {
		if pid == anchor && anchorExit {
			sample.anchorExited = true
			continue
		}
		old, ok := previous[pid]
		now, err := observe(pid)
		if err != nil {
			return sample, nil, false, fmt.Errorf("bracket identity recheck: %w", &memberSampleError{pid: pid, err: err})
		}
		// Positively observed RSS is a subtotal even if identity
		// continuity later fails. Invalid native evidence is never
		// added, and no contradictory pass is accepted as current.
		if err := addSampledMember(&sample, anchor, pid, now); err != nil {
			return sample, nil, false, err
		}
		if !ok {
			return sample, nil, false, fmt.Errorf("member identity absent from prior bracketed observation")
		}
		if !sameMemberEvidence(old, now) {
			if !allowTransition || !old.independent || !old.exiting ||
				!now.independent || !now.zombie || old.birth != now.birth {
				return sample, nil, false, fmt.Errorf("member identity/state/provenance changed during bracketed observation")
			}
			transitioned = true
		}
		identities[pid] = now
	}
	return sample, identities, transitioned, nil
}

const (
	maxDisappearanceWait      = 5 * time.Millisecond
	disappearancePollInterval = time.Millisecond
	maxDisappearanceWaits     = 4
)

// Darwin may briefly continue listing an unobservable exiting descendant
// while its parent reaps it. Permit a short, bounded wait in the original
// sampling interval only if the listed membership remains exactly the
// original anchored group. A still-listed unobservable member never counts
// as exited or zero RSS. If polling is needed, the one permitted membership
// change is removal of that exact numeric ID; any additional change is
// ambiguous and unreconciled. After absence, the caller still requires the
// complete two-pass observation and three-enumeration proof.
func waitForGroupDisappearance(anchor int, missing *memberSampleError, original []int, list func() ([]int, error), now func() time.Time, pause func(time.Duration)) ([]int, uint64, error) {
	deadline := now().Add(maxDisappearanceWait)
	fresh, err := list()
	if err != nil {
		return nil, 0, fmt.Errorf("member disappearance re-enumeration: %w", err)
	}
	if stableGroupSet(anchor, missing.pid, fresh, fresh) {
		return fresh, 0, nil
	}
	remaining := make([]int, 0, len(original)-1)
	for _, pid := range original {
		if pid != missing.pid {
			remaining = append(remaining, pid)
		}
	}
	var waits uint64
	for {
		if !stableGroupSet(anchor, 0, original, fresh) {
			return nil, waits, fmt.Errorf("ambiguous membership while disappearance unresolved: %w", missing)
		}
		left := deadline.Sub(now())
		if waits >= maxDisappearanceWaits || left <= 0 {
			return nil, waits, fmt.Errorf("member disappearance unresolved at wait cutoff: %w", missing)
		}
		pause(min(left, disappearancePollInterval))
		if !now().Before(deadline) {
			return nil, waits, fmt.Errorf("member disappearance unresolved at wait cutoff: %w", missing)
		}
		waits++
		fresh, err = list()
		if err != nil {
			return nil, waits, fmt.Errorf("member disappearance wait enumeration: %w", err)
		}
		if !now().Before(deadline) {
			return nil, waits, fmt.Errorf("member disappearance unresolved at wait cutoff: %w", missing)
		}
		if stableGroupSet(anchor, missing.pid, fresh, fresh) {
			if !stableGroupSet(anchor, missing.pid, remaining, fresh) {
				return nil, waits, fmt.Errorf("ambiguous other membership change during disappearance wait: %w", missing)
			}
			return fresh, waits, nil
		}
	}
}

// stableGroupSet requires exactly the same bounded, valid full membership,
// anchored by the unreaped child, and the failed member remains absent.
func stableGroupSet(anchor, missing int, left, right []int) bool {
	if len(left) == 0 || len(left) > runner.MaxGroupMembers || len(left) != len(right) {
		return false
	}
	seen := make(map[int]bool, len(left))
	for _, pid := range left {
		if pid <= 0 || pid == missing || seen[pid] {
			return false
		}
		seen[pid] = true
	}
	if !seen[anchor] {
		return false
	}
	for _, pid := range right {
		if !seen[pid] {
			return false
		}
		delete(seen, pid)
	}
	return len(seen) == 0
}

func sampleMembers(anchor int, anchorExit bool, ids []int, list func() ([]int, error), observe func(int) (sampledMember, error), identities map[int]sampledMember) (groupSample, error) {
	var sample groupSample
	sample.ids = ids
	found := false
	var exitedBirths map[int]memberBirth
	for _, pid := range ids {
		// On Darwin the unreaped zombie can be listed in the group while
		// proc_pidinfo returns ESRCH. Direct-child waitid(WNOWAIT) is an
		// independent positive exit observation for this one owned anchor.
		if pid == anchor && anchorExit {
			found = true
			sample.anchorExited = true
			continue
		}
		obs, err := observe(pid)
		if err != nil {
			return sample, &memberSampleError{pid: pid, err: err}
		}
		if err := addSampledMember(&sample, anchor, pid, obs); err != nil {
			return sample, err
		}
		identities[pid] = obs
		if pid == anchor {
			found = true
		}
		if obs.zombie && pid != anchor {
			if exitedBirths == nil {
				exitedBirths = make(map[int]memberBirth)
			}
			exitedBirths[pid] = obs.birth
		}
	}
	if !found {
		return sample, fmt.Errorf("unreaped group anchor absent from list")
	}
	// A descendant could have spawned another member and exited after
	// the first enumeration. Preserve the independent exit-only recheck
	// before allowing cleanup even on the replacement sample.
	if anchorExit && sample.live == 0 {
		current, err := list()
		if err != nil {
			return sample, err
		}
		var recheck groupSample
		if err := confirmExitOnlyGroup(anchor, exitedBirths, current, func(pid int) (memberBirth, bool, error) {
			obs, err := observe(pid)
			if err != nil {
				return memberBirth{}, false, err
			}
			if err := addSampledMember(&recheck, anchor, pid, obs); err != nil {
				return memberBirth{}, false, err
			}
			old, ok := identities[pid]
			if !ok || !sameMemberEvidence(old, obs) {
				return memberBirth{}, false, fmt.Errorf("exit-only state/provenance changed")
			}
			// If independent evidence was used here, the same evidence
			// was already present in the first pass and requires the
			// strict full bracket before the sample may be accepted.
			return obs.birth, obs.zombie, nil
		}); err != nil {
			recordIncompletePass(&sample, recheck)
			return sample, err
		}
	}
	return sample, nil
}

type memberBirth struct{ sec, usec uint64 }

func confirmExitOnlyGroup(anchor int, exited map[int]memberBirth, current []int, observe func(int) (memberBirth, bool, error)) error {
	found := false
	for _, pid := range current {
		if pid == anchor {
			found = true
			continue
		}
		old, seen := exited[pid]
		if !seen {
			return fmt.Errorf("new group member after exit-only observation")
		}
		// Numeric membership equality is not enough: a previously
		// observed zombie could be reaped and a last-live descendant
		// could create another member reusing that PID. Check birth
		// and exit again for every still-listed non-anchor member.
		now, zombie, err := observe(pid)
		if err != nil {
			return &memberSampleError{pid: pid, err: err}
		}
		if old != now || !zombie {
			return fmt.Errorf("group member birth or exit changed after exit-only observation")
		}
	}
	if !found {
		return fmt.Errorf("unreaped group anchor absent from final list")
	}
	return nil
}

// HostPressure observes the Darwin native level, not free bytes or summed RSS.
// If the current host's native facility is unavailable or an unknown level
// appears, callers must not admit work based on a guessed level.
type HostPressure struct {
	Level      int
	Known      bool
	Normal     bool
	Diagnostic string
}

func classifyPressure(level int) HostPressure {
	switch level {
	case 1:
		return HostPressure{Level: level, Known: true, Normal: true}
	case 2, 4:
		return HostPressure{Level: level, Known: true, Diagnostic: "host memory pressure"}
	default:
		return HostPressure{Level: level, Diagnostic: "unknown host memory-pressure level"}
	}
}

func ObserveHostPressure() HostPressure {
	level := int(C.pressure_level())
	if level < 0 {
		return HostPressure{Diagnostic: fmt.Sprintf("native pressure observation unavailable: %v", syscall.Errno(-level))}
	}
	return classifyPressure(level)
}

// RequireHostPressure is the native admission prerequisite. Isolated
// qualification fixtures may exercise process primitives separately, but no
// application readiness claim can bypass this actual native observation.
func RequireHostPressure() error {
	p := ObserveHostPressure()
	if !p.Known || !p.Normal {
		return fmt.Errorf("runner: host pressure not qualified: %s", p.Diagnostic)
	}
	return nil
}
