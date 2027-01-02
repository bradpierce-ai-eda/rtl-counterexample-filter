package sqlite

/*
#include <stdio.h>
#include <stdlib.h>
*/
import "C"
import (
	"os"
	"syscall"
	"unsafe"
)

func renameNoReplace(from, to string) error {
	a, b := C.CString(from), C.CString(to)
	defer C.free(unsafe.Pointer(a))
	defer C.free(unsafe.Pointer(b))
	if n, err := C.renamex_np(a, b, C.RENAME_EXCL); n != 0 {
		return err
	}
	return nil
}

func syncSnapshotFile(f *os.File) error {
	if err := f.Sync(); err != nil {
		return err
	}
	_, _, errno := syscall.Syscall(syscall.SYS_FCNTL, f.Fd(), uintptr(syscall.F_FULLFSYNC), 0)
	if errno != 0 {
		return errno
	}
	return nil
}
