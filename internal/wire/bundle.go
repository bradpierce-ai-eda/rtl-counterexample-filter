package wire

import "github.com/bradpierce-ai-eda/rtl-counterexample-filter/docs"

// NewBundledValidator loads the exact published schema embedded at build time.
// It does not access the filesystem or network.
func NewBundledValidator() (*Validator, error) {
	return NewValidator([]byte(docs.SchemaV1()))
}
