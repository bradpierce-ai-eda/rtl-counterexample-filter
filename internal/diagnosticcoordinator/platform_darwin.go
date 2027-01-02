//go:build darwin && arm64 && cgo

package diagnosticcoordinator

import (
	"errors"
	"os"
	"syscall"
)

func requireCoordinatorGroup() error {
	if syscall.Getpgrp() != os.Getpid() {
		return errors.New("coordinator is not independently owned outer group leader")
	}
	return nil
}
func observeMember(pid int) error {
	group, e := syscall.Getpgid(pid)
	if e != nil || group != syscall.Getpgrp() {
		return errors.New("child is not a live member of owned group")
	}
	return syscall.Kill(pid, 0)
}
func openResultPipe(p string) (*os.File, error) {
	return os.OpenFile(p, os.O_WRONLY|syscall.O_NONBLOCK, 0)
}
