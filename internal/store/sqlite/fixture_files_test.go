package sqlite

import (
	"bytes"
	"context"
	"os"
	"sync"
	"testing"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
)

// TestFixtureFileMetadata is an isolated leaf harness with controlled bytes
// and two competing claim calls, not an assembled worker or a prepared RTL model.
func TestFixtureFileMetadata(t *testing.T) {
	ctx := context.Background()
	s := start(t, dir(t))
	defer s.Close()
	files, err := local.Open(dir(t))
	if err != nil {
		t.Fatal(err)
	}
	defer files.Close()
	descriptor := "{\"fixture\":\"model-A\"}"
	key := digest("rtlfilter.prep/1\n" + descriptor)
	type result struct {
		p     Prepared
		owner bool
		err   error
	}
	results := make(chan result, 2)
	barrier := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-barrier
			p, owner, err := s.Claim(ctx, key, descriptor)
			results <- result{p, owner, err}
		}()
	}
	close(barrier)
	wg.Wait()
	first, second := <-results, <-results
	if first.err != nil || second.err != nil || first.owner == second.owner || first.p != second.p {
		t.Fatalf("expected single fixture producer: %+v %+v", first, second)
	}
	modelBytes := "fixture model A, not native RTL"
	mappingBytes := "fixture mapping for model A: " + digest(modelBytes)
	model := Artifact{Digest: digest(modelBytes), Bytes: int64(len(modelBytes))}
	mapping := Artifact{Digest: digest(mappingBytes), Bytes: int64(len(mappingBytes))}
	modelRef := local.Ref{SHA256: model.Digest, Bytes: model.Bytes}
	mapRef := local.Ref{SHA256: mapping.Digest, Bytes: mapping.Bytes}
	if err := files.Publish(ctx, bytes.NewBufferString(modelBytes), modelRef); err != nil {
		t.Fatal(err)
	}
	if err := files.Publish(ctx, bytes.NewBufferString(mappingBytes), mapRef); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Acquire(ctx, key); err == nil {
		t.Fatal("files alone gave ready hit")
	}
	if err := s.PublishPrepared(ctx, first.p, model, mapping); err != nil {
		t.Fatal(err)
	}
	a, l1, err := s.Acquire(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer l1.Release(ctx)
	b, l2, err := s.Acquire(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer l2.Release(ctx)
	if a != b || a.Model != model || a.Mapping != mapping {
		t.Fatalf("metadata differs: %+v %+v", a, b)
	}
	f1, err := files.PrivateCopy(ctx, modelRef, dir(t))
	if err != nil {
		t.Fatal(err)
	}
	f2, err := files.PrivateCopy(ctx, modelRef, dir(t))
	if err != nil {
		t.Fatal(err)
	}
	if f1 == f2 {
		t.Fatal("same private copy pathname")
	}
	if err := os.Chmod(f1, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f1, []byte("test mutation"), 0400); err != nil {
		t.Fatal(err)
	}
	other, err := os.ReadFile(f2)
	if err != nil || string(other) != modelBytes {
		t.Fatalf("other copy changed: %q %v", other, err)
	}
	if err := files.Verify(ctx, modelRef); err != nil {
		t.Fatal(err)
	}
	if err := s.EvictMetadata(ctx, a); err == nil {
		t.Fatal("metadata eviction ignored live reader")
	}
}
