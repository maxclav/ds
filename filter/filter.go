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

// comparableHash returns a hash function for comparable values under a new
// random seed. maphash.Comparable does not allocate for values without
// pointers (ints, strings, structs of those).
func comparableHash[T comparable]() func(T) uint64 {
	seed := maphash.MakeSeed()
	return func(value T) uint64 { return maphash.Comparable(seed, value) }
}

// hasherHash returns a hash function that feeds values to hasher under a new
// random seed. It panics if hasher is nil, so a missing hasher fails in the
// constructor rather than on a later Add.
//
// ponytail: h escapes through the Hasher interface call, one 160-byte
// allocation per hash on the ...Func path. A scratch Hash kept in the filter
// would remove it but make concurrent readers race; the comparable
// constructors avoid it with maphash.Comparable. Upgrade path: a constructor
// that takes a plain func(T) uint64, as the sketch package does (an API
// change).
func hasherHash[T any](hasher maphash.Hasher[T]) func(T) uint64 {
	if hasher == nil {
		panic("filter: nil hasher")
	}
	seed := maphash.MakeSeed()
	return func(value T) uint64 {
		var h maphash.Hash
		h.SetSeed(seed)
		hasher.Hash(&h, value)
		return h.Sum64()
	}
}
