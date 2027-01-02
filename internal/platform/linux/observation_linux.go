//go:build linux && (amd64 || arm64)

package linux

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// A fresh offset-zero read from the retained directory. No control FD or
// sampled value survives this read. The Domain lock serializes scratch reuse.
func readBoundControl(dir *os.File, name string, scratch []byte) (string, error) {
	return readBoundControlObserved(dir, name, scratch, nil)
}

func readBoundControlObserved(dir *os.File, name string, scratch []byte, recorder *vRecorder) (_ string, err error) {
	if recorder != nil && recorder.active {
		recorder.count(vCountBound, 1)
		defer func() {
			if err != nil {
				recorder.count(vCountError, 1)
			}
		}()
	}
	if dir == nil || name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\x00") || len(scratch) != maxControlRead+1 {
		return "", fmt.Errorf("invalid bound control request")
	}
	fd, e := syscall.Openat(int(dir.Fd()), name, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK, 0)
	if e != nil {
		return "", fmt.Errorf("open bound control %s: %w", name, e)
	}
	var st syscall.Stat_t
	if e = syscall.Fstat(fd, &st); e == nil && st.Mode&syscall.S_IFMT != syscall.S_IFREG {
		e = fmt.Errorf("nonregular bound control %s", name)
	}
	if e != nil {
		syscall.Close(fd)
		return "", e
	}
	n := 0
	for {
		if n == len(scratch) {
			e = fmt.Errorf("oversized control %s", name)
			break
		}
		var got int
		recorder.count(vCountRead, 1)
		got, e = syscall.Read(fd, scratch[n:])
		if e != nil {
			e = fmt.Errorf("read bound control %s: %w", name, e)
			break
		}
		if got == 0 {
			recorder.count(vCountEOF, 1)
			break // affirmative EOF, including empty cgroup.procs
		}
		n += got
	}
	closeErr := syscall.Close(fd)
	if e != nil {
		return "", e
	}
	if closeErr != nil {
		return "", fmt.Errorf("close bound control %s: %w", name, closeErr)
	}
	return strings.TrimSpace(string(scratch[:n])), nil
}

// A separate directory stream gives a fresh roster and independent offset.
// ReadDir resolves unknown native dirent types instead of assuming absent
// descendants.
func entriesBound(dir *os.File) ([]os.DirEntry, error) {
	if dir == nil {
		return nil, fmt.Errorf("missing retained directory")
	}
	fd, e := syscall.Openat(int(dir.Fd()), ".", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if e != nil {
		return nil, e
	}
	f := os.NewFile(uintptr(fd), dir.Name())
	if f == nil {
		syscall.Close(fd)
		return nil, fmt.Errorf("invalid directory stream")
	}
	entries, e := f.ReadDir(-1)
	closeErr := f.Close()
	if e != nil {
		return nil, e
	}
	return entries, closeErr
}

func bindCgroupDirectory(root *os.Root, path string) (*os.File, error) {
	f, e := root.Open(path)
	if e != nil {
		return nil, e
	}
	if e = checkFS(f); e == nil {
		e = same(root, path, f)
	}
	if e != nil {
		f.Close()
		return nil, e
	}
	return f, nil
}

func (d *Domain) bindObservationSources() error {
	var e error
	if d.supervisorFD, e = bindCgroupDirectory(d.root, "supervisor"); e != nil {
		return e
	}
	d.ancestorFDs = map[string]*os.File{d.rel: d.rootFD}
	for path := filepath.Dir(d.rel); path != "."; path = filepath.Dir(path) {
		if len(d.ancestorFDs) >= MaxScopes {
			return fmt.Errorf("ancestor directory inventory exceeds observation cap")
		}
		f, e := bindCgroupDirectory(d.mount, path)
		if e != nil {
			return e
		}
		d.ancestorFDs[path] = f
	}
	return nil
}

// The provider root and scope handles retain their original separate owners.
func (d *Domain) closeObservationSources() {
	if d.supervisorFD != nil {
		d.supervisorFD.Close()
		d.supervisorFD = nil
	}
	for path, f := range d.ancestorFDs {
		if path != d.rel {
			f.Close()
		}
	}
	d.ancestorFDs = nil
}

func (d *Domain) boundReader(f *os.File) func(string) (string, error) {
	return func(name string) (string, error) {
		return readBoundControlObserved(f, name, d.controlScratch[:], d.vTrace)
	}
}

func (d *Domain) countersBound(f *os.File) (Counters, error) {
	return countersFrom(d.boundReader(f))
}

func (d *Domain) pidListBound(f *os.File) ([]int, error) {
	return pidListFrom(d.boundReader(f))
}

func (d *Domain) observeSame(root *os.Root, path string, f *os.File) error {
	d.vTrace.count(vCountIdentity, 1)
	e := same(root, path, f)
	if e != nil {
		d.vTrace.count(vCountError, 1)
	}
	return e
}
func (d *Domain) observeEntries(f *os.File) ([]os.DirEntry, error) {
	d.vTrace.count(vCountRoster, 1)
	es, e := entriesBound(f)
	if e != nil {
		d.vTrace.count(vCountError, 1)
	}
	return es, e
}

// Membership counts cover actual roster/path validation calls and
// successfully parsed member counts. Failed operations include nested source
// errors (e.g. failed membership and failed bound transport); they are not a
// count of unique failing syscalls.
func (d *Domain) observePIDs(f *os.File) ([]int, error) {
	d.vTrace.count(vCountMembership, 1)
	pids, e := d.pidListBound(f)
	if e != nil {
		d.vTrace.count(vCountError, 1)
	} else {
		d.vTrace.count(vCountMembers, uint32(len(pids)))
	}
	return pids, e
}
func (d *Domain) observeProcessPath(pid int) (string, error) {
	d.vTrace.count(vCountMembership, 1)
	path, e := processPath(pid)
	if e != nil {
		d.vTrace.count(vCountError, 1)
	} else {
		d.vTrace.count(vCountMembers, 1)
	}
	return path, e
}
