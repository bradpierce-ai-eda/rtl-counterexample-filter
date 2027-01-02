//go:build darwin && arm64 && cgo

package darwin

/*
#include <errno.h>
#include <libproc.h>
#include <mach/mach_time.h>
#include <stdint.h>
#include <stdlib.h>
#include <sys/proc.h>
#include <sys/proc_info.h>
#include <sys/resource.h>
#include <sys/sysctl.h>

// An explicit absence result is distinct from a malformed/denied observation.
// Only the exact expected native representation counts as a successful read.
struct group_identity {
    int pid, pgid, state, inexit;
    uint64_t sec, usec;
};
struct group_task {
    struct group_identity id;
    uint64_t rss;
};
struct group_usage {
    uint64_t start, exit, rss, age_ns;
};

static struct group_identity group_bsd_identity(struct proc_bsdinfo b) {
    return (struct group_identity){(int)b.pbi_pid, (int)b.pbi_pgid,
        (int)b.pbi_status, !!(b.pbi_flags & PROC_FLAG_INEXIT),
        b.pbi_start_tvsec, b.pbi_start_tvusec};
}

static int group_read_bsd(int pid, int include_zombie, struct group_identity *out) {
    struct proc_bsdinfo b = {0};
    errno = 0;
    int n = proc_pidinfo(pid, PROC_PIDTBSDINFO, include_zombie ? 1 : 0, &b, sizeof(b));
    if (n != sizeof(b)) {
        // Partial records must never become disappearance evidence.
        if (n == 0 && (errno == ESRCH || errno == ENOENT)) return 1;
        return -(n <= 0 && errno ? errno : EIO);
    }
    *out = group_bsd_identity(b);
    return 0;
}

static int group_read_task(int pid, struct group_task *out) {
    struct proc_taskallinfo a = {0};
    errno = 0;
    int n = proc_pidinfo(pid, PROC_PIDTASKALLINFO, 0, &a, sizeof(a));
    if (n != sizeof(a)) {
        if (n == 0 && (errno == ESRCH || errno == ENOENT)) return 1;
        return -(n <= 0 && errno ? errno : EIO);
    }
    out->id = group_bsd_identity(a.pbsd);
    out->rss = a.ptinfo.pti_resident_size;
    return 0;
}

static int group_read_sysctl(int pid, struct group_identity *out) {
    struct kinfo_proc k = {0};
    int mib[] = {CTL_KERN, KERN_PROC, KERN_PROC_PID, pid};
    size_t n = sizeof(k);
    errno = 0;
    if (sysctl(mib, 4, &k, &n, NULL, 0) != 0) return -(errno ? errno : EIO);
    if (n == 0) return 1;
    if (n != sizeof(k) || k.kp_proc.p_starttime.tv_sec <= 0 ||
        k.kp_proc.p_starttime.tv_usec < 0 || k.kp_proc.p_starttime.tv_usec >= 1000000) return -EIO;
    *out = (struct group_identity){k.kp_proc.p_pid, k.kp_eproc.e_pgid,
        k.kp_proc.p_stat, !!(k.kp_proc.p_flag & P_WEXIT),
        (uint64_t)k.kp_proc.p_starttime.tv_sec, (uint64_t)k.kp_proc.p_starttime.tv_usec};
    return 0;
}

// Independent bounded full group census. Reject truncation and malformed
// records; a numeric set alone does not give identity or exit evidence.
static int group_read_census(int group, struct group_identity *out, int capacity) {
    if (capacity < 2 || capacity > 257) return -EINVAL;
    struct kinfo_proc *ks = calloc((size_t)capacity, sizeof(*ks));
    if (!ks) return -ENOMEM;
    int mib[] = {CTL_KERN, KERN_PROC, KERN_PROC_PGRP, group};
    size_t n = (size_t)capacity * sizeof(*ks);
    errno = 0;
    if (sysctl(mib, 4, ks, &n, NULL, 0) != 0) {
        int e = errno ? errno : EIO;
        free(ks);
        return -e;
    }
    if (!n || n % sizeof(*ks) || n >= (size_t)capacity * sizeof(*ks)) {
        free(ks);
        return -EIO;
    }
    int count = (int)(n / sizeof(*ks));
    for (int i = 0; i < count; ++i) {
        struct kinfo_proc k = ks[i];
        if (k.kp_proc.p_starttime.tv_sec <= 0 ||
            k.kp_proc.p_starttime.tv_usec < 0 ||
            k.kp_proc.p_starttime.tv_usec >= 1000000) {
            free(ks);
            return -EIO;
        }
        out[i] = (struct group_identity){k.kp_proc.p_pid, k.kp_eproc.e_pgid,
            k.kp_proc.p_stat, !!(k.kp_proc.p_flag & P_WEXIT),
            (uint64_t)k.kp_proc.p_starttime.tv_sec, (uint64_t)k.kp_proc.p_starttime.tv_usec};
    }
    free(ks);
    return count;
}

static int group_read_usage(int pid, struct group_usage *out) {
    struct rusage_info_v0 u = {0};
    errno = 0;
    if (proc_pid_rusage(pid, RUSAGE_INFO_V0, (rusage_info_t *)&u) != 0)
        return -(errno ? errno : EIO);
    if (!u.ri_proc_start_abstime || !u.ri_resident_size) return -EIO;
    uint64_t age = 0;
    if (u.ri_proc_exit_abstime) {
        uint64_t now = mach_absolute_time();
        mach_timebase_info_data_t tb = {0};
        if (u.ri_proc_exit_abstime < u.ri_proc_start_abstime || u.ri_proc_exit_abstime > now ||
            mach_timebase_info(&tb) != KERN_SUCCESS || !tb.numer || !tb.denom) return -EIO;
        __uint128_t ns = ((__uint128_t)(now - u.ri_proc_exit_abstime) * tb.numer) / tb.denom;
        if (ns > INT64_MAX) return -EOVERFLOW;
        age = (uint64_t)ns;
    }
    *out = (struct group_usage){u.ri_proc_start_abstime, u.ri_proc_exit_abstime,
        u.ri_resident_size, age};
    return 0;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// A positive absence from the typed API is not exit authority. It can only
// permit the existing independently re-enumerated group disappearance proof.
var errGroupNativeAbsent = errors.New("native identity absent")

type nativeGroupIdentity struct {
	pid, group, state int
	inexit            bool
	birth             memberBirth
}

type nativeGroupTask struct {
	id  nativeGroupIdentity
	rss uint64
}

type nativeGroupUsage struct {
	start, exit, rss uint64
	age              time.Duration
}

const groupZombieState = int(C.SZOMB)

func groupNativeResult(code C.int, name string) error {
	if code == 0 {
		return nil
	}
	if code == 1 {
		return errGroupNativeAbsent
	}
	// Deliberately do not wrap ESRCH/ENOENT from failed native calls. Only
	// explicitly eligible dual absence may reach the old replacement proof.
	return fmt.Errorf("%s: %v", name, syscall.Errno(-code))
}

func typedGroupIdentity(c C.struct_group_identity) nativeGroupIdentity {
	return nativeGroupIdentity{
		pid: int(c.pid), group: int(c.pgid), state: int(c.state), inexit: c.inexit != 0,
		birth: memberBirth{uint64(c.sec), uint64(c.usec)},
	}
}

func readGroupBSD(pid int, includeZombie bool) (nativeGroupIdentity, error) {
	var c C.struct_group_identity
	var flag C.int
	if includeZombie {
		flag = 1
	}
	err := groupNativeResult(C.group_read_bsd(C.int(pid), flag, &c), "libproc BSD identity")
	return typedGroupIdentity(c), err
}

func readGroupTask(pid int) (nativeGroupTask, error) {
	var c C.struct_group_task
	err := groupNativeResult(C.group_read_task(C.int(pid), &c), "libproc task observation")
	return nativeGroupTask{typedGroupIdentity(c.id), uint64(c.rss)}, err
}

func readGroupSysctl(pid int) (nativeGroupIdentity, error) {
	var c C.struct_group_identity
	err := groupNativeResult(C.group_read_sysctl(C.int(pid), &c), "independent KERN_PROC_PID identity")
	return typedGroupIdentity(c), err
}

func readGroupCensus(group int) (map[int]nativeGroupIdentity, error) {
	var raw [runner.MaxGroupMembers + 1]C.struct_group_identity
	n := int(C.group_read_census(C.int(group), &raw[0], C.int(len(raw))))
	if n <= 0 || n >= len(raw) {
		return nil, fmt.Errorf("independent KERN_PROC_PGRP census unavailable: %v", syscall.Errno(-n))
	}
	ids := make(map[int]nativeGroupIdentity, n)
	for _, entry := range raw[:n] {
		id := typedGroupIdentity(entry)
		if !validGroupIdentity(id, id.pid, group) {
			return nil, errors.New("invalid independent group census identity")
		}
		if _, duplicate := ids[id.pid]; duplicate {
			return nil, errors.New("duplicate independent group census identity")
		}
		ids[id.pid] = id
	}
	return ids, nil
}

// A removal proof requires explicit absence from BOTH per-PID sources.
// Even a positive zombie here is not absence.
func confirmGroupAbsent(pid int) error {
	_, bErr := readGroupBSD(pid, true)
	_, kErr := readGroupSysctl(pid)
	if errors.Is(bErr, errGroupNativeAbsent) && errors.Is(kErr, errGroupNativeAbsent) {
		return nil
	}
	return fmt.Errorf("dual per-PID absence not established: BSD=%v, sysctl=%v", bErr, kErr)
}

// This error is a typed eligibility fact, NOT an ESRCH, a zombie
// classification, or a complete current measurement.
type groupRemovalHint struct {
	id nativeGroupIdentity
	// A later positive same-birth zombie permits a fresh independent
	// proof including a still-listed, independently measured zombie.
	stillListed bool
}

func (e *groupRemovalHint) Error() string {
	if e.stillListed {
		return "positive same-birth forward zombie transition between independent reads"
	}
	return "positive exiting or zombie BSD identity followed by explicit independent absence"
}

func readGroupUsage(pid int) (nativeGroupUsage, error) {
	var c C.struct_group_usage
	err := groupNativeResult(C.group_read_usage(C.int(pid), &c), "native rusage observation")
	return nativeGroupUsage{uint64(c.start), uint64(c.exit), uint64(c.rss), time.Duration(c.age_ns)}, err
}

type nativeGroupReads struct {
	bsd    func(int, bool) (nativeGroupIdentity, error)
	task   func(int) (nativeGroupTask, error)
	sysctl func(int) (nativeGroupIdentity, error)
	usage  func(int) (nativeGroupUsage, error)
}

func observeGroupMember(pid, group int) (sampledMember, error) {
	return observeGroupMemberWith(pid, group, nativeGroupReads{readGroupBSD, readGroupTask, readGroupSysctl, readGroupUsage})
}

func validGroupIdentity(id nativeGroupIdentity, pid, group int) bool {
	// The current Darwin SDK declares SIDL through SZOMB (1..5).
	return pid > 0 && group > 0 && id.pid == pid && id.group == group &&
		id.birth.sec > 0 && id.birth.usec < 1_000_000 && id.state >= 1 && id.state <= groupZombieState
}

func sameGroupBirth(a, b nativeGroupIdentity) bool {
	return a.pid == b.pid && a.group == b.group && a.birth == b.birth
}

func sameGroupState(a, b nativeGroupIdentity) bool {
	return sameGroupBirth(a, b) && a.state == b.state && a.inexit == b.inexit
}

// Preserve the original positive current task RSS path, including its birth
// binding. A malformed or denied primary result never grants fallback.
func observeGroupMemberWith(pid, group int, reads nativeGroupReads) (sampledMember, error) {
	var prior *nativeGroupIdentity
	first, err := reads.bsd(pid, false)
	if err == nil {
		if !validGroupIdentity(first, pid, group) {
			return sampledMember{}, fmt.Errorf("primary group birth/state mismatch")
		}
		prior = &first
		if first.state != groupZombieState {
			task, taskErr := reads.task(pid)
			if taskErr == nil {
				if !validGroupIdentity(task.id, pid, group) || !sameGroupBirth(first, task.id) {
					return sampledMember{}, fmt.Errorf("primary task identity changed")
				}
				if task.id.state != groupZombieState {
					if task.rss == 0 {
						return sampledMember{}, fmt.Errorf("primary live RSS unmeasured")
					}
					// This is actual task measurement, even if exit has
					// begun; no historical rusage was substituted.
					return sampledMember{birth: task.id.birth, rss: task.rss}, nil
				}
				prior = &task.id // never subsequently accept live resurrection
			} else if !errors.Is(taskErr, errGroupNativeAbsent) {
				return sampledMember{}, fmt.Errorf("primary group task failed: %v", taskErr)
			}
		}
	} else if !errors.Is(err, errGroupNativeAbsent) {
		return sampledMember{}, fmt.Errorf("primary group identity failed: %v", err)
	}

	return independentGroupMember(pid, group, prior, reads)
}

func independentGroupMember(pid, group int, prior *nativeGroupIdentity, reads nativeGroupReads) (sampledMember, error) {
	// Independent KERN_PROC_PID and libproc zombie-inclusive state must both
	// confirm the current exact identity. A same-birth earlier live state is
	// compatible with transition to an exiting state, never the reverse.
	b, bErr := reads.bsd(pid, true)
	k, kErr := reads.sysctl(pid)
	if errors.Is(bErr, errGroupNativeAbsent) && errors.Is(kErr, errGroupNativeAbsent) {
		return sampledMember{}, fmt.Errorf("dual native identity absence: %w", syscall.ESRCH)
	}
	if bErr != nil || kErr != nil {
		// Exact positive BSD followed in time by explicit zero-length
		// KERN_PROC_PID can be a reap between sources. Only a validated
		// exiting/zombie birth consistent with any primary observation
		// permits the separate full monotonic-removal proof. Never accept
		// reverse-order absence, a denied/malformed result, or a live
		// non-exiting identity as a removal hint.
		if bErr == nil && errors.Is(kErr, errGroupNativeAbsent) &&
			validGroupIdentity(b, pid, group) && (b.state == groupZombieState || b.inexit) &&
			(prior == nil || sameGroupBirth(*prior, b) &&
				(prior.state != groupZombieState || b.state == groupZombieState)) {
			return sampledMember{}, &groupRemovalHint{id: b}
		}
		return sampledMember{}, fmt.Errorf("independent group state unavailable: BSD=%v, sysctl=%v", bErr, kErr)
	}
	if !validGroupIdentity(b, pid, group) || !validGroupIdentity(k, pid, group) || !sameGroupBirth(b, k) ||
		(prior != nil && (!sameGroupBirth(*prior, b) || (prior.state == groupZombieState && b.state != groupZombieState))) {
		return sampledMember{}, fmt.Errorf("independent group identity contradiction")
	}
	if b.state == groupZombieState && k.state == groupZombieState {
		// The outer group proof reobserves every member, including this
		// independent positive zombie; no unmeasured live RSS is waived.
		return sampledMember{birth: b.birth, zombie: true, independent: true}, nil
	}
	if b.state != groupZombieState && k.state == groupZombieState {
		// Ordered positive same-birth transition is not yet a corroborated
		// zombie. The fixed fresh proof must independently measure it,
		// or establish positive dual absence.
		return sampledMember{}, &groupRemovalHint{id: k, stillListed: true}
	}
	if b.state == groupZombieState || k.state == groupZombieState || !b.inexit || !k.inexit {
		return sampledMember{}, fmt.Errorf("independent state is not a corroborated exit transition")
	}
	// Both independently identified the same non-zombie exiting process.
	// Two immutable, positive exit snapshots bracketed by identical identity
	// observations bind the opaque timestamp token to the exact birth. This
	// is actual historical RSS, not an instantaneous sample or a hard bound.
	u, uErr := reads.usage(pid)
	v, vErr := reads.usage(pid)
	b2, b2Err := reads.bsd(pid, true)
	k2, k2Err := reads.sysctl(pid)
	if uErr != nil || vErr != nil || b2Err != nil || k2Err != nil {
		return sampledMember{}, fmt.Errorf("exit measurement verification unavailable: %v %v %v %v", uErr, vErr, b2Err, k2Err)
	}
	if !validGroupIdentity(b2, pid, group) || !validGroupIdentity(k2, pid, group) ||
		!sameGroupBirth(b, b2) || !sameGroupBirth(k, k2) ||
		b2.state == groupZombieState || k2.state == groupZombieState || !b2.inexit || !k2.inexit ||
		u.start == 0 || u.exit == 0 || u.exit < u.start || u.rss == 0 || u.age < 0 ||
		u.start != v.start || u.exit != v.exit || u.rss != v.rss || v.age < u.age {
		return sampledMember{}, fmt.Errorf("exit measurement identity/state/stamp contradiction")
	}
	return sampledMember{birth: b.birth, exiting: true, independent: true, rss: u.rss,
		opaqueStart: u.start, exitStamp: u.exit, exitAge: v.age}, nil
}
