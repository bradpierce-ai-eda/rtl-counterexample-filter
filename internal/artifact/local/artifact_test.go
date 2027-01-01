package local

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func privateDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func fixture() ([]byte, Ref) {
	data := []byte("independent prepared fixture\n")
	return data, Ref{SHA256: fmt.Sprintf("%x", sha256.Sum256(data)), Bytes: int64(len(data))}
}

func TestPublicationAndOwnedCopy(t *testing.T) {
	dir := privateDir(t)
	p, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	ctx := context.Background()
	data, ref := fixture()
	if err := p.Publish(ctx, bytes.NewReader(data), ref); err != nil {
		t.Fatal(err)
	}
	if err := p.Publish(ctx, bytes.NewReader(data), ref); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, refPath(ref))
	got, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("final bytes %q: %v", got, err)
	}
	path, err := p.PrivateCopy(ctx, ref, privateDir(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dest, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, bytes.Repeat([]byte{'x'}, len(data)), 0400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dest, 0400); err != nil {
		t.Fatal(err)
	}
	if err := p.Verify(ctx, ref); err == nil {
		t.Fatal("changed bytes accepted")
	}
	if err := p.Publish(ctx, bytes.NewReader(data), ref); err == nil {
		t.Fatal("corrupt existing name replaced or accepted")
	}
	got, err = os.ReadFile(path)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("private copy changed %q: %v", got, err)
	}
	changed, err := os.ReadFile(dest)
	if err != nil || bytes.Equal(changed, data) {
		t.Fatalf("publication clobbered corrupt name: %v", err)
	}
}

func TestNegativeBoundaries(t *testing.T) {
	dir := privateDir(t)
	p, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	ctx := context.Background()
	data, ref := fixture()
	for _, tc := range []struct {
		name  string
		bytes []byte
		ref   Ref
	}{
		{"short", data[:len(data)-1], ref},
		{"long", append(append([]byte(nil), data...), 0), ref},
		{"same length wrong", bytes.Repeat([]byte{'x'}, len(data)), ref},
		{"invalid digest", data, Ref{SHA256: "../" + ref.SHA256, Bytes: ref.Bytes}},
		{"oversized", data, Ref{SHA256: ref.SHA256, Bytes: MaxBytes + 1}},
		{"upper", data, Ref{SHA256: strings.ToUpper(ref.SHA256), Bytes: ref.Bytes}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := p.Publish(ctx, bytes.NewReader(tc.bytes), tc.ref); err == nil {
				t.Fatal("invalid input accepted")
			}
		})
	}
	dest := filepath.Join(dir, refPath(ref))
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		t.Fatalf("failed input visible as published: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := p.Publish(cancelled, bytes.NewReader(data), ref); err == nil {
		t.Fatal("cancelled publication succeeded")
	}
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, data, 0400); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, dest); err != nil {
		t.Fatal(err)
	}
	if err := p.Verify(ctx, ref); err == nil {
		t.Fatal("symlink verified")
	}
	if err := p.Publish(ctx, bytes.NewReader(data), ref); err == nil {
		t.Fatal("symlink accepted as publication")
	}
	got, err := os.ReadFile(target)
	if err != nil || !bytes.Equal(data, got) {
		t.Fatal("target affected")
	}
}
