//go:build !darwin || !arm64 || !cgo

package diagnosticcoordinator

import (
	"errors"
	"os"
)

func requireCoordinatorGroup() error {
	return errors.New("Darwin ARM64 native diagnostic coordinator required")
}
func observeMember(int) error                 { return requireCoordinatorGroup() }
func openResultPipe(string) (*os.File, error) { return nil, requireCoordinatorGroup() }
