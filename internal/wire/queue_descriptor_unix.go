//go:build darwin || linux

package wire

import (
	"os"
	"syscall"
)

// descriptor checks an actual pollable pipe without File.Fd. File.Fd
// can disable OS deadline polling on Unix. A blocking descriptor may
// otherwise silently accept SetReadDeadline without unblocking actual
// stalled I/O. The receiving native owner must transfer the descriptor
// exclusively and never call Fd or alter its mode after transfer.
func descriptor(f *os.File, receive bool) (pipeDescriptor, error) {
	if f == nil {
		return pipeDescriptor{}, ErrQueueState
	}
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeNamedPipe == 0 {
		return pipeDescriptor{}, ErrQueueState
	}
	raw, err := f.SyscallConn()
	if err != nil {
		return pipeDescriptor{}, err
	}
	var fd uintptr
	var flagErr error
	err = raw.Control(func(n uintptr) {
		flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, n, syscall.F_GETFL, 0)
		direction := uintptr(syscall.O_WRONLY)
		if receive {
			direction = uintptr(syscall.O_RDONLY)
		}
		if errno != 0 || flags&syscall.O_NONBLOCK == 0 || flags&syscall.O_ACCMODE != direction {
			flagErr = ErrQueueState
			return
		}
		fd = n
	})
	if err != nil {
		return pipeDescriptor{}, err
	}
	return pipeDescriptor{fd: fd, fileInfo: info}, flagErr
}
