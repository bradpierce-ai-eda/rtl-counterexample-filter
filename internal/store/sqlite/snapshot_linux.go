package sqlite

/*
#define _GNU_SOURCE
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
*/
import "C"
import (
	"os"
	"unsafe"
)

func renameNoReplace(from, to string) error {
	a, b := C.CString(from), C.CString(to)
	defer C.free(unsafe.Pointer(a))
	defer C.free(unsafe.Pointer(b))
	if n, err := C.renameat2(C.AT_FDCWD, a, C.AT_FDCWD, b, C.RENAME_NOREPLACE); n != 0 {
		return err
	}
	return nil
}

func syncSnapshotFile(f *os.File) error { return f.Sync() }
