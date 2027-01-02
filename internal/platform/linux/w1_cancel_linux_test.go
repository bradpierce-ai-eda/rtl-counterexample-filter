//go:build linux && (amd64 || arm64)

package linux

import (
	"os"
	"testing"
	"time"
)

// Refusal/state/clock tests, not fabricated native closure.
func TestW1RefuseInvalidBinding(t *testing.T) {
	if w, err := newW1Cancellation("/sys/fs/cgroup/not-authorized", nil, nil); err == nil || w != nil {
		t.Fatal("accepted missing identities")
	}
	f, err := os.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if w, err := newW1Cancellation("/not-cgroup-authorization", f, f); err == nil || w != nil {
		t.Fatal("accepted non-cgroup target")
	}
}
func TestW1OriginalClockNeverRenews(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		original time.Time
		valid    bool
	}{{now.Add(-time.Second), true}, {now, true}, {time.Time{}, false}, {now.Add(time.Nanosecond), false}} {
		f, g, v, o, err := w1CancellationClocks(now, tc.original)
		if tc.valid && (err != nil || f != tc.original || g != f.Add(TermGrace) || v != f.Add(TermGrace+KillVerify) || o != f.Add(CleanupAllowance)) {
			t.Fatalf("lost original clock: %v %v", f, err)
		}
		if !tc.valid && (err == nil || f != now || g != now || v != now) {
			t.Fatalf("accepted invalid clock or invented new grace: %v %v", f, err)
		}
	}
}
func TestW1StateAndMissingHandlesFailClosed(t *testing.T) {
	w := &w1Cancellation{}
	if err := w.register(-1); err == nil {
		t.Fatal("negative pidfd accepted")
	}
	full := &w1Cancellation{n: MaxTasks}
	if err := full.register(0); err == nil {
		t.Fatal("registration above bound accepted")
	}
	active := &w1Cancellation{revoked: true, active: true}
	if err := active.close(); err == nil {
		t.Fatal("closed active canceler")
	}
	if err := active.register(0); err == nil {
		t.Fatal("registered under revoke")
	}
	registering := &w1Cancellation{registering: 1}
	if err := registering.close(); err == nil {
		t.Fatal("closed active registration")
	}
	// Deliberately absent handles + elapsed clock cannot create closure;
	// no native cgroup operation is exercised.
	old := time.Now().Add(-time.Second)
	r, err := w.revoke(old)
	if err == nil || r.FaultAt != old || r.FenceConfirmed || r.KillSent || r.Empty {
		t.Fatalf("fabricated closure: %+v %v", r, err)
	}
	if _, err = w.revoke(time.Now()); err == nil {
		t.Fatal("renewed consumed cancellation")
	}
	if err = w.close(); err != nil {
		t.Fatal(err)
	}
	if err = w.register(0); err == nil {
		t.Fatal("registered after close")
	}
}
