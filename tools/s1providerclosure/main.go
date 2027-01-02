//go:build linux || darwin

// Command s1providerclosure checks the exact provider scope authenticated by
// the native Linux qualification bootstrap. It runs outside the scope, does
// not write cgroup controls, signal or retry, and is not operational code.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

const (
	mountPath = "/sys/fs/cgroup"
	maxRead   = 64 << 10
)

type identity struct{ dev, ino uint64 }

type receipt struct {
	path         string
	parent, root identity
}

// Only this sentinel authorizes the existing best-effort exact-unit stop.
// It is returned after matching the live pathname identities again, and is
// never an acceptance result (even if the subsequent stop succeeds).
var errExactScopeHOLD = errors.New("exact provider scope not confirmed empty")

func bounded(f *os.File) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(f, maxRead+1))
	if err == nil && len(b) > maxRead {
		err = errors.New("oversized qualification record")
	}
	return b, err
}

func identityLine(line string) (identity, error) {
	parts := strings.Split(line, " ")
	if len(parts) != 2 {
		return identity{}, errors.New("invalid identity line")
	}
	var v [2]uint64
	for i, field := range parts {
		if field == "" || strings.IndexFunc(field, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
			return identity{}, errors.New("invalid identity value")
		}
		n, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return identity{}, err
		}
		v[i] = n
	}
	if v[1] == 0 {
		return identity{}, errors.New("invalid zero inode")
	}
	return identity{v[0], v[1]}, nil
}

func parseReceipt(b []byte, unit string) (receipt, error) {
	lines := strings.Split(string(b), "\n")
	if len(lines) != 4 || lines[3] != "" || !strings.HasPrefix(unit, "rtlfilter-s1p2-") || !strings.HasSuffix(unit, ".scope") || filepath.Base(unit) != unit {
		return receipt{}, errors.New("invalid provider receipt or unit")
	}
	path := lines[0]
	if filepath.Clean(path) != path || !strings.HasPrefix(path, mountPath+"/") || filepath.Dir(path) == mountPath || filepath.Base(path) != unit || strings.ContainsAny(path, "\x00\r\t ") {
		return receipt{}, errors.New("invalid exact provider path")
	}
	parent, err := identityLine(lines[1])
	if err != nil {
		return receipt{}, err
	}
	root, err := identityLine(lines[2])
	if err != nil {
		return receipt{}, err
	}
	if parent.dev != root.dev || parent.ino == root.ino {
		return receipt{}, errors.New("provider and parent identity mismatch")
	}
	return receipt{path, parent, root}, nil
}

func dirIdentity(info fs.FileInfo) (identity, error) {
	if info == nil || !info.IsDir() {
		return identity{}, errors.New("not a physical directory")
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Ino == 0 {
		return identity{}, errors.New("unavailable native directory identity")
	}
	return identity{uint64(st.Dev), uint64(st.Ino)}, nil
}

func matchDir(info fs.FileInfo, want identity, err error) error {
	if err != nil {
		return err
	}
	got, err := dirIdentity(info)
	if err != nil {
		return err
	}
	if got != want {
		return errors.New("directory identity changed")
	}
	return nil
}

func physicalDir(path string, want identity) error {
	actual, err := filepath.EvalSymlinks(path)
	if err != nil || actual != path {
		return fmt.Errorf("noncanonical/unavailable directory %q: %v", path, err)
	}
	info, err := os.Lstat(path)
	return matchDir(info, want, err)
}

// Do not accept duplicate, malformed, unexpected or missing records. A
// partial matching line is never enough; freezer need not be on every kernel.
func emptyEvents(b []byte) (bool, error) {
	if !strings.HasSuffix(string(b), "\n") {
		return false, errors.New("unterminated cgroup.events record")
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		p := strings.Split(line, " ")
		if len(p) != 2 || (p[0] != "populated" && p[0] != "frozen") || (p[1] != "0" && p[1] != "1") {
			return false, errors.New("malformed/unrecognized cgroup.events")
		}
		if _, exists := seen[p[0]]; exists {
			return false, errors.New("duplicate cgroup.events key")
		}
		seen[p[0]] = p[1] == "0"
	}
	empty, ok := seen["populated"]
	if !ok {
		return false, errors.New("missing populated evidence")
	}
	return empty, nil
}

func cgroup2(root *os.Root) error {
	if runtime.GOOS != "linux" {
		return errors.New("provider proof requires actual Linux")
	}
	f, err := root.Open(".")
	if err != nil {
		return err
	}
	defer f.Close()
	var st syscall.Statfs_t
	if err = syscall.Fstatfs(int(f.Fd()), &st); err != nil {
		return err
	}
	if uint64(st.Type) != 0x63677270 {
		return errors.New("not cgroup2")
	}
	return nil
}

func readEvents(root *os.Root) ([]byte, error) {
	a, err := root.Lstat("cgroup.events")
	if err != nil {
		return nil, err
	}
	if !a.Mode().IsRegular() {
		return nil, errors.New("cgroup.events is not a direct regular control")
	}
	f, err := root.Open("cgroup.events")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !b.Mode().IsRegular() || !os.SameFile(a, b) {
		return nil, errors.New("cgroup.events identity changed")
	}
	return bounded(f)
}

// rootAbsent is a separate exact Lstat under the anchored parent, NOT a retry
// of the original failed control read. No other error (including permissions
// or disappearance of a different pathname) is evidence of root absence.
func rootAbsent(cause error, parent *os.Root, name string) error {
	if !errors.Is(cause, fs.ErrNotExist) {
		return cause
	}
	_, err := parent.Lstat(name)
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("ENOENT without exact root absence: %v", err)
	}
	return nil
}

// Tests substitute filesystem and event-read operations only to cover the
// state machine deterministically on ordinary temporary directories.
// main always supplies the actual cgroup2 check and bounded control reader.
func prove(r receipt, checkFS func(*os.Root) error, events func(*os.Root) ([]byte, error)) (string, error) {
	dir, name := filepath.Dir(r.path), filepath.Base(r.path)
	if err := physicalDir(dir, r.parent); err != nil {
		return "", err
	}
	parent, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer parent.Close()
	parentOK := func() error {
		info, err := parent.Lstat(".")
		if err = matchDir(info, r.parent, err); err != nil {
			return err
		}
		return physicalDir(dir, r.parent)
	}
	if err = parentOK(); err != nil {
		return "", err
	}
	if err = checkFS(parent); err != nil {
		return "", err
	}
	finish := func(outcome string) (string, error) {
		if err := parentOK(); err != nil {
			return "", err
		}
		return outcome, nil
	}
	missing := func(cause error) (string, error) {
		if err := rootAbsent(cause, parent, name); err != nil {
			return "", err
		}
		return finish("absent")
	}
	lookup := func() error {
		info, err := parent.Lstat(name)
		return matchDir(info, r.root, err)
	}
	if err = lookup(); err != nil {
		return missing(err)
	}
	root, err := parent.OpenRoot(name)
	if err != nil {
		return missing(err)
	}
	defer root.Close()
	info, err := root.Lstat(".")
	if err = matchDir(info, r.root, err); err != nil {
		return missing(err)
	}
	if err = checkFS(root); err != nil {
		return missing(err)
	}
	b, err := events(root)
	if errors.Is(err, fs.ErrNotExist) {
		outcome, proofErr := missing(err)
		if proofErr != nil && lookup() == nil && parentOK() == nil {
			return "", fmt.Errorf("%w: %v", errExactScopeHOLD, proofErr)
		}
		return outcome, proofErr
	}
	var empty bool
	if err == nil {
		empty, err = emptyEvents(b)
	}
	if err == nil && !empty {
		err = errors.New("populated 1")
	}
	if err != nil {
		// No positive result from unknown or populated, even if the root
		// later disappears. Only authorize exact-unit best-effort cleanup
		// if both authenticated pathname identities are still observable.
		if lookup() == nil && parentOK() == nil {
			return "", fmt.Errorf("%w: %v", errExactScopeHOLD, err)
		}
		return "", fmt.Errorf("scope closure unresolved: %v", err)
	}
	if err = lookup(); err != nil {
		return missing(err)
	}
	return finish("empty")
}

func run(args []string) (string, error) {
	if len(args) != 2 || runtime.GOOS != "linux" {
		return "", errors.New("provider closure requires Linux, receipt and exact unit")
	}
	f, err := os.Open(args[0])
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", errors.New("invalid provider receipt file")
	}
	b, err := bounded(f)
	if err != nil {
		return "", err
	}
	r, err := parseReceipt(b, args[1])
	if err != nil {
		return "", err
	}
	return prove(r, cgroup2, readEvents)
}

func main() {
	out, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "HOLD: provider closure:", err)
		if errors.Is(err, errExactScopeHOLD) {
			// Reserve 42 for an exact-scope cleanup authorization. Generic
			// runtime failure/panic status 2 must never authorize stop.
			os.Exit(42)
		}
		os.Exit(1)
	}
	fmt.Printf("independently observed provider %s\n", out)
}
