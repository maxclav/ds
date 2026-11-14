package rangetree

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"sort"

	"github.com/maxclav/ds/container"
)

var _ fmt.Stringer = (*RangeTree[int])(nil)

// Point is a point in the plane.
type Point[T cmp.Ordered] struct {
	X, Y T
}

// RangeTree is a static two-dimensional range tree (de Berg et al.,
// Computational Geometry, chapter 5). It answers orthogonal range queries:
// which points lie in the rectangle [minX, maxX] x [minY, maxY]? The standard
// library has no equivalent.
//
// The main tree is a balanced binary tree whose leaves are the points sorted
// by x (ties broken by y). Every node also keeps the points of its subtree
// sorted by y: that sorted array is its associated structure, standing in for
// the book's one-dimensional range tree. A query finds the O(log n) nodes whose
// subtrees exactly cover the points with x in [minX, maxX] (the canonical
// subsets), then binary searches each of their arrays on y. That costs
// O(log^2 n) to count the points and O(log^2 n + k) to report k of them.
// Fractional cascading would bring both down by a log factor; it is left out
// to keep the code readable. Each point is stored once per level, so the tree
// takes O(n log n) memory.
//
// The tree is static: there is no Insert or Delete. To change its points,
// build a new tree with NewRangeTree. Duplicate points are allowed: each copy
// is counted and reported. Coordinates are compared with cmp.Compare, so a
// floating-point NaN sorts before every other value.
//
// The zero value is an empty tree.
type RangeTree[T cmp.Ordered] struct {
	points []Point[T] // the leaves in order: every point, sorted by x then y
	root   *node[T]
}

// node covers the leaves points[lo:hi] of its tree.
type node[T cmp.Ordered] struct {
	lo, hi      int
	left, right *node[T]
	byY         []Point[T] // points[lo:hi] sorted by y then x
}

// NewRangeTree returns a range tree holding a copy of points. It sorts them by
// x, then builds the tree bottom up, merging the y-sorted arrays of each
// node's children the way merge sort does. NewRangeTree runs in O(n log n).
func NewRangeTree[T cmp.Ordered](points ...Point[T]) *RangeTree[T] {
	pts := slices.Clone(points)
	slices.SortFunc(pts, compareXY[T])
	t := &RangeTree[T]{points: pts}
	if len(pts) > 0 {
		t.root = build(pts, 0, len(pts))
	}
	return t
}

// build returns the subtree whose leaves are pts[lo:hi], with hi > lo.
func build[T cmp.Ordered](pts []Point[T], lo, hi int) *node[T] {
	n := &node[T]{lo: lo, hi: hi}
	if hi-lo == 1 {
		n.byY = pts[lo:hi:hi]
		return n
	}
	mid := lo + (hi-lo)/2
	n.left = build(pts, lo, mid)
	n.right = build(pts, mid, hi)
	n.byY = merge(n.left.byY, n.right.byY)
	return n
}

// merge returns a new slice holding a and b, both sorted by y then x, in that
// order.
func merge[T cmp.Ordered](a, b []Point[T]) []Point[T] {
	out := make([]Point[T], 0, len(a)+len(b))
	for len(a) > 0 && len(b) > 0 {
		if compareYX(b[0], a[0]) < 0 {
			out, b = append(out, b[0]), b[1:]
		} else {
			out, a = append(out, a[0]), a[1:]
		}
	}
	out = append(out, a...)
	return append(out, b...)
}

// Len returns the number of points, counting duplicates. Len runs in O(1).
func (t *RangeTree[T]) Len() int {
	return len(t.points)
}

// Query yields every point in the rectangle [minX, maxX] x [minY, maxY],
// bounds included, and nothing when minX > maxX or minY > maxY. The order is
// unspecified (points come grouped by canonical subset); sort them if you need
// one. Query is lazy and runs in O(log^2 n + k) for k reported points.
func (t *RangeTree[T]) Query(minX, minY, maxX, maxY T) iter.Seq[Point[T]] {
	return func(yield func(Point[T]) bool) {
		lo, hi := between(t.points, xOf, minX, maxX)
		t.root.canonical(lo, hi, func(n *node[T]) bool {
			i, j := between(n.byY, yOf, minY, maxY)
			for _, p := range n.byY[i:j] {
				if !yield(p) {
					return false
				}
			}
			return true
		})
	}
}

// Count returns the number of points in the rectangle [minX, maxX] x
// [minY, maxY], bounds included, without enumerating them. Count runs in
// O(log^2 n).
func (t *RangeTree[T]) Count(minX, minY, maxX, maxY T) int {
	count := 0
	lo, hi := between(t.points, xOf, minX, maxX)
	t.root.canonical(lo, hi, func(n *node[T]) bool {
		i, j := between(n.byY, yOf, minY, maxY)
		count += j - i
		return true
	})
	return count
}

// All yields every point sorted by x, then by y. All runs in O(n).
func (t *RangeTree[T]) All() iter.Seq[Point[T]] {
	return slices.Values(t.points)
}

// String formats the points like a slice, sorted by x then y:
// [{1 2} {3 4}]. String runs in O(n).
func (t *RangeTree[T]) String() string {
	return container.String(t.All())
}

// canonical calls visit on the canonical nodes of the leaf range [lo, hi): the
// highest nodes whose leaves all lie inside it, from left to right. There are
// at most two per level, so O(log n) in all. It stops and returns false as
// soon as visit returns false.
func (n *node[T]) canonical(lo, hi int, visit func(*node[T]) bool) bool {
	switch {
	case n == nil || hi <= n.lo || n.hi <= lo:
		return true // no leaf of n is in range
	case lo <= n.lo && n.hi <= hi:
		return visit(n)
	default: // partial overlap, so n is not a leaf
		return n.left.canonical(lo, hi, visit) && n.right.canonical(lo, hi, visit)
	}
}

// between returns the index range [i, j) of the points of s whose key lies in
// [lo, hi]. s must be sorted by key. The range is empty when lo > hi. between
// runs in O(log n).
func between[T cmp.Ordered](s []Point[T], key func(Point[T]) T, lo, hi T) (int, int) {
	i := sort.Search(len(s), func(k int) bool { return cmp.Compare(key(s[k]), lo) >= 0 })
	j := sort.Search(len(s), func(k int) bool { return cmp.Compare(key(s[k]), hi) > 0 })
	return i, max(i, j)
}

func xOf[T cmp.Ordered](p Point[T]) T { return p.X }
func yOf[T cmp.Ordered](p Point[T]) T { return p.Y }

// compareXY orders points by x, then by y.
func compareXY[T cmp.Ordered](a, b Point[T]) int {
	return cmp.Or(cmp.Compare(a.X, b.X), cmp.Compare(a.Y, b.Y))
}

// compareYX orders points by y, then by x.
func compareYX[T cmp.Ordered](a, b Point[T]) int {
	return cmp.Or(cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X))
}
