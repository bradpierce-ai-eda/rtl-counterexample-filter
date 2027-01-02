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
	"strings"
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
	if strings.Contains(input.Name, "/") {
		return fmt.Errorf("runner: flat staging helper does not authorize nested paths")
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
	files, dirs, err := p.StagedTree()
	if err != nil {
		return err
	}
	root, err := openSourceRoot(p.Directory)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := verifyStagedTree(ctx, root, p.Directory, "", files, dirs); err != nil {
		return err
	}
	if len(files) != 0 || len(dirs) != 0 {
		return fmt.Errorf("runner: missing staged input or directory")
	}
	return ctx.Err()
}

// Verify each actual directory once and each actual file's bytes once. The
// expected inventory is consumed from owned maps; unexpected content refuses
// immediately, including an unlisted empty directory. Source paths are never
// reopened. The staged tree is exclusively owned by trusted composition.
func verifyStagedTree(ctx context.Context, dir *os.File, root, relative string, files map[string]runner.StagedInput, dirs map[string]bool) error {
	info, err := dir.Stat()
	if err != nil {
		return err
	}
	owner, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || info.Mode().Perm()&0077 != 0 || owner.Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("runner: private staged directory mode or owner invalid")
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		entries, err := dir.ReadDir(32)
		if err != nil && err != io.EOF {
			return err
		}
		for _, entry := range entries {
			name := filepath.Join(relative, entry.Name())
			expected := filepath.Join(root, name)
			if dirs[name] {
				child, openErr := exactOpen(int(dir.Fd()), entry.Name(), expected, true)
				if openErr != nil {
					return openErr
				}
				delete(dirs, name)
				checkErr := verifyStagedTree(ctx, child, root, name, files, dirs)
				child.Close()
				if checkErr != nil {
					return checkErr
				}
				continue
			}
			input, known := files[name]
			if !known {
				return fmt.Errorf("runner: unlisted staged input or directory")
			}
			file, openErr := exactOpen(int(dir.Fd()), entry.Name(), expected, false)
			if openErr != nil {
				return openErr
			}
			checkErr := verifyStagedFile(ctx, file, expected, input)
			file.Close()
			if checkErr != nil {
				return checkErr
			}
			delete(files, name)
		}
		if err == io.EOF {
			return nil
		}
	}
}

func verifyStagedFile(ctx context.Context, file *os.File, expected string, input runner.StagedInput) error {
	before, err := sourceInfo(file)
	if err != nil {
		return err
	}
	owner, ok := before.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Geteuid()) || before.Mode().Perm() != 0400 || before.Size() != input.Bytes {
		return fmt.Errorf("runner: staged input mode, size or owner invalid")
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(contextReader{ctx: ctx, reader: file}, input.Bytes+1))
	if err != nil {
		return err
	}
	after, err := sourceInfo(file)
	if err != nil {
		return err
	}
	named, err := os.Lstat(expected)
	if err != nil {
		return err
	}
	if err := exactDescriptorPath(file, expected); err != nil {
		return err
	}
	if n != input.Bytes || after.Size() != n || after.Mode() != before.Mode() ||
		!after.ModTime().Equal(before.ModTime()) || !os.SameFile(before, after) ||
		!os.SameFile(after, named) || hex.EncodeToString(h.Sum(nil)) != input.SHA256 {
		return fmt.Errorf("runner: staged input identity mismatch")
	}
	return ctx.Err()
}
