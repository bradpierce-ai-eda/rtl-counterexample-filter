//go:build !darwin && !linux

package wire

import "os"

// No physical pipe qualification on this lane. Preserve portable
// compilation of wire while refusing unqualified deadline ownership.
func descriptor(*os.File, bool) (pipeDescriptor, error) { return pipeDescriptor{}, ErrQueueState }
