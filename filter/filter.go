package filter

import (
	"fmt"
	"hash/maphash"
)

// Filter tests membership approximately, using little memory: MayContain can
// return true for a value that was never added, but never false for one that was.
type Filter[T any] interface {
	fmt.Stringer
	Add(value T)
	MayContain(value T) bool
}

// mustHasher panics if hasher is nil, so a missing hasher fails in the
// constructor rather than on a later Add.
func mustHasher[T any](hasher maphash.Hasher[T]) {
	if hasher == nil {
		panic("filter: nil hasher")
	}
}
