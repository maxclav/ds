package rangetree

import (
	"cmp"
	"iter"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
)

// rect is an inclusive query rectangle.
type rect struct{ minX, minY, maxX, maxY int }

func (r rect) contains(p Point[int]) bool {
	return r.minX <= p.X && p.X <= r.maxX && r.minY <= p.Y && p.Y <= r.maxY
}

// bruteQuery is the reference model: a linear scan of pts, sorted by x then y.
func bruteQuery(pts []Point[int], r rect) []Point[int] {
	var out []Point[int]
	for _, p := range pts {
		if r.contains(p) {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, compareXY[int])
	return out
}

// sorted collects seq sorted by x then y.
func sorted[T cmp.Ordered](seq iter.Seq[Point[T]]) []Point[T] {
	return slices.SortedFunc(seq, compareXY[T])
}

// equalPoints reports whether a and b hold equal points under cmp.Compare, so
// a NaN coordinate equals itself (slices.Equal would say it does not).
func equalPoints[T cmp.Ordered](a, b []Point[T]) bool {
	return slices.EqualFunc(a, b, func(p, q Point[T]) bool { return compareXY(p, q) == 0 })
}

// checkInvariants verifies that the leaves are sorted by x then y, that every
// node covers the right leaf range with balanced children, that its y array
// is exactly its leaves sorted by y then x, and that the height is
// ceil(log2 n).
func checkInvariants[T cmp.Ordered](t *testing.T, tr *RangeTree[T]) {
	t.Helper()
	if !slices.IsSortedFunc(tr.points, compareXY[T]) {
		t.Fatalf("leaves not sorted by x then y: %v", tr.points)
	}
	n := len(tr.points)
	if n == 0 {
		if tr.root != nil {
			t.Fatal("empty tree has a root")
		}
		return
	}
	if h, limit := checkNode(t, tr, tr.root, 0, n), bits.Len(uint(n-1)); h != limit {
		t.Fatalf("height %d with %d points, want %d", h, n, limit)
	}
}

// checkNode checks the subtree n, which must cover leaves [lo, hi), and
// returns its height.
func checkNode[T cmp.Ordered](t *testing.T, tr *RangeTree[T], n *node[T], lo, hi int) int {
	t.Helper()
	if n == nil {
		t.Fatalf("missing node for leaves [%d, %d)", lo, hi)
	}
	if n.lo != lo || n.hi != hi {
		t.Fatalf("node covers [%d, %d), want [%d, %d)", n.lo, n.hi, lo, hi)
	}
	if !slices.IsSortedFunc(n.byY, compareYX[T]) {
		t.Fatalf("node [%d, %d) not sorted by y: %v", lo, hi, n.byY)
	}
	if got := sorted(slices.Values(n.byY)); !equalPoints(got, tr.points[lo:hi]) {
		t.Fatalf("node [%d, %d) holds %v, want %v", lo, hi, got, tr.points[lo:hi])
	}
	if hi-lo == 1 {
		if n.left != nil || n.right != nil {
			t.Fatalf("leaf %d has children", lo)
		}
		return 0
	}
	mid := lo + (hi-lo)/2
	return 1 + max(checkNode(t, tr, n.left, lo, mid), checkNode(t, tr, n.right, mid, hi))
}

func TestEmpty(t *testing.T) {
	tests := []struct {
		name string
		tree *RangeTree[int]
	}{
		{"zero value", &RangeTree[int]{}},
		{"no points", NewRangeTree[int]()},
		{"empty slice", NewRangeTree([]Point[int]{}...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkInvariants(t, tt.tree)
			if got := tt.tree.Len(); got != 0 {
				t.Errorf("Len() = %d, want 0", got)
			}
			if got := slices.Collect(tt.tree.All()); len(got) != 0 {
				t.Errorf("All() = %v, want nothing", got)
			}
			if got := slices.Collect(tt.tree.Query(-100, -100, 100, 100)); len(got) != 0 {
				t.Errorf("Query() = %v, want nothing", got)
			}
			if got := tt.tree.Count(-100, -100, 100, 100); got != 0 {
				t.Errorf("Count() = %d, want 0", got)
			}
			if got := tt.tree.String(); got != "[]" {
				t.Errorf("String() = %q, want %q", got, "[]")
			}
		})
	}
}

func TestNewRangeTreeCopiesInput(t *testing.T) {
	input := []Point[int]{{3, 1}, {1, 2}, {2, 0}}
	tr := NewRangeTree(input...)
	if want := []Point[int]{{3, 1}, {1, 2}, {2, 0}}; !slices.Equal(input, want) {
		t.Fatalf("NewRangeTree reordered its input to %v", input)
	}
	input[0] = Point[int]{100, 100}
	want := []Point[int]{{1, 2}, {2, 0}, {3, 1}}
	if got := slices.Collect(tr.All()); !slices.Equal(got, want) {
		t.Fatalf("All() = %v after changing the input, want %v", got, want)
	}
}

func TestAll(t *testing.T) {
	tr := NewRangeTree(Point[int]{2, 1}, Point[int]{1, 5}, Point[int]{1, 3}, Point[int]{2, 1}, Point[int]{0, 9})
	want := []Point[int]{{0, 9}, {1, 3}, {1, 5}, {2, 1}, {2, 1}}
	if got := slices.Collect(tr.All()); !slices.Equal(got, want) {
		t.Fatalf("All() = %v, want %v", got, want)
	}
	var got []Point[int]
	for p := range tr.All() {
		got = append(got, p)
		if len(got) == 2 {
			break
		}
	}
	if !slices.Equal(got, want[:2]) {
		t.Fatalf("All() with break = %v, want %v", got, want[:2])
	}
}

func TestString(t *testing.T) {
	tr := NewRangeTree(Point[int]{2, 1}, Point[int]{1, 5}, Point[int]{1, 3})
	if got, want := tr.String(), "[{1 3} {1 5} {2 1}]"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestQueryAndCount(t *testing.T) {
	tr := NewRangeTree([]Point[int]{
		{0, 0}, {1, 1}, {1, 1}, {2, 5}, {3, 3}, {3, 3},
		{3, 7}, {5, 2}, {5, 2}, {6, 6}, {8, 1}, {9, 9},
	}...)
	checkInvariants(t, tr)
	tests := []struct {
		name string
		r    rect
		want []Point[int]
	}{
		{"everything", rect{-10, -10, 10, 10}, slices.Collect(tr.All())},
		{"left of all points", rect{-5, -5, -1, 10}, nil},
		{"above all points", rect{-10, 10, 10, 20}, nil},
		{"single point with duplicates", rect{3, 3, 3, 3}, []Point[int]{{3, 3}, {3, 3}}},
		{"single point no match", rect{4, 4, 4, 4}, nil},
		{"vertical line", rect{3, -10, 3, 10}, []Point[int]{{3, 3}, {3, 3}, {3, 7}}},
		{"vertical line between columns", rect{4, -10, 4, 10}, nil},
		{"horizontal line", rect{-10, 2, 10, 2}, []Point[int]{{5, 2}, {5, 2}}},
		{"bounds included", rect{1, 1, 5, 3}, []Point[int]{{1, 1}, {1, 1}, {3, 3}, {3, 3}, {5, 2}, {5, 2}}},
		{"first point only", rect{0, 0, 0, 0}, []Point[int]{{0, 0}}},
		{"last point only", rect{9, 9, 9, 9}, []Point[int]{{9, 9}}},
		{"x slab", rect{5, -10, 8, 10}, []Point[int]{{5, 2}, {5, 2}, {6, 6}, {8, 1}}},
		{"y slab", rect{-10, 5, 10, 7}, []Point[int]{{2, 5}, {3, 7}, {6, 6}}},
		{"inverted x", rect{5, 0, 3, 10}, nil},
		{"inverted y", rect{0, 5, 10, 3}, nil},
		{"inverted both", rect{10, 10, -10, -10}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sorted(tr.Query(tt.r.minX, tt.r.minY, tt.r.maxX, tt.r.maxY))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Query(%v) = %v, want %v", tt.r, got, tt.want)
			}
			if got := tr.Count(tt.r.minX, tt.r.minY, tt.r.maxX, tt.r.maxY); got != len(tt.want) {
				t.Errorf("Count(%v) = %d, want %d", tt.r, got, len(tt.want))
			}
		})
	}
}

func TestQueryEarlyBreak(t *testing.T) {
	var pts []Point[int]
	for x := range 10 {
		for y := range 10 {
			pts = append(pts, Point[int]{x, y})
		}
	}
	tr := NewRangeTree(pts...)
	r := rect{2, 2, 7, 7}
	for limit := 1; limit <= 40; limit++ {
		n := 0
		for p := range tr.Query(r.minX, r.minY, r.maxX, r.maxY) {
			if !r.contains(p) {
				t.Fatalf("Query(%v) yielded %v", r, p)
			}
			n++
			if n == limit {
				break
			}
		}
		if want := min(limit, 36); n != want {
			t.Fatalf("Query with break after %d yielded %d points, want %d", limit, n, want)
		}
	}
}

func TestOtherOrderedTypes(t *testing.T) {
	floats := NewRangeTree(Point[float64]{-1.5, 2}, Point[float64]{0, 0}, Point[float64]{2.25, -3}, Point[float64]{0.5, 0.5})
	checkInvariants(t, floats)
	wantF := []Point[float64]{{-1.5, 2}, {0, 0}, {0.5, 0.5}}
	if got := sorted(floats.Query(-2, -1, 1, 3)); !slices.Equal(got, wantF) {
		t.Errorf("float Query = %v, want %v", got, wantF)
	}
	if got := floats.Count(-2, -1, 1, 3); got != len(wantF) {
		t.Errorf("float Count = %d, want %d", got, len(wantF))
	}

	words := NewRangeTree(Point[string]{"b", "x"}, Point[string]{"a", "y"}, Point[string]{"c", "z"}, Point[string]{"b", "q"})
	checkInvariants(t, words)
	wantS := []Point[string]{{"a", "y"}, {"b", "x"}}
	if got := sorted(words.Query("a", "r", "b", "y")); !slices.Equal(got, wantS) {
		t.Errorf("string Query = %v, want %v", got, wantS)
	}
	if got := words.Count("a", "r", "b", "y"); got != len(wantS) {
		t.Errorf("string Count = %d, want %d", got, len(wantS))
	}
	if got, want := words.String(), "[{a y} {b q} {b x} {c z}]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

// TestFloatSpecialValues checks the documented cmp.Compare order against
// brute force: NaN sorts before every other value and equals itself, and -0
// equals +0.
func TestFloatSpecialValues(t *testing.T) {
	vals := []float64{math.NaN(), math.Inf(-1), -1, math.Copysign(0, -1), 0, 0.5, math.Inf(1)}
	in := func(lo, v, hi float64) bool { return cmp.Compare(lo, v) <= 0 && cmp.Compare(v, hi) <= 0 }
	rng := rand.New(rand.NewPCG(1, 2))
	pick := func() float64 { return vals[rng.IntN(len(vals))] }
	for round := range 500 {
		pts := make([]Point[float64], rng.IntN(40))
		for i := range pts {
			pts[i] = Point[float64]{pick(), pick()}
		}
		tr := NewRangeTree(pts...)
		checkInvariants(t, tr)
		for range 20 {
			minX, minY, maxX, maxY := pick(), pick(), pick(), pick()
			var want []Point[float64]
			for _, p := range pts {
				if in(minX, p.X, maxX) && in(minY, p.Y, maxY) {
					want = append(want, p)
				}
			}
			want = sorted(slices.Values(want))
			if got := sorted(tr.Query(minX, minY, maxX, maxY)); !equalPoints(got, want) {
				t.Fatalf("round %d: Query(%v, %v, %v, %v) = %v, want %v", round, minX, minY, maxX, maxY, got, want)
			}
			if got := tr.Count(minX, minY, maxX, maxY); got != len(want) {
				t.Fatalf("round %d: Count(%v, %v, %v, %v) = %d, want %d", round, minX, minY, maxX, maxY, got, len(want))
			}
		}
	}
}

// TestCanonicalCover checks, for every leaf range of trees of up to 64
// points, that the canonical nodes tile exactly that range from left to right
// with at most two per level below the root: the bound behind the O(log^2 n)
// claims of Query and Count.
func TestCanonicalCover(t *testing.T) {
	for n := 1; n <= 64; n++ {
		pts := make([]Point[int], n)
		for i := range pts {
			pts[i] = Point[int]{i, -i}
		}
		tr := NewRangeTree(pts...)
		limit := max(1, 2*bits.Len(uint(n-1)))
		for lo := range n + 1 {
			for hi := lo; hi <= n; hi++ {
				next, count := lo, 0
				tr.root.canonical(lo, hi, func(c *node[int]) bool {
					if c.lo != next {
						t.Fatalf("n=%d, range [%d, %d): canonical node [%d, %d) does not start at %d", n, lo, hi, c.lo, c.hi, next)
					}
					next, count = c.hi, count+1
					return true
				})
				if next != hi {
					t.Fatalf("n=%d, range [%d, %d): canonical nodes stop at %d", n, lo, hi, next)
				}
				if count > limit {
					t.Fatalf("n=%d, range [%d, %d): %d canonical nodes, want at most %d", n, lo, hi, count, limit)
				}
			}
		}
	}
}

// randomRect draws a query rectangle over coordinates in [-span, span],
// reaching a little outside, and often a degenerate one: a single point
// (sometimes an existing point), a vertical or horizontal line, or an inverted
// rectangle.
func randomRect(rng *rand.Rand, span int, pts []Point[int]) rect {
	c := func() int { return rng.IntN(2*span+5) - span - 2 }
	x1, y1, x2, y2 := c(), c(), c(), c()
	switch rng.IntN(6) {
	case 0: // as drawn, so possibly inverted
		return rect{x1, y1, x2, y2}
	case 1: // a single point, on an existing one when there is one
		if len(pts) > 0 {
			p := pts[rng.IntN(len(pts))]
			x1, y1 = p.X, p.Y
		}
		return rect{x1, y1, x1, y1}
	case 2: // vertical line
		return rect{x1, min(y1, y2), x1, max(y1, y2)}
	case 3: // horizontal line
		return rect{min(x1, x2), y1, max(x1, x2), y1}
	default:
		return rect{min(x1, x2), min(y1, y2), max(x1, x2), max(y1, y2)}
	}
}

func TestRandomDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for round := range 300 {
		n := rng.IntN(70)
		if round%20 == 0 {
			n = 300 + rng.IntN(300)
		}
		span := 1 + rng.IntN(20) // small spans force duplicate coordinates
		pts := make([]Point[int], n)
		for i := range pts {
			pts[i] = Point[int]{rng.IntN(2*span+1) - span, rng.IntN(2*span+1) - span}
		}
		tr := NewRangeTree(pts...)
		checkInvariants(t, tr)
		if tr.Len() != n {
			t.Fatalf("round %d: Len() = %d, want %d", round, tr.Len(), n)
		}
		want := slices.SortedFunc(slices.Values(pts), compareXY[int])
		if got := slices.Collect(tr.All()); !slices.Equal(got, want) {
			t.Fatalf("round %d: All() = %v, want %v", round, got, want)
		}
		for range 40 {
			r := randomRect(rng, span, pts)
			want := bruteQuery(pts, r)
			if got := sorted(tr.Query(r.minX, r.minY, r.maxX, r.maxY)); !slices.Equal(got, want) {
				t.Fatalf("round %d: Query(%v) = %v, want %v", round, r, got, want)
			}
			if got := tr.Count(r.minX, r.minY, r.maxX, r.maxY); got != len(want) {
				t.Fatalf("round %d: Count(%v) = %d, want %d", round, r, got, len(want))
			}
		}
	}
}
