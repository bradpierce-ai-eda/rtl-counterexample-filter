package local

import "os"

// Linux portable component tests do not establish Darwin durability.
func syncFile(f *os.File) error { return f.Sync() }
