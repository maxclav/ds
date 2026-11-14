package rangequery

import (
	"slices"

	"github.com/maxclav/ds/container"
)

var _ RangeQuery[int] = (*FenwickTree[int])(nil)

// FenwickTree, also called a binary indexed tree, keeps the prefix sums of a
// sequence of numbers so that changing a value and summing a range both run
// in O(log n). Counting positions from 1, node i of the tree holds the sum of
// the lowbit(i) values that end at i, where lowbit(i) = i & -i is the lowest
// set bit of i. Adding lowbit(i) to i walks up to the nodes that also cover
// position i, and removing it walks down to the previous disjoint block.
//
// Integer sums wrap around on overflow like Go arithmetic. Float sums carry
// the usual rounding error, which can grow with every Update, and since Query
// subtracts two prefix sums, a range that follows an infinite value sums to
// NaN.
//
// The zero value is an empty tree with no positions; use NewFenwickTree to
// build one with values.
type FenwickTree[T Number] struct {
	values []T // values[i] is the value at position i, kept so Update can find the delta
	tree   []T // tree[i], for 1 <= i <= len(values), is the sum of values[i-lowbit(i) : i]
}

// NewFenwickTree returns a tree over a copy of values. It runs in O(n): each
// node adds its finished sum to its parent, the next node that covers it.
func NewFenwickTree[T Number](values ...T) *FenwickTree[T] {
	n := len(values)
	f := &FenwickTree[T]{values: slices.Clone(values), tree: make([]T, n+1)}
	copy(f.tree[1:], values)
	for i := 1; i <= n; i++ {
		if parent := i + i&-i; parent <= n {
			f.tree[parent] += f.tree[i]
		}
	}
	return f
}

// Add adds delta to the value at position i. It runs in O(log n).
func (f *FenwickTree[T]) Add(i int, delta T) {
	checkIndex(i, len(f.values))
	f.values[i] += delta
	for j := i + 1; j < len(f.tree); j += j & -j {
		f.tree[j] += delta
	}
}

// Update sets the value at position i by adding the difference to the old
// value. It runs in O(log n). When that difference is infinite or NaN (a
// float value going to or from an infinity or NaN, or a difference that
// overflows), adding it would leave NaN in the tree for good, so Update
// instead recomputes each node above i from its children, in O(log^2 n).
func (f *FenwickTree[T]) Update(i int, value T) {
	checkIndex(i, len(f.values))
	delta := value - f.values[i]
	// Keep the exact value, even when float rounding makes old+delta differ.
	f.values[i] = value
	if delta-delta == 0 { // finite: always true for integers
		for j := i + 1; j < len(f.tree); j += j & -j {
			f.tree[j] += delta
		}
		return
	}
	for j := i + 1; j < len(f.tree); j += j & -j {
		// Node j holds its own value plus its children j-1, j-2, j-4, ...
		// above j-lowbit(j), found by the walk of PrefixSum. The child on
		// the path to i was recomputed by the previous step.
		sum := f.values[j-1]
		for k := j - 1; k > j-j&-j; k -= k & -k {
			sum += f.tree[k]
		}
		f.tree[j] = sum
	}
}

// PrefixSum returns the sum of the values at positions 0 to i-1, and panics
// unless 0 <= i <= Len. It runs in O(log n).
func (f *FenwickTree[T]) PrefixSum(i int) T {
	if i < 0 || i > len(f.values) {
		panic("rangequery: index out of range")
	}
	var sum T
	for ; i > 0; i -= i & -i {
		sum += f.tree[i]
	}
	return sum
}

// Query returns the sum of the values at positions l to r-1, or 0 when
// l == r, and panics unless 0 <= l <= r <= Len. It is the difference of two
// prefix sums, so it runs in O(log n).
func (f *FenwickTree[T]) Query(l, r int) T {
	checkRange(l, r, len(f.values))
	if l == r {
		return 0 // even when a prefix sum is an infinity, which would give NaN
	}
	return f.PrefixSum(r) - f.PrefixSum(l)
}

// Len returns the number of positions. It runs in O(1).
func (f *FenwickTree[T]) Len() int {
	return len(f.values)
}

// String prints the values like a slice: [1 2 3]. It runs in O(n).
func (f *FenwickTree[T]) String() string {
	return container.String(slices.Values(f.values))
}
