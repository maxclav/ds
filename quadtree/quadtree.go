package quadtree

import (
	"cmp"
	"iter"
	"math"
	"slices"

	"github.com/maxclav/ds/container"
)

// Number is the set of coordinate types a Quadtree accepts.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Point is a point of the plane.
type Point[T Number] struct {
	X, Y T
}

const (
	// capacity is the number of points a leaf holds before it splits.
	capacity = 4
	// maxDepth caps the depth of the tree: a leaf at this depth never splits,
	// so duplicates cannot split forever.
	maxDepth = 32
)

var _ container.Collection[Point[int]] = (*Quadtree[int])(nil)

// Quadtree is a point-region (PR) quadtree: a tree over a fixed bounding box
// in which every node covers a rectangular region. A leaf stores up to 4
// points; when it overflows, its region is cut at its midpoint into four
// equal quadrants (SW, SE, NW, NE) and its points move down into four new
// leaves. When a removal leaves an inner node with 4 points or fewer, its
// children are merged back into one leaf. So the shape of the tree depends
// only on the points it holds, not on the order of the operations. The
// standard library has no equivalent.
//
// Midpoints and distances are computed in float64, so integer coordinates
// cannot overflow. A point on a split line belongs to the west or south
// quadrant. Duplicate points are allowed: each Insert adds one copy, Len
// counts every copy and Remove deletes one. A leaf at depth 32 never splits
// and takes any number of points, so duplicates (or points closer than
// float64 can tell apart) cannot split forever.
//
// A Quadtree must be created with NewQuadtree: the zero value has no
// bounding box. Modifying the tree while iterating over it is not supported.
type Quadtree[T Number] struct {
	lo, hi Point[T] // inclusive bounding box
	root   *node[T]
	size   int
}

// node is a leaf (children == nil) holding its points, or an inner node
// whose four children, indexed by quadrant, split its region.
type node[T Number] struct {
	box      box
	points   []Point[T]   // leaf only
	children *[4]*node[T] // inner only
	count    int          // inner only: points in the subtree, always > capacity
}

// box is an axis-aligned region with inclusive bounds, in float64.
type box struct {
	minX, minY, maxX, maxY float64
}

// boxOf returns the float64 region spanned by the corners lo and hi.
func boxOf[T Number](lo, hi Point[T]) box {
	return box{float64(lo.X), float64(lo.Y), float64(hi.X), float64(hi.Y)}
}

// mid returns the center of b. Halving each bound first keeps the sum finite.
func (b box) mid() (x, y float64) {
	return b.minX/2 + b.maxX/2, b.minY/2 + b.maxY/2
}

// quadrant returns the region of b's quadrant q: bit 0 set means east, bit 1
// set means north.
func (b box) quadrant(q int) box {
	mx, my := b.mid()
	if q&1 == 0 {
		b.maxX = mx
	} else {
		b.minX = mx
	}
	if q&2 == 0 {
		b.maxY = my
	} else {
		b.minY = my
	}
	return b
}

// intersects reports whether b and o share at least one point.
func (b box) intersects(o box) bool {
	return b.minX <= o.maxX && o.minX <= b.maxX && b.minY <= o.maxY && o.minY <= b.maxY
}

// offset returns the offset from (x, y) to the closest point of b, per axis.
func (b box) offset(x, y float64) (dx, dy float64) {
	return max(b.minX-x, 0, x-b.maxX), max(b.minY-y, 0, y-b.maxY)
}

// shorter reports whether the offset (ax, ay) is strictly shorter than
// (bx, by). It scales all four by the same power of two before squaring, so
// the squares cannot overflow and only underflow for coordinates too small to
// matter next to the largest. An offset with an infinite coordinate counts as
// longer than any finite one.
func shorter(ax, ay, bx, by float64) bool {
	ax, ay, bx, by = math.Abs(ax), math.Abs(ay), math.Abs(bx), math.Abs(by)
	if aInf, bInf := math.IsInf(max(ax, ay), 1), math.IsInf(max(bx, by), 1); aInf || bInf {
		return !aInf && bInf
	}
	_, e := math.Frexp(max(ax, ay, bx, by))
	ax, ay, bx, by = math.Ldexp(ax, -e), math.Ldexp(ay, -e), math.Ldexp(bx, -e), math.Ldexp(by, -e)
	return ax*ax+ay*ay < bx*bx+by*by
}

// NewQuadtree returns an empty quadtree covering the box from (minX, minY) to
// (maxX, maxY), bounds included. A box that is a segment or a single point is
// allowed. It panics if the box is empty (minX > maxX, minY > maxY or a NaN
// bound) or has an infinite bound. NewQuadtree runs in O(1).
func NewQuadtree[T Number](minX, minY, maxX, maxY T) *Quadtree[T] {
	if !(minX <= maxX && minY <= maxY) { //nolint:staticcheck // the negated form also rejects NaN bounds
		panic("quadtree: empty bounding box")
	}
	b := boxOf(Point[T]{minX, minY}, Point[T]{maxX, maxY})
	if math.IsInf(b.minX, 0) || math.IsInf(b.minY, 0) || math.IsInf(b.maxX, 0) || math.IsInf(b.maxY, 0) {
		panic("quadtree: infinite bounding box")
	}
	t := &Quadtree[T]{lo: Point[T]{minX, minY}, hi: Point[T]{maxX, maxY}}
	t.Clear()
	return t
}

// Len returns the number of points, duplicates included. Len runs in O(1).
func (t *Quadtree[T]) Len() int {
	return t.size
}

// Clear removes every point. Clear runs in O(1).
func (t *Quadtree[T]) Clear() {
	t.root = &node[T]{box: boxOf(t.lo, t.hi)}
	t.size = 0
}

// Insert adds p and reports whether it did: it returns false, and leaves the
// tree unchanged, if p lies outside the bounding box. Insert runs in O(d),
// where d is the depth of the leaf p lands in (at most 32, about log4(n) for
// well-spread points); a split moves only the 5 points of the full leaf.
func (t *Quadtree[T]) Insert(p Point[T]) bool {
	if !(t.lo.X <= p.X && p.X <= t.hi.X && t.lo.Y <= p.Y && p.Y <= t.hi.Y) { //nolint:staticcheck // the negated form also rejects NaN coordinates
		return false
	}
	t.root.insert(p, 0)
	t.size++
	return true
}

// Remove deletes one copy of p and reports whether there was one. Remove runs
// in O(d + k), where d is the depth of the leaf p maps to and k the number of
// points in it (at most 4 except at depth 32).
func (t *Quadtree[T]) Remove(p Point[T]) bool {
	if !t.root.remove(p) {
		return false
	}
	t.size--
	return true
}

// Contains reports whether p is in the tree. Contains runs in O(d + k), where
// d is the depth of the leaf p maps to and k the number of points in it (at
// most 4 except at depth 32).
func (t *Quadtree[T]) Contains(p Point[T]) bool {
	return slices.Contains(t.leaf(p).points, p)
}

// Range yields the points p with minX <= p.X <= maxX and minY <= p.Y <= maxY,
// lazily. It skips every node whose region misses the query box, so a full
// iteration runs in O(v + k), where v is the number of nodes whose region
// meets the box and k the number of points in those of them that are leaves
// (at most 4 per leaf except at depth 32).
func (t *Quadtree[T]) Range(minX, minY, maxX, maxY T) iter.Seq[Point[T]] {
	lo, hi := Point[T]{minX, minY}, Point[T]{maxX, maxY}
	return func(yield func(Point[T]) bool) {
		t.root.search(lo, hi, boxOf(lo, hi), yield)
	}
}

// All yields every point, quadrant by quadrant (SW, SE, NW, NE), lazily. A
// full iteration runs in O(n).
func (t *Quadtree[T]) All() iter.Seq[Point[T]] {
	return t.Range(t.lo.X, t.lo.Y, t.hi.X, t.hi.Y)
}

// Nearest returns a point of the tree closest to p (Euclidean distance,
// computed in float64), or false if the tree is empty. Ties are broken
// arbitrarily, and p may lie outside the bounding box. Distances are compared
// without overflow or underflow at any magnitude; only a coordinate difference
// too large for a float64 counts as infinitely far. It visits the closest
// quadrants first and skips those farther than the best point found so far,
// so it runs in about O(log n) for well-spread points and O(n) in the worst
// case.
func (t *Quadtree[T]) Nearest(p Point[T]) (Point[T], bool) {
	if t.size == 0 {
		var zero Point[T]
		return zero, false
	}
	s := nearest[T]{x: float64(p.X), y: float64(p.Y)}
	s.visit(t.root)
	return s.best, true
}

// String formats the points like a slice, in the order of All: [{1 2} {3 4}].
// String runs in O(n).
func (t *Quadtree[T]) String() string {
	return container.String(t.All())
}

// quadrant returns the index of the child of n whose region holds p.
func (n *node[T]) quadrant(p Point[T]) int {
	mx, my := n.box.mid()
	q := 0
	if float64(p.X) > mx {
		q |= 1
	}
	if float64(p.Y) > my {
		q |= 2
	}
	return q
}

// leaf returns the leaf whose region p falls in.
func (t *Quadtree[T]) leaf(p Point[T]) *node[T] {
	n := t.root
	for n.children != nil {
		n = n.children[n.quadrant(p)]
	}
	return n
}

// insert adds p to the subtree rooted at n, which sits at the given depth.
func (n *node[T]) insert(p Point[T], depth int) {
	for n.children != nil {
		n.count++
		n = n.children[n.quadrant(p)]
		depth++
	}
	n.points = append(n.points, p)
	if len(n.points) > capacity && depth < maxDepth {
		n.split(depth)
	}
}

// split turns the overfull leaf n into an inner node and moves its points
// into four new leaves; a leaf that receives them all splits in turn.
func (n *node[T]) split(depth int) {
	points := n.points
	n.points = nil
	n.children = new([4]*node[T])
	for q := range n.children {
		n.children[q] = &node[T]{box: n.box.quadrant(q)}
	}
	for _, p := range points {
		n.insert(p, depth)
	}
}

// remove deletes one copy of p from the subtree rooted at n and reports
// whether there was one, merging inner nodes that fall to capacity points.
func (n *node[T]) remove(p Point[T]) bool {
	if n.children == nil {
		i := slices.Index(n.points, p)
		if i < 0 {
			return false
		}
		n.points = slices.Delete(n.points, i, i+1)
		return true
	}
	if !n.children[n.quadrant(p)].remove(p) {
		return false
	}
	n.count--
	if n.count <= capacity {
		n.merge()
	}
	return true
}

// merge turns the inner node n back into a leaf holding all its points. Every
// child is a leaf: an inner child would hold more than capacity points, and so
// would n.
func (n *node[T]) merge() {
	points := make([]Point[T], 0, capacity)
	for _, c := range n.children {
		points = append(points, c.points...)
	}
	n.points, n.children, n.count = points, nil, 0
}

// search yields the points of n's subtree inside the box [lo, hi], whose
// float64 region is q, and reports whether to keep going.
func (n *node[T]) search(lo, hi Point[T], q box, yield func(Point[T]) bool) bool {
	if !n.box.intersects(q) {
		return true
	}
	if n.children == nil {
		for _, p := range n.points {
			if lo.X <= p.X && p.X <= hi.X && lo.Y <= p.Y && p.Y <= hi.Y && !yield(p) {
				return false
			}
		}
		return true
	}
	for _, c := range n.children {
		if !c.search(lo, hi, q, yield) {
			return false
		}
	}
	return true
}

// nearest is the state of a nearest-neighbor search around (x, y).
type nearest[T Number] struct {
	x, y   float64
	best   Point[T]
	dx, dy float64 // offset from (x, y) to best
	found  bool
}

// visit offers every point of n's subtree that could beat the best so far.
func (s *nearest[T]) visit(n *node[T]) {
	if n.children == nil {
		for _, p := range n.points {
			dx, dy := float64(p.X)-s.x, float64(p.Y)-s.y
			if !s.found || shorter(dx, dy, s.dx, s.dy) {
				s.best, s.dx, s.dy, s.found = p, dx, dy, true
			}
		}
		return
	}
	var dx, dy, dist [4]float64
	order := [4]int{0, 1, 2, 3}
	for q, c := range n.children {
		dx[q], dy[q] = c.box.offset(s.x, s.y)
		dist[q] = dx[q]*dx[q] + dy[q]*dy[q] // may overflow: only orders the visits
	}
	slices.SortFunc(order[:], func(a, b int) int { return cmp.Compare(dist[a], dist[b]) })
	for _, q := range order {
		if !s.found || shorter(dx[q], dy[q], s.dx, s.dy) {
			s.visit(n.children[q])
		}
	}
}
