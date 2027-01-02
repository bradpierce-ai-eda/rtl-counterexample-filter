//go:build darwin && arm64 && cgo

package sourceadmit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/artifact/local"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/platform/darwin"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

// Staged is owned by the trusted caller. Inputs and directories become the
// exact runner profile inventory; no compiler/observer behavior is inferred.
type Staged struct {
	Directory                             string
	ContextHash, ReviewHash, ObserverHash string
	Inputs                                []runner.StagedInput
	Directories                           []string
}

// Stage checks the actual copied original closure and installs only the
// independently bound observer, never any original-provided observer bytes.
// This lower seam does not run a compiler. Native launch must reverify the
// exact physical inventory and separately qualify elaboration and observation.
func (b *Bound) Stage(ctx context.Context, requestRoot, privateParent string, side darwin.SourceSide) (out Staged, err error) {
	if b == nil {
		return out, fmt.Errorf("source: missing approved admission")
	}
	c, o := b.ref, b.refObserver
	if side == darwin.CandidateSource {
		c, o = b.cand, b.candObserver
	} else if side != darwin.ReferenceSource {
		return out, fmt.Errorf("source: invalid side")
	}
	stage, err := darwin.StageSourceClosure(ctx, requestRoot, privateParent, side, c)
	if err != nil {
		return out, err
	}
	complete := false
	defer func() {
		if !complete {
			err = errors.Join(err, os.RemoveAll(stage))
		}
	}()
	root, err := os.OpenRoot(stage)
	if err != nil {
		return out, err
	}
	defer root.Close()
	read := func(name string, limit int64) ([]byte, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			return nil, err
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || !info.Mode().IsRegular() || info.Mode().Perm() != 0400 || stat.Nlink != 1 || stat.Uid != uint32(os.Geteuid()) {
			return nil, fmt.Errorf("source: invalid owned staged file")
		}
		return io.ReadAll(io.LimitReader(f, limit))
	}
	if err := CheckClosure(ctx, c, read); err != nil {
		return out, err
	}
	obs := runner.StagedInput{Name: observerName, Bytes: int64(len(o.Bytes)), SHA256: o.SHA256}
	if err := darwin.StageInput(ctx, stage, obs, o.Bytes); err != nil {
		return out, err
	}
	out = Staged{Directory: stage, ContextHash: o.ContextHash, ReviewHash: o.ReviewHash, ObserverHash: o.SHA256, Directories: append([]string(nil), c.IncludeDirs...)}
	for _, f := range c.Files {
		out.Inputs = append(out.Inputs, runner.StagedInput{Name: f.Path, Bytes: int64(f.Bytes), SHA256: f.SHA256})
	}
	out.Inputs = append(out.Inputs, obs)
	// Only the bounded detached inventory is supplied. Native runner verifies
	// actual physical tree again on invocation (including observer).
	if _, _, err := (runner.Profile{StagedInputs: out.Inputs, StagedDirectories: out.Directories}).StagedTree(); err != nil {
		return Staged{}, err
	}
	complete = true
	return out, nil
}

// StageBudgeted binds source and observer staging to the same independently
// provisioned physical owner as the state/artifact/copy budget. Staged bytes
// remain charged until their owner safely removes them. Native output growth
// and live-process reservations are separate obligations before tool launch.
func (b *Bound) StageBudgeted(ctx context.Context, requestRoot, privateParent string, side darwin.SourceSide, budget *local.Budget) (out Staged, err error) {
	if b == nil || budget == nil || !budget.Covered(privateParent) {
		return out, local.ErrCapacityHold
	}
	c, o := b.ref, b.refObserver
	if side == darwin.CandidateSource {
		c, o = b.cand, b.candObserver
	} else if side != darwin.ReferenceSource {
		return out, fmt.Errorf("source: invalid side")
	}
	profile := runner.Profile{StagedDirectories: c.IncludeDirs}
	a := local.Allocation{Files: []int64{int64(len(o.Bytes))}}
	for _, f := range c.Files {
		profile.StagedInputs = append(profile.StagedInputs, runner.StagedInput{Name: f.Path, Bytes: int64(f.Bytes), SHA256: f.SHA256})
		a.Files = append(a.Files, int64(f.Bytes))
	}
	_, dirs, err := profile.StagedTree()
	if err != nil {
		return out, err
	}
	a.Directories = 1 + len(dirs)
	permit, err := budget.Reserve(ctx, a)
	if err != nil {
		return out, err
	}
	defer func() {
		c, done := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer done()
		_, e := permit.Finish(c)
		if e != nil {
			out = Staged{}
			err = errors.Join(err, e)
		}
	}()
	return b.Stage(ctx, requestRoot, privateParent, side)
}
