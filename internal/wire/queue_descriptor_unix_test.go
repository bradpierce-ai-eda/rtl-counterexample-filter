//go:build darwin || linux

package wire

import (
	"errors"
	"os"
	"syscall"
	"testing"
)

func TestPhysicalQueuePipeDupAndDirection(t *testing.T) {
	f := newQueueFixture(t, 1, 5000000, 0)
	q := newQueue(t, f)
	inR, inW := openTestPipe(t)
	outR, outW := openTestPipe(t)
	if err := q.AttachWorker("reversed", inW, outR, frozenCapability(), 1000000); !errors.Is(err, ErrQueueState) {
		t.Fatalf("worker pipe directions accepted: %v", err)
	}
	if err := q.AttachWorker("w1", inR, outW, frozenCapability(), 1000000); err != nil {
		t.Fatal(err)
	}
	conn, err := inR.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var n int
	var dupErr error
	if err := conn.Control(func(fd uintptr) { n, dupErr = syscall.Dup(int(fd)) }); err != nil || dupErr != nil {
		t.Fatalf("fixture dup: %v %v", err, dupErr)
	}
	duplicate := os.NewFile(uintptr(n), "queue_fixture_dup")
	t.Cleanup(func() { _ = duplicate.Close() })
	_, spareW := openTestPipe(t)
	if err := q.AttachWorker("w2", duplicate, spareW, frozenCapability(), 1000000); !errors.Is(err, ErrQueueState) {
		t.Fatal("duplicated kernel endpoint accepted")
	}
}
