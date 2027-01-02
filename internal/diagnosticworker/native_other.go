//go:build !darwin || !arm64 || !cgo

package diagnosticworker

import (
	"context"
	"errors"
)

func supportedPlatform() bool { return false }
func validateOuterGroup() error {
	return errors.New("diagnostic native worker unsupported on this platform")
}
func nativeChild(context.Context, Config, string, string) error { return validateOuterGroup() }
