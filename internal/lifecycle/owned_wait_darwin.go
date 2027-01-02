//go:build darwin && arm64 && cgo

package lifecycle

/*
#include <sys/types.h>
#include <sys/wait.h>
#include <signal.h>
#include <errno.h>

static int terminal_held_exit(int pid, int blocking) {
	siginfo_t info = {0};
	int flags = WEXITED | WNOWAIT;
	if (!blocking) flags |= WNOHANG;
	if (waitid(P_PID, (id_t)pid, &info, flags) != 0) return -errno;
	if (info.si_pid != pid) return -EIO;
	if (info.si_code != CLD_EXITED && info.si_code != CLD_KILLED &&
	    info.si_code != CLD_DUMPED) return -EIO;
	return 1;
}
*/
import "C"

import (
	"fmt"
	"syscall"
)

func waitTerminal(pid int, blocking bool) error {
	if pid <= 0 {
		return fmt.Errorf("invalid direct owned pid")
	}
	block := 0
	if blocking {
		block = 1
	}
	// A failed/interrupting native call is not positive evidence. The caller
	// still performs direct Wait for actual cleanup, with an unsafe report.
	n := C.terminal_held_exit(C.int(pid), C.int(block))
	if n == 1 {
		return nil
	}
	return fmt.Errorf("direct-owner WNOWAIT terminal proof: %w", syscall.Errno(-n))
}
