package sketch

import (
	"errors"
	"hash/maphash"
	"math"
)

// ErrIncompatible is returned by Merge when the two sketches differ in shape
// (precision, width and depth, k, or relative accuracy), so their summaries
// cannot be combined.
var ErrIncompatible = errors.New("sketch: incompatible sketches")

// seed is shared by every sketch built with a default constructor, so any two
// of them hash a value alike and can be merged within one process. It changes
// from one process to the next: use a ...Func constructor with a fixed hash to
// merge sketches across processes.
var seed = maphash.MakeSeed()

// comparableHash hashes v with maphash under the package seed.
func comparableHash[T comparable](v T) uint64 { return maphash.Comparable(seed, v) }

// mix64 scrambles a hash (the splitmix64 finalizer, a bijection), so a
// hash with weak high or low bits, like FNV-1a on short keys, still picks
// registers and counters evenly.
func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

// mustHash panics if hash is nil, so a missing hash fails in the constructor
// rather than on a later Add.
func mustHash[T any](hash func(T) uint64) {
	if hash == nil {
		panic("sketch: nil hash function")
	}
}

// addTotal returns a + b, panicking if the sum overflows: the frequency
// guarantees assume a total count below 2^64.
func addTotal(a, b uint64) uint64 {
	if b > math.MaxUint64-a {
		panic("sketch: total count overflows uint64")
	}
	return a + b
}
