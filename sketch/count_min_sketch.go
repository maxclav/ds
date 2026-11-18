package sketch

import (
	"fmt"
	"math"
)

// CountMinSketch estimates how often each value occurred in a stream
// (Cormode and Muthukrishnan 2005). It keeps d rows of w counters: Add adds a
// value's count to one counter per row, and Estimate returns the smallest of
// those d counters. Other values can only add to them, so the estimate never
// under-counts; with w = ceil(e/epsilon) and d = ceil(ln(1/delta)) it
// over-counts by at most epsilon*Total() with probability at least 1-delta.
//
// The d positions come from a single 64-bit hash by double hashing (Kirsch
// and Mitzenmacher 2006): position i is h1 + i*h2 mod w, where h1 and h2 are
// the two 32-bit halves of the hash. The bound above assumes independent rows,
// which double hashing approximates.
//
// Counts are uint64: Add and Merge panic if the total would overflow.
//
// The zero value is not usable: create one with NewCountMinSketch or
// NewCountMinSketchFunc.
type CountMinSketch[T any] struct {
	counts []uint64 // d rows of w counters, row after row
	width  uint64
	depth  uint64
	total  uint64
	hash   func(T) uint64
}

// NewCountMinSketch returns an empty Count-Min sketch whose estimates exceed
// the true count by at most epsilon times the total count, with probability
// at least 1-delta, comparing values with ==. It uses w = ceil(e/epsilon)
// counters per row and d = ceil(ln(1/delta)) rows. Every sketch it returns in
// a process hashes alike, so two built with the same epsilon and delta can be
// merged. It panics if epsilon or delta is not in (0, 1).
// NewCountMinSketch runs in O(w*d).
func NewCountMinSketch[T comparable](epsilon, delta float64) *CountMinSketch[T] {
	return NewCountMinSketchFunc(epsilon, delta, comparableHash[T])
}

// NewCountMinSketchFunc is like NewCountMinSketch but hashes values with hash.
// The sketch scrambles the hash's bits itself, so any hash that rarely
// collides works. A deterministic one (FNV-1a, say) lets sketches built in
// different processes be merged. It panics if hash is nil. NewCountMinSketchFunc runs in O(w*d).
func NewCountMinSketchFunc[T any](epsilon, delta float64, hash func(T) uint64) *CountMinSketch[T] {
	mustHash(hash)
	if !(epsilon > 0 && epsilon < 1) { // also rejects NaN
		panic("sketch: epsilon must be in (0, 1)")
	}
	if !(delta > 0 && delta < 1) {
		panic("sketch: delta must be in (0, 1)")
	}
	w := math.Ceil(math.E / epsilon)
	d := math.Ceil(math.Log(1 / delta))
	if w*d > math.MaxInt {
		panic("sketch: sketch too large")
	}
	return &CountMinSketch[T]{
		counts: make([]uint64, int(w*d)),
		width:  uint64(w),
		depth:  uint64(d),
		hash:   hash,
	}
}

// Add records count occurrences of value. Add runs in O(d).
func (s *CountMinSketch[T]) Add(value T, count uint64) {
	s.total = addTotal(s.total, count)
	x := mix64(s.hash(value))
	h1, h2 := x&math.MaxUint32, x>>32|1 // h2 odd, so never 0
	for i := range s.depth {
		s.counts[i*s.width+(h1+i*h2)%s.width] += count
	}
}

// Estimate returns the estimated number of occurrences of value: never fewer
// than the true count. Estimate runs in O(d).
func (s *CountMinSketch[T]) Estimate(value T) uint64 {
	x := mix64(s.hash(value))
	h1, h2 := x&math.MaxUint32, x>>32|1
	least := uint64(math.MaxUint64)
	for i := range s.depth {
		least = min(least, s.counts[i*s.width+(h1+i*h2)%s.width])
	}
	return least
}

// Total returns the sum of all counts added. Total runs in O(1).
func (s *CountMinSketch[T]) Total() uint64 { return s.total }

// Merge adds every count recorded by other to s, as if s had seen both
// streams. Both sketches must hash alike. Two from NewCountMinSketch do; Func
// sketches must share the same hash function, which Merge cannot check. Merge
// returns an error wrapping ErrIncompatible if the widths or depths differ.
// Merge runs in O(w*d).
func (s *CountMinSketch[T]) Merge(other *CountMinSketch[T]) error {
	if s.width != other.width || s.depth != other.depth {
		return fmt.Errorf("%w: width %d and %d, depth %d and %d",
			ErrIncompatible, s.width, other.width, s.depth, other.depth)
	}
	s.total = addTotal(s.total, other.total)
	for i, c := range other.counts {
		s.counts[i] += c
	}
	return nil
}

// Clear empties the sketch. Clear runs in O(w*d).
func (s *CountMinSketch[T]) Clear() {
	clear(s.counts)
	s.total = 0
}

// String returns the size of the sketch, like
// CountMinSketch{width: 272, depth: 5}. String runs in O(1).
func (s *CountMinSketch[T]) String() string {
	return fmt.Sprintf("CountMinSketch{width: %d, depth: %d}", s.width, s.depth)
}
