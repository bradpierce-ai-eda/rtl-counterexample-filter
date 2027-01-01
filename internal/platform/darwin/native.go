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
	return info.si_pid == pid ? 1 : -EIO;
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
	"fmt"
	"math"
	"os"
	"syscall"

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

func sampleGroup(anchor int, anchorExit bool) (groupSample, error) {
	var sample groupSample
	ids, err := groupIDs(anchor)
	if err != nil {
		return sample, err
	}
	sample.ids = ids
	found := false
	for _, pid := range ids {
		// On Darwin the unreaped zombie can be listed in the group while
		// proc_pidinfo returns ESRCH. Direct-child waitid(WNOWAIT) is an
		// independent positive exit observation for this one owned anchor.
		if pid == anchor && anchorExit {
			found = true
			sample.anchorExited = true
			continue
		}
		obs, err := observeMember(pid, anchor)
		if err != nil {
			return sample, &memberSampleError{pid: pid, err: err}
		}
		if pid == anchor {
			found = true
			sample.anchorExited = obs.zombie != 0
		}
		if obs.zombie != 0 {
			continue
		}
		sample.live++
		rss := uint64(obs.rss)
		if rss > math.MaxUint64-sample.rss {
			return sample, fmt.Errorf("RSS aggregate overflow")
		}
		sample.rss += rss
	}
	if !found {
		return sample, fmt.Errorf("unreaped group anchor absent from list")
	}
	return sample, nil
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

type childIdentity struct {
	pid, group int
	sec, usec  uint64
}

func bindChild(pid, group int) (childIdentity, error) {
	exited, err := observeExit(pid)
	if err != nil {
		return childIdentity{}, err
	}
	if exited {
		return childIdentity{}, fmt.Errorf("owned child exited before live birth observation")
	}
	obs, err := observeMember(pid, group)
	if err != nil {
		return childIdentity{}, err
	}
	if obs.zombie != 0 {
		return childIdentity{}, fmt.Errorf("owned child not live at birth observation")
	}
	return childIdentity{pid: pid, group: group, sec: uint64(obs.start_sec), usec: uint64(obs.start_usec)}, nil
}

func sampleChild(id childIdentity) (exited bool, rss uint64, err error) {
	if id.pid <= 0 || id.group <= 0 {
		return false, 0, fmt.Errorf("missing owned child identity")
	}
	exited, err = observeExit(id.pid)
	if err != nil || exited {
		return exited, 0, err
	}
	obs, err := observeMember(id.pid, id.group)
	if err != nil {
		return false, 0, err
	}
	if uint64(obs.start_sec) != id.sec || uint64(obs.start_usec) != id.usec {
		return false, 0, fmt.Errorf("owned child birth identity changed")
	}
	if obs.zombie != 0 {
		// Need the direct-owner exit fact rather than a state bit alone.
		return false, 0, fmt.Errorf("owned child exited during native sample")
	}
	return false, uint64(obs.rss), nil
}

func signalChild(id childIdentity, signal syscall.Signal) error {
	exited, _, err := sampleChild(id)
	if err != nil || exited {
		return err
	}
	return syscall.Kill(id.pid, signal)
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
