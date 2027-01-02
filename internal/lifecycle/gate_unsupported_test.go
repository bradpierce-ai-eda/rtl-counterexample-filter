//go:build !darwin || !arm64 || !cgo

package lifecycle

import (
	"errors"
	"testing"
)

func TestUnsupportedLifecycleGateFailsClosed(t *testing.T) {
	if g, err := Create(t.TempDir()); g != nil || !errors.Is(err, ErrUnsupported) {
		t.Fatal("unsupported gate create must reject", err)
	}
	if g, err := Open(Binding{}); g != nil || !errors.Is(err, ErrUnsupported) {
		t.Fatal("unsupported gate open must reject", err)
	}
}
