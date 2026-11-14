package filter

import (
	"fmt"
	"hash/maphash"
	"math"
)

// CountingBloomFilter is a Bloom filter whose bits are replaced by small
// counters (Fan, Cao, Almeida and Broder 2000), so values can be removed: Add
// increments the k counters a value hashes to, Remove decrements them and
// MayContain reports whether they are all non-zero. It is sized like
// BloomFilter, with one counter per bit.
//
// Counters are bytes that saturate at 255: a saturated counter no longer
// knows its true count, so it is never decremented again. That keeps it from
// causing false negatives, at the cost of never returning to zero.
//
// Removing a value that was never added can create false negatives: if it was
// a false positive, the counters it decrements belong to other values.
//
// The zero value is not usable: create one with NewCountingBloomFilter or
// NewCountingBloomFilterFunc.
type CountingBloomFilter[T any] struct {
	counters []uint8 // m counters
	k        int     // number of hash functions
	hasher   maphash.Hasher[T]
	seed     maphash.Seed
}

var _ Filter[int] = (*CountingBloomFilter[int])(nil)

// NewCountingBloomFilter returns an empty counting Bloom filter sized to hold
// n values with the given false positive rate, comparing values with ==. It is
// sized like NewBloomFilter and panics on the same invalid arguments.
// NewCountingBloomFilter runs in O(m).
func NewCountingBloomFilter[T comparable](n int, falsePositiveRate float64) *CountingBloomFilter[T] {
	return NewCountingBloomFilterFunc(n, falsePositiveRate, maphash.ComparableHasher[T]{})
}

// NewCountingBloomFilterFunc is like NewCountingBloomFilter but hashes values
// with hasher. NewCountingBloomFilterFunc runs in O(m).
func NewCountingBloomFilterFunc[T any](n int, falsePositiveRate float64, hasher maphash.Hasher[T]) *CountingBloomFilter[T] {
	mustHasher(hasher)
	m, k := bloomSize(n, falsePositiveRate)
	return &CountingBloomFilter[T]{
		counters: make([]uint8, m),
		k:        k,
		hasher:   hasher,
		seed:     maphash.MakeSeed(),
	}
}

// Add increments the k counters value hashes to, except saturated ones.
// Add runs in O(k).
func (f *CountingBloomFilter[T]) Add(value T) {
	h1, h2 := f.hash(value)
	for i := range uint64(f.k) {
		c := &f.counters[f.position(h1, h2, i)]
		if *c < math.MaxUint8 {
			*c++
		}
	}
}

// Remove removes one occurrence of value by decrementing the k counters it
// hashes to. If one of them is zero, value is certainly absent and nothing
// changes. Saturated counters are left as they are. Removing a value that was
// never added can create false negatives (see CountingBloomFilter).
// Remove runs in O(k).
func (f *CountingBloomFilter[T]) Remove(value T) {
	h1, h2 := f.hash(value)
	if !f.contains(h1, h2) {
		return
	}
	for i := range uint64(f.k) {
		c := &f.counters[f.position(h1, h2, i)]
		// The zero check matters when two of the k positions coincide.
		if *c > 0 && *c < math.MaxUint8 {
			*c--
		}
	}
}

// MayContain reports whether value may have been added: false means it
// certainly was not (or was removed). MayContain runs in O(k).
func (f *CountingBloomFilter[T]) MayContain(value T) bool {
	return f.contains(f.hash(value))
}

// String returns the size of the filter, like
// CountingBloomFilter{counters: 9586, hashes: 7}. String runs in O(1).
func (f *CountingBloomFilter[T]) String() string {
	return fmt.Sprintf("CountingBloomFilter{counters: %d, hashes: %d}", len(f.counters), f.k)
}

// hash returns the two halves of value's hash used by double hashing.
func (f *CountingBloomFilter[T]) hash(value T) (h1, h2 uint64) {
	return doubleHash(hash64(f.hasher, f.seed, value))
}

// position returns the i-th of the k counter positions.
func (f *CountingBloomFilter[T]) position(h1, h2, i uint64) uint64 {
	return (h1 + i*h2) % uint64(len(f.counters))
}

// contains reports whether the k counters at the positions are all non-zero.
func (f *CountingBloomFilter[T]) contains(h1, h2 uint64) bool {
	for i := range uint64(f.k) {
		if f.counters[f.position(h1, h2, i)] == 0 {
			return false
		}
	}
	return true
}
