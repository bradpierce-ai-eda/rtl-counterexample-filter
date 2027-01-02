//go:build linux && (amd64 || arm64)

package linux

import (
	"fmt"
	"math"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Linux UAPI clock ID (linux/time.h): CLOCK_THREAD_CPUTIME_ID = 3.
// No process clock, tracing privilege, scheduler settings or helper process.
const clockThreadCPUTimeID = 3

func threadCPUTimeNS() (int64, error) {
	var ts syscall.Timespec
	_, _, errno := syscall.Syscall(syscall.SYS_CLOCK_GETTIME, clockThreadCPUTimeID, uintptr(unsafe.Pointer(&ts)), 0)
	if errno != 0 {
		return 0, errno
	}
	if ts.Sec < 0 || ts.Nsec < 0 || ts.Nsec >= 1_000_000_000 || ts.Sec > (math.MaxInt64-ts.Nsec)/1_000_000_000 {
		return 0, errV2Scope
	}
	return ts.Sec*1_000_000_000 + ts.Nsec, nil
}

// Stamp uses the V1 origin and refuses a timestamp without an actual Go
// monotonic component. It never imputes a missing reading from another clock.
func (r *vRecorder) v2Stamp(dst *int64) bool {
	offset, ok := r.offset(time.Now())
	if ok {
		*dst = offset
	} else {
		r.current.V2.Flags |= v2Invalid
	}
	return ok
}

// Preserve the earliest known failure on a diagnostic unwind. Its purpose
// is solely to prevent extra unlock bookkeeping from moving the existing
// failAt cleanup clock later; accepted authority still uses the original
// complete observation/guard clock.
func (r *vRecorder) noteV2Fault() {
	if r.v2FaultAt.IsZero() {
		r.v2FaultAt = time.Now()
	}
}

func v2TID() uint32 {
	tid := syscall.Gettid()
	if tid <= 0 || uint64(tid) > math.MaxUint32 {
		return 0
	}
	return uint32(tid)
}

// Called only for an explicitly armed diagnostic after the original proof
// start and vPhaseScopes boundary. The actual lock supplies the continuity
// guarantee until the end reading; matching endpoint TIDs alone cannot.
// Install the caller's abort defer before invoking this function.
func v2ScopeBegin(r *vRecorder) (err error) {
	if r == nil || !r.v2Enabled {
		return errV2Scope
	}
	m := &r.current.V2
	if !r.active || r.prepared || r.current.Invalid || r.current.Phase != vPhaseScopes || m.Flags != 0 {
		m.Flags |= v2Invalid
		r.noteV2Fault()
		return errV2Scope
	}
	runtime.LockOSThread()
	m.Flags |= v2Pin
	defer func() {
		// Failed acquisition of essential measurement must not leave the
		// diagnostic goroutine pinned, even when Begin itself is refused.
		if err != nil {
			m.Flags |= v2Invalid
			r.noteV2Fault()
			v2ScopeAbort(r)
		}
	}()
	m.TIDStart = v2TID()
	if m.TIDStart == 0 {
		return errV2Scope
	}
	before := r.v2Stamp(&m.StartBeforeNS)
	cpu, e := threadCPUTimeNS()
	after := r.v2Stamp(&m.StartAfterNS)
	if e != nil {
		r.noteV2Fault()
		return fmt.Errorf("%w: starting clock: %v", errV2Scope, e)
	}
	if !before || !after || m.StartBeforeNS < r.phaseStart || m.StartAfterNS < m.StartBeforeNS {
		return errV2Scope
	}
	m.CPUStartNS = cpu
	m.Flags |= v2StartKnown
	return nil
}

// Called immediately after the unchanged original scope sweep. Every fallible
// measurement and unlocking operation happens before the host phase and sole
// existing final full-proof guard clock. No diagnostic authority is added.
func v2ScopeEnd(r *vRecorder) (err error) {
	if r == nil || !r.v2Enabled {
		return errV2Scope
	}
	m := &r.current.V2
	defer func() {
		if err != nil {
			m.Flags |= v2Invalid
			r.noteV2Fault()
		}
		v2ScopeAbort(r)
		if err == nil && !m.complete(r.phaseStart, m.UnlockAfterNS) {
			m.Flags |= v2Invalid
			r.noteV2Fault()
			err = errV2Scope
		}
	}()
	if !r.active || r.prepared || r.current.Invalid || r.current.Phase != vPhaseScopes || m.Flags != v2Pin|v2StartKnown || r.current.ScopeInProgressOrdinal != 0 {
		return errV2Scope
	}
	before := r.v2Stamp(&m.EndBeforeNS)
	cpu, e := threadCPUTimeNS()
	after := r.v2Stamp(&m.EndAfterNS)
	m.TIDEnd = v2TID()
	if e != nil {
		r.noteV2Fault()
		return fmt.Errorf("%w: ending clock: %v", errV2Scope, e)
	}
	if !before || !after || m.TIDEnd == 0 || m.EndBeforeNS < m.StartAfterNS || m.EndAfterNS < m.EndBeforeNS {
		return errV2Scope
	}
	m.CPUEndNS = cpu
	m.Flags |= v2EndKnown
	return nil
}

// Idempotent for the actual sampling path. If a native source refuses during
// the sweep, preserve its original error and only balance the pin; never
// fabricate an end CPU sample for an unfinished source observation. This
// defer runs inside the original observation before its refusal/fault receipt.
func v2ScopeAbort(r *vRecorder) {
	if r == nil || !r.v2Enabled {
		return
	}
	m := &r.current.V2
	if m.Flags&v2Pin == 0 || m.Flags&v2Unlocked != 0 {
		return
	}
	runtime.UnlockOSThread()
	m.Flags |= v2Unlocked
	if r.v2Stamp(&m.UnlockAfterNS) && (m.UnlockAfterNS < r.phaseStart ||
		m.UnlockAfterNS < m.StartBeforeNS || m.UnlockAfterNS < m.StartAfterNS ||
		m.UnlockAfterNS < m.EndBeforeNS || m.UnlockAfterNS < m.EndAfterNS) {
		m.Flags |= v2Invalid
	}
}
