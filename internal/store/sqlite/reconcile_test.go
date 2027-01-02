package sqlite

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
)

func TestPreparedActualKillRecovery(t *testing.T) {
	ctx := context.Background()
	key := digest("rtlfilter.prep/1\n{}")
	for _, stage := range []string{"cache-file-before-metadata", "cache-metadata-before-notify"} {
		t.Run(stage, func(t *testing.T) {
			d := dir(t)
			if err := os.Mkdir(filepath.Join(d, "artifacts"), 0700); err != nil {
				t.Fatal(err)
			}
			_, elapsed := killAtBarrier(t, d, stage, true)
			s := start(t, d)
			defer s.Close()
			old, err := readPrepared(ctx, s.conn, key)
			if err != nil || old.Generation != 1 {
				t.Fatalf("lost original token: %+v %v", old, err)
			}
			f, err := local.OpenExisting(filepath.Join(d, "artifacts"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			for _, data := range []string{"model fixture", "mapping fixture"} {
				if err := f.Verify(ctx, fixtureRef(data)); err != nil {
					t.Fatal(err)
				}
			}
			// Both crashed fixtures published files; only one made a durable
			// ready entry. Independent process wait above proves direct fixture
			// termination (no descendants created by this fixture).
			if stage == "cache-file-before-metadata" {
				if _, _, err := s.Acquire(ctx, key); err == nil {
					t.Fatal("partial cache hit")
				}
				if _, err := s.ReconcileOwnedArtifacts(ctx); err == nil {
					t.Fatal("cleanup with unresolved producer")
				}
				n, err := s.ReconcileInterruptedBuilds(ctx)
				if err != nil || n != 1 {
					t.Fatalf("reconcile %d %v", n, err)
				}
				p, owner, err := s.Claim(ctx, key, "{}")
				if err != nil || !owner || p.Generation != 2 {
					t.Fatalf("new generation %+v %t %v", p, owner, err)
				}
				if err := s.PublishPrepared(ctx, old, storeRef(fixtureRef("model fixture")), storeRef(fixtureRef("mapping fixture"))); err == nil {
					t.Fatal("old generation republished")
				}
			} else {
				n, err := s.ReconcileInterruptedBuilds(ctx)
				if err != nil || n != 0 {
					t.Fatalf("ready metadata revoked %d %v", n, err)
				}
				p, lease, err := s.Acquire(ctx, key)
				if err != nil || p != old {
					t.Fatalf("lost committed ready fixture %v %v", p, err)
				}
				defer lease.Release(ctx)
			}
			t.Logf("direct child reaped after %s; original generation %d state=%q", elapsed, old.Generation, old.State)
		})
	}
}

func TestScopedPreparedCapacity(t *testing.T) {
	ctx := context.Background()
	s := start(t, dir(t))
	defer s.Close()
	f, err := local.Open(dir(t))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	// Small actual fixture caps exercise the same transactions used with
	// production 512 MiB/8192 defaults, not a giant physical allocation.
	s.preparedEntries = 2
	s.preparedBytes = 7
	for _, data := range []string{"xxx", "yyyy", "extra"} {
		if err := f.Publish(ctx, bytes.NewBufferString(data), fixtureRef(data)); err != nil {
			t.Fatal(err)
		}
	}
	p, own, err := s.Claim(ctx, digest("rtlfilter.prep/1\n{}"), "{}")
	if err != nil || !own {
		t.Fatalf("first claim: %v %v", own, err)
	}
	if err := s.PublishPrepared(ctx, p, storeRef(fixtureRef("xxx")), storeRef(fixtureRef("yyyy"))); err != nil {
		t.Fatal(err)
	}
	q, own, err := s.Claim(ctx, digest("rtlfilter.prep/1\n{\"x\":1}"), "{\"x\":1}")
	if err != nil || !own {
		t.Fatalf("second claim: %v %v", own, err)
	}
	if err := s.PublishPrepared(ctx, q, storeRef(fixtureRef("xxx")), storeRef(fixtureRef("extra"))); err == nil {
		t.Fatal("excess bytes committed")
	}
	var count int
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM artifacts").Scan(&count); err != nil || count != 2 {
		t.Fatalf("failed capacity commit leaked metadata count=%d %v", count, err)
	}
	if _, _, err := s.Acquire(ctx, q.Key); err == nil {
		t.Fatal("capacity-failed entry became ready")
	}
	// Same two digests consume 7 distinct bytes, not 14.
	if err := s.PublishPrepared(ctx, q, storeRef(fixtureRef("xxx")), storeRef(fixtureRef("yyyy"))); err != nil {
		t.Fatal(err)
	}
	u, err := s.PreparedUsage(ctx)
	if err != nil || u != (PreparedUsage{Entries: 2, Bytes: 7}) {
		t.Fatalf("distinct byte accounting %+v %v", u, err)
	}
	if _, own, err := s.Claim(ctx, digest("rtlfilter.prep/1\n{\"x\":2}"), "{\"x\":2}"); err == nil || own {
		t.Fatal("third claimed beyond entry cap")
	}
	u, err = s.PreparedUsage(ctx)
	if err != nil || u != (PreparedUsage{Entries: 2, Bytes: 7}) {
		t.Fatalf("failed claim mutated usage %+v %v", u, err)
	}
	q, lease, err := s.Acquire(ctx, q.Key)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.EvictMetadata(ctx, q); err == nil {
		t.Fatal("active readers evicted by capacity")
	}
	if err := lease.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EvictMetadata(ctx, q); err != nil {
		t.Fatal(err)
	}
	u, err = s.PreparedUsage(ctx)
	if err != nil || u != (PreparedUsage{Entries: 1, Bytes: 7}) {
		t.Fatalf("shared file accounting after eviction %+v %v", u, err)
	}
	third, own, err := s.Claim(ctx, digest("rtlfilter.prep/1\n{\"x\":2}"), "{\"x\":2}")
	if err != nil || !own || third.Generation != 3 {
		t.Fatalf("new entry after full cap %+v %v %v", third, own, err)
	}
}

func TestReconcileOwnedArtifacts(t *testing.T) {
	ctx := context.Background()
	s := start(t, dir(t))
	defer s.Close()
	e, in, p, orphan := populateBackup(t, s)
	ad := filepath.Join(s.directory, "artifacts")
	// Controlled interrupted staging path beneath an existing digest dir.
	stage := filepath.Join(ad, "sha256", orphan.SHA256[:2], ".stage-"+strings.Repeat("a", 32))
	if err := os.WriteFile(stage, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	_, lease, err := s.Acquire(ctx, p.Key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReconcileOwnedArtifacts(ctx); err == nil {
		t.Fatal("startup cleanup under active lease")
	}
	if err := lease.Release(ctx); err != nil {
		t.Fatal(err)
	}
	// Unexpected path stops before any deletes, including valid orphan.
	alien := filepath.Join(filepath.Dir(stage), "unrecognized")
	if err := os.WriteFile(alien, []byte("leave"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReconcileOwnedArtifacts(ctx); err == nil {
		t.Fatal("unknown path silently deleted or ignored")
	}
	if _, err := os.Stat(stage); err != nil {
		t.Fatal("deleted known stage despite invalid inventory")
	}
	if err := os.Remove(alien); err != nil {
		t.Fatal(err)
	}
	f, err := local.OpenExisting(ad)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	// Missing required reference fails before unreferenced deletes.
	path := filepath.Join(ad, "sha256", e.Witness.Digest[:2], e.Witness.Digest)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReconcileOwnedArtifacts(ctx); err == nil {
		t.Fatal("cleanup with missing essential file")
	}
	if err := f.Verify(ctx, orphan); err != nil {
		t.Fatal("orphan removed despite invalid required file")
	}
	if err := f.Publish(ctx, bytes.NewBufferString(witnessBytes), fixtureRef(witnessBytes)); err != nil {
		t.Fatal(err)
	}
	result, err := s.ReconcileOwnedArtifacts(ctx)
	if err != nil || result.Removed != 2 || result.Bytes != orphan.Bytes+3 {
		t.Fatalf("startup cleanup result %+v %v", result, err)
	}
	for _, a := range []Artifact{e.Witness, e.Replay, p.Model, p.Mapping} {
		if err := f.Verify(ctx, local.Ref{SHA256: a.Digest, Bytes: a.Bytes}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Lstat(stage); !os.IsNotExist(err) {
		t.Fatal("stage retained")
	}
	if err := f.Verify(ctx, orphan); err == nil {
		t.Fatal("orphan retained")
	}
	state, err := s.Recover(ctx, in.Attempt)
	if err != nil || state.Intent == nil || *state.Intent != in {
		t.Fatal("committed intent changed")
	}
	result, err = s.ReconcileOwnedArtifacts(ctx)
	if err != nil || result != (local.Cleanup{}) {
		t.Fatalf("retry not idempotent %+v %v", result, err)
	}
}
