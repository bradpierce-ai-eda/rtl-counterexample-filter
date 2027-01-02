//go:build darwin && arm64 && cgo

package lifecycle

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

const execFixtureEnv = "RTLFILTER_LIFECYCLE_EXEC_TEST"

func TestLifecycleExecFixture(t *testing.T) {
	switch os.Getenv(execFixtureEnv) {
	case "exit":
		os.Exit(0)
	case "exit7":
		os.Exit(7)
	case "held":
		var bytebuf [1]byte
		if _, err := io.ReadFull(os.Stdin, bytebuf[:]); err != nil {
			os.Exit(111)
		}
		os.Exit(0)
	}
}
func fixtureCmd(t *testing.T, mode string) *exec.Cmd {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, "-test.run=^TestLifecycleExecFixture$")
	cmd.Env = []string{execFixtureEnv + "=" + mode, "GOMAXPROCS=2", "GORACE=atexit_sleep_ms=0"}
	return cmd
}

func TestDarwinOwnedExecFencedStartAndDeniedReap(t *testing.T) {
	root := newGate(t)
	owner := openedGate(t, root.Binding())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	held := observe(t, root)
	cmd := fixtureCmd(t, "exit")
	if started, err := Start(ctx, cmd, owner); started || !errors.Is(err, ErrCoordination) || cmd.Process != nil {
		t.Fatalf("denied owner launch started=%v process=%v err=%v", started, cmd.Process, err)
	}
	releaseLease(t, held)

	cmd = fixtureCmd(t, "exit")
	started, err := Start(ctx, cmd, owner)
	if !started {
		t.Fatal("owner launch missing", err)
	}
	// Even an unexpected release failure after start needs direct cleanup.
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	if err != nil {
		t.Fatal(err)
	}
	if err := waitTerminal(cmd.Process.Pid, true); err != nil {
		t.Fatal(err)
	}
	held = observe(t, root)
	// This owner has an actual terminal unreaped child, not an inference
	// from the gate. Contention denial must never prevent direct cleanup.
	err = Reap(ctx, cmd, owner)
	if !errors.Is(err, ErrCoordination) || cmd.ProcessState == nil || !cmd.ProcessState.Exited() {
		t.Fatalf("denied coordination must still reap: status=%v err=%v", cmd.ProcessState, err)
	}
	if err := waitTerminal(cmd.Process.Pid, false); !errors.Is(err, syscall.ECHILD) {
		t.Fatalf("direct native owner should no longer own reaped child: %v", err)
	}
	releaseLease(t, held)
}

func TestDarwinOwnedExecWaitsHeldExitOutsideGate(t *testing.T) {
	root := newGate(t)
	owner := openedGate(t, root.Binding())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	cmd := fixtureCmd(t, "held")
	cmd.Stdin = r
	started, err := Start(ctx, cmd, owner)
	if !started {
		t.Fatal("owner launch missing", err)
	}
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.Fatal(err)
	}
	r.Close()
	wait := make(chan error, 1)
	go func() { wait <- Wait(ctx, cmd, owner) }()
	reaped := false
	defer func() {
		if !reaped {
			_ = cmd.Process.Kill()
			select {
			case <-wait:
			case <-ctx.Done():
				t.Error("direct owner fixture cleanup unresolved")
			}
		}
	}()
	// Actual child cannot exit before its byte, so native terminal proof
	// cannot yet occur. The exclusive observer lease must be available during that wait.
	lease := observe(t, root)
	releaseLease(t, lease)
	select {
	case err := <-wait:
		reaped = true
		t.Fatalf("child wait returned before release: %v", err)
	default:
	}
	if _, err = w.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	w.Close()
	select {
	case err := <-wait:
		reaped = true
		if err != nil || cmd.ProcessState == nil || !cmd.ProcessState.Success() {
			t.Fatalf("normal owner reap: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("held exit fixture exceeded existing bound")
	}
	// Real nonzero terminal process status is distinct from coordination.
	bad := fixtureCmd(t, "exit7")
	started, err = Start(ctx, bad, owner)
	if !started {
		t.Fatal("exit7 launch missing", err)
	}
	if err != nil {
		_ = bad.Process.Kill()
		_ = bad.Wait()
		t.Fatal(err)
	}
	err = Wait(ctx, bad, owner)
	var ee *exec.ExitError
	if errors.Is(err, ErrCoordination) || !errors.As(err, &ee) || ee.ExitCode() != 7 {
		t.Fatalf("ordinary exit status conflated with coordination: %v", err)
	}
}

// Misuse of the reap-only API is fail-closed and never holds the gate or
// blocks in Wait on a still-running process. Keep the child alive on its pipe
// until the test has actually received that refusal. Then the regular owned
// Wait proves exit and reaps. A cutoff path kills and resolves the test child.
func TestDarwinReapLivePreconditionRefusesWithoutWaiting(t *testing.T) {
	root := newGate(t)
	owner := openedGate(t, root.Binding())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	cmd := fixtureCmd(t, "held")
	cmd.Stdin = r
	started, err := Start(ctx, cmd, owner)
	if !started {
		t.Fatal("owner launch missing", err)
	}
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.Fatal(err)
	}
	r.Close()
	result := make(chan error, 1)
	waitReturned := false
	defer func() {
		// If reap returned, sole ownership belongs back to this fixture.
		// A failed assertion before normal release must not leak its child.
		if waitReturned && cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	go func() { result <- Reap(ctx, cmd, owner) }()
	select {
	case err = <-result:
		waitReturned = true
		if !errors.Is(err, ErrCoordination) || cmd.ProcessState != nil {
			t.Fatalf("reap misused on live child: status=%v err=%v", cmd.ProcessState, err)
		}
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		// The misuse call owns any wait it attempted. After kill, no
		// concurrent direct Wait is allowed; it must finish first.
		select {
		case <-result:
			waitReturned = true
		case <-time.After(time.Second):
			t.Error("test child direct wait still unresolved after kill")
		}
		t.Fatal("reap blocked on a running child")
	}
	// The failure did not take or retain the gate.
	releaseLease(t, observe(t, root))
	if _, err := w.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	w.Close()
	if err := Wait(ctx, cmd, owner); err != nil || cmd.ProcessState == nil || !cmd.ProcessState.Success() {
		t.Fatalf("actual held-exit cleanup failed status=%v err=%v", cmd.ProcessState, err)
	}
}
