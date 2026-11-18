package rangequery

import (
	"math/bits"
	"slices"

	"github.com/maxclav/ds/container"
)

// SparseTable answers range queries over values that never change in O(1),
// after an O(n log n) build, for a combine function that is associative and
// idempotent, combine(x, x) == x: min, max, gcd, bitwise and, bitwise or.
// Level j of the table holds, at index i, the combination of the 2^j values
// that start at position i. A query over [l, r) combines the two blocks of
// length 2^k, the largest power of two that fits, that start at l and end at
// r. They overlap, and idempotence makes the overlap harmless. A sum or a
// product is not idempotent: use FenwickTree or SegmentTree for those.
//
// SparseTable has no Update, so it is not a RangeQuery. Pick it over
// SegmentTree when the values never change and queries dominate: a query runs
// in O(1) instead of O(log n), at the cost of O(n log n) memory instead of
// O(n). Since it never changes, queries may run concurrently.
//
// Use NewSparseTable to create one: the zero value has no combine function.
type SparseTable[T any] struct {
	table    [][]T // table[j][i] combines the values at positions i to i+2^j-1; table[0] holds the values
	combine  func(a, b T) T
	identity T
}

// NewSparseTable returns a table over a copy of values. combine must be
// associative and idempotent, and identity its neutral element, as in
// NewSegmentTree. combine need not be commutative: values are always combined
// from left to right. NewSparseTable panics if combine is nil, and runs in
// O(n log n).
func NewSparseTable[T any](values []T, combine func(a, b T) T, identity T) *SparseTable[T] {
	if combine == nil {
		panic("rangequery: nil combine function")
	}
	table := [][]T{slices.Clone(values)}
	for j := 1; 1<<j <= len(values); j++ {
		prev, half := table[j-1], 1<<(j-1)
		level := make([]T, len(prev)-half)
		for i := range level {
			level[i] = combine(prev[i], prev[i+half])
		}
		table = append(table, level)
	}
	return &SparseTable[T]{table: table, combine: combine, identity: identity}
}

// Query returns the combination of the values at positions l to r-1, in
// order, or the identity when l == r. It panics unless 0 <= l <= r <= Len,
// and runs in O(1).
func (s *SparseTable[T]) Query(l, r int) T {
	checkRange(l, r, s.Len())
	if l == r {
		return s.identity
	}
	k := bits.Len(uint(r-l)) - 1
	return s.combine(s.table[k][l], s.table[k][r-1<<k])
}

// Len returns the number of positions. It runs in O(1).
func (s *SparseTable[T]) Len() int {
	return len(s.table[0])
}

// String prints the values like a slice: [1 2 3]. It runs in O(n).
func (s *SparseTable[T]) String() string {
	return container.String(slices.Values(s.table[0]))
}
