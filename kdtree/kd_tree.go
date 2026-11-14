package kdtree

import (
	"cmp"
	"fmt"
	"iter"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/maxclav/ds/container"
)

// Number is the set of coordinate types a KDTree accepts.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

var _ container.Collection[[]int] = (*KDTree[int])(nil)

// KDTree is a k-dimensional tree (Bentley 1975): a binary search tree over
// points of k coordinates. A node at depth d splits its subtree on axis
// d mod k: every point in its left subtree has a smaller coordinate on that
// axis, every point in its right subtree an equal or larger one. The standard
// library has no equivalent.
//
// Points are []T slices of length k. The tree copies them on the way in and
// out, so callers never alias its storage. Duplicate points are allowed: each
// Insert adds one copy, Len counts every copy and Delete removes one.
// Coordinates must not be NaN. Distances are Euclidean, computed in float64 so
// integer coordinates cannot overflow or wrap around (but integers beyond 2^53
// lose precision).
//
// NewKDTree builds a balanced tree when coordinates are distinct. Equal
// coordinates always go right, so m copies of one point lie on a single path
// and make the tree at least m deep. Insert and Delete do not rebalance it, so
// many of them can make it lopsided; rebuild with NewKDTree when that matters.
//
// A KDTree must be created with NewKDTree: the zero value has no dimension.
// Modifying the tree while iterating over it is not supported.
type KDTree[T Number] struct {
	k    int
	root *node[T]
	size int
}

// node holds one point; its depth in the tree decides its splitting axis.
type node[T Number] struct {
	point       []T
	left, right *node[T]
}

// NewKDTree returns a tree of k-dimensional points holding a copy of points.
// It builds a balanced tree by splitting each subtree at the median of its
// points on the subtree's axis (found with quickselect), so the height is
// about log2(n) when coordinates are distinct. It panics if k < 1 or if a
// point does not have k coordinates. NewKDTree runs in expected O(n log n)
// when the coordinates on each axis are distinct, and in expected O(n h) in
// general, where h is the height of the tree it builds: duplicates deepen it,
// up to O(n^2) for n copies of one point.
func NewKDTree[T Number](k int, points ...[]T) *KDTree[T] {
	if k < 1 {
		panic(fmt.Sprintf("kdtree: dimension %d is less than 1", k))
	}
	t := &KDTree[T]{k: k, size: len(points)}
	pts := make([][]T, len(points))
	for i, p := range points {
		t.check(p)
		pts[i] = slices.Clone(p)
	}
	t.root = t.build(pts, 0)
	return t
}

// build returns a balanced subtree of pts (which it reorders and keeps)
// rooted at the given depth.
func (t *KDTree[T]) build(pts [][]T, depth int) *node[T] {
	if len(pts) == 0 {
		return nil
	}
	m := medianSplit(pts, depth%t.k)
	return &node[T]{
		point: pts[m],
		left:  t.build(pts[:m], depth+1),
		right: t.build(pts[m+1:], depth+1),
	}
}

// medianSplit reorders pts around their median on axis and returns its index
// m: pts[:m] are strictly below pts[m] on axis and pts[m+1:] are not, as the
// tree requires. When several points share the median coordinate, m is the
// first of them (so the strict "left is smaller" rule holds) and the
// lexicographically smallest one is chosen, so the tree shape depends only on
// the points and not on the random pivots. It is quickselect with a
// three-way partition and runs in expected O(len(pts)).
func medianSplit[T Number](pts [][]T, axis int) int {
	target := len(pts) / 2
	lo, hi := 0, len(pts) // the median lies in pts[lo:hi]
	for {
		pivot := pts[lo+rand.IntN(hi-lo)][axis]
		// Dutch national flag: pts[lo:lt] < pivot, pts[lt:gt] == pivot,
		// pts[gt:hi] > pivot.
		lt, i, gt := lo, lo, hi
		for i < gt {
			switch v := pts[i][axis]; {
			case v < pivot:
				pts[lt], pts[i] = pts[i], pts[lt]
				lt++
				i++
			case v > pivot:
				gt--
				pts[i], pts[gt] = pts[gt], pts[i]
			default:
				i++
			}
		}
		switch {
		case target < lt:
			hi = lt
		case target >= gt:
			lo = gt
		default:
			// Everything before lt is smaller and everything from gt on is
			// larger, so pts[lt:gt] holds every point equal to the median.
			best := lt
			for j := lt + 1; j < gt; j++ {
				if slices.Compare(pts[j], pts[best]) < 0 {
					best = j
				}
			}
			pts[lt], pts[best] = pts[best], pts[lt]
			return lt
		}
	}
}

// check panics unless p is a valid point for t: k coordinates, none NaN.
func (t *KDTree[T]) check(p []T) {
	if t.k < 1 {
		panic("kdtree: KDTree must be created with NewKDTree")
	}
	if len(p) != t.k {
		panic(fmt.Sprintf("kdtree: point has %d coordinates, want %d", len(p), t.k))
	}
	for _, v := range p {
		if math.IsNaN(float64(v)) {
			panic("kdtree: NaN coordinate")
		}
	}
}

// sqDist returns the squared Euclidean distance between a and b. Each
// coordinate is converted to float64 before subtracting so unsigned types
// cannot wrap around and large integers cannot overflow. Equal coordinates
// are skipped so two equal infinities count as 0 apart, not NaN.
func sqDist[T Number](a, b []T) float64 {
	var d float64
	for i := range a {
		if a[i] != b[i] {
			diff := float64(a[i]) - float64(b[i])
			d += diff * diff
		}
	}
	return d
}

// Insert adds a copy of p, even if an equal point is already present. It
// panics if p does not have k coordinates. Insert runs in O(h), where h is the
// height of the tree: O(log n) when balanced, O(n) in the worst case.
func (t *KDTree[T]) Insert(p []T) {
	t.check(p)
	link := &t.root
	for depth := 0; *link != nil; depth++ {
		n := *link
		if axis := depth % t.k; p[axis] < n.point[axis] {
			link = &n.left
		} else {
			link = &n.right
		}
	}
	*link = &node[T]{point: slices.Clone(p)}
	t.size++
}

// Contains reports whether the tree holds a point equal to p. It panics if p
// does not have k coordinates. Contains runs in O(h), where h is the height of
// the tree: O(log n) when balanced, O(n) in the worst case.
func (t *KDTree[T]) Contains(p []T) bool {
	t.check(p)
	for n, depth := t.root, 0; n != nil; depth++ {
		if slices.Equal(n.point, p) {
			return true
		}
		if axis := depth % t.k; p[axis] < n.point[axis] {
			n = n.left
		} else {
			n = n.right
		}
	}
	return false
}

// Delete removes one copy of p and reports whether it was present. It panics
// if p does not have k coordinates.
//
// A leaf is simply unlinked. An inner node splitting on axis a takes the point
// with the smallest coordinate on a from its right subtree, which is then
// deleted from there recursively. With no right subtree, it takes the minimum
// of its left subtree instead and that subtree becomes its right one: every
// remaining point is then equal or larger on a, as the right side requires.
//
// Delete runs in O(h) to find p, where h is the height of the tree, plus the
// minimum searches: O(h) when k = 1, and up to O(n^(1-1/k)) each in a
// balanced tree otherwise, because they must explore both children on the
// other axes.
func (t *KDTree[T]) Delete(p []T) bool {
	t.check(p)
	var ok bool
	t.root, ok = t.delete(t.root, p, 0)
	if ok {
		t.size--
	}
	return ok
}

// delete removes one copy of p from the subtree rooted at n, at the given
// depth, and returns the new subtree root and whether p was found.
func (t *KDTree[T]) delete(n *node[T], p []T, depth int) (*node[T], bool) {
	if n == nil {
		return nil, false
	}
	axis := depth % t.k
	var ok bool
	switch {
	case !slices.Equal(n.point, p):
		// Equal coordinates go right, so p can only be on one side.
		if p[axis] < n.point[axis] {
			n.left, ok = t.delete(n.left, p, depth+1)
		} else {
			n.right, ok = t.delete(n.right, p, depth+1)
		}
		return n, ok
	case n.right != nil:
		n.point = t.findMin(n.right, axis, depth+1).point
		n.right, _ = t.delete(n.right, n.point, depth+1)
	case n.left != nil:
		n.point = t.findMin(n.left, axis, depth+1).point
		n.right, _ = t.delete(n.left, n.point, depth+1)
		n.left = nil
	default:
		return nil, true
	}
	return n, true
}

// findMin returns the node with the smallest coordinate on axis in the
// non-empty subtree rooted at n, at the given depth.
func (t *KDTree[T]) findMin(n *node[T], axis, depth int) *node[T] {
	if depth%t.k == axis {
		// n splits on axis: its right side is never smaller than n.
		if n.left == nil {
			return n
		}
		return t.findMin(n.left, axis, depth+1)
	}
	best := n
	for _, c := range [2]*node[T]{n.left, n.right} {
		if c == nil {
			continue
		}
		if m := t.findMin(c, axis, depth+1); m.point[axis] < best.point[axis] {
			best = m
		}
	}
	return best
}

// Nearest returns a copy of the point closest to p by Euclidean distance and
// true, or (nil, false) if the tree is empty. Among equally close points it
// returns one of them. It panics if p does not have k coordinates.
//
// The search descends towards p first, then only visits the far side of a
// splitting plane when the plane is closer than the best point found so far.
// Nearest runs in O(log n) on average for a balanced tree and well-spread
// points, O(n) in the worst case.
func (t *KDTree[T]) Nearest(p []T) (q []T, ok bool) {
	t.check(p)
	if t.root == nil {
		return nil, false
	}
	best, bestDist := t.root, math.Inf(1)
	var search func(n *node[T], depth int)
	search = func(n *node[T], depth int) {
		if n == nil {
			return
		}
		if d := sqDist(p, n.point); d < bestDist {
			best, bestDist = n, d
		}
		axis := depth % t.k
		near, far := n.right, n.left
		if p[axis] < n.point[axis] {
			near, far = far, near
		}
		search(near, depth+1)
		// Every point beyond the plane is at least this far from p.
		if plane := float64(p[axis]) - float64(n.point[axis]); plane*plane < bestDist {
			search(far, depth+1)
		}
	}
	search(t.root, 0)
	return slices.Clone(best.point), true
}

// KNearest returns copies of the n points closest to p, closest first, or
// every point if the tree holds fewer than n. Points at equal distance come in
// an unspecified order. It panics if n < 0 or if p does not have k
// coordinates.
//
// It runs the Nearest search while keeping the n best candidates in a binary
// max-heap, so the worst candidate is known in O(1) and replaced in O(log n).
// KNearest runs in O((n + log size) log n) on average for a balanced tree and
// well-spread points, O(size log n) in the worst case.
func (t *KDTree[T]) KNearest(p []T, n int) [][]T {
	t.check(p)
	if n < 0 {
		panic(fmt.Sprintf("kdtree: negative neighbor count %d", n))
	}
	if n == 0 || t.root == nil {
		return nil
	}
	h := make(neighborHeap[T], 0, min(n, t.size))
	var search func(nd *node[T], depth int)
	search = func(nd *node[T], depth int) {
		if nd == nil {
			return
		}
		if d := sqDist(p, nd.point); len(h) < n {
			h.push(neighbor[T]{nd.point, d})
		} else if d < h[0].dist {
			h.replaceTop(neighbor[T]{nd.point, d})
		}
		axis := depth % t.k
		near, far := nd.right, nd.left
		if p[axis] < nd.point[axis] {
			near, far = far, near
		}
		search(near, depth+1)
		if plane := float64(p[axis]) - float64(nd.point[axis]); len(h) < n || plane*plane < h[0].dist {
			search(far, depth+1)
		}
	}
	search(t.root, 0)
	slices.SortFunc(h, func(a, b neighbor[T]) int { return cmp.Compare(a.dist, b.dist) })
	out := make([][]T, len(h))
	for i, c := range h {
		out[i] = slices.Clone(c.point)
	}
	return out
}

// neighbor is a KNearest candidate and its squared distance to the query.
type neighbor[T Number] struct {
	point []T
	dist  float64
}

// neighborHeap is a binary max-heap of candidates ordered by distance: the
// farthest one sits at index 0.
type neighborHeap[T Number] []neighbor[T]

// push adds x and sifts it up. It runs in O(log n).
func (h *neighborHeap[T]) push(x neighbor[T]) {
	*h = append(*h, x)
	s := *h
	for i := len(s) - 1; i > 0; {
		parent := (i - 1) / 2
		if s[parent].dist >= s[i].dist {
			return
		}
		s[parent], s[i] = s[i], s[parent]
		i = parent
	}
}

// replaceTop replaces the farthest candidate with x and sifts it down. It runs
// in O(log n).
func (h neighborHeap[T]) replaceTop(x neighbor[T]) {
	h[0] = x
	for i := 0; ; {
		largest := i
		if l := 2*i + 1; l < len(h) && h[l].dist > h[largest].dist {
			largest = l
		}
		if r := 2*i + 2; r < len(h) && h[r].dist > h[largest].dist {
			largest = r
		}
		if largest == i {
			return
		}
		h[i], h[largest] = h[largest], h[i]
		i = largest
	}
}

// Range returns an iterator over copies of the points inside the axis-aligned
// box [lo, hi], bounds included: every p with lo[i] <= p[i] <= hi[i] on every
// axis i. The box is empty if lo[i] > hi[i] on some axis. Points come in tree
// order. It panics if lo or hi does not have k coordinates.
//
// The search skips every subtree whose side of a splitting plane lies outside
// the box. Range runs in O(n^(1-1/k) + m) for a balanced tree, where m is the
// number of points yielded.
func (t *KDTree[T]) Range(lo, hi []T) iter.Seq[[]T] {
	t.check(lo)
	t.check(hi)
	lo, hi = slices.Clone(lo), slices.Clone(hi)
	return func(yield func([]T) bool) {
		var walk func(n *node[T], depth int) bool
		walk = func(n *node[T], depth int) bool {
			if n == nil {
				return true
			}
			if inBox(n.point, lo, hi) && !yield(slices.Clone(n.point)) {
				return false
			}
			axis := depth % t.k
			// The left side is smaller than n on axis, the right side is not.
			if lo[axis] < n.point[axis] && !walk(n.left, depth+1) {
				return false
			}
			return hi[axis] < n.point[axis] || walk(n.right, depth+1)
		}
		walk(t.root, 0)
	}
}

// inBox reports whether lo[i] <= p[i] <= hi[i] on every axis i.
func inBox[T Number](p, lo, hi []T) bool {
	for i, v := range p {
		if v < lo[i] || v > hi[i] {
			return false
		}
	}
	return true
}

// Len returns the number of points, counting duplicates. Len runs in O(1).
func (t *KDTree[T]) Len() int {
	return t.size
}

// Clear removes every point, keeping the dimension. Clear runs in O(1).
func (t *KDTree[T]) Clear() {
	t.root = nil
	t.size = 0
}

// All returns an iterator over copies of every point in preorder (a node
// before its left then right subtree). A full iteration runs in O(n k).
func (t *KDTree[T]) All() iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		var walk func(n *node[T]) bool
		walk = func(n *node[T]) bool {
			return n == nil || yield(slices.Clone(n.point)) && walk(n.left) && walk(n.right)
		}
		walk(t.root)
	}
}

// String formats the points in All order, like [[1 2] [3 4]]. String runs in
// O(n k).
func (t *KDTree[T]) String() string {
	return container.String(t.All())
}
