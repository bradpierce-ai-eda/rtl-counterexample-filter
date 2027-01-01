//go:build darwin && arm64 && cgo

package darwin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

func privateDirectory(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return fmt.Errorf("runner: private directory requires clean absolute path")
	}
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	if canonical != path {
		return fmt.Errorf("runner: private directory requires physical path")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	owner, ok := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 || !ok || owner.Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("runner: private non-symlink working directory required")
	}
	return nil
}

// StageInput prepares bytes whose identity was already reviewed by trusted
// composition. It does not inspect RTL, infer source closure, or authorize
// native execution. Only direct basenames in a private directory are supported.
func StageInput(ctx context.Context, directory string, input runner.StagedInput, data []byte) error {
	if err := input.Validate(); err != nil {
		return err
	}
	if err := privateDirectory(directory); err != nil {
		return err
	}
	if int64(len(data)) != input.Bytes {
		return fmt.Errorf("runner: staged bytes length mismatch")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	temp, err := os.CreateTemp(directory, ".stage-")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	h := sha256.New()
	writer := io.MultiWriter(temp, h)
	for len(data) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		n := min(len(data), 64<<10)
		if _, err := writer.Write(data[:n]); err != nil {
			return err
		}
		data = data[n:]
	}
	if hex.EncodeToString(h.Sum(nil)) != input.SHA256 {
		return fmt.Errorf("runner: staged bytes digest mismatch")
	}
	if err := temp.Chmod(0400); err != nil {
		return err
	}
	if err := temp.Sync(); err != nil {
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Publication in this ephemeral work directory must not replace an
	// existing pathname. Link and unlink ourselves; no rename-clobber.
	return os.Link(temp.Name(), filepath.Join(directory, input.Name))
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

func fileDigest(ctx context.Context, path string, limit int64, executable bool) (string, int64, error) {
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", 0, err
	}
	if canonical != path {
		return "", 0, fmt.Errorf("runner: reviewed file requires physical path")
	}
	// Reject symlink and don't block on a FIFO if the final component
	// changed before open. No claim of hostile same-UID FS isolation.
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return "", 0, err
	}
	file := os.NewFile(uintptr(fd), path)
	defer file.Close()
	before, err := file.Stat()
	if err != nil {
		return "", 0, err
	}
	owner, own := before.Sys().(*syscall.Stat_t)
	if !before.Mode().IsRegular() || before.Size() < 0 || before.Size() > limit ||
		(executable && before.Mode().Perm()&0111 == 0) ||
		(!executable && (before.Mode().Perm() != 0400 || !own || owner.Uid != uint32(os.Geteuid()))) {
		return "", 0, fmt.Errorf("runner: reviewed file mode, size or owner invalid")
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(contextReader{ctx: ctx, reader: file}, limit+1))
	if err != nil {
		return "", 0, err
	}
	after, err := file.Stat()
	if err != nil {
		return "", 0, err
	}
	named, err := os.Lstat(path)
	if err != nil {
		return "", 0, err
	}
	if n != before.Size() || n != after.Size() || n > limit || after.Mode() != before.Mode() ||
		!after.ModTime().Equal(before.ModTime()) || !os.SameFile(before, after) || !os.SameFile(after, named) {
		return "", 0, fmt.Errorf("runner: reviewed file changed during verification")
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func verifyProfile(ctx context.Context, p runner.Profile) error {
	if err := privateDirectory(p.Directory); err != nil {
		return err
	}
	digest, _, err := fileDigest(ctx, p.Executable, runner.MaxExecutableBytes, true)
	if err != nil {
		return err
	}
	if digest != p.ExecutableSHA256 {
		return fmt.Errorf("runner: executable digest mismatch")
	}
	directory, err := os.Open(p.Directory)
	if err != nil {
		return err
	}
	defer directory.Close()
	entries, err := directory.ReadDir(runner.MaxStagedFiles + 1)
	if err != nil && err != io.EOF {
		return err
	}
	if len(entries) != len(p.StagedInputs) {
		return fmt.Errorf("runner: unlisted or missing staged input")
	}
	byName := make(map[string]runner.StagedInput, len(p.StagedInputs))
	for _, input := range p.StagedInputs {
		byName[input.Name] = input
	}
	for _, entry := range entries {
		input, ok := byName[entry.Name()]
		if !ok {
			return fmt.Errorf("runner: unlisted staged input")
		}
		digest, n, err := fileDigest(ctx, filepath.Join(p.Directory, input.Name), input.Bytes, false)
		if err != nil {
			return err
		}
		if digest != input.SHA256 || n != input.Bytes {
			return fmt.Errorf("runner: staged input identity mismatch")
		}
	}
	return ctx.Err()
}
