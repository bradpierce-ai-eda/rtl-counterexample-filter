package sqlite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"
)

const snapshotMaxRefs = 8192
const snapshotMaxBytes int64 = 2 << 30

// snapshotRefs is bounded and indexes only artifacts currently referenced by
// this fixture schema. Unreferenced historical metadata is not a file lease.
// Wider production schema must extend this query with every essential role.
func (s *Store) snapshotRefs(ctx context.Context) ([]local.Ref, int64, error) {
	rows, err := s.conn.QueryContext(ctx, `SELECT digest,bytes FROM artifacts WHERE digest IN (
SELECT witness_digest FROM evidence UNION SELECT replay_digest FROM evidence
UNION SELECT model_digest FROM prepared WHERE model_digest IS NOT NULL
UNION SELECT mapping_digest FROM prepared WHERE mapping_digest IS NOT NULL)
ORDER BY digest LIMIT ?`, snapshotMaxRefs+1)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var refs []local.Ref
	var total int64
	for rows.Next() {
		var r local.Ref
		if err := rows.Scan(&r.SHA256, &r.Bytes); err != nil {
			return nil, 0, err
		}
		if err := r.Validate(); err != nil {
			return nil, 0, err
		}
		if len(refs) == snapshotMaxRefs || r.Bytes > snapshotMaxBytes-total {
			return nil, 0, errors.New("snapshot artifact inventory exceeds bounded scope")
		}
		refs = append(refs, r)
		total += r.Bytes
	}
	return refs, total, rows.Err()
}

func syncDirectory(path string) error {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}

func descendantOf(base, path string) bool {
	r, err := filepath.Rel(base, path)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

func snapshotDestination(source, dest string) (string, error) {
	if !filepath.IsAbs(dest) || filepath.Clean(dest) != dest {
		return "", errors.New("snapshot destination must be absolute and clean")
	}
	parent := filepath.Dir(dest)
	info, err := os.Lstat(parent)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return "", errors.New("snapshot destination parent must be private")
	}
	src, err := filepath.EvalSymlinks(source)
	if err != nil {
		return "", err
	}
	realParent, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return "", err
	}
	if descendantOf(src, filepath.Join(realParent, filepath.Base(dest))) {
		return "", errors.New("snapshot destination cannot be inside source")
	}
	if _, err := os.Lstat(dest); err == nil {
		return "", errors.New("snapshot destination already exists")
	} else if !os.IsNotExist(err) {
		return "", err
	}
	return parent, nil
}

// Backup creates a new verified local snapshot while the existing owner is
// quiescent. It holds the store admission gate, never a transaction over file
// copies. No worker or live lease may depend on the operation. The caller must
// prove absence of other live owners/descendants and provision disk capacity.
// A sync error after successful rename leaves the new destination untouched,
// with publication durability explicitly unresolved.
func (s *Store) Backup(ctx context.Context, dest string) error {
	return s.backup(ctx, dest, func() {})
}

// beforePublish is an internal barrier used by the real test subprocess to
// interrupt only after a fully verified staged directory exists. It may not
// change any verified bytes or DB records. Normal operation is an empty call.
func (s *Store) backup(ctx context.Context, dest string, beforePublish func()) (err error) {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	if len(s.activeLeases) != 0 {
		return errors.New("snapshot refused with live reader leases")
	}
	parent, err := snapshotDestination(s.directory, dest)
	if err != nil {
		return err
	}
	var building int
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM prepared WHERE state='building'").Scan(&building); err != nil {
		return err
	}
	if building != 0 {
		return errors.New("snapshot refused with unreconciled producers")
	}
	if err := s.verifyHistory(ctx); err != nil {
		return err
	}
	refs, total, err := s.snapshotRefs(ctx)
	if err != nil {
		return err
	}
	dbInfo, err := os.Lstat(filepath.Join(s.directory, dbName))
	if err != nil {
		return err
	}
	if !dbInfo.Mode().IsRegular() || dbInfo.Size() > snapshotMaxBytes-total {
		return errors.New("source database or snapshot byte bound invalid")
	}
	settled := true
	if s.budget != nil {
		if !s.budget.Covered(parent) {
			return local.ErrCapacityHold
		}
		// Snapshot destination and staging are within the same owner tree.
		// Reserve all artifact copies plus conservative DB/VACUUM/journal
		// envelopes and directory overhead before creating anything.
		allocation := databaseAllocation(s.maxDBBytes)
		allocation.Files = append(allocation.Files, s.maxDBBytes)
		allocation.Directories = 3 + min(256, len(refs))
		for _, ref := range refs {
			allocation.Files = append(allocation.Files, ref.Bytes)
		}
		permit, e := s.budget.Reserve(ctx, allocation)
		if e != nil {
			return e
		}
		defer func() {
			if !settled {
				permit.Hold()
				return
			}
			err = errors.Join(err, finishStoragePermit(permit))
		}()
	}
	stage, err := os.MkdirTemp(parent, ".snapshot-*")
	if err != nil {
		return err
	}
	// Best effort removes only the owned private stage on ordinary error. An
	// interrupted process may leave an orphan stage, never a destination.
	defer func() {
		if settled {
			err = errors.Join(err, os.RemoveAll(stage))
		}
	}()
	if _, err := s.conn.ExecContext(ctx, "VACUUM INTO ?", filepath.Join(stage, dbName)); err != nil {
		return fmt.Errorf("snapshot SQLite VACUUM INTO: %w", err)
	}
	// The staged validator must use the same page cap and memory
	// temporary-store profile; default SQL temp files could escape the
	// independently covered root. Legacy isolated fixture remains zero.
	snapshot, err := openWithLimit(ctx, stage, true, s.maxDBBytes)
	if err != nil {
		settled = false
		return err
	}
	saved, savedBytes, err := snapshot.snapshotRefs(ctx)
	closeErr := snapshot.Close()
	if closeErr != nil {
		settled = false
	}
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	if total != savedBytes || len(refs) != len(saved) {
		return errors.New("snapshot artifact inventory mismatch")
	}
	for i := range refs {
		if refs[i] != saved[i] {
			return errors.New("snapshot artifact identity mismatch")
		}
	}
	dbInfo, err = os.Lstat(filepath.Join(stage, dbName))
	if err != nil {
		return err
	}
	if !dbInfo.Mode().IsRegular() || dbInfo.Size() > snapshotMaxBytes-total {
		return errors.New("snapshot database or byte bound invalid")
	}
	artifactDir := filepath.Join(stage, "artifacts")
	if err := os.Mkdir(artifactDir, 0700); err != nil {
		return err
	}
	dst, err := local.Open(artifactDir)
	if err != nil {
		return err
	}
	if err := s.copySnapshotRefs(ctx, dst, refs); err != nil {
		_ = dst.Close()
		return err
	}
	if err := dst.Close(); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(stage, dbName), os.O_RDWR|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	if err := errors.Join(syncSnapshotFile(f), f.Close()); err != nil {
		return err
	}
	if err := syncDirectory(artifactDir); err != nil {
		return err
	}
	if err := syncDirectory(stage); err != nil {
		return err
	}
	beforePublish()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := renameNoReplace(stage, dest); err != nil {
		return fmt.Errorf("publish snapshot (no replace): %w", err)
	}
	if err := syncDirectory(parent); err != nil {
		return fmt.Errorf("snapshot published but parent sync not acknowledged: %w", err)
	}
	return nil
}

func (s *Store) copySnapshotRefs(ctx context.Context, dst *local.Publisher, refs []local.Ref) error {
	if len(refs) == 0 {
		return nil
	}
	src, err := local.OpenExisting(filepath.Join(s.directory, "artifacts"))
	if err != nil {
		return err
	}
	for _, ref := range refs {
		if err := src.CopyTo(ctx, dst, ref); err != nil {
			return errors.Join(fmt.Errorf("snapshot required artifact %s: %w", ref.SHA256, err), src.Close())
		}
	}
	return src.Close()
}

// Restore verifies the existing snapshot rather than bootstrapping an empty
// source, then uses the same full copying/hash/nonreplacement procedure in a
// different private local destination. Never replaces a live state directory.
func Restore(ctx context.Context, backup, dest string) error {
	s, err := open(ctx, backup, true)
	if err != nil {
		return err
	}
	return errors.Join(s.Backup(ctx, dest), s.Close())
}

// ReconcileOwnedArtifacts cleans only staged/unreferenced artifacts in the
// fixture store after the caller has independently established full restart
// quiescence. The owner gate excludes SQL changes during the complete
// reference-snapshot and bounded filesystem pass. No normal lookup scans.
func (s *Store) ReconcileOwnedArtifacts(ctx context.Context) (local.Cleanup, error) {
	unlock, err := s.enter(ctx)
	if err != nil {
		return local.Cleanup{}, err
	}
	defer unlock()
	if len(s.activeLeases) != 0 {
		return local.Cleanup{}, errors.New("startup cleanup refused with live readers")
	}
	var building int
	if err := s.conn.QueryRowContext(ctx, "SELECT count(*) FROM prepared WHERE state='building'").Scan(&building); err != nil {
		return local.Cleanup{}, err
	}
	if building != 0 {
		return local.Cleanup{}, errors.New("startup cleanup refused with unreconciled producers")
	}
	refs, _, err := s.snapshotRefs(ctx)
	if err != nil {
		return local.Cleanup{}, err
	}
	files, err := local.OpenExisting(filepath.Join(s.directory, "artifacts"))
	if err != nil {
		return local.Cleanup{}, err
	}
	result, err := files.PruneUnreferenced(ctx, refs)
	return result, errors.Join(err, files.Close())
}
