//go:build !darwin || !arm64 || !cgo

package lifecycle

import "context"

// Gate is unsupported on unqualified platforms. Stubs deliberately fail
// closed rather than emulating the Darwin coordination semantics.
type Gate struct{}

func Create(string) (*Gate, error)                               { return nil, ErrUnsupported }
func Open(Binding) (*Gate, error)                                { return nil, ErrUnsupported }
func (*Gate) Binding() Binding                                   { return Binding{} }
func (*Gate) TryObserve() (func() error, bool, error)            { return nil, false, ErrUnsupported }
func (*Gate) AcquireOwner(context.Context) (func() error, error) { return nil, ErrUnsupported }
func (*Gate) Close() error                                       { return ErrUnsupported }
