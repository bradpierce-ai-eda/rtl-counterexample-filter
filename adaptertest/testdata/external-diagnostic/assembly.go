package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"time"

	api "github.com/bradpierce-ai-eda/rtl-counterexample-filter/adapterapi"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/app/diagnosticrun"
)

const assemblyConfigEnv = "RTLFILTER_DIAGNOSTIC_PRIVATE_CONFIG"

// checkAssemblyPrivateConfig independently checks actual local controlled
// fixture bytes at the caller, coordinator, and worker startup boundaries.
// The expected declaration is not sourced from the private config. No
// config/path/OS error is returned or logged. Bounded regular-file handling
// here is for this private fixture only, not arbitrary hostile input.
func checkAssemblyPrivateConfig(ctx context.Context) error {
	if ctx == nil || ctx.Err() != nil {
		return app.ErrAdmission
	}
	path := os.Getenv(assemblyConfigEnv)
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return app.ErrAdmission
	}
	physical, e := filepath.EvalSymlinks(path)
	if e != nil || physical != path {
		return app.ErrAdmission
	}
	fd, e := syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if e != nil {
		return app.ErrAdmission
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() < 1 || st.Size() > 256 {
		return app.ErrAdmission
	}
	info, ok := st.Sys().(*syscall.Stat_t)
	if !ok || info.Uid != uint32(os.Geteuid()) || info.Nlink != 1 {
		return app.ErrAdmission
	}
	data, e := io.ReadAll(io.LimitReader(f, 257))
	if e != nil || int64(len(data)) != st.Size() || !strings.HasPrefix(string(data), "seat=granted\n") || ctx.Err() != nil {
		return app.ErrAdmission
	}
	after, e := f.Stat()
	named, ne := os.Lstat(path)
	if e != nil || ne != nil || !os.SameFile(st, after) || !os.SameFile(st, named) || after.Mode() != st.Mode() || !after.ModTime().Equal(st.ModTime()) || after.Size() != st.Size() {
		return app.ErrAdmission
	}
	observed := diagnosticDeclaration(fmt.Sprintf("%x", sha256.Sum256(data)))
	if !reflect.DeepEqual(observed, expectedDeclaration()) {
		return app.ErrAdmission
	}
	return nil
}

// The assembly selection is compile-time private search plus retained
// default replay. Every actual operation-factory admission rechecks private
// fixture configuration; this is deliberately not a fallback path.
func privateAssemblyFactory(ctx context.Context) (app.DiagnosticOperations, error) {
	if e := checkAssemblyPrivateConfig(ctx); e != nil {
		return app.DiagnosticOperations{}, app.ErrAdmission
	}
	ops, e := privateSearchComposition(ctx)
	if e != nil {
		return app.DiagnosticOperations{}, e
	}
	// A bounded, redacted stderr marker from the actual selected callback;
	// never put diagnostics into the worker protocol stdout.
	selected := ops.Search
	if len(os.Args) > 1 && os.Args[1] == "--diagnostic-worker" {
		ops.Search = func(ctx context.Context, in api.DiagnosticSearchInput) (api.DiagnosticProposal, error) {
			p, e := selected(ctx, in)
			if e == nil {
				_, _ = fmt.Fprintf(os.Stderr, "private diagnostic search completed pid=%d fixture=%s\n", os.Getpid(), p.RequestID)
			}
			return p, e
		}
	}
	return ops, nil
}

func runPrivateAssembly(args []string) error {
	// Harmless child re-execution only implements the fixed process fixture;
	// it does not run a private adapter or require private configuration.
	if len(args) > 0 && args[0] != "--diagnostic-child" {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		e := checkAssemblyPrivateConfig(ctx)
		cancel()
		if e != nil {
			return app.ErrAdmission
		}
	}
	return diagnosticrun.Main(args, privateAssemblyFactory)
}
