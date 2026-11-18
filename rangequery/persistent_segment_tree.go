package rangequery

import "github.com/maxclav/ds/container"

// PersistentSegmentTree is a SegmentTree that keeps every version of its
// values. Version 0 holds the initial values. Update copies only the
// O(log n) nodes on the path from the root to the changed leaf and shares
// every other node with the version it starts from, so each older version
// stays intact and keeps answering queries (path copying, Driscoll et al.
// 1989). Each node splits its range of positions at the middle.
//
// Versions are never freed: memory grows by O(log n) nodes per Update. Its
// Update has a version argument, so it is not a RangeQuery. Queries only
// read, so they may run concurrently with each other, but not with Update.
//
// Use NewPersistentSegmentTree to create one: the zero value has no versions.
type PersistentSegmentTree[T any] struct {
	n        int                  // number of positions
	roots    []*persistentNode[T] // roots[v] is the root of version v, nil when n == 0
	combine  func(a, b T) T
	identity T
}

// persistentNode covers a range of positions [lo, hi). A leaf, where
// hi-lo == 1, has no children; an inner node has both, split at the middle.
type persistentNode[T any] struct {
	value       T // the combination of the values in the node's range
	left, right *persistentNode[T]
}

// NewPersistentSegmentTree returns a tree whose version 0 holds a copy of
// values. combine and identity follow the rules of NewSegmentTree, and
// combine need not be commutative. NewPersistentSegmentTree panics if combine
// is nil, and runs in O(n).
func NewPersistentSegmentTree[T any](values []T, combine func(a, b T) T, identity T) *PersistentSegmentTree[T] {
	if combine == nil {
		panic("rangequery: nil combine function")
	}
	s := &PersistentSegmentTree[T]{n: len(values), roots: make([]*persistentNode[T], 1), combine: combine, identity: identity}
	if s.n == 0 {
		return s
	}
	// A tree with n leaves has 2n-1 nodes: take them all from one slice.
	nodes := make([]persistentNode[T], 2*s.n-1)
	var build func(lo, hi int) *persistentNode[T]
	build = func(lo, hi int) *persistentNode[T] {
		k := &nodes[0]
		nodes = nodes[1:]
		if hi-lo == 1 {
			k.value = values[lo]
			return k
		}
		mid := (lo + hi) / 2
		k.left, k.right = build(lo, mid), build(mid, hi)
		k.value = combine(k.left.value, k.right.value)
		return k
	}
	s.roots[0] = build(0, s.n)
	return s
}

// root returns the root of version, and panics unless 0 <= version < Versions.
func (s *PersistentSegmentTree[T]) root(version int) *persistentNode[T] {
	if version < 0 || version >= len(s.roots) {
		panic("rangequery: version out of range")
	}
	return s.roots[version]
}

// Update returns a new version: a copy of version with the value at position
// i set to value. version and every other version stay unchanged. It panics
// unless 0 <= version < Versions and 0 <= i < Len. It runs in O(log n) and
// allocates O(log n) nodes.
func (s *PersistentSegmentTree[T]) Update(version, i int, value T) int {
	root := s.root(version)
	checkIndex(i, s.n)
	s.roots = append(s.roots, s.set(root, 0, s.n, i, value))
	return len(s.roots) - 1
}

// set returns a copy of node k, which covers [lo, hi), with position i set
// to value. Only the nodes on the path to i are copied.
func (s *PersistentSegmentTree[T]) set(k *persistentNode[T], lo, hi, i int, value T) *persistentNode[T] {
	if hi-lo == 1 {
		return &persistentNode[T]{value: value}
	}
	c := *k
	if mid := (lo + hi) / 2; i < mid {
		c.left = s.set(k.left, lo, mid, i, value)
	} else {
		c.right = s.set(k.right, mid, hi, i, value)
	}
	c.value = s.combine(c.left.value, c.right.value)
	return &c
}

// Query returns the combination of the values of version at positions l to
// r-1, in order, or the identity when l == r. It panics unless
// 0 <= version < Versions and 0 <= l <= r <= Len, and runs in O(log n).
func (s *PersistentSegmentTree[T]) Query(version, l, r int) T {
	root := s.root(version)
	checkRange(l, r, s.n)
	if l == r {
		return s.identity
	}
	return s.query(root, 0, s.n, l, r)
}

// query combines the values at positions [l, r) below node k, which covers
// [lo, hi). [l, r) must overlap [lo, hi).
func (s *PersistentSegmentTree[T]) query(k *persistentNode[T], lo, hi, l, r int) T {
	if l <= lo && hi <= r {
		return k.value
	}
	mid := (lo + hi) / 2
	switch {
	case r <= mid:
		return s.query(k.left, lo, mid, l, r)
	case l >= mid:
		return s.query(k.right, mid, hi, l, r)
	}
	return s.combine(s.query(k.left, lo, mid, l, r), s.query(k.right, mid, hi, l, r))
}

// Len returns the number of positions, the same in every version. It runs in
// O(1).
func (s *PersistentSegmentTree[T]) Len() int {
	return s.n
}

// Versions returns the number of versions: 1 plus the number of Update
// calls. Valid versions run from 0 to Versions-1. It runs in O(1).
func (s *PersistentSegmentTree[T]) Versions() int {
	return len(s.roots)
}

// String prints the values of the newest version, Versions-1, like a slice:
// [1 2 3]. It runs in O(n).
func (s *PersistentSegmentTree[T]) String() string {
	return container.String(func(yield func(T) bool) {
		if s.n > 0 {
			leaves(s.roots[len(s.roots)-1], s.n, yield)
		}
	})
}

// leaves yields the values below node k, which covers n positions, from left
// to right, and reports whether yield asked for more.
func leaves[T any](k *persistentNode[T], n int, yield func(T) bool) bool {
	if n == 1 {
		return yield(k.value)
	}
	return leaves(k.left, n/2, yield) && leaves(k.right, n-n/2, yield)
}
