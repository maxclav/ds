package rangequery

import (
	"slices"

	"github.com/maxclav/ds/container"
)

var _ RangeQuery[int] = (*LazySegmentTree[int, int])(nil)

// LazySegmentTree is a SegmentTree that also applies an update to a whole
// range in O(log n), in the style of the AtCoder Library. Values have the
// type T and are combined by an associative combine function with an
// identity, as in SegmentTree. Updates have the type F: apply(f, x) is the
// value x after the update f, and compose(f, g) is the single update that
// does g first and then f.
//
// Apply(l, r, f) updates the O(log n) nodes that exactly cover [l, r) and
// writes f into their lazy slot instead of visiting every leaf below. A lazy
// update moves down to the children (a push) only when a later operation
// needs to look inside that node. Query and String push too, so they change
// the tree: unlike reads on most types, two of them must not run at the same
// time from different goroutines.
//
// Use NewLazySegmentTree to create one: the zero value has no functions.
type LazySegmentTree[T, F any] struct {
	n         int // number of positions
	size      int // number of leaves: the smallest power of two that is at least n, and at least 1
	log       int // height of the tree: size == 1 << log
	tree      []T // tree[1] is the root; position i is the leaf tree[size+i]
	lazy      []F // lazy[k], for an inner node k, is applied to tree[k] but not yet to its children
	combine   func(a, b T) T
	identity  T
	apply     func(f F, x T) T
	compose   func(f, g F) F
	identityF F
}

// NewLazySegmentTree returns a tree over a copy of values. combine and
// identity follow the rules of NewSegmentTree. The updates must follow these
// rules, for all f, g, x and y:
//
//	apply(identityF, x) == x
//	apply(f, combine(x, y)) == combine(apply(f, x), apply(f, y))
//	apply(compose(f, g), x) == apply(f, apply(g, x))
//
// A sum does not follow the second rule for "add v to each value", since the
// sum of a range grows by v times its length: carry the length inside T.
// NewLazySegmentTree panics if a function is nil, and runs in O(n).
func NewLazySegmentTree[T, F any](values []T, combine func(a, b T) T, identity T, apply func(f F, x T) T, compose func(f, g F) F, identityF F) *LazySegmentTree[T, F] {
	if combine == nil || apply == nil || compose == nil {
		panic("rangequery: nil combine, apply or compose function")
	}
	size, log := 1, 0
	for size < len(values) {
		size *= 2
		log++
	}
	s := &LazySegmentTree[T, F]{
		n: len(values), size: size, log: log,
		tree: make([]T, 2*size), lazy: make([]F, size),
		combine: combine, identity: identity,
		apply: apply, compose: compose, identityF: identityF,
	}
	copy(s.tree[size:], values)
	for i := size + len(values); i < 2*size; i++ {
		s.tree[i] = identity
	}
	for k := size - 1; k >= 1; k-- {
		s.lazy[k] = identityF
		s.pull(k)
	}
	return s
}

// pull recomputes node k from its two children. Its lazy slot must be empty.
func (s *LazySegmentTree[T, F]) pull(k int) {
	s.tree[k] = s.combine(s.tree[2*k], s.tree[2*k+1])
}

// applyNode applies f to every value below node k: right away to tree[k],
// and lazily to its children.
func (s *LazySegmentTree[T, F]) applyNode(k int, f F) {
	s.tree[k] = s.apply(f, s.tree[k])
	if k < s.size {
		s.lazy[k] = s.compose(f, s.lazy[k])
	}
}

// push moves the pending update of the inner node k down to its children.
func (s *LazySegmentTree[T, F]) push(k int) {
	s.applyNode(2*k, s.lazy[k])
	s.applyNode(2*k+1, s.lazy[k])
	s.lazy[k] = s.identityF
}

// pushBounds pushes, from the root down, the pending updates of the nodes
// that hold the leaf l or the leaf r-1 but stick out of [l, r): Query and
// Apply then see exact values on every node they touch inside the range.
// l and r are leaf indexes, already offset by size.
func (s *LazySegmentTree[T, F]) pushBounds(l, r int) {
	for h := s.log; h >= 1; h-- {
		if (l>>h)<<h != l {
			s.push(l >> h)
		}
		if (r>>h)<<h != r {
			s.push((r - 1) >> h)
		}
	}
}

// Update sets the value at position i. It pushes the pending updates on the
// path from the root first, then recomputes that path, so it runs in
// O(log n).
func (s *LazySegmentTree[T, F]) Update(i int, value T) {
	checkIndex(i, s.n)
	k := s.size + i
	for h := s.log; h >= 1; h-- {
		s.push(k >> h)
	}
	s.tree[k] = value
	for h := 1; h <= s.log; h++ {
		s.pull(k >> h)
	}
}

// Query returns the combination of the values at positions l to r-1, in
// order, or the identity when l == r. It panics unless 0 <= l <= r <= Len,
// and runs in O(log n).
func (s *LazySegmentTree[T, F]) Query(l, r int) T {
	checkRange(l, r, s.n)
	if l == r {
		return s.identity
	}
	l, r = l+s.size, r+s.size
	s.pushBounds(l, r)
	// The same climb as SegmentTree.Query.
	left, right := s.identity, s.identity
	for ; l < r; l, r = l/2, r/2 {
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

// Apply replaces every value x at positions l to r-1 by apply(f, x). It
// panics unless 0 <= l <= r <= Len, and runs in O(log n).
func (s *LazySegmentTree[T, F]) Apply(l, r int, f F) {
	checkRange(l, r, s.n)
	if l == r {
		return
	}
	l, r = l+s.size, r+s.size
	s.pushBounds(l, r)
	// The climb of Query finds the nodes that exactly cover [l, r).
	for lo, hi := l, r; lo < hi; lo, hi = lo/2, hi/2 {
		if lo%2 == 1 {
			s.applyNode(lo, f)
			lo++
		}
		if hi%2 == 1 {
			hi--
			s.applyNode(hi, f)
		}
	}
	// Recompute, from the bottom up, the nodes that stick out of the range.
	for h := 1; h <= s.log; h++ {
		if (l>>h)<<h != l {
			s.pull(l >> h)
		}
		if (r>>h)<<h != r {
			s.pull((r - 1) >> h)
		}
	}
}

// Len returns the number of positions. It runs in O(1).
func (s *LazySegmentTree[T, F]) Len() int {
	return s.n
}

// String prints the values like a slice: [1 2 3]. It pushes every pending
// update down to the leaves first, so it runs in O(n).
func (s *LazySegmentTree[T, F]) String() string {
	for k := 1; k < s.size; k++ {
		s.push(k)
	}
	return container.String(slices.Values(s.tree[s.size : s.size+s.n]))
}
