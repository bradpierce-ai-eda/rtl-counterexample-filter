package sqlite

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
)

func sharedFixture(t *testing.T) (*Store, *local.Publisher, *SharedBuilds, context.Context, time.Time) {
	t.Helper()
	s := start(t, dir(t))
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	artifactDir := filepath.Join(s.directory, "artifacts")
	if err := os.Mkdir(artifactDir, 0700); err != nil {
		t.Fatal(err)
	}
	f, err := local.Open(artifactDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	m, err := NewSharedBuilds(ctx, s, f)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewSharedBuilds(ctx, s, f); err == nil {
		t.Fatal("second scheduler attached to the same active state owner")
	}
	return s, f, m, ctx, time.Now().Add(5 * time.Second)
}

func publishBundle(t *testing.T, f *local.Publisher, ctx context.Context, key string) (Artifact, Artifact) {
	t.Helper()
	model, mapping := "model "+key, "mapping "+key
	for _, data := range []string{model, mapping} {
		if err := f.Publish(ctx, bytes.NewBufferString(data), fixtureRef(data)); err != nil {
			t.Fatal(err)
		}
	}
	return storeRef(fixtureRef(model)), storeRef(fixtureRef(mapping))
}

func TestSharedProducerTwoWaiters(t *testing.T) {
	s, f, m, ctx, cutoff := sharedFixture(t)
	descriptor := "{}"
	key := digest("rtlfilter.prep/1\n" + descriptor)
	type result struct {
		w      *Waiter
		p      *Producer
		err    error
		cancel context.CancelFunc
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wctx, cancel := context.WithCancel(ctx)
		t.Cleanup(cancel)
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			w, p, err := m.Join(wctx, key, descriptor, cutoff)
			results <- result{w, p, err, cancel}
		}()
	}
	close(start)
	wg.Wait()
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || (a.p == nil) == (b.p == nil) {
		t.Fatalf("expected sole current producer, got %+v %+v", a, b)
	}
	if a.p == nil {
		a, b = b, a
	}
	if a.w == b.w || a.w.build != b.w.build || a.p.build.prep.Generation != 1 {
		t.Fatal("wrong waiter/generation association")
	}
	if _, _, err := m.Join(ctx, key, descriptor, cutoff); err == nil {
		t.Fatal("third waiter admitted")
	}
	if usage, err := s.PreparedUsage(ctx); err != nil || usage.Entries != 1 || usage.Bytes != 0 {
		t.Fatalf("waiting holds SQL or has premature ready bytes %+v %v", usage, err)
	}
	a.cancel()
	if err := m.Cancel(ctx, a.w); err != nil || a.p.Context().Err() != nil {
		t.Fatalf("one cancellation affected useful sibling: %v", err)
	}
	model, mapping := publishBundle(t, f, ctx, key)
	if err := m.PublishStopped(ctx, a.p, model, mapping); err != nil {
		t.Fatal(err)
	}
	select {
	case <-b.w.Done():
	default:
		t.Fatal("ready waiter not notified")
	}
	if _, _, err := m.Take(ctx, a.w); err == nil {
		t.Fatal("cancelled waiter took model")
	}
	p, lease, err := m.Take(ctx, b.w)
	if err != nil || p.Generation != 1 || p.Model != model || p.Mapping != mapping {
		t.Fatalf("wrong ready bundle: %+v %v", p, err)
	}
	if err := s.EvictMetadata(ctx, p); err == nil {
		t.Fatal("evicted current reader")
	}
	w, owner, err := m.Join(ctx, key, descriptor, cutoff)
	if err != nil || owner != nil {
		t.Fatalf("ready hit started second physical build: %v", err)
	}
	q, second, err := m.Take(ctx, w)
	if err != nil || p != q {
		t.Fatalf("wrong ready hit: %+v %v", q, err)
	}
	path1, err := f.PrivateCopy(ctx, ref(p.Model), dir(t))
	if err != nil {
		t.Fatal(err)
	}
	path2, err := f.PrivateCopy(ctx, ref(q.Model), dir(t))
	if err != nil || path1 == path2 {
		t.Fatalf("copy failure/shared path: %v", err)
	}
	one, err := os.ReadFile(path1)
	if err != nil {
		t.Fatal(err)
	}
	two, err := os.ReadFile(path2)
	if err != nil || string(one) != "model "+key || !bytes.Equal(one, two) {
		t.Fatalf("private verified fixture bytes mismatch: %v", err)
	}
	if err := lease.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EvictMetadata(ctx, p); err == nil {
		t.Fatal("second reader not protected")
	}
	if err := second.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EvictMetadata(ctx, p); err != nil {
		t.Fatal(err)
	}
}

func TestSharedLastCancelAndCleanupBarrier(t *testing.T) {
	s, f, m, ctx, cutoff := sharedFixture(t)
	key := digest("rtlfilter.prep/1\n{}")
	w, p, err := m.Join(ctx, key, "{}", cutoff)
	if err != nil || p == nil {
		t.Fatal("no producer", err)
	}
	model, mapping := publishBundle(t, f, ctx, key)
	if err := m.Cancel(ctx, w); err != nil || p.Context().Err() == nil {
		t.Fatalf("last waiter did not revoke: %v", err)
	}
	if _, _, err := m.Join(ctx, key, "{}", cutoff); err == nil {
		t.Fatal("renewed before independent stopped barrier")
	}
	if err := m.PublishStopped(ctx, p, model, mapping); err == nil {
		t.Fatal("cancelled producer published late")
	}
	if _, _, err := s.Acquire(ctx, key); err == nil {
		t.Fatal("revoked generation ready")
	}
	if err := m.ProducerStopped(ctx, p); err != nil {
		t.Fatal(err)
	}
	w, q, err := m.Join(ctx, key, "{}", cutoff)
	if err != nil || q == nil || q.build.prep.Generation != 2 {
		t.Fatalf("new generation not monotone: %v", err)
	}
	if err := m.PublishStopped(ctx, p, model, mapping); err == nil {
		t.Fatal("superseded producer published")
	}
	if err := m.PublishStopped(ctx, q, model, mapping); err != nil {
		t.Fatal(err)
	}
	_, lease, err := m.Take(ctx, w)
	if err != nil {
		t.Fatal(err)
	}
	if err := lease.Release(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestSharedFixedProducerCutoff(t *testing.T) {
	s, f, m, ctx, cutoff := sharedFixture(t)
	key := digest("rtlfilter.prep/1\n{}")
	// Real context timer; CI delay before first join is tolerated via a
	// sufficiently long cutoff rather than asserting narrow elapsed bounds.
	firstCutoff := time.Now().Add(350 * time.Millisecond)
	w, p, err := m.Join(ctx, key, "{}", firstCutoff)
	if err != nil || p == nil {
		t.Fatal("no producer", err)
	}
	w2, other, err := m.Join(ctx, key, "{}", cutoff)
	observed, ok := p.Context().Deadline()
	if err != nil || other != nil || !ok || !observed.Equal(firstCutoff) {
		t.Fatal("second waiter renewed physical cutoff", err)
	}
	model, mapping := publishBundle(t, f, ctx, key)
	select {
	case <-p.Context().Done():
	case <-ctx.Done():
		t.Fatal("producer cutoff lost")
	}
	if err := m.PublishStopped(ctx, p, model, mapping); err == nil {
		t.Fatal("published expired producer")
	}
	if err := m.ProducerStopped(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Acquire(ctx, key); err == nil {
		t.Fatal("expired cache was ready")
	}
	for _, waiter := range []*Waiter{w, w2} {
		if err := m.Cancel(ctx, waiter); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSharedMissingAndCorruptReadback(t *testing.T) {
	s, f, m, ctx, cutoff := sharedFixture(t)
	key := digest("rtlfilter.prep/1\n{}")
	w, p, err := m.Join(ctx, key, "{}", cutoff)
	if err != nil || p == nil {
		t.Fatal("no producer", err)
	}
	model, mapping := storeRef(fixtureRef("absent")), storeRef(fixtureRef("mapping"))
	if err := m.PublishStopped(ctx, p, model, mapping); err == nil {
		t.Fatal("missing artifacts qualified")
	}
	if _, _, err := s.Acquire(ctx, key); err == nil {
		t.Fatal("missing model ready")
	}
	model, mapping = publishBundle(t, f, ctx, key)
	if err := m.PublishStopped(ctx, p, model, mapping); err != nil {
		t.Fatal(err)
	}
	// Change byte contents at the exact final fixture path, preserving
	// size and read-only mode. This is a test fault (not normal owner use).
	path := filepath.Join(s.directory, "artifacts", "sha256", model.Digest[:2], model.Digest)
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), int(model.Bytes)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal(err)
	}
	if _, lease, err := m.Take(ctx, w); err == nil || lease != nil {
		t.Fatal("same-size corrupt model accepted")
	}
	if _, _, err := s.Acquire(ctx, key); err == nil {
		t.Fatal("corrupt model metadata remained ready")
	}
	if len(s.activeLeases) != 0 {
		t.Fatal("failed readback leaked reader lease")
	}
	w, q, err := m.Join(ctx, key, "{}", cutoff)
	if err != nil || q == nil || q.build.prep.Generation != 2 {
		t.Fatalf("corrupt ready generation not invalidated: %v", err)
	}
	if err := m.Cancel(ctx, w); err != nil {
		t.Fatal(err)
	}
	if err := m.ProducerStopped(ctx, q); err != nil {
		t.Fatal(err)
	}
}

func TestSharedRevocationFailureRetainsBarrier(t *testing.T) {
	s, f, m, ctx, cutoff := sharedFixture(t)
	key := digest("rtlfilter.prep/1\n{}")
	w, p, err := m.Join(ctx, key, "{}", cutoff)
	if err != nil || p == nil {
		t.Fatal("no producer", err)
	}
	model, mapping := publishBundle(t, f, ctx, key)
	// Real read-only SQLite fault during revocation, not a mock or a fake
	// rollback. Process stopping and SQL success are separate observations.
	if _, err := s.conn.ExecContext(ctx, "PRAGMA query_only=ON"); err != nil {
		t.Fatal(err)
	}
	if err := m.Cancel(ctx, w); err == nil || p.Context().Err() == nil {
		t.Fatal("revocation failure not surfaced or producer not cancelled")
	}
	if _, _, err := m.Join(ctx, key, "{}", cutoff); err == nil {
		t.Fatal("admission resumed despite failed revocation")
	}
	if err := m.PublishStopped(ctx, p, model, mapping); err == nil {
		t.Fatal("old authority survived failed revocation")
	}
	if _, err := s.conn.ExecContext(ctx, "PRAGMA query_only=OFF"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Join(ctx, key, "{}", cutoff); err == nil {
		t.Fatal("retry inferred physical cleanup from SQL revocation")
	}
	if err := m.ProducerStopped(ctx, p); err != nil {
		t.Fatal(err)
	}
	w, q, err := m.Join(ctx, key, "{}", cutoff)
	if err != nil || q == nil || q.build.prep.Generation != 2 {
		t.Fatalf("new generation not monotone after fault: %v", err)
	}
	if err := m.Cancel(ctx, w); err != nil {
		t.Fatal(err)
	}
	if err := m.ProducerStopped(ctx, q); err != nil {
		t.Fatal(err)
	}
}
