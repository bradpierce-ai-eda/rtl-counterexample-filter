//go:build darwin && arm64 && cgo

package lifecycle

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func newGate(t *testing.T) *Gate {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	g, err := Create(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := g.Close(); err != nil {
			t.Error(err)
		}
	})
	return g
}
func openedGate(t *testing.T, b Binding) *Gate {
	t.Helper()
	g, err := Open(b)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := g.Close(); err != nil {
			t.Error(err)
		}
	})
	return g
}
func releaseLease(t *testing.T, release func() error) {
	t.Helper()
	if release == nil {
		t.Fatal("missing lease")
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
}
func observe(t *testing.T, g *Gate) func() error {
	t.Helper()
	release, busy, err := g.TryObserve()
	if err != nil || busy || release == nil {
		t.Fatalf("observe: busy=%v err=%v", busy, err)
	}
	t.Cleanup(func() { release() })
	return release
}
func assertBusy(t *testing.T, g *Gate, mode int) {
	t.Helper()
	if release, busy, err := g.try(mode); err != nil || !busy || release != nil {
		if release != nil {
			release()
		}
		t.Fatalf("unexpected contention result: busy=%v err=%v", busy, err)
	}
}

func assertObserverBusy(t *testing.T, g *Gate) {
	t.Helper()
	release, busy, err := g.TryObserve()
	if err != nil || !busy || release != nil {
		if release != nil {
			release()
		}
		t.Fatalf("exclusive observer should be busy: busy=%t err=%v", busy, err)
	}
}

func TestDarwinIndependentOpenDescriptionsAndFourOwners(t *testing.T) {
	root := newGate(t)
	owners := make([]*Gate, 4)
	for i := range owners {
		owners[i] = openedGate(t, root.Binding())
	}
	secondObserver := openedGate(t, root.Binding())

	// All four individually opened owner descriptions may hold shared
	// mutation leases at the same time. The observer must be busy for
	// each prefix of the acquisitions and until the final owner releases.
	leases := make([]func() error, len(owners))
	for i, g := range owners {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		lease, err := g.AcquireOwner(ctx)
		cancel()
		if err != nil || lease == nil {
			t.Fatalf("owner %d could not share gate: %v", i, err)
		}
		leases[i] = lease
		t.Cleanup(func() { _ = lease() })
		assertObserverBusy(t, root)
		assertObserverBusy(t, secondObserver)
	}
	for i, lease := range leases {
		releaseLease(t, lease)
		if i < len(leases)-1 {
			assertObserverBusy(t, root)
			assertObserverBusy(t, secondObserver)
		}
	}

	// An exclusive observer excludes every independent owner, including
	// a second observer. It cannot be bypassed by reusing our description.
	observing := observe(t, root)
	assertObserverBusy(t, secondObserver)
	for _, g := range owners {
		assertBusy(t, g, syscall.LOCK_SH)
	}
	if _, busy, err := root.TryObserve(); busy || err == nil {
		t.Fatal("same-description nested acquisition must be a misuse")
	}
	releaseLease(t, observing)
	// Observer exclusion is released precisely and another description can
	// take it. A stale or duplicate release must not unlock it.
	observing2 := observe(t, secondObserver)
	releaseLease(t, observing)
	for _, g := range owners {
		assertBusy(t, g, syscall.LOCK_SH)
	}
	assertObserverBusy(t, root)
	releaseLease(t, observing2)
	// A stale release on the owner description must not unlock a later
	// owner lease, and root still cannot acquire while it is held.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	reacquired, err := owners[0].AcquireOwner(ctx)
	cancel()
	if err != nil || reacquired == nil {
		t.Fatalf("owner reacquire: %v", err)
	}
	t.Cleanup(func() { _ = reacquired() })
	releaseLease(t, leases[0])
	assertObserverBusy(t, root)
	releaseLease(t, reacquired)
	releaseLease(t, observe(t, root))
}

func TestDarwinBindingAndPathAdversaries(t *testing.T) {
	t.Run("wrong identity and duplicate create", func(t *testing.T) {
		g := newGate(t)
		b := g.Binding()
		for _, wrong := range []Binding{
			{Path: b.Path, Device: b.Device, Inode: b.Inode + 1},
			{Path: b.Path, Device: b.Device + 1, Inode: b.Inode},
			{Path: b.Path, Device: b.Device, Inode: 0},
			{Path: "relative", Device: b.Device, Inode: b.Inode},
		} {
			if other, err := Open(wrong); err == nil {
				other.Close()
				t.Fatal("malformed binding opened")
			}
		}
		if other, err := Create(filepath.Dir(b.Path)); err == nil {
			other.Close()
			t.Fatal("create overwrote gate")
		}
		other := openedGate(t, b)
		releaseLease(t, observe(t, other))
	})
	for _, kind := range []string{"mode", "hardlink", "replacement", "symlink", "ancestor-alias"} {
		t.Run(kind, func(t *testing.T) {
			g := newGate(t)
			b := g.Binding()
			switch kind {
			case "mode":
				if err := os.Chmod(b.Path, 0644); err != nil {
					t.Fatal(err)
				}
			case "hardlink":
				if err := os.Link(b.Path, b.Path+"-alias"); err != nil {
					t.Fatal(err)
				}
			case "replacement", "symlink":
				if err := os.Rename(b.Path, b.Path+"-old"); err != nil {
					t.Fatal(err)
				}
				if kind == "replacement" {
					if err := os.WriteFile(b.Path, nil, 0600); err != nil {
						t.Fatal(err)
					}
				} else if err := os.Symlink(b.Path+"-old", b.Path); err != nil {
					t.Fatal(err)
				}
			case "ancestor-alias":
				alias := filepath.Join(t.TempDir(), "alias")
				if err := os.Symlink(filepath.Dir(b.Path), alias); err != nil {
					t.Fatal(err)
				}
				b.Path = filepath.Join(alias, GateName)
			}
			if other, err := Open(b); err == nil {
				other.Close()
				t.Fatal("changed path opened")
			}
			if kind != "ancestor-alias" {
				if release, busy, err := g.TryObserve(); release != nil || busy || err == nil {
					if release != nil {
						release()
					}
					t.Fatal("changed gate must fail, not busy/positive")
				}
				if err := g.Close(); err == nil {
					t.Fatal("changed binding must be reported at close")
				}
				if err := g.Close(); err != nil {
					t.Fatalf("subsequent close should be idempotent: %v", err)
				}
			}
		})
	}
}
func TestDarwinCloseAndReleaseOwnership(t *testing.T) {
	root := newGate(t)
	other := openedGate(t, root.Binding())
	lease := observe(t, root)
	releaseLease(t, lease)
	newLease := observe(t, root)
	// Stale release on same participant cannot unlock subsequent acquisition.
	releaseLease(t, lease)
	assertBusy(t, other, syscall.LOCK_SH)
	if err := root.Close(); err == nil {
		t.Fatal("active lease close must report misuse")
	}
	if err := newLease(); err == nil {
		t.Fatal("closed lease must report loss")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	release, err := other.AcquireOwner(ctx)
	if err != nil {
		t.Fatal(err)
	}
	releaseLease(t, release)
	if err = root.Close(); err != nil {
		t.Fatal("idempotent close", err)
	}
}

// A mutation after the last successful observation/release must prevent
// the root from considering the currently named path its own inode to remove.
func TestDarwinCloseRejectsReplacementAfterGoodLease(t *testing.T) {
	root := newGate(t)
	other := openedGate(t, root.Binding())
	releaseLease(t, observe(t, root))
	path := root.Binding().Path
	if err := os.Rename(path, path+"-old"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := root.Close(); err == nil {
		t.Fatal("close accepted a replaced path")
	}
	if err := other.Close(); err == nil {
		t.Fatal("independent owner close accepted a replaced path")
	}
	if err := root.Close(); err != nil {
		t.Fatal("idempotent close", err)
	}
	if err := other.Close(); err != nil {
		t.Fatal("idempotent owner close", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("close removed replacement", err)
	}
}
