package rangequery

import (
	"slices"

	"github.com/maxclav/ds/container"
)

var _ RangeQuery[int] = (*SegmentTree[int])(nil)

// SegmentTree combines the values in any range with an associative function,
// such as sum, min, max, gcd or matrix product, while values change. It is a
// complete binary tree stored in a slice like a binary heap: node k has the
// children 2k and 2k+1 and holds the combination of every leaf below it. The
// leaves are the values, padded with the identity up to a power of two.
//
// Use NewSegmentTree to create one: the zero value has no combine function.
type SegmentTree[T any] struct {
	n        int // number of positions
	size     int // number of leaves: the smallest power of two that is at least n, and at least 1
	tree     []T // tree[1] is the root; position i is the leaf tree[size+i]
	combine  func(a, b T) T
	identity T
}

// NewSegmentTree returns a tree over a copy of values. combine must be
// associative, combine(combine(a, b), c) == combine(a, combine(b, c)), and
// identity its neutral element, combine(identity, x) == combine(x, identity)
// == x. combine need not be commutative: values are always combined from left
// to right. NewSegmentTree panics if combine is nil, and runs in O(n).
func NewSegmentTree[T any](values []T, combine func(a, b T) T, identity T) *SegmentTree[T] {
	if combine == nil {
		panic("rangequery: nil combine function")
	}
	size := 1
	for size < len(values) {
		size *= 2
	}
	s := &SegmentTree[T]{n: len(values), size: size, tree: make([]T, 2*size), combine: combine, identity: identity}
	copy(s.tree[size:], values)
	for i := size + len(values); i < 2*size; i++ {
		s.tree[i] = identity
	}
	for k := size - 1; k >= 1; k-- {
		s.pull(k)
	}
	return s
}

// pull recomputes node k from its two children.
func (s *SegmentTree[T]) pull(k int) {
	s.tree[k] = s.combine(s.tree[2*k], s.tree[2*k+1])
}

// Update sets the value at position i and recomputes every node above it, so
// it runs in O(log n).
func (s *SegmentTree[T]) Update(i int, value T) {
	checkIndex(i, s.n)
	k := s.size + i
	s.tree[k] = value
	for k > 1 {
		k /= 2
		s.pull(k)
	}
}

// Query returns the combination of the values at positions l to r-1, in
// order, or the identity when l == r. It panics unless 0 <= l <= r <= Len,
// and runs in O(log n).
func (s *SegmentTree[T]) Query(l, r int) T {
	checkRange(l, r, s.n)
	// Climb from both ends at once over the leaves in [l, r). A left end that
	// is a right child sticks out of its parent: it joins the left result and
	// the end moves right. The right end works the same way, mirrored. Two
	// separate results keep the left-to-right order.
	left, right := s.identity, s.identity
	for l, r = l+s.size, r+s.size; l < r; l, r = l/2, r/2 {
		if l%2 == 1 {
			left = s.combine(left, s.tree[l])
			l++
		}
		if r%2 == 1 {
			r--
			right = s.combine(s.tree[r], right)
		}
	}
	return s.combine(left, right)
}

// Len returns the number of positions. It runs in O(1).
func (s *SegmentTree[T]) Len() int {
	return s.n
}

// String prints the values like a slice: [1 2 3]. It runs in O(n).
func (s *SegmentTree[T]) String() string {
	return container.String(slices.Values(s.tree[s.size : s.size+s.n]))
}

// checkIndex panics unless 0 <= i < n. Every RangeQuery in the package uses it.
func checkIndex(i, n int) {
	if i < 0 || i >= n {
		panic("rangequery: index out of range")
	}
}

// checkRange panics unless 0 <= l <= r <= n. Every RangeQuery in the package
// uses it.
func checkRange(l, r, n int) {
	if l < 0 || l > r || r > n {
		panic("rangequery: invalid range, need 0 <= l <= r <= Len")
	}
}
