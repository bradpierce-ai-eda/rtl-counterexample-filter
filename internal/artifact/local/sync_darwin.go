package local

import (
	"os"
	"syscall"
)

// Darwin's native full-file flush supplements ordinary fsync for durable artifact publication.
func syncFile(f *os.File) error {
	if err := f.Sync(); err != nil {
		return err
	}
	_, _, errno := syscall.Syscall(syscall.SYS_FCNTL, f.Fd(), uintptr(syscall.F_FULLFSYNC), 0)
	if errno != 0 {
		return errno
	}
	return nil
}
