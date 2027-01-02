//go:build darwin && arm64 && cgo

package darwin

/*
#include <errno.h>
#include <fcntl.h>
#include <limits.h>
#include <stdlib.h>
#include <sys/stat.h>
#include <unistd.h>

static int open_source_at(int parent, const char *name, int directory) {
    int flags = O_RDONLY | O_NOFOLLOW | O_CLOEXEC | O_NONBLOCK;
    if (directory) {
        flags |= O_DIRECTORY;
    } else {
        // Avoid opening an already-visible device/FIFO/symlink. The
        // subsequently opened descriptor is independently checked again.
        struct stat info;
        if (fstatat(parent, name, &info, AT_SYMLINK_NOFOLLOW) != 0) return -errno;
        if (!S_ISREG(info.st_mode) || info.st_nlink != 1) return -EINVAL;
    }
    int fd = openat(parent, name, flags);
    return fd < 0 ? -errno : fd;
}

static int source_path(int fd, char *name) {
    return fcntl(fd, F_GETPATH, name) == 0 ? 0 : -errno;
}
*/
import "C"

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
)

const (
	maxSourceFiles  = 64
	maxSourceBytes  = 2 << 20
	maxClosureBytes = 16 << 20
)

// SourceSide names one of the two independently reviewed source roots.
type SourceSide string

const (
	ReferenceSource SourceSide = "reference"
	CandidateSource SourceSide = "candidate"
)

// exactOpen checks the actual native descriptor path rather than trusting a
// lexical path or permitting aliases on a case-insensitive volume. O_NOFOLLOW
// applies to each open; parent is already a separately opened directory.
func exactOpen(parent int, name, expected string, directory bool) (*os.File, error) {
	native := C.CString(name)
	defer C.free(unsafe.Pointer(native))
	d := C.int(0)
	if directory {
		d = 1
	}
	fd := C.open_source_at(C.int(parent), native, d)
	if fd < 0 {
		return nil, fmt.Errorf("source: descriptor-relative open of %q: %w", name, syscall.Errno(-fd))
	}
	file := os.NewFile(uintptr(fd), expected)
	if err := exactDescriptorPath(file, expected); err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

func exactDescriptorPath(file *os.File, expected string) error {
	var physical [C.PATH_MAX]C.char
	if rc := C.source_path(C.int(file.Fd()), &physical[0]); rc < 0 {
		return fmt.Errorf("source: descriptor path query: %w", syscall.Errno(-rc))
	}
	if C.GoString(&physical[0]) != expected {
		return fmt.Errorf("source: physical path alias")
	}
	return nil
}

func sourceRelative(name string) bool {
	if len(name) == 0 || len(name) > 512 {
		return false
	}
	for _, component := range strings.Split(name, "/") {
		if component == "" || component == "." || component == ".." {
			return false
		}
		for i := range len(component) {
			c := component[i]
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
				c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
				return false
			}
		}
	}
	return true
}

// openSourceRoot walks the absolute root one directory at a time, without
// following a symlink even in an intermediate component. Its descriptor is
// kept alive until all reads and include resolution are complete.
func openSourceRoot(path string) (*os.File, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || len(path) >= int(C.PATH_MAX) || strings.ContainsRune(path, 0) {
		return nil, fmt.Errorf("source: clean bounded physical request directory required")
	}
	root, err := os.Open("/")
	if err != nil {
		return nil, err
	}
	if path == "/" {
		return root, nil
	}
	return openSourcePath(root, "/", strings.TrimPrefix(path, "/"), true, true)
}

// openSourcePath descends from an owned descriptor. Optionally consume root
// (for the absolute path walk); the caller owns the returned handle.
func openSourcePath(root *os.File, rootPath, name string, directory, consume bool) (*os.File, error) {
	components := strings.Split(name, "/")
	current, path := root, rootPath
	owned := consume
	for i, component := range components {
		if component == "" || component == "." || component == ".." || strings.ContainsRune(component, 0) {
			if owned {
				current.Close()
			}
			return nil, fmt.Errorf("source: unsafe path component")
		}
		path = filepath.Join(path, component)
		next, err := exactOpen(int(current.Fd()), component, path, directory || i != len(components)-1)
		if owned {
			current.Close()
		}
		if err != nil {
			return nil, err
		}
		current, owned = next, true
	}
	return current, nil
}

func validSourceClosure(c api.Context) error {
	if len(c.Files) < 1 || len(c.Files) > maxSourceFiles || len(c.Units) < 1 || len(c.Units) > maxSourceFiles ||
		len(c.IncludeDirs) > maxSourceFiles || len(c.Includes) > maxSourceFiles {
		return fmt.Errorf("source: closure cardinality")
	}
	files := make(map[string]api.Source, len(c.Files))
	var total uint64
	for _, source := range c.Files {
		digest, err := hex.DecodeString(source.SHA256)
		if !sourceRelative(source.Path) || len(digest) != sha256.Size || err != nil ||
			strings.ToLower(source.SHA256) != source.SHA256 || source.Bytes > maxSourceBytes ||
			files[source.Path].Path != "" || source.Bytes > maxClosureBytes-total {
			return fmt.Errorf("source: invalid or repeated file identity")
		}
		total += source.Bytes
		files[source.Path] = source
	}
	units := make(map[string]bool, len(c.Units))
	for _, unit := range c.Units {
		if files[unit].Path == "" || units[unit] {
			return fmt.Errorf("source: missing or repeated unit")
		}
		units[unit] = true
	}
	dirs := make(map[string]bool, len(c.IncludeDirs))
	for _, directory := range c.IncludeDirs {
		if !sourceRelative(directory) || dirs[directory] {
			return fmt.Errorf("source: invalid or repeated include directory")
		}
		dirs[directory] = true
	}
	seen := make(map[[2]string]bool, len(c.Includes))
	for _, inc := range c.Includes {
		key := [2]string{inc.From, inc.Literal}
		if files[inc.From].Path == "" || files[inc.Resolved].Path == "" || !sourceRelative(inc.Literal) || seen[key] {
			return fmt.Errorf("source: invalid declared include mapping")
		}
		seen[key] = true
	}
	return nil
}

func sourceInfo(f *os.File) (os.FileInfo, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !info.Mode().IsRegular() || !ok || stat.Nlink != 1 {
		return nil, fmt.Errorf("source: regular single-link file required")
	}
	return info, nil
}

func checkDeclaredIncludes(ctx context.Context, root *os.File, path string, c api.Context) error {
	for _, dir := range c.IncludeDirs {
		if err := ctx.Err(); err != nil {
			return err
		}
		f, err := openSourcePath(root, path, dir, true, false)
		if err != nil {
			return fmt.Errorf("source: unavailable include directory: %w", err)
		}
		f.Close()
	}
	for _, inc := range c.Includes {
		candidates := make([]string, 0, len(c.IncludeDirs)+1)
		candidates = append(candidates, filepath.Join(filepath.Dir(inc.From), inc.Literal))
		for _, dir := range c.IncludeDirs {
			candidates = append(candidates, filepath.Join(dir, inc.Literal))
		}
		seen := map[string]bool{}
		var resolved string
		for _, candidate := range candidates {
			if err := ctx.Err(); err != nil {
				return err
			}
			if seen[candidate] {
				continue
			}
			seen[candidate] = true
			file, err := openSourcePath(root, path, candidate, false, false)
			if errors.Is(err, syscall.ENOENT) {
				continue
			}
			if err != nil {
				return fmt.Errorf("source: unsafe include candidate: %w", err)
			}
			_, err = sourceInfo(file)
			file.Close()
			if err != nil {
				return err
			}
			if resolved != "" {
				return fmt.Errorf("source: ambiguous literal include")
			}
			resolved = candidate
		}
		if resolved != inc.Resolved {
			return fmt.Errorf("source: declared include resolution mismatch")
		}
	}
	return nil
}

func copySource(ctx context.Context, sourceRoot *os.File, rootPath, stage string, source api.Source) error {
	f, err := openSourcePath(sourceRoot, rootPath, source.Path, false, false)
	if err != nil {
		return err
	}
	defer f.Close()
	before, err := sourceInfo(f)
	if err != nil || before.Size() < 0 || uint64(before.Size()) != source.Bytes {
		return fmt.Errorf("source: source size or type mismatch")
	}
	dest := filepath.Join(stage, source.Path)
	if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
		return err
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer out.Close()
	if err := exactDescriptorPath(out, dest); err != nil {
		return err
	}
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, hash), io.LimitReader(contextReader{ctx: ctx, reader: f}, int64(source.Bytes)+1))
	if err != nil {
		return err
	}
	after, err := sourceInfo(f)
	if err != nil || n != int64(source.Bytes) || after.Size() != n ||
		!os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) ||
		hex.EncodeToString(hash.Sum(nil)) != source.SHA256 {
		return fmt.Errorf("source: actual source identity mismatch")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := out.Chmod(0400); err != nil {
		return err
	}
	if err := out.Sync(); err != nil {
		return err
	}
	return out.Close()
}

// StageSourceClosure copies only the caller's already-reviewed source
// identities from one fixed original root into a unique private hierarchy.
// It validates declared include path resolution, NOT actual HDL directives,
// inspection, namespace, observer or tool dependency closure. Actual native
// preprocessing/elaboration and command admission remain separate gates.
// The caller owns the returned ephemeral directory, not a durable artifact.
func StageSourceClosure(ctx context.Context, requestRoot, privateParent string, side SourceSide, c api.Context) (result string, err error) {
	if side != ReferenceSource && side != CandidateSource {
		return "", fmt.Errorf("source: unknown original side")
	}
	if err := validSourceClosure(c); err != nil {
		return "", err
	}
	if requestRoot == "/" || requestRoot == privateParent || strings.HasPrefix(privateParent, requestRoot+"/") {
		return "", fmt.Errorf("source: stage must be outside request root")
	}
	if err := privateDirectory(privateParent); err != nil {
		return "", err
	}
	// The trusted private parent is not an arbitrary mutable same-UID tree.
	// Verify its physical spelling and no-link ancestors before any writes.
	parent, err := openSourceRoot(privateParent)
	if err != nil {
		return "", err
	}
	parent.Close()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	request, err := openSourceRoot(requestRoot)
	if err != nil {
		return "", err
	}
	defer request.Close()
	rootPath := filepath.Join(requestRoot, string(side))
	root, err := openSourcePath(request, requestRoot, string(side), true, false)
	if err != nil {
		return "", err
	}
	defer root.Close()
	if err := checkDeclaredIncludes(ctx, root, rootPath, c); err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp(privateParent, string(side)+"-")
	if err != nil {
		return "", err
	}
	complete := false
	defer func() {
		if !complete {
			if cleanupErr := os.RemoveAll(stage); cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("source: staging cleanup unresolved: %w", cleanupErr))
			}
		}
	}()
	// Create even empty declared directories so resolution in the staged
	// hierarchy has the exact same private include-directory options.
	for _, dir := range c.IncludeDirs {
		path := filepath.Join(stage, dir)
		if err := os.MkdirAll(path, 0700); err != nil {
			return "", err
		}
		directory, err := openSourceRoot(path)
		if err != nil {
			return "", err
		}
		directory.Close()
	}
	for _, source := range c.Files {
		if err := copySource(ctx, root, rootPath, stage, source); err != nil {
			return "", err
		}
	}
	// A declared alternative include could have appeared in the original
	// after preflight but before its exact bytes were copied. The completed
	// private closure must independently resolve the same sole mapping.
	stagedRoot, err := openSourceRoot(stage)
	if err != nil {
		return "", err
	}
	err = checkDeclaredIncludes(ctx, stagedRoot, stage, c)
	stagedRoot.Close()
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	complete = true
	return stage, nil
}
