package disjointset

import (
	"slices"

	"github.com/maxclav/ds/container"
)

var _ DisjointSet = (*QuickFind)(nil)

// QuickFind is the eager disjoint set: id[x] names x's group directly, so
// Find is a single array read, but Union must relabel every element of one
// group by scanning the whole array.
//
// The zero value is an empty set ready to use. The standard library has no
// equivalent.
type QuickFind struct {
	id    []int // id[x] is the representative of x's group
	count int   // number of groups
}

// NewQuickFind returns a set of n elements, numbered 0 to n-1, each in a group
// of its own. It panics if n is negative. NewQuickFind runs in O(n).
func NewQuickFind(n int) *QuickFind {
	checkSize(n)
	q := &QuickFind{id: make([]int, n), count: n}
	for x := range n {
		q.id[x] = x
	}
	return q
}

// Add adds an element in a group of its own and returns its number.
// Add runs in amortized O(1).
func (q *QuickFind) Add() int {
	x := len(q.id)
	q.id = append(q.id, x)
	q.count++
	return x
}

// Union merges the groups of a and b and reports whether they were different.
// Every element of a's group gets b's representative. It panics if a or b is
// not an element. Union runs in O(n).
func (q *QuickFind) Union(a, b int) bool {
	from, to := q.Find(a), q.Find(b)
	if from == to {
		return false
	}
	for x, id := range q.id {
		if id == from {
			q.id[x] = to
		}
	}
	q.count--
	return true
}

// Find returns the element that represents x's group. It panics if x is not
// an element. Find runs in O(1).
func (q *QuickFind) Find(x int) int {
	checkElement(x, len(q.id))
	return q.id[x]
}

// Connected reports whether a and b are in the same group. It panics if a or
// b is not an element. Connected runs in O(1).
func (q *QuickFind) Connected(a, b int) bool {
	return q.Find(a) == q.Find(b)
}

// Count returns the number of groups. Count runs in O(1).
func (q *QuickFind) Count() int { return q.count }

// Len returns the number of elements. Len runs in O(1).
func (q *QuickFind) Len() int { return len(q.id) }

// String lists the groups like [[0 3] [1] [2 4]]: each group in increasing
// order, the groups ordered by their smallest element. String runs in O(n).
func (q *QuickFind) String() string {
	return groupsString(len(q.id), q.Find)
}

// checkSize panics if n is not a valid number of elements.
func checkSize(n int) {
	if n < 0 {
		panic("disjointset: negative size")
	}
}

// checkElement panics if x is not one of the n elements 0 to n-1.
func checkElement(x, n int) {
	if x < 0 || x >= n {
		panic("disjointset: element out of range")
	}
}

// groupsString formats the groups of the n elements, using find to get each
// element's representative, as [[0 3] [1] [2 4]]. Walking the elements in
// increasing order fills each group in order and meets the groups in the order
// of their smallest element. All three implementations share it.
func groupsString(n int, find func(int) int) string {
	// slot[r] is the index in groups of representative r's group, -1 before
	// r is met. A slice, not a map, keeps every lookup O(1) in the worst case.
	slot := slices.Repeat([]int{-1}, n)
	var groups [][]int
	for x := range n {
		r := find(x)
		i := slot[r]
		if i < 0 {
			i = len(groups)
			slot[r] = i
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], x)
	}
	return container.String(slices.Values(groups))
}
