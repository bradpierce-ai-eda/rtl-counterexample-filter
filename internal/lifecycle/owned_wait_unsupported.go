//go:build !darwin || !arm64 || !cgo

package lifecycle

func waitTerminal(int, bool) error { return ErrUnsupported }
