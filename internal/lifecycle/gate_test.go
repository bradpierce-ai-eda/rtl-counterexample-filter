package lifecycle

import (
	"context"
	"errors"
	"testing"
	"time"
)

// The fake clock tests are schedule independent. They are about acquisition
// policy, not proof of the actual Darwin advisory-lock semantics.
func TestOwnerBoundedAcquisition(t *testing.T) {
	start := time.Now()
	clock := start
	now := func() time.Time { return clock }
	pause := func(_ context.Context, d time.Duration) error {
		if d <= 0 || d > ownerPoll {
			t.Fatalf("unexpected wait %s", d)
		}
		clock = clock.Add(d)
		return nil
	}
	attempts := 0
	busy := func() (func() error, bool, error) { attempts++; return nil, true, nil }
	if lease, err := acquireOwner(context.Background(), now, pause, busy); lease != nil || !errors.Is(err, ErrBusy) {
		t.Fatal("persistent contention must fail", err)
	}
	if elapsed := clock.Sub(start); elapsed != OwnerWait || attempts != int(OwnerWait/ownerPoll) {
		t.Fatalf("attempts=%d elapsed=%s", attempts, elapsed)
	}

	clock = start
	attempts = 0
	ctx, cancel := context.WithDeadline(context.Background(), start.Add(2*time.Millisecond))
	defer cancel()
	// Preserve exact deadline independently of real scheduler timing.
	ctxFake := deadlineFixture{Context: context.Background(), deadline: start.Add(2 * time.Millisecond)}
	if lease, err := acquireOwner(ctxFake, now, pause, busy); lease != nil || !errors.Is(err, ErrBusy) {
		t.Fatal("earlier deadline must stop contention", err)
	}
	if elapsed := clock.Sub(start); elapsed != 2*time.Millisecond || attempts != 2 {
		t.Fatalf("attempts=%d elapsed=%s", attempts, elapsed)
	}
	cancel()
	attempts = 0
	if lease, err := acquireOwner(ctx, now, pause, busy); lease != nil || err == nil || attempts != 0 {
		t.Fatal("cancelled context must not acquire", err, attempts)
	}
}

type deadlineFixture struct {
	context.Context
	deadline time.Time
}

func (d deadlineFixture) Deadline() (time.Time, bool) { return d.deadline, true }

func TestOwnerRejectsLateSuccessAndMalformed(t *testing.T) {
	t0 := time.Now()
	clock := t0
	now := func() time.Time { return clock }
	noPause := func(_ context.Context, _ time.Duration) error {
		t.Fatal("nonbusy result must not retry")
		return nil
	}
	releases := 0
	lateRelease := errors.New("release failure")
	late := func() (func() error, bool, error) {
		clock = clock.Add(OwnerWait + time.Millisecond)
		return func() error { releases++; return lateRelease }, false, nil
	}
	if lease, err := acquireOwner(context.Background(), now, noPause, late); lease != nil || !errors.Is(err, ErrBusy) || !errors.Is(err, lateRelease) || releases != 1 {
		t.Fatal("late acquisition must release and fail", err, releases)
	}
	clock = t0
	malformed := errors.New("malformed gate")
	if lease, err := acquireOwner(context.Background(), now, noPause, func() (func() error, bool, error) {
		return nil, false, malformed
	}); lease != nil || !errors.Is(err, malformed) {
		t.Fatal("malformed gate must fail immediately", err)
	}
}
