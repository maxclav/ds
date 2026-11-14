package quadtree

import (
	"cmp"
	"math"
	"math/big"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// comparePoints orders points by X, then Y.
func comparePoints[T Number](a, b Point[T]) int {
	return cmp.Or(cmp.Compare(a.X, b.X), cmp.Compare(a.Y, b.Y))
}

// dist2 is the brute-force squared length of the float64 offset from a to b.
// It squares in big.Float, so unlike float64 it neither overflows nor
// underflows: the reference Nearest must match at any magnitude.
func dist2[T Number](a, b Point[T]) *big.Float {
	dx := big.NewFloat(float64(b.X) - float64(a.X))
	dy := big.NewFloat(float64(b.Y) - float64(a.Y))
	dx.SetPrec(200).Mul(dx, dx)
	dy.SetPrec(200).Mul(dy, dy)
	return dx.Add(dx, dy)
}

// harness runs every operation on a Quadtree and on a brute-force model (a
// slice of points) and fails the test as soon as they disagree.
type harness[T Number] struct {
	tree   *Quadtree[T]
	lo, hi Point[T]
	model  []Point[T]
}

func newHarness[T Number](minX, minY, maxX, maxY T) *harness[T] {
	return &harness[T]{
		tree: NewQuadtree(minX, minY, maxX, maxY),
		lo:   Point[T]{minX, minY},
		hi:   Point[T]{maxX, maxY},
	}
}

func inBox[T Number](p, lo, hi Point[T]) bool {
	return lo.X <= p.X && p.X <= hi.X && lo.Y <= p.Y && p.Y <= hi.Y
}

func (h *harness[T]) insert(t *testing.T, p Point[T]) {
	t.Helper()
	want := inBox(p, h.lo, h.hi)
	if got := h.tree.Insert(p); got != want {
		t.Fatalf("Insert(%v) = %v, want %v", p, got, want)
	}
	if want {
		h.model = append(h.model, p)
	}
}

func (h *harness[T]) remove(t *testing.T, p Point[T]) {
	t.Helper()
	i := slices.Index(h.model, p)
	if got := h.tree.Remove(p); got != (i >= 0) {
		t.Fatalf("Remove(%v) = %v, want %v", p, got, i >= 0)
	}
	if i >= 0 {
		h.model = slices.Delete(h.model, i, i+1)
	}
}

func (h *harness[T]) contains(t *testing.T, p Point[T]) {
	t.Helper()
	if got, want := h.tree.Contains(p), slices.Contains(h.model, p); got != want {
		t.Fatalf("Contains(%v) = %v, want %v", p, got, want)
	}
}

func (h *harness[T]) rangeQuery(t *testing.T, lo, hi Point[T]) {
	t.Helper()
	got := slices.SortedFunc(h.tree.Range(lo.X, lo.Y, hi.X, hi.Y), comparePoints)
	var want []Point[T]
	for _, p := range h.model {
		if inBox(p, lo, hi) {
			want = append(want, p)
		}
	}
	slices.SortFunc(want, comparePoints)
	if !slices.Equal(got, want) {
		t.Fatalf("Range(%v, %v) = %v, want %v", lo, hi, got, want)
	}
}

func (h *harness[T]) nearest(t *testing.T, p Point[T]) {
	t.Helper()
	got, ok := h.tree.Nearest(p)
	if len(h.model) == 0 {
		if ok {
			t.Fatalf("Nearest(%v) on an empty tree = %v, true", p, got)
		}
		return
	}
	if !ok || !slices.Contains(h.model, got) {
		t.Fatalf("Nearest(%v) = %v, %v: not a stored point", p, got, ok)
	}
	best := dist2(p, h.model[0])
	for _, q := range h.model[1:] {
		if d := dist2(p, q); d.Cmp(best) < 0 {
			best = d
		}
	}
	// Nearest squares in float64, so it may miss the best by a rounding error.
	limit := new(big.Float).Mul(best, big.NewFloat(1+0x1p-40))
	if d := dist2(p, got); d.Cmp(limit) > 0 {
		t.Fatalf("Nearest(%v) = %v at squared distance %v, want %v", p, got, d, best)
	}
}

// check compares the whole contents of the tree with the model.
func (h *harness[T]) check(t *testing.T) {
	t.Helper()
	if got, want := h.tree.Len(), len(h.model); got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}
	got := slices.SortedFunc(h.tree.All(), comparePoints)
	want := slices.SortedFunc(slices.Values(h.model), comparePoints)
	if !slices.Equal(got, want) {
		t.Fatalf("All() = %v, want %v", got, want)
	}
	checkInvariants(t, h.tree)
}

// checkInvariants checks that the root covers the bounding box, every point
// lies in its leaf's region and is reached by descending its quadrants,
// children cover the quadrants of their parent, leaves respect the capacity
// (except at maximum depth), inner nodes count their points and hold more
// than capacity of them, and Len matches.
func checkInvariants[T Number](t *testing.T, tr *Quadtree[T]) {
	t.Helper()
	if got, want := tr.root.box, boxOf(tr.lo, tr.hi); got != want {
		t.Fatalf("root region %+v, want %+v", got, want)
	}
	if n := checkNode(t, tr, tr.root, 0); n != tr.size {
		t.Fatalf("tree holds %d points, Len() = %d", n, tr.size)
	}
}

// checkNode checks the subtree rooted at n, at the given depth, and returns
// its number of points.
func checkNode[T Number](t *testing.T, tr *Quadtree[T], n *node[T], depth int) int {
	t.Helper()
	if n.children == nil {
		if len(n.points) > capacity && depth < maxDepth {
			t.Fatalf("leaf at depth %d holds %d points", depth, len(n.points))
		}
		if n.count != 0 {
			t.Fatalf("leaf has count %d", n.count)
		}
		b := n.box
		for _, p := range n.points {
			if !inBox(p, tr.lo, tr.hi) {
				t.Fatalf("point %v outside the bounding box", p)
			}
			if x, y := float64(p.X), float64(p.Y); x < b.minX || x > b.maxX || y < b.minY || y > b.maxY {
				t.Fatalf("point %v outside its leaf region %+v", p, b)
			}
			if tr.leaf(p) != n {
				t.Fatalf("point %v is not in the leaf of its quadrant", p)
			}
		}
		return len(n.points)
	}
	if depth >= maxDepth {
		t.Fatalf("inner node at depth %d", depth)
	}
	if n.points != nil {
		t.Fatalf("inner node at depth %d holds points %v", depth, n.points)
	}
	total := 0
	for q, c := range n.children {
		if got, want := c.box, n.box.quadrant(q); got != want {
			t.Fatalf("child %d region %+v, want %+v", q, got, want)
		}
		total += checkNode(t, tr, c, depth+1)
	}
	if total != n.count {
		t.Fatalf("inner node counts %d points, holds %d", n.count, total)
	}
	if n.count <= capacity {
		t.Fatalf("inner node holds %d points, should have merged", n.count)
	}
	return total
}

// height returns the depth of the deepest leaf.
func height[T Number](n *node[T]) int {
	if n.children == nil {
		return 0
	}
	h := 0
	for _, c := range n.children {
		h = max(h, height(c))
	}
	return h + 1
}

// sameShape reports whether a and b have the same nodes and regions and
// their leaves hold the same points (in any order).
func sameShape[T Number](a, b *node[T]) bool {
	if a.box != b.box || (a.children == nil) != (b.children == nil) {
		return false
	}
	if a.children == nil {
		pa := slices.SortedFunc(slices.Values(a.points), comparePoints)
		pb := slices.SortedFunc(slices.Values(b.points), comparePoints)
		return slices.Equal(pa, pb)
	}
	for q := range a.children {
		if !sameShape(a.children[q], b.children[q]) {
			return false
		}
	}
	return true
}

func TestNewQuadtreePanics(t *testing.T) {
	tests := []struct {
		name string
		new  func()
	}{
		{"minX > maxX", func() { NewQuadtree(1, 0, 0, 1) }},
		{"minY > maxY", func() { NewQuadtree(0, 1, 1, 0) }},
		{"unsigned inverted", func() { NewQuadtree[uint8](0, 9, 9, 8) }},
		{"NaN bound", func() { NewQuadtree(math.NaN(), 0, 1, 1) }},
		{"+Inf bound", func() { NewQuadtree(0, 0, 1, math.Inf(1)) }},
		{"-Inf bound", func() { NewQuadtree(math.Inf(-1), 0, 1, 1) }},
		{"float32 Inf bound", func() { NewQuadtree(0, float32(math.Inf(-1)), 1, 1) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				msg, _ := recover().(string)
				if !strings.HasPrefix(msg, "quadtree: ") {
					t.Fatalf("panic %q, want a quadtree: panic", msg)
				}
			}()
			tt.new()
		})
	}
}

func TestQuadtreeDegenerateBox(t *testing.T) {
	h := newHarness(5, 5, 5, 5)
	for range 10 {
		h.insert(t, Point[int]{5, 5})
	}
	h.insert(t, Point[int]{5, 6})
	h.contains(t, Point[int]{5, 5})
	h.nearest(t, Point[int]{0, 0})
	h.check(t)
}

func TestQuadtreeEmpty(t *testing.T) {
	tr := NewQuadtree(0, 0, 10, 10)
	if n := tr.Len(); n != 0 {
		t.Errorf("Len() = %d, want 0", n)
	}
	if tr.Contains(Point[int]{1, 1}) {
		t.Error("Contains on an empty tree = true")
	}
	if tr.Remove(Point[int]{1, 1}) {
		t.Error("Remove on an empty tree = true")
	}
	if p, ok := tr.Nearest(Point[int]{1, 1}); ok || p != (Point[int]{}) {
		t.Errorf("Nearest on an empty tree = %v, %v, want zero, false", p, ok)
	}
	for p := range tr.Range(0, 0, 10, 10) {
		t.Errorf("Range on an empty tree yielded %v", p)
	}
	for p := range tr.All() {
		t.Errorf("All on an empty tree yielded %v", p)
	}
	if s := tr.String(); s != "[]" {
		t.Errorf("String() = %q, want []", s)
	}
	checkInvariants(t, tr)
}

func TestQuadtreeInsert(t *testing.T) {
	tests := []struct {
		p    Point[float64]
		want bool
	}{
		{Point[float64]{5, 5}, true},
		{Point[float64]{0, 0}, true},
		{Point[float64]{10, 10}, true},
		{Point[float64]{0, 10}, true},
		{Point[float64]{math.Copysign(0, -1), 3}, true},
		{Point[float64]{-0.001, 5}, false},
		{Point[float64]{5, 10.001}, false},
		{Point[float64]{11, -1}, false},
		{Point[float64]{math.NaN(), 5}, false},
		{Point[float64]{5, math.Inf(1)}, false},
	}
	tr := NewQuadtree(0.0, 0.0, 10.0, 10.0)
	n := 0
	for _, tt := range tests {
		if got := tr.Insert(tt.p); got != tt.want {
			t.Errorf("Insert(%v) = %v, want %v", tt.p, got, tt.want)
		}
		if tt.want {
			n++
			if !tr.Contains(tt.p) {
				t.Errorf("Contains(%v) = false after Insert", tt.p)
			}
		}
		if tr.Len() != n {
			t.Errorf("Len() = %d after Insert(%v), want %d", tr.Len(), tt.p, n)
		}
		checkInvariants(t, tr)
	}
}

func TestQuadtreeContainsRemove(t *testing.T) {
	points := []Point[int]{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}, {6, 6}, {2, 2}}
	tests := []struct {
		name     string
		p        Point[int]
		contains bool
		count    int // copies Remove deletes
	}{
		{"single", Point[int]{1, 1}, true, 1},
		{"duplicate", Point[int]{2, 2}, true, 2},
		{"after split", Point[int]{6, 6}, true, 1},
		{"absent inside", Point[int]{7, 7}, false, 0},
		{"absent outside", Point[int]{-3, 50}, false, 0},
		{"swapped coordinates", Point[int]{1, 2}, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewQuadtree(0, 0, 10, 10)
			for _, p := range points {
				tr.Insert(p)
			}
			if got := tr.Contains(tt.p); got != tt.contains {
				t.Fatalf("Contains(%v) = %v, want %v", tt.p, got, tt.contains)
			}
			for i := range tt.count {
				if !tr.Remove(tt.p) {
					t.Fatalf("Remove(%v) #%d = false, want true", tt.p, i+1)
				}
				checkInvariants(t, tr)
			}
			if tr.Remove(tt.p) {
				t.Fatalf("Remove(%v) = true after removing every copy", tt.p)
			}
			if tr.Contains(tt.p) {
				t.Fatalf("Contains(%v) = true after removing every copy", tt.p)
			}
			if got, want := tr.Len(), len(points)-tt.count; got != want {
				t.Fatalf("Len() = %d, want %d", got, want)
			}
		})
	}
}

func TestQuadtreeRange(t *testing.T) {
	h := newHarness(0, 0, 9, 9)
	for x := range 10 {
		for y := range 10 {
			h.insert(t, Point[int]{x, y})
		}
	}
	tests := []struct {
		name   string
		lo, hi Point[int]
		want   int
	}{
		{"whole box", Point[int]{0, 0}, Point[int]{9, 9}, 100},
		{"larger than box", Point[int]{-100, -100}, Point[int]{100, 100}, 100},
		{"single point", Point[int]{3, 3}, Point[int]{3, 3}, 1},
		{"row", Point[int]{0, 5}, Point[int]{9, 5}, 10},
		{"column", Point[int]{4, 0}, Point[int]{4, 9}, 10},
		{"window on split lines", Point[int]{4, 4}, Point[int]{5, 5}, 4},
		{"overlaps a corner", Point[int]{-5, -5}, Point[int]{1, 1}, 4},
		{"outside", Point[int]{20, 20}, Point[int]{30, 30}, 0},
		{"inverted", Point[int]{5, 5}, Point[int]{4, 4}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := 0
			for p := range h.tree.Range(tt.lo.X, tt.lo.Y, tt.hi.X, tt.hi.Y) {
				if !inBox(p, tt.lo, tt.hi) {
					t.Errorf("Range yielded %v outside the query", p)
				}
				n++
			}
			if n != tt.want {
				t.Errorf("Range yielded %d points, want %d", n, tt.want)
			}
			h.rangeQuery(t, tt.lo, tt.hi)
		})
	}
}

func TestQuadtreeNearest(t *testing.T) {
	tr := NewQuadtree(0, 0, 10, 10)
	for _, p := range []Point[int]{{1, 1}, {8, 2}, {5, 9}, {2, 7}, {9, 9}, {5, 5}} {
		tr.Insert(p)
	}
	tests := []struct {
		name string
		p    Point[int]
		want Point[int]
	}{
		{"stored point", Point[int]{5, 5}, Point[int]{5, 5}},
		{"corner", Point[int]{0, 0}, Point[int]{1, 1}},
		{"between", Point[int]{7, 3}, Point[int]{8, 2}},
		{"near the top", Point[int]{6, 10}, Point[int]{5, 9}},
		{"across a split line", Point[int]{6, 6}, Point[int]{5, 5}},
		{"far outside", Point[int]{100, 100}, Point[int]{9, 9}},
		{"outside to the left", Point[int]{-5, 7}, Point[int]{2, 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := tr.Nearest(tt.p); !ok || got != tt.want {
				t.Errorf("Nearest(%v) = %v, %v, want %v, true", tt.p, got, ok, tt.want)
			}
		})
	}
}

// Regression: Nearest compared float64 squared distances, which overflow
// beyond about 1e154 and underflow below about 1e-154, so it returned a
// farther point (or pruned the quadrant holding the nearest one).
func TestQuadtreeNearestExtremeMagnitudes(t *testing.T) {
	const s, m = 5e-324, math.MaxFloat64
	tests := []struct {
		name        string
		lo, hi      Point[float64]
		points      []Point[float64]
		query, want Point[float64]
	}{
		{"squares overflow", Point[float64]{-1e300, -1e300}, Point[float64]{1e300, 1e300},
			[]Point[float64]{{1e200, 0}, {1e199, 0}}, Point[float64]{0, 0}, Point[float64]{1e199, 0}},
		{"squares underflow", Point[float64]{0, 0}, Point[float64]{1e-200, 1e-200},
			[]Point[float64]{{1e-200, 0}, {1e-201, 0}}, Point[float64]{0, 0}, Point[float64]{1e-201, 0}},
		{"subnormal", Point[float64]{0, 0}, Point[float64]{4 * s, 4 * s},
			[]Point[float64]{{4 * s, 4 * s}, {s, 0}}, Point[float64]{0, 0}, Point[float64]{s, 0}},
		{"pruning with underflowing squares", Point[float64]{0, 0}, Point[float64]{4e-200, 4e-200},
			[]Point[float64]{{1e-200, 1e-200}, {0, 0}, {0, 1e-200}, {1e-200, 0}, {2.00001e-200, 2.00001e-200}},
			Point[float64]{2e-200, 2e-200}, Point[float64]{2.00001e-200, 2.00001e-200}},
		{"offset overflows float64", Point[float64]{-m, -m}, Point[float64]{m, m},
			[]Point[float64]{{m, m}, {0, 0}}, Point[float64]{-m, m}, Point[float64]{0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewQuadtree(tt.lo.X, tt.lo.Y, tt.hi.X, tt.hi.Y)
			for _, p := range tt.points {
				tr.Insert(p)
			}
			if got, ok := tr.Nearest(tt.query); !ok || got != tt.want {
				t.Errorf("Nearest(%v) = %v, %v, want %v, true", tt.query, got, ok, tt.want)
			}
		})
	}
}

func TestQuadtreeSplitMerge(t *testing.T) {
	tr := NewQuadtree(0, 0, 100, 100)
	points := []Point[int]{{10, 10}, {90, 10}, {10, 90}, {90, 90}, {50, 50}}
	for _, p := range points[:capacity] {
		tr.Insert(p)
	}
	if tr.root.children != nil {
		t.Fatalf("root split with %d points", capacity)
	}
	tr.Insert(points[capacity])
	if tr.root.children == nil {
		t.Fatalf("root did not split with %d points", capacity+1)
	}
	checkInvariants(t, tr)
	// (50, 50) lies on both split lines, so it belongs to the SW quadrant.
	if sw := tr.root.children[0].points; !slices.Contains(sw, Point[int]{50, 50}) {
		t.Errorf("SW quadrant holds %v, want it to hold {50 50}", sw)
	}
	tr.Remove(points[0])
	if tr.root.children != nil {
		t.Fatalf("root did not merge back with %d points", capacity)
	}
	checkInvariants(t, tr)
}

func TestQuadtreeDuplicates(t *testing.T) {
	h := newHarness(0, 0, 7, 7)
	p := Point[int]{3, 3}
	for range 50 {
		h.insert(t, p)
		checkInvariants(t, h.tree)
	}
	h.insert(t, Point[int]{6, 6})
	h.check(t)
	if got := height(h.tree.root); got != maxDepth {
		t.Fatalf("height %d with 50 duplicates, want the depth cap %d", got, maxDepth)
	}
	h.rangeQuery(t, p, p)
	h.nearest(t, Point[int]{4, 4})
	for range 50 {
		h.remove(t, p)
		checkInvariants(t, h.tree)
	}
	h.remove(t, p)
	h.check(t)
	if h.tree.root.children != nil {
		t.Fatalf("root still inner with %d point", h.tree.Len())
	}
}

func TestQuadtreeShapeIgnoresOrder(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	points := make([]Point[int], 300)
	for i := range points {
		points[i] = Point[int]{rng.IntN(40), rng.IntN(40)}
	}
	a := NewQuadtree(0, 0, 39, 39)
	for _, p := range points {
		a.Insert(p)
	}
	// b gets the points in another order, plus extra points it removes again.
	b := NewQuadtree(0, 0, 39, 39)
	extra := []Point[int]{{1, 1}, {1, 1}, {1, 1}, {1, 2}, {2, 1}, {30, 30}}
	for _, p := range extra {
		b.Insert(p)
	}
	for _, i := range rng.Perm(len(points)) {
		b.Insert(points[i])
	}
	for _, p := range extra {
		b.Remove(p)
	}
	checkInvariants(t, a)
	checkInvariants(t, b)
	if !sameShape(a.root, b.root) {
		t.Fatal("trees holding the same points have different shapes")
	}
}

func TestQuadtreeIteratorsBreak(t *testing.T) {
	tr := NewQuadtree(0, 0, 9, 9)
	for x := range 10 {
		for y := range 10 {
			tr.Insert(Point[int]{x, y})
		}
	}
	tests := []struct {
		name string
		seq  func(yield func(Point[int]) bool)
	}{
		{"All", tr.All()},
		{"Range", tr.Range(2, 2, 7, 7)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for stop := range 6 {
				n := 0
				for range tt.seq {
					if n == stop {
						break
					}
					n++
				}
				if n != stop {
					t.Fatalf("stopped after %d points, want %d", n, stop)
				}
			}
		})
	}
}

func TestQuadtreeClear(t *testing.T) {
	h := newHarness(0, 0, 9, 9)
	for i := range 30 {
		h.insert(t, Point[int]{i % 10, i / 3})
	}
	h.tree.Clear()
	h.model = nil
	h.check(t)
	if h.tree.root.children != nil || h.tree.root.points != nil {
		t.Fatal("Clear kept nodes or points")
	}
	h.contains(t, Point[int]{0, 0})
	h.nearest(t, Point[int]{0, 0})
	for i := range 30 {
		h.insert(t, Point[int]{i / 3, i % 10})
	}
	h.check(t)
}

func TestQuadtreeString(t *testing.T) {
	tests := []struct {
		name   string
		points []Point[int]
		want   string
	}{
		{"empty", nil, "[]"},
		{"one", []Point[int]{{1, 2}}, "[{1 2}]"},
		{"leaf keeps insertion order", []Point[int]{{9, 9}, {1, 1}, {9, 1}}, "[{9 9} {1 1} {9 1}]"},
		{
			"quadrant order SW, SE, NW, NE",
			[]Point[int]{{9, 9}, {1, 1}, {9, 1}, {1, 9}, {5, 5}},
			"[{1 1} {5 5} {9 1} {1 9} {9 9}]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewQuadtree(0, 0, 10, 10)
			for _, p := range tt.points {
				tr.Insert(p)
			}
			if got := tr.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

// exercise runs every operation on points with extreme coordinates, where a
// midpoint or a distance computed in T would overflow.
func exercise[T Number](t *testing.T, h *harness[T], points []Point[T]) {
	t.Helper()
	for _, p := range points {
		h.insert(t, p)
		checkInvariants(t, h.tree)
	}
	h.check(t)
	corners := []Point[T]{h.lo, h.hi, {h.lo.X, h.hi.Y}, {h.hi.X, h.lo.Y}}
	for _, p := range append(corners, points...) {
		h.contains(t, p)
		h.nearest(t, p)
		h.rangeQuery(t, h.lo, p)
		h.rangeQuery(t, p, h.hi)
	}
	for _, p := range points {
		h.remove(t, p)
		checkInvariants(t, h.tree)
	}
	h.check(t)
}

func TestQuadtreeExtremeCoordinates(t *testing.T) {
	t.Run("int8", func(t *testing.T) {
		h := newHarness[int8](math.MinInt8, math.MinInt8, math.MaxInt8, math.MaxInt8)
		exercise(t, h, []Point[int8]{
			{-128, -128}, {127, 127}, {-128, 127}, {127, -128}, {0, 0}, {-1, -1}, {-1, 0}, {0, -1}, {126, 127},
		})
	})
	t.Run("uint8", func(t *testing.T) {
		h := newHarness[uint8](0, 0, 255, 255)
		exercise(t, h, []Point[uint8]{{0, 0}, {255, 255}, {128, 127}, {127, 128}, {255, 0}, {254, 255}})
	})
	t.Run("uint64 beyond float64 precision", func(t *testing.T) {
		const top = math.MaxUint64
		h := newHarness[uint64](0, 0, top, top)
		// These all round to 2^64 in float64, so they share one leaf at the
		// depth cap and only exact comparisons tell them apart.
		exercise(t, h, []Point[uint64]{
			{top, top}, {top - 1, top}, {top, top - 1}, {top - 2, top - 2}, {top - 3, top}, {top - 4, top},
			{0, 0}, {top, 0},
		})
	})
	t.Run("float64 full range", func(t *testing.T) {
		const m = math.MaxFloat64
		h := newHarness(-m, -m, m, m)
		exercise(t, h, []Point[float64]{{-m, -m}, {m, m}, {m, -m}, {0, 0}, {1e300, -1e300}, {5e-324, 0}, {-5e-324, 0}})
	})
	t.Run("float32", func(t *testing.T) {
		const m = math.MaxFloat32
		h := newHarness[float32](-m, 0, m, 1)
		exercise(t, h, []Point[float32]{{-m, 0}, {m, 1}, {0, 0.5}, {1, 0.25}, {1, 0.25}, {-1, 0.75}})
	})
	t.Run("subnormal box", func(t *testing.T) {
		const s = 5e-324
		h := newHarness(0, 0, s, s)
		exercise(t, h, []Point[float64]{{0, 0}, {s, s}, {0, s}, {s, 0}, {s, s}, {0, 0}})
	})
}

// randomOps runs steps random operations on h, inserting more than removing
// in the first half and the reverse in the second, and checks every result
// and the invariants after each step.
func randomOps[T Number](t *testing.T, rng *rand.Rand, h *harness[T], steps int, point func() Point[T]) {
	t.Helper()
	for step := range steps {
		p := point()
		op := rng.IntN(6)
		if step >= steps/2 && op == 0 {
			op = 2
		}
		switch op {
		case 0, 1:
			h.insert(t, p)
		case 2:
			if len(h.model) > 0 && rng.IntN(4) != 0 {
				p = h.model[rng.IntN(len(h.model))]
			}
			h.remove(t, p)
		case 3:
			h.contains(t, p)
		case 4:
			q := point()
			h.rangeQuery(t, Point[T]{min(p.X, q.X), min(p.Y, q.Y)}, Point[T]{max(p.X, q.X), max(p.Y, q.Y)})
		case 5:
			h.nearest(t, p)
		}
		checkInvariants(t, h.tree)
	}
	h.check(t)
}

func TestQuadtreeRandom(t *testing.T) {
	t.Run("int with duplicates", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		h := newHarness(0, 0, 15, 15)
		randomOps(t, rng, h, 4000, func() Point[int] {
			return Point[int]{rng.IntN(20) - 2, rng.IntN(20) - 2}
		})
	})
	t.Run("float64", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		h := newHarness(-1.0, -1.0, 1.0, 1.0)
		randomOps(t, rng, h, 4000, func() Point[float64] {
			return Point[float64]{rng.Float64()*2.2 - 1.1, rng.Float64()*2.2 - 1.1}
		})
	})
	t.Run("int64 wide box", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		h := newHarness[int64](math.MinInt64, -1000, math.MaxInt64, 1000)
		randomOps(t, rng, h, 2000, func() Point[int64] {
			return Point[int64]{int64(rng.Uint64()), rng.Int64N(2001) - 1000}
		})
	})
	// The next three reach squared distances that overflow or underflow float64.
	t.Run("float64 tiny box", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		h := newHarness(0.0, 0.0, 1e-300, 1e-300)
		randomOps(t, rng, h, 2000, func() Point[float64] {
			return Point[float64]{rng.Float64() * 1.1e-300, rng.Float64() * 1.1e-300}
		})
	})
	t.Run("float64 huge box", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		h := newHarness(-1e300, -1e300, 1e300, 1e300)
		randomOps(t, rng, h, 2000, func() Point[float64] {
			return Point[float64]{rng.Float64()*2.2e300 - 1.1e300, rng.Float64()*2.2e300 - 1.1e300}
		})
	})
	t.Run("float64 every magnitude", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		const m = math.MaxFloat64
		h := newHarness(-m, -m, m, m)
		coord := func() float64 { // random sign and binary exponent, subnormals included
			return math.Copysign(math.Ldexp(1+rng.Float64(), rng.IntN(2098)-1075), rng.Float64()-0.5)
		}
		randomOps(t, rng, h, 2000, func() Point[float64] { return Point[float64]{coord(), coord()} })
	})
}
