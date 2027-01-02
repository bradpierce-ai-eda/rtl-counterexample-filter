package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// ErrCoordination marks a failed cooperative lifecycle transition or positive
// ownership assertion separately from ordinary native program exit status.
var ErrCoordination = errors.New("lifecycle: cooperative transition unsafe")

func coordination(err error) error {
	if err == nil {
		return nil
	}
	return errors.Join(ErrCoordination, err)
}

func directIO(cmd *exec.Cmd) bool {
	// cmd.Wait must not hold a lease across exec-managed I/O drains or a
	// context interrupt/wait-delay goroutine. These wrappers support the
	// reviewed ordinary exec.Command + direct files/pipes only.
	if cmd == nil || cmd.Cancel != nil || cmd.WaitDelay != 0 {
		return false
	}
	for _, stream := range []any{cmd.Stdin, cmd.Stdout, cmd.Stderr} {
		if stream == nil {
			continue
		}
		if f, ok := stream.(*os.File); !ok || f == nil {
			return false
		}
	}
	return true
}

// Start holds the shared owner mutation fence only across launch. started is true
// even if release subsequently fails, in which case the caller still owns an
// actual process and must clean it up and mark qualification unsafe.
func Start(ctx context.Context, cmd *exec.Cmd, g *Gate) (started bool, err error) {
	if cmd == nil {
		return false, coordination(errors.New("missing command"))
	}
	if g == nil {
		err = cmd.Start()
		return err == nil, err
	}
	if !directIO(cmd) {
		return false, coordination(errors.New("unsupported command I/O/wait ownership"))
	}
	release, err := g.AcquireOwner(ctx)
	if err != nil {
		return false, coordination(err)
	}
	if err = ctx.Err(); err != nil {
		return false, errors.Join(err, coordination(release()))
	}
	err = cmd.Start()
	return err == nil, errors.Join(err, coordination(release()))
}

// Reap may only be called by the sole actual direct owner after a positive
// WNOWAIT exit observation. Verify that precondition even for a bad caller;
// if terminal ownership is not affirmatively established, refuse without a
// blocking Wait or pretending cleanup is complete. Once positively terminal,
// always perform actual direct Wait even if the fence fails; callers report
// that coordination failure as unsafe. A normal nonzero ExitError alone does
// not imply coordination failure.
func Reap(ctx context.Context, cmd *exec.Cmd, g *Gate) error {
	if cmd == nil || cmd.Process == nil {
		return coordination(errors.New("missing owned process"))
	}
	if err := waitTerminal(cmd.Process.Pid, false); err != nil {
		return coordination(fmt.Errorf("reap precondition: %w", err))
	}
	if g == nil {
		return cmd.Wait()
	}
	return reapTerminal(ctx, cmd, g)
}

// Wait is the ordinary directly owned process waiter. Block on the native
// terminal WNOWAIT assertion with no fence held; then reap the held exit under
// the shared owner fence. The actual caller remains responsible for existing
// bounded shutdown/cancellation. This never starts a fresh cleanup timer.
func Wait(ctx context.Context, cmd *exec.Cmd, g *Gate) error {
	if cmd == nil || cmd.Process == nil {
		return coordination(errors.New("missing owned process"))
	}
	if g == nil {
		return cmd.Wait()
	}
	if err := waitTerminal(cmd.Process.Pid, true); err != nil {
		return errors.Join(coordination(fmt.Errorf("held exit: %w", err)), cmd.Wait())
	}
	return reapTerminal(ctx, cmd, g)
}

func reapTerminal(ctx context.Context, cmd *exec.Cmd, g *Gate) error {
	if !directIO(cmd) {
		return errors.Join(coordination(errors.New("unsupported command I/O/wait ownership")), cmd.Wait())
	}
	release, err := g.AcquireOwner(ctx)
	if err != nil {
		return errors.Join(coordination(err), cmd.Wait())
	}
	waitErr := cmd.Wait() // already affirmatively terminal, no running-child wait
	return errors.Join(waitErr, coordination(release()))
}
