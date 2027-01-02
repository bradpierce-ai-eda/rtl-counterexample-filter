// Package lifecycle provides a cooperative fence for trusted native process
// owners' launch and reap transitions. Distinct owners share mutation
// leases; an observer's exclusive lease excludes all such transitions without
// serializing owners against each other. A lease is only coordination. Neither
// the file nor a lease is process identity, liveness, RSS or cleanup evidence.
package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Binding identifies the root-created, private gate file. It may be conveyed
// to trusted participants; every participant must open its own descriptor.
type Binding struct {
	Path   string
	Device uint64
	Inode  uint64
}

const (
	GateName = "lifecycle-gate"
	// OwnerWait bounds coordination acquisition, within the original context.
	// It does not extend any process or qualification deadline.
	OwnerWait = 5 * time.Millisecond
	ownerPoll = time.Millisecond
)

var (
	ErrBusy        = errors.New("lifecycle: owner coordination unavailable within bound")
	ErrUnsupported = errors.New("lifecycle: native gate unavailable on this platform")
)

// acquireOwner bounds acquisition attempts, not the operation protected by a
// lease. OS/scheduler stalls cannot be made real-time here; a success returned
// after the earlier of context and gate deadlines is instead released/rejected.
// No retries are allowed on observer acquisition or on malformed gates.
func acquireOwner(
	ctx context.Context,
	now func() time.Time,
	pause func(context.Context, time.Duration) error,
	try func() (func() error, bool, error),
) (func() error, error) {
	if ctx == nil {
		return nil, errors.New("lifecycle: missing owner context")
	}
	stop := now().Add(OwnerWait)
	if deadline, ok := ctx.Deadline(); ok && deadline.Before(stop) {
		stop = deadline
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !now().Before(stop) {
			return nil, ErrBusy
		}
		release, busy, err := try()
		if err != nil {
			return nil, err
		}
		if !busy {
			// A delayed acquisition cannot authorize work beyond its budget.
			late := ctx.Err()
			if late == nil && !now().Before(stop) {
				late = ErrBusy
			}
			if release == nil {
				return nil, errors.New("lifecycle: acquisition returned no release")
			}
			if late != nil {
				return nil, errors.Join(late, release())
			}
			return release, nil
		}
		remaining := stop.Sub(now())
		if remaining <= 0 {
			return nil, ErrBusy
		}
		if err := pause(ctx, min(ownerPoll, remaining)); err != nil {
			return nil, fmt.Errorf("lifecycle: owner coordination interrupted: %w", err)
		}
	}
}

func pause(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
