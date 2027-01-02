// Package local implements digest-addressed fixture artifacts in a coordinator-owned directory.
// It does not establish RTL legality, model semantics, or a sandbox against other owners.
package local

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const MaxBytes int64 = 16 << 20

// Ref describes immutable byte identity; roles and eligibility live elsewhere.
type Ref struct {
	SHA256 string
	Bytes  int64
}

func (r Ref) Validate() error {
	_, err := hex.DecodeString(r.SHA256)
	if len(r.SHA256) != sha256.Size*2 || strings.ToLower(r.SHA256) != r.SHA256 || err != nil ||
		r.Bytes < 0 || r.Bytes > MaxBytes {
		return errors.New("invalid artifact identity or size")
	}
	return nil
}

// Publisher expects a private, trusted directory with a single state owner.
// Do not pass caller-selected source paths or permit other owners to modify its directory.
type Publisher struct {
	root   *os.Root
	budget *Budget // nil for retained isolated lower fixtures
}

// OpenBudgeted consumes the shared physical state owner's admission guard.
// Every publisher destination and private copy must remain within its root.
// Use a single Budget for all allocation consumers under that owner.
func OpenBudgeted(ctx context.Context, dir string, budget *Budget) (*Publisher, error) {
	if budget == nil || !budget.Covered(dir) {
		return nil, ErrCapacityHold
	}
	permit, err := budget.Reserve(ctx, Allocation{Directories: 1})
	if err != nil {
		return nil, err
	}
	p, err := open(dir, false)
	finishErr := finishPermit(permit)
	if err != nil || finishErr != nil {
		if p != nil {
			_ = p.Close()
		}
		return nil, errors.Join(err, finishErr)
	}
	p.budget = budget
	return p, nil
}

func finishPermit(p *Permit) error {
	// No active writes here; bounded independent observation also runs when
	// job deadline elapsed. It is not permission to resume expired work.
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_, err := p.Finish(ctx)
	return err
}

func Open(dir string) (*Publisher, error) {
	return open(dir, false)
}

// OpenExisting refuses a missing artifact directory rather than creating it
// during recovery or snapshot validation.
func OpenExisting(dir string) (*Publisher, error) {
	return open(dir, true)
}

func open(dir string, existingOnly bool) (*Publisher, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("artifact root must be a private directory")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	p := &Publisher{root: root}
	if existingOnly {
		info, err := p.root.Lstat("sha256")
		if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			_ = p.Close()
			return nil, errors.New("existing artifact digest directory missing or invalid")
		}
	} else if err := p.ensureDir("sha256"); err != nil {
		_ = p.Close()
		return nil, err
	}
	return p, nil
}

func (p *Publisher) Close() error { return p.root.Close() }

func (p *Publisher) ensureDir(name string) error {
	if err := p.root.Mkdir(name, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	info, err := p.root.Lstat(name)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("non-private or non-directory artifact component")
	}
	return p.syncDir(filepath.Dir(name))
}

func (p *Publisher) syncDir(name string) error {
	f, err := p.root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}

func refPath(ref Ref) string {
	return filepath.Join("sha256", ref.SHA256[:2], ref.SHA256)
}

func (p *Publisher) openRef(ref Ref) (*os.File, error) {
	if err := ref.Validate(); err != nil {
		return nil, err
	}
	// Reject aliases even within the rooted tree before consuming a file.
	for _, part := range []string{"sha256", filepath.Dir(refPath(ref))} {
		info, err := p.root.Lstat(part)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			return nil, errors.New("invalid artifact directory")
		}
	}
	f, err := p.root.OpenFile(refPath(ref), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0222 != 0 || info.Size() != ref.Bytes {
		_ = f.Close()
		return nil, errors.New("artifact must be regular read-only file of declared size")
	}
	return f, nil
}

type contextReader struct {
	ctx context.Context
	src io.Reader
}

func (r contextReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.src.Read(b)
}

// checkedCopy verifies the actual owned stream, not its path, name or metadata.
// Reader must be a bounded cooperative/regular local stream; cancellation cannot
// interrupt an arbitrary caller-controlled blocked Read.
func checkedCopy(ctx context.Context, dst io.Writer, src io.Reader, ref Ref) error {
	if err := ref.Validate(); err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, h), io.LimitReader(contextReader{ctx, src}, ref.Bytes+1))
	if err != nil {
		return err
	}
	if n != ref.Bytes || hex.EncodeToString(h.Sum(nil)) != ref.SHA256 {
		return errors.New("artifact length or digest mismatch")
	}
	return ctx.Err()
}

func (p *Publisher) Verify(ctx context.Context, ref Ref) error {
	f, err := p.openRef(ref)
	if err != nil {
		return err
	}
	return errors.Join(checkedCopy(ctx, io.Discard, f, ref), f.Close())
}

// Publish accepts bytes from a trusted owned staging handle and installs only
// a complete, durable, verified immutable identity. It never overwrites a name.
func (p *Publisher) Publish(ctx context.Context, src io.Reader, ref Ref) (err error) {
	if err := ref.Validate(); err != nil {
		return err
	}
	if p.budget != nil {
		permit, reserveErr := p.budget.Reserve(ctx, Allocation{Files: []int64{ref.Bytes}, Directories: 1})
		if reserveErr != nil {
			return reserveErr
		}
		defer func() { err = errors.Join(err, finishPermit(permit)) }()
	}
	return p.publish(ctx, src, ref)
}

func (p *Publisher) publish(ctx context.Context, src io.Reader, ref Ref) error {
	dest := refPath(ref)
	parent := filepath.Dir(dest)
	if err := p.ensureDir(parent); err != nil {
		return err
	}
	var suffix [16]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return err
	}
	stage := filepath.Join(parent, ".stage-"+hex.EncodeToString(suffix[:]))
	f, err := p.root.OpenFile(stage, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	defer p.root.Remove(stage) // failure may leave a safe orphan; no readiness is inferred
	if err := checkedCopy(ctx, f, src, ref); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Chmod(0400); err != nil {
		_ = f.Close()
		return err
	}
	if err := errors.Join(syncFile(f), f.Close()); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := p.root.Link(stage, dest); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	// If an identical name already exists, verify its actual bytes; if corrupt,
	// refuse rather than replacing it. The current final contents are authoritative.
	if err := p.Verify(ctx, ref); err != nil {
		return fmt.Errorf("verify final artifact: %w", err)
	}
	if err := p.root.Remove(stage); err != nil {
		return err
	}
	return p.syncDir(parent)
}

// PrivateCopy returns only a complete verified closed private file. The caller
// retains its lease and owns the returned copy until consuming work is safe.
func (p *Publisher) PrivateCopy(ctx context.Context, ref Ref, privateDir string) (result string, err error) {
	if err := ref.Validate(); err != nil {
		return "", err
	}
	if p.budget != nil {
		if !p.budget.Covered(privateDir) {
			return "", ErrCapacityHold
		}
		permit, reserveErr := p.budget.Reserve(ctx, Allocation{Files: []int64{ref.Bytes}})
		if reserveErr != nil {
			return "", reserveErr
		}
		defer func() {
			finishErr := finishPermit(permit)
			if finishErr != nil {
				// Retain the physical file for owner reconciliation; do not
				// return a path that might authorize load on unresolved cap.
				result = ""
				err = errors.Join(err, finishErr)
			}
		}()
	}
	return p.privateCopy(ctx, ref, privateDir)
}
func (p *Publisher) privateCopy(ctx context.Context, ref Ref, privateDir string) (string, error) {
	f, err := p.openRef(ref)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := os.Lstat(privateDir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return "", errors.New("copy directory must be private")
	}
	copyFile, err := os.CreateTemp(privateDir, "verified-*")
	if err != nil {
		return "", err
	}
	path := copyFile.Name()
	if err := errors.Join(checkedCopy(ctx, copyFile, f, ref), copyFile.Chmod(0400), copyFile.Close()); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	return path, nil
}

// CopyTo moves no ownership or eligibility: it streams the currently opened
// immutable bytes through the destination's full hash/length/publication gate.
// The coordinator must hold the source reference lifetime throughout.
func (p *Publisher) CopyTo(ctx context.Context, dst *Publisher, ref Ref) error {
	f, err := p.openRef(ref)
	if err != nil {
		return err
	}
	return errors.Join(dst.Publish(ctx, f, ref), f.Close())
}
