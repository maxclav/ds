package disjointset

var _ DisjointSet = (*WeightedQuickUnion)(nil)

// WeightedQuickUnion is QuickUnion with its two classic fixes, and it is what
// people usually mean by "union-find":
//
//   - union by size: Union hangs the smaller tree under the root of the larger
//     one, so a tree of k elements is at most log2(k) high;
//   - path compression: Find points every element it walks through directly
//     at the root, flattening the tree for later calls.
//
// Together they make every operation run in amortized O(alpha(n)), alpha being
// the inverse Ackermann function, which is at most 4 for any n that fits in
// memory.
//
// The zero value is an empty set ready to use. The standard library has no
// equivalent.
type WeightedQuickUnion struct {
	parent []int // parent[x] is x's parent, or x itself for a root
	size   []int // size[r] is the number of elements in r's tree, for a root r
	count  int   // number of groups
}

// NewWeightedQuickUnion returns a set of n elements, numbered 0 to n-1, each in
// a group of its own. It panics if n is negative. NewWeightedQuickUnion runs in
// O(n).
func NewWeightedQuickUnion(n int) *WeightedQuickUnion {
	checkSize(n)
	w := &WeightedQuickUnion{parent: make([]int, n), size: make([]int, n), count: n}
	for x := range n {
		w.parent[x] = x
		w.size[x] = 1
	}
	return w
}

// Add adds an element in a group of its own and returns its number.
// Add runs in amortized O(1).
func (w *WeightedQuickUnion) Add() int {
	x := len(w.parent)
	w.parent = append(w.parent, x)
	w.size = append(w.size, 1)
	w.count++
	return x
}

// Union merges the groups of a and b and reports whether they were different.
// The root of the smaller tree becomes a child of the root of the larger one;
// on a tie, b's root goes under a's root. It panics if a or b is not an
// element. Union runs in amortized O(alpha(n)).
func (w *WeightedQuickUnion) Union(a, b int) bool {
	ra, rb := w.Find(a), w.Find(b)
	if ra == rb {
		return false
	}
	if w.size[ra] < w.size[rb] {
		ra, rb = rb, ra
	}
	w.parent[rb] = ra
	w.size[ra] += w.size[rb]
	w.count--
	return true
}

// Find returns the element that represents x's group: the root of its tree.
// On the way, it makes every element of the path from x a child of the root.
// It panics if x is not an element. Find runs in amortized O(alpha(n)), and in
// O(log n) in the worst case.
func (w *WeightedQuickUnion) Find(x int) int {
	checkElement(x, len(w.parent))
	root := x
	for w.parent[root] != root {
		root = w.parent[root]
	}
	for x != root {
		next := w.parent[x]
		w.parent[x] = root
		x = next
	}
	return root
}

// Connected reports whether a and b are in the same group. It panics if a or
// b is not an element. Connected runs in amortized O(alpha(n)).
func (w *WeightedQuickUnion) Connected(a, b int) bool {
	return w.Find(a) == w.Find(b)
}

// Count returns the number of groups. Count runs in O(1).
func (w *WeightedQuickUnion) Count() int { return w.count }

// Len returns the number of elements. Len runs in O(1).
func (w *WeightedQuickUnion) Len() int { return len(w.parent) }

// String lists the groups like [[0 3] [1] [2 4]]: each group in increasing
// order, the groups ordered by their smallest element. String runs in
// amortized O(n alpha(n)).
func (w *WeightedQuickUnion) String() string {
	return groupsString(len(w.parent), w.Find)
}
