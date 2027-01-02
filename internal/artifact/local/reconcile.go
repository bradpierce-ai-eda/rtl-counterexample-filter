package local

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Cleanup is an observed completed startup pass, not a disk capacity or
// durable deletion guarantee when an error accompanies it.
type Cleanup struct {
	Removed int
	Bytes   int64
}

const maxReconcileEntries = 16384

func exactHex(s string, bytes int) bool {
	if len(s) != 2*bytes || strings.ToLower(s) != s {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

// readEntries bounds actual filesystem list allocation, including untrusted
// names, rather than reading an entire unbounded directory.
func (p *Publisher) readEntries(path string, limit int) ([]os.DirEntry, error) {
	if limit < 0 {
		return nil, errors.New("startup artifact inventory bound exceeded")
	}
	f, err := p.root.OpenFile(path, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	var entries []os.DirEntry
	for {
		batch, readErr := f.ReadDir(limit + 1 - len(entries))
		entries = append(entries, batch...)
		if len(entries) > limit {
			err = errors.New("startup artifact inventory bound exceeded")
			break
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			err = readErr
			break
		}
		if len(batch) == 0 {
			err = errors.New("startup artifact inventory made no progress")
			break
		}
	}
	return entries, errors.Join(err, f.Close())
}

// PruneUnreferenced is a bounded startup-only operation. The independent
// caller must establish exclusive quiescence (no live writers/readers) and
// supply the complete current SQL reference set. Do not call with a partial
// query or stale lease snapshot. Verify every referenced object first; refuse
// unexpected or aliased paths rather than deleting unknown content. If
// interrupted, rerun after obtaining fresh state and quiescence.
func (p *Publisher) PruneUnreferenced(ctx context.Context, refs []Ref) (Cleanup, error) {
	if len(refs) > maxReconcileEntries {
		return Cleanup{}, errors.New("startup reference inventory bound exceeded")
	}
	preserved := make(map[string]Ref, len(refs))
	for _, ref := range refs {
		if err := p.Verify(ctx, ref); err != nil {
			return Cleanup{}, fmt.Errorf("startup required file invalid: %w", err)
		}
		preserved[refPath(ref)] = ref
	}
	dirs, err := p.readEntries("sha256", 256)
	if err != nil {
		return Cleanup{}, err
	}
	type candidate struct {
		path  string
		bytes int64
	}
	var remove []candidate
	observed := 0
	for _, prefix := range dirs {
		if err := ctx.Err(); err != nil {
			return Cleanup{}, err
		}
		// Only two-digit private digest directories are part of this layout.
		dir := filepath.Join("sha256", prefix.Name())
		info, err := p.root.Lstat(dir)
		if err != nil || !exactHex(prefix.Name(), 1) || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			return Cleanup{}, errors.New("startup unexpected digest directory")
		}
		files, err := p.readEntries(dir, maxReconcileEntries-observed)
		if err != nil {
			return Cleanup{}, err
		}
		observed += len(files)
		for _, entry := range files {
			name := entry.Name()
			isStage := strings.HasPrefix(name, ".stage-") && exactHex(strings.TrimPrefix(name, ".stage-"), 16)
			isFinal := exactHex(name, 32) && strings.HasPrefix(name, prefix.Name())
			path := filepath.Join(dir, name)
			info, err := p.root.Lstat(path)
			if err != nil || (!isStage && !isFinal) || !info.Mode().IsRegular() {
				return Cleanup{}, errors.New("startup unexpected or aliased artifact path")
			}
			if _, keep := preserved[path]; !keep {
				remove = append(remove, candidate{path, info.Size()})
			}
		}
	}
	var result Cleanup
	dirtyDirs := make(map[string]bool)
	for _, candidate := range remove {
		if err = ctx.Err(); err != nil {
			break
		}
		// Bound arithmetic even for oversized orphan files, report uncertain
		// count/bytes explicitly rather than silently wrapping a measurement.
		if candidate.bytes > int64(^uint64(0)>>1)-result.Bytes {
			err = errors.New("orphan byte count overflow")
			break
		}
		if err = p.root.Remove(candidate.path); err != nil {
			break
		}
		result.Removed++
		result.Bytes += candidate.bytes
		dirtyDirs[filepath.Dir(candidate.path)] = true
	}
	for dir := range dirtyDirs {
		err = errors.Join(err, p.syncDir(dir))
	}
	return result, err
}
