package diagnosticworker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func supportedMode(mode string) bool {
	switch mode {
	case "normal", "barrier", "crash", "hang", "flood", "malformed", "partial", "late", "stale", "bounded_no_bug", "failure", "wrong-identity", "registration-kill", "registration-window":
		return true
	}
	return false
}

// RunChild is the trusted same-binary harmless diagnostic child role. The
// ready marker is an observation of activity, not signal authority. No RTL
// or arbitrary caller command is accepted. External oversight remains needed.
func RunChild(ctx context.Context, dir, mode string) error {
	if ctx == nil || ctx.Err() != nil || !supportedMode(mode) {
		return errors.New("diagnostic child mode refused")
	}
	if _, ok := ctx.Deadline(); !ok {
		return errors.New("bounded child context required")
	}
	if err := privateDir(dir); err != nil {
		return err
	}
	wd, err := os.Getwd()
	if err != nil || wd != dir {
		return errors.New("child directory mismatch")
	}
	if err := writeExclusive(filepath.Join(dir, "ready"), []byte(fmt.Sprintf("%d\n", os.Getpid()))); err != nil {
		return err
	}
	if mode != "normal" {
		if err := waitMarker(ctx, filepath.Join(dir, "release")); err != nil {
			return err
		}
	}
	if mode == "hang" || mode == "crash" || mode == "registration-kill" || mode == "registration-window" {
		<-ctx.Done()
		return ctx.Err()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(100 * time.Millisecond):
		return nil
	}
}
