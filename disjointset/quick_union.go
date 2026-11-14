package disjointset

var _ DisjointSet = (*QuickUnion)(nil)

// QuickUnion is the lazy disjoint set: each group is a tree stored in a parent
// array, and its root is the representative. Union just hangs one root under
// the other, so it is cheap, but nothing keeps the trees short: a bad sequence
// of unions builds a chain of height n, and Find walks all of it.
//
// The zero value is an empty set ready to use. The standard library has no
// equivalent.
type QuickUnion struct {
	parent []int // parent[x] is x's parent, or x itself for a root
	count  int   // number of groups
}

// NewQuickUnion returns a set of n elements, numbered 0 to n-1, each in a
// group of its own. It panics if n is negative. NewQuickUnion runs in O(n).
func NewQuickUnion(n int) *QuickUnion {
	checkSize(n)
	q := &QuickUnion{parent: make([]int, n), count: n}
	for x := range n {
		q.parent[x] = x
	}
	return q
}

// Add adds an element in a group of its own and returns its number.
// Add runs in amortized O(1).
func (q *QuickUnion) Add() int {
	x := len(q.parent)
	q.parent = append(q.parent, x)
	q.count++
	return x
}

// Union merges the groups of a and b and reports whether they were different.
// The root of a's tree becomes a child of the root of b's tree. It panics if a
// or b is not an element. Union runs in O(h), h being the height of the
// trees, which is O(n) in the worst case.
func (q *QuickUnion) Union(a, b int) bool {
	ra, rb := q.Find(a), q.Find(b)
	if ra == rb {
		return false
	}
	q.parent[ra] = rb
	q.count--
	return true
}

// Find returns the element that represents x's group: the root of its tree.
// It panics if x is not an element. Find runs in O(h), h being the height of
// x's tree, which is O(n) in the worst case.
func (q *QuickUnion) Find(x int) int {
	checkElement(x, len(q.parent))
	for q.parent[x] != x {
		x = q.parent[x]
	}
	return x
}

// Connected reports whether a and b are in the same group. It panics if a or
// b is not an element. Connected runs in O(h), like Find.
func (q *QuickUnion) Connected(a, b int) bool {
	return q.Find(a) == q.Find(b)
}

// Count returns the number of groups. Count runs in O(1).
func (q *QuickUnion) Count() int { return q.count }

// Len returns the number of elements. Len runs in O(1).
func (q *QuickUnion) Len() int { return len(q.parent) }

// String lists the groups like [[0 3] [1] [2 4]]: each group in increasing
// order, the groups ordered by their smallest element. String runs in O(n h).
func (q *QuickUnion) String() string {
	return groupsString(len(q.parent), q.Find)
}
