package diagnosticworker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/runner"
)

func safeID(s string) bool {
	if len(s) < 1 || len(s) > 128 || s == "." || s == ".." {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.') {
			return false
		}
	}
	return true
}
func digestOK(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
func privateDir(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return errors.New("diagnostic physical directory required")
	}
	p, err := filepath.EvalSymlinks(path)
	if err != nil || p != path {
		return errors.New("diagnostic directory alias refused")
	}
	s, err := os.Lstat(path)
	if err != nil {
		return err
	}
	st, ok := s.Sys().(*syscall.Stat_t)
	if !s.IsDir() || s.Mode().Perm()&0077 != 0 || !ok || st.Uid != uint32(os.Geteuid()) {
		return errors.New("diagnostic private directory required")
	}
	return nil
}
func fileDigest(ctx context.Context, path string, max int64) (string, int64, error) {
	p, err := filepath.EvalSymlinks(path)
	if err != nil || p != path {
		return "", 0, errors.New("diagnostic file alias refused")
	}
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return "", 0, err
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	before, err := f.Stat()
	if err != nil || !before.Mode().IsRegular() || before.Size() < 0 || before.Size() > max {
		return "", 0, errors.New("diagnostic file not bounded regular")
	}
	h := sha256.New()
	buf := make([]byte, 64<<10)
	var n int64
	for {
		if err := ctx.Err(); err != nil {
			return "", 0, err
		}
		read, err := f.Read(buf)
		if read > 0 {
			n += int64(read)
			if n > max {
				return "", 0, errors.New("diagnostic file exceeds bound")
			}
			_, _ = h.Write(buf[:read])
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", 0, err
		}
	}
	after, err := f.Stat()
	named, nameErr := os.Lstat(path)
	if err != nil || nameErr != nil || n != before.Size() || n != after.Size() || !after.ModTime().Equal(before.ModTime()) || before.Mode() != after.Mode() || !os.SameFile(before, after) || !os.SameFile(after, named) {
		return "", 0, errors.New("diagnostic file changed during verification")
	}
	return fmt.Sprintf("%x", h.Sum(nil)), n, nil
}
func ensureExecutable(ctx context.Context, c Config) error {
	if !filepath.IsAbs(c.Executable) || filepath.Clean(c.Executable) != c.Executable || !digestOK(c.ExecutableSHA256) {
		return errors.New("diagnostic executable binding invalid")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil || exe != c.Executable {
		return errors.New("diagnostic executable mismatch")
	}
	h, _, err := fileDigest(ctx, c.Executable, runner.MaxExecutableBytes)
	if err != nil || h != c.ExecutableSHA256 {
		return errors.New("diagnostic executable digest mismatch")
	}
	return nil
}
func writeExclusive(path string, data []byte) error {
	if len(data) == 0 || len(data) > 1<<20 {
		return errors.New("diagnostic bytes out of bounds")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	n, writeErr := f.Write(data)
	if writeErr == nil && n != len(data) {
		writeErr = io.ErrShortWrite
	}
	return errors.Join(writeErr, f.Close())
}
func marker(path string) bool {
	s, err := os.Lstat(path)
	return err == nil && s.Mode().IsRegular() && s.Size() <= 64
}
func waitMarker(ctx context.Context, path string) error {
	t := time.NewTicker(10 * time.Millisecond)
	defer t.Stop()
	for {
		if marker(path) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
}
func jsonFile(path string, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return writeExclusive(path, raw)
}
func verifiedBundle(ctx context.Context, dir string, b bundle) error {
	if !digestOK(b.Key) || b.Generation == 0 || b.Model.Kind != "model" || b.Mapping.Kind != "mapping" {
		return errors.New("diagnostic prepared bundle binding invalid")
	}
	path := filepath.Join(dir, "prepared-"+b.Key)
	if err := privateDir(path); err != nil {
		return err
	}
	for _, f := range []struct {
		name string
		ref  artifact
	}{{"model", b.Model}, {"mapping", b.Mapping}} {
		if f.ref.Bytes <= 0 || f.ref.Bytes > runner.MaxStagedBytes || !digestOK(f.ref.SHA256) {
			return errors.New("diagnostic prepared artifact size invalid")
		}
		h, n, err := fileDigest(ctx, filepath.Join(path, f.name), f.ref.Bytes)
		if err != nil || h != f.ref.SHA256 || n != f.ref.Bytes {
			return errors.New("diagnostic prepared artifact mismatch")
		}
	}
	return nil
}
