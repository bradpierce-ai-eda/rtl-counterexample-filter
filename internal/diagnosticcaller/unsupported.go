//go:build !darwin || !arm64 || !cgo

package diagnosticcaller

import (
	"context"
	"os"
)

// Run refuses unsupported native execution; no portable success stub.
func Run(context.Context, Config) (Outcome, error) {
	return Outcome{CallerDisposition: "incomplete"}, ErrUnavailable
}

// OpenResultWriter refuses native pipe dispatch on unsupported hosts.
func OpenResultWriter(int) (*os.File, error) { return nil, ErrUnavailable }
