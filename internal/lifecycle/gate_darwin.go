//go:build darwin && arm64 && cgo

package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// Gate represents exactly one participant's independently opened file
// description. Sharing/duplicating the open description among participants
// would not implement flock mutual exclusion; never pass or inherit its fd.
// The participant may hold at most one lease; local contention is a misuse,
// not evidence of another native owner.
type Gate struct {
	mu      sync.Mutex
	binding Binding
	fd      int
	closed  bool
	active  bool
}

func privateDirectory(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return errors.New("lifecycle: directory must be clean and absolute")
	}
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	if canonical != path {
		return errors.New("lifecycle: directory must be physical")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || info.Mode().Perm() != 0700 || st.Uid != uint32(os.Geteuid()) {
		return errors.New("lifecycle: directory must be private mode 0700 and owned")
	}
	return nil
}

func validateStat(st *syscall.Stat_t, b Binding) error {
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Mode&07777 != 0600 ||
		st.Uid != uint32(os.Geteuid()) || st.Nlink != 1 ||
		uint64(st.Dev) != b.Device || uint64(st.Ino) != b.Inode || b.Inode == 0 {
		return errors.New("lifecycle: gate identity, type, ownership, link count or mode changed")
	}
	return nil
}

// Validate both the open description and the current on-disk name. The
// private directory and participants are trusted; this is not confinement
// against malicious code running under the same UID.
func validate(fd int, b Binding) error {
	if !filepath.IsAbs(b.Path) || filepath.Clean(b.Path) != b.Path || filepath.Base(b.Path) != GateName {
		return errors.New("lifecycle: malformed gate path")
	}
	if err := privateDirectory(filepath.Dir(b.Path)); err != nil {
		return err
	}
	var open, named syscall.Stat_t
	if err := syscall.Fstat(fd, &open); err != nil {
		return err
	}
	if err := validateStat(&open, b); err != nil {
		return err
	}
	if err := syscall.Lstat(b.Path, &named); err != nil {
		return err
	}
	return validateStat(&named, b)
}

// Create exclusively creates the gate before any trusted participants launch.
// Resolve the supplied private directory to a physical absolute name once;
// callers receive that canonical gate binding. Close never unlinks the gate:
// a still-running participant must not accidentally use a replacement inode.
func Create(directory string) (*Gate, error) {
	if !filepath.IsAbs(directory) || filepath.Clean(directory) != directory {
		return nil, errors.New("lifecycle: directory must be clean and absolute")
	}
	dir, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return nil, err
	}
	if err = privateDirectory(dir); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, GateName)
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_CREAT|syscall.O_EXCL|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0600)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: create: %w", err)
	}
	var st syscall.Stat_t
	if err = syscall.Fstat(fd, &st); err != nil {
		return nil, errors.Join(err, syscall.Close(fd))
	}
	b := Binding{Path: path, Device: uint64(st.Dev), Inode: uint64(st.Ino)}
	if err = validate(fd, b); err != nil {
		return nil, errors.Join(err, syscall.Close(fd))
	}
	return &Gate{binding: b, fd: fd}, nil
}

// Open independently opens the exact gate described in a trusted binding.
// Validate path/type/mode/identity before open as well as after it. O_NONBLOCK
// also prevents blocking on a swapped special file. O_NOFOLLOW rejects a
// symlink at the gate basename; physical directory validation rejects symlink
// ancestors. The descriptor cannot survive exec.
func Open(b Binding) (*Gate, error) {
	if !filepath.IsAbs(b.Path) || filepath.Clean(b.Path) != b.Path || filepath.Base(b.Path) != GateName {
		return nil, errors.New("lifecycle: malformed gate path")
	}
	if err := privateDirectory(filepath.Dir(b.Path)); err != nil {
		return nil, err
	}
	var named syscall.Stat_t
	if err := syscall.Lstat(b.Path, &named); err != nil {
		return nil, err
	}
	if err := validateStat(&named, b); err != nil {
		return nil, err
	}
	fd, err := syscall.Open(b.Path, syscall.O_RDWR|syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("lifecycle: open: %w", err)
	}
	if err = validate(fd, b); err != nil {
		return nil, errors.Join(err, syscall.Close(fd))
	}
	return &Gate{binding: b, fd: fd}, nil
}

func (g *Gate) Binding() Binding {
	if g == nil {
		return Binding{}
	}
	return g.binding
}

// TryObserve makes exactly one nonblocking exclusive-lock attempt. Holding
// it excludes every trusted owner's currently fenced launch/reap operation,
// not natural exits. Busy means another independent participant held an
// incompatible lock at that instant; it is never native-state evidence.
func (g *Gate) TryObserve() (func() error, bool, error) { return g.try(syscall.LOCK_EX) }

// AcquireOwner takes a shared lock only over a trusted launch/reap
// transition. Independent owners may mutate concurrently; there is no
// owner-to-owner serialization. The shared lock excludes only the observer's
// exclusive lease. On any failure, callers must still ensure actual
// owned-process cleanup and report the failed coordination, without
// pretending it was fenced. Never wait for exit while holding a lease.
func (g *Gate) AcquireOwner(ctx context.Context) (func() error, error) {
	return acquireOwner(ctx, time.Now, pause, func() (func() error, bool, error) { return g.try(syscall.LOCK_SH) })
}

func (g *Gate) try(mode int) (func() error, bool, error) {
	if g == nil {
		return nil, false, errors.New("lifecycle: missing gate")
	}
	if !g.mu.TryLock() {
		return nil, false, errors.New("lifecycle: concurrent participant use")
	}
	defer g.mu.Unlock()
	if g.closed || g.active {
		return nil, false, errors.New("lifecycle: closed or already leased gate")
	}
	if err := validate(g.fd, g.binding); err != nil {
		return nil, false, err
	}
	err := syscall.Flock(g.fd, mode|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
		if err = validate(g.fd, g.binding); err != nil {
			return nil, false, err
		}
		return nil, true, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("lifecycle: lock: %w", err)
	}
	if err = validate(g.fd, g.binding); err != nil {
		return nil, false, errors.Join(err, g.unlockLocked())
	}
	g.active = true
	var once sync.Once
	var releaseErr error
	// Each release is scoped to exactly this acquisition. A stale duplicate
	// release cannot unlock a later lease on the same description.
	return func() error {
		once.Do(func() {
			g.mu.Lock()
			defer g.mu.Unlock()
			if g.closed || !g.active {
				releaseErr = errors.New("lifecycle: lease lost")
				return
			}
			releaseErr = errors.Join(validate(g.fd, g.binding), g.unlockLocked())
		})
		return releaseErr
	}, false, nil
}

// Failure to unlock an owned file description must not retain a lock
// indefinitely. Close invalidates the gate; success must not be reported.
func (g *Gate) unlockLocked() error {
	g.active = false
	if err := syscall.Flock(g.fd, syscall.LOCK_UN); err != nil {
		g.closed = true
		return errors.Join(fmt.Errorf("lifecycle: unlock: %w", err), syscall.Close(g.fd))
	}
	return nil
}

// Close is idempotent. Verify the still-named exact gate one last time
// while the description is open, so the root cannot infer that a replaced
// path is ours to unlink. Always close the owned descriptor, even when
// integrity or outstanding-lease misuse is detected. A failed close or
// validation conveys no path-removal authority.
func (g *Gate) Close() error {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return nil
	}
	if g.binding.Inode == 0 {
		return errors.New("lifecycle: invalid gate was never opened")
	}
	g.closed = true
	var misuse error
	if g.active {
		misuse = errors.New("lifecycle: closed with an outstanding lease")
		g.active = false
	}
	integrity := validate(g.fd, g.binding)
	return errors.Join(misuse, integrity, syscall.Close(g.fd))
}
