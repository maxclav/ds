package kdtree

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// checkInvariants verifies that every node splits correctly on its axis
// (depth mod k): every point of its left subtree is strictly smaller on that
// axis and every point of its right subtree is equal or larger. It also checks
// that every point has k coordinates and that Len matches the node count.
// Coordinates are compared as float64, which is exact for the test values.
func checkInvariants[T Number](tb testing.TB, t *KDTree[T]) {
	tb.Helper()
	lo := make([]float64, t.k) // inclusive lower bound per axis
	hi := make([]float64, t.k) // exclusive upper bound per axis
	for i := range t.k {
		lo[i], hi[i] = math.Inf(-1), math.Inf(1)
	}
	count := 0
	var walk func(n *node[T], depth int)
	walk = func(n *node[T], depth int) {
		if n == nil {
			return
		}
		count++
		if len(n.point) != t.k {
			tb.Fatalf("point %v has %d coordinates, want %d", n.point, len(n.point), t.k)
		}
		for i, v := range n.point {
			if f := float64(v); f < lo[i] || f >= hi[i] {
				tb.Fatalf("point %v at depth %d breaks an ancestor's split on axis %d: want %v <= x < %v",
					n.point, depth, i, lo[i], hi[i])
			}
		}
		axis := depth % t.k
		v := float64(n.point[axis])
		saved := hi[axis]
		hi[axis] = v
		walk(n.left, depth+1)
		hi[axis] = saved
		saved = lo[axis]
		lo[axis] = v
		walk(n.right, depth+1)
		lo[axis] = saved
	}
	walk(t.root, 0)
	if count != t.Len() {
		tb.Fatalf("Len() = %d, but the tree holds %d nodes", t.Len(), count)
	}
}

// height returns the number of nodes on the longest root-to-leaf path.
func height[T Number](n *node[T]) int {
	if n == nil {
		return 0
	}
	return 1 + max(height(n.left), height(n.right))
}

// sortPoints sorts points lexicographically so results can be compared as
// multisets.
func sortPoints[T Number](pts [][]T) [][]T {
	slices.SortFunc(pts, slices.Compare)
	return pts
}

func equalTo[T Number](p []T) func([]T) bool {
	return func(q []T) bool { return slices.Equal(p, q) }
}

// harness runs every operation on a KDTree and on a brute-force model (an
// unordered slice of points) and fails the test on any disagreement.
type harness[T Number] struct {
	tree  *KDTree[T]
	model [][]T
}

func newHarness[T Number](k int, initial [][]T) *harness[T] {
	h := &harness[T]{tree: NewKDTree(k, initial...)}
	for _, p := range initial {
		h.model = append(h.model, slices.Clone(p))
	}
	return h
}

func (h *harness[T]) insert(tb testing.TB, p []T) {
	tb.Helper()
	h.tree.Insert(p)
	h.model = append(h.model, slices.Clone(p))
}

func (h *harness[T]) delete(tb testing.TB, p []T) {
	tb.Helper()
	p = slices.Clone(p) // p may alias the model entry removed below
	i := slices.IndexFunc(h.model, equalTo(p))
	if got, want := h.tree.Delete(p), i >= 0; got != want {
		tb.Fatalf("Delete(%v) = %v, want %v", p, got, want)
	}
	if i >= 0 {
		h.model = slices.Delete(h.model, i, i+1)
	}
}

func (h *harness[T]) contains(tb testing.TB, p []T) {
	tb.Helper()
	if got, want := h.tree.Contains(p), slices.ContainsFunc(h.model, equalTo(p)); got != want {
		tb.Fatalf("Contains(%v) = %v, want %v", p, got, want)
	}
}

// dists returns the sorted squared distances from p to every model point.
func (h *harness[T]) dists(p []T) []float64 {
	d := make([]float64, len(h.model))
	for i, q := range h.model {
		for j := range q {
			diff := float64(p[j]) - float64(q[j])
			d[i] += diff * diff
		}
	}
	slices.Sort(d)
	return d
}

func (h *harness[T]) nearest(tb testing.TB, p []T) {
	tb.Helper()
	q, ok := h.tree.Nearest(p)
	if ok != (len(h.model) > 0) {
		tb.Fatalf("Nearest(%v) ok = %v with %d points", p, ok, len(h.model))
	}
	if !ok {
		if q != nil {
			tb.Fatalf("Nearest(%v) = %v on an empty tree, want nil", p, q)
		}
		return
	}
	if !slices.ContainsFunc(h.model, equalTo(q)) {
		tb.Fatalf("Nearest(%v) = %v, which is not a stored point", p, q)
	}
	if got, want := sqDist(p, q), h.dists(p)[0]; got != want {
		tb.Fatalf("Nearest(%v) = %v at squared distance %v, want %v", p, q, got, want)
	}
}

func (h *harness[T]) kNearest(tb testing.TB, p []T, n int) {
	tb.Helper()
	got := h.tree.KNearest(p, n)
	want := h.dists(p)[:min(n, len(h.model))]
	if len(got) != len(want) {
		tb.Fatalf("KNearest(%v, %d) returned %d points, want %d", p, n, len(got), len(want))
	}
	rest := slices.Clone(h.model)
	for i, q := range got {
		if d := sqDist(p, q); d != want[i] {
			tb.Fatalf("KNearest(%v, %d)[%d] = %v at squared distance %v, want %v", p, n, i, q, d, want[i])
		}
		j := slices.IndexFunc(rest, equalTo(q))
		if j < 0 {
			tb.Fatalf("KNearest(%v, %d) returned %v more often than it is stored", p, n, q)
		}
		rest = slices.Delete(rest, j, j+1)
	}
}

func (h *harness[T]) rangeQuery(tb testing.TB, lo, hi []T) {
	tb.Helper()
	got := sortPoints(slices.Collect(h.tree.Range(lo, hi)))
	var want [][]T
	for _, q := range h.model {
		in := true
		for i := range q {
			in = in && lo[i] <= q[i] && q[i] <= hi[i]
		}
		if in {
			want = append(want, q)
		}
	}
	sortPoints(want)
	if !slices.EqualFunc(got, want, slices.Equal) {
		tb.Fatalf("Range(%v, %v) = %v, want %v", lo, hi, got, want)
	}
}

// check verifies the invariants and Len in O(n).
func (h *harness[T]) check(tb testing.TB) {
	tb.Helper()
	checkInvariants(tb, h.tree)
	if h.tree.Len() != len(h.model) {
		tb.Fatalf("Len() = %d, want %d", h.tree.Len(), len(h.model))
	}
}

// checkAll verifies that All yields exactly the model's points. It sorts
// both, so it costs O(n log n).
func (h *harness[T]) checkAll(tb testing.TB) {
	tb.Helper()
	got := sortPoints(slices.Collect(h.tree.All()))
	want := sortPoints(slices.Clone(h.model))
	if !slices.EqualFunc(got, want, slices.Equal) {
		tb.Fatalf("All() = %v, want %v", got, want)
	}
}

// runDifferential builds a tree from random points, then applies random
// operations, comparing each with the brute-force model and checking the
// invariants after every step and the full contents every few steps.
func runDifferential[T Number](t *testing.T, k int, coord func(*rand.Rand) T) {
	rng := rand.New(rand.NewPCG(1, 2))
	point := func() []T {
		p := make([]T, k)
		for i := range p {
			p[i] = coord(rng)
		}
		return p
	}
	initial := make([][]T, 200)
	for i := range initial {
		initial[i] = point()
	}
	h := newHarness(k, initial)
	h.check(t)
	h.checkAll(t)
	for step := range 3000 {
		switch rng.IntN(8) {
		case 0, 1:
			h.insert(t, point())
		case 2:
			h.delete(t, point())
		case 3:
			if len(h.model) > 0 {
				h.delete(t, h.model[rng.IntN(len(h.model))])
			}
		case 4:
			p := point()
			h.contains(t, p)
			h.nearest(t, p)
		case 5:
			h.kNearest(t, point(), rng.IntN(12))
		case 6, 7:
			lo, hi := point(), point()
			if rng.IntN(4) > 0 { // mostly well-formed boxes, sometimes inverted
				for i := range lo {
					lo[i], hi[i] = min(lo[i], hi[i]), max(lo[i], hi[i])
				}
			}
			h.rangeQuery(t, lo, hi)
		}
		h.check(t)
		if step%10 == 0 {
			h.checkAll(t)
		}
	}
	h.checkAll(t)
	for len(h.model) > 0 {
		h.delete(t, h.model[rng.IntN(len(h.model))])
		h.check(t)
	}
	h.checkAll(t)
}

func TestDifferential(t *testing.T) {
	for _, k := range []int{1, 2, 3, 5} {
		t.Run(fmt.Sprintf("int/k=%d", k), func(t *testing.T) {
			// Few distinct values: many duplicates and equal coordinates.
			runDifferential(t, k, func(r *rand.Rand) int { return r.IntN(10) - 5 })
		})
		t.Run(fmt.Sprintf("float64/k=%d", k), func(t *testing.T) {
			runDifferential(t, k, func(r *rand.Rand) float64 { return r.Float64()*200 - 100 })
		})
	}
	t.Run("uint8/k=2", func(t *testing.T) {
		runDifferential(t, 2, func(r *rand.Rand) uint8 { return uint8(r.UintN(256)) })
	})
}

// mustPanic fails unless f panics with a message prefixed by the package name.
func mustPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if s, ok := recover().(string); !ok || !strings.HasPrefix(s, "kdtree: ") {
			t.Errorf("panic value %q, want a message starting with \"kdtree: \"", s)
		}
	}()
	f()
}

func TestPanics(t *testing.T) {
	tr := NewKDTree(2, []int{1, 2})
	var zero KDTree[int]
	tests := []struct {
		name string
		f    func()
	}{
		{"NewKDTree k=0", func() { NewKDTree[int](0) }},
		{"NewKDTree k<0", func() { NewKDTree[int](-1) }},
		{"NewKDTree short point", func() { NewKDTree(2, []int{1, 2}, []int{1}) }},
		{"NewKDTree long point", func() { NewKDTree(1, []int{1, 2}) }},
		{"NewKDTree NaN", func() { NewKDTree(2, []float64{0, math.NaN()}) }},
		{"Insert short", func() { tr.Insert([]int{1}) }},
		{"Insert nil", func() { tr.Insert(nil) }},
		{"Insert NaN", func() { NewKDTree[float32](1).Insert([]float32{float32(math.NaN())}) }},
		{"Contains long", func() { tr.Contains([]int{1, 2, 3}) }},
		{"Delete short", func() { tr.Delete([]int{1}) }},
		{"Nearest short", func() { tr.Nearest([]int{1}) }},
		{"KNearest short", func() { tr.KNearest([]int{1}, 1) }},
		{"KNearest negative", func() { tr.KNearest([]int{1, 2}, -1) }},
		{"Range lo short", func() { tr.Range([]int{1}, []int{1, 2}) }},
		{"Range hi short", func() { tr.Range([]int{1, 2}, []int{1}) }},
		{"zero value Insert", func() { zero.Insert(nil) }},
		{"zero value Nearest", func() { zero.Nearest([]int{1}) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { mustPanic(t, tt.f) })
	}
}

func TestZeroValue(t *testing.T) {
	var tr KDTree[int]
	if tr.Len() != 0 || tr.String() != "[]" {
		t.Fatalf("zero value: Len() = %d, String() = %q", tr.Len(), tr.String())
	}
	for p := range tr.All() {
		t.Fatalf("zero value yielded %v", p)
	}
	tr.Clear()
}

func TestEmpty(t *testing.T) {
	tr := NewKDTree[int](2)
	checkInvariants(t, tr)
	if tr.Len() != 0 || tr.String() != "[]" {
		t.Fatalf("Len() = %d, String() = %q", tr.Len(), tr.String())
	}
	if tr.Contains([]int{0, 0}) || tr.Delete([]int{0, 0}) {
		t.Fatal("empty tree contains or deleted a point")
	}
	if q, ok := tr.Nearest([]int{0, 0}); ok || q != nil {
		t.Fatalf("Nearest = %v, %v, want nil, false", q, ok)
	}
	if got := tr.KNearest([]int{0, 0}, 3); len(got) != 0 {
		t.Fatalf("KNearest = %v, want none", got)
	}
	if got := slices.Collect(tr.Range([]int{-9, -9}, []int{9, 9})); len(got) != 0 {
		t.Fatalf("Range = %v, want none", got)
	}
}

// wiki is the 2-d tree example from Wikipedia's k-d tree article.
func wiki() *KDTree[int] {
	return NewKDTree(2, []int{2, 3}, []int{5, 4}, []int{9, 6}, []int{4, 7}, []int{8, 1}, []int{7, 2})
}

func TestNewKDTreeShape(t *testing.T) {
	tr := wiki()
	checkInvariants(t, tr)
	if got, want := tr.String(), "[[7 2] [5 4] [2 3] [4 7] [9 6] [8 1]]"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestNewKDTreeBalanced(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{0, 1, 2, 3, 7, 8, 100, 1000, 4096} {
		for _, k := range []int{1, 2, 3} {
			// Each axis is a permutation of 0..n-1, so coordinates are
			// distinct on every axis and each split is exactly at n/2.
			pts := make([][]int, n)
			for i := range pts {
				pts[i] = make([]int, k)
			}
			for a := range k {
				for i, v := range rng.Perm(n) {
					pts[i][a] = v
				}
			}
			tr := NewKDTree(k, pts...)
			checkInvariants(t, tr)
			if want := bits.Len(uint(n)); height(tr.root) != want {
				t.Errorf("n=%d k=%d: height %d, want %d", n, k, height(tr.root), want)
			}
		}
	}
}

func TestNewKDTreeDeterministic(t *testing.T) {
	// The shape depends only on the points, not on their order or on the
	// random pivots, even with many equal coordinates.
	rng := rand.New(rand.NewPCG(1, 2))
	pts := make([][]int, 300)
	for i := range pts {
		pts[i] = []int{rng.IntN(5), rng.IntN(5), rng.IntN(5)}
	}
	want := NewKDTree(3, pts...).String()
	for range 20 {
		rng.Shuffle(len(pts), func(i, j int) { pts[i], pts[j] = pts[j], pts[i] })
		tr := NewKDTree(3, pts...)
		checkInvariants(t, tr)
		if got := tr.String(); got != want {
			t.Fatalf("String() differs after shuffling the input:\n got %s\nwant %s", got, want)
		}
	}
}

func TestCopies(t *testing.T) {
	in := []int{1, 2}
	tr := NewKDTree(2, in)
	in[0] = 99
	p := []int{3, 4}
	tr.Insert(p)
	p[0] = 99
	if !tr.Contains([]int{1, 2}) || !tr.Contains([]int{3, 4}) {
		t.Fatalf("changing an input slice changed the tree: %v", tr)
	}
	q, _ := tr.Nearest([]int{1, 2})
	q[0] = 99
	tr.KNearest([]int{3, 4}, 1)[0][0] = 99
	for p := range tr.All() {
		p[0] = 99
	}
	for p := range tr.Range([]int{0, 0}, []int{9, 9}) {
		p[0] = 99
	}
	if got, want := tr.String(), "[[1 2] [3 4]]"; got != want {
		t.Fatalf("changing an output slice changed the tree: got %s, want %s", got, want)
	}
	lo, hi := []int{0, 0}, []int{2, 2}
	seq := tr.Range(lo, hi)
	hi[0], hi[1] = 9, 9
	if got := slices.Collect(seq); len(got) != 1 {
		t.Fatalf("changing the bounds after Range changed its result: %v", got)
	}
}

func TestDuplicates(t *testing.T) {
	tr := NewKDTree(2, []int{1, 1}, []int{1, 1})
	tr.Insert([]int{1, 1})
	tr.Insert([]int{1, 2})
	if tr.Len() != 4 {
		t.Fatalf("Len() = %d, want 4", tr.Len())
	}
	if got := tr.KNearest([]int{1, 1}, 3); !slices.EqualFunc(got, [][]int{{1, 1}, {1, 1}, {1, 1}}, slices.Equal) {
		t.Fatalf("KNearest = %v, want three copies of [1 1]", got)
	}
	for want := 3; want > 0; want-- {
		if !tr.Delete([]int{1, 1}) {
			t.Fatalf("Delete with %d copies left returned false", want)
		}
		checkInvariants(t, tr)
		if got := tr.Contains([]int{1, 1}); got != (want > 1) {
			t.Fatalf("Contains after deleting a copy = %v with %d copies left", got, want-1)
		}
	}
	if tr.Delete([]int{1, 1}) || tr.Len() != 1 {
		t.Fatalf("Delete of a gone point succeeded or Len() = %d, want 1", tr.Len())
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name     string
		inserts  [][]int
		del      []int
		found    bool
		wantRoot []int // root point after the deletion
		want     string
	}{
		{
			name:     "leaf",
			inserts:  [][]int{{5, 5}, {3, 3}},
			del:      []int{3, 3},
			found:    true,
			wantRoot: []int{5, 5},
			want:     "[[5 5]]",
		},
		{
			name:     "only point",
			inserts:  [][]int{{5, 5}},
			del:      []int{5, 5},
			found:    true,
			wantRoot: nil,
			want:     "[]",
		},
		{
			name:     "root with right subtree takes its x minimum",
			inserts:  [][]int{{5, 5}, {7, 1}, {8, 9}, {6, 0}, {9, 2}},
			del:      []int{5, 5},
			found:    true,
			wantRoot: []int{6, 0},
			want:     "[[6 0] [7 1] [8 9] [9 2]]",
		},
		{
			name:     "root with only a left subtree moves it right",
			inserts:  [][]int{{5, 5}, {3, 7}, {1, 2}, {4, 9}, {2, 8}},
			del:      []int{5, 5},
			found:    true,
			wantRoot: []int{1, 2},
			want:     "[[1 2] [3 7] [4 9] [2 8]]",
		},
		{
			name:     "equal coordinates on the axis go right",
			inserts:  [][]int{{5, 5}, {5, 1}, {5, 9}, {5, 0}},
			del:      []int{5, 5},
			found:    true,
			wantRoot: []int{5, 1},
			want:     "[[5 1] [5 9] [5 0]]",
		},
		{
			name:     "inner node on the y axis",
			inserts:  [][]int{{5, 5}, {8, 5}, {9, 3}, {7, 8}, {6, 6}},
			del:      []int{8, 5},
			found:    true,
			wantRoot: []int{5, 5},
			want:     "[[5 5] [6 6] [9 3] [7 8]]",
		},
		{
			name:     "missing point",
			inserts:  [][]int{{5, 5}, {3, 3}},
			del:      []int{3, 4},
			wantRoot: []int{5, 5},
			want:     "[[5 5] [3 3]]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewKDTree[int](2)
			for _, p := range tt.inserts {
				tr.Insert(p)
			}
			found := tr.Delete(tt.del)
			checkInvariants(t, tr)
			if found != tt.found {
				t.Errorf("Delete(%v) = %v, want %v", tt.del, found, tt.found)
			}
			var root []int
			if tr.root != nil {
				root = tr.root.point
			}
			if !slices.Equal(root, tt.wantRoot) {
				t.Errorf("root = %v, want %v", root, tt.wantRoot)
			}
			if got := tr.String(); got != tt.want {
				t.Errorf("String() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestNearest(t *testing.T) {
	tr := wiki()
	tests := []struct{ query, want []int }{
		{[]int{9, 2}, []int{8, 1}},
		{[]int{3, 4}, []int{2, 3}},
		{[]int{4, 8}, []int{4, 7}},
		{[]int{7, 2}, []int{7, 2}},
		{[]int{100, 100}, []int{9, 6}},
		{[]int{-100, -100}, []int{2, 3}},
	}
	for _, tt := range tests {
		if got, ok := tr.Nearest(tt.query); !ok || !slices.Equal(got, tt.want) {
			t.Errorf("Nearest(%v) = %v, %v, want %v, true", tt.query, got, ok, tt.want)
		}
	}
}

func TestNearestUnsigned(t *testing.T) {
	// 0 - 250 wraps to 6 in uint8 arithmetic, which would pick 250.
	tr := NewKDTree(1, []uint8{250}, []uint8{5})
	if got, _ := tr.Nearest([]uint8{0}); !slices.Equal(got, []uint8{5}) {
		t.Fatalf("Nearest([0]) = %v, want [5]", got)
	}
	big := NewKDTree(1, []int64{math.MinInt64}, []int64{math.MaxInt64})
	if got, _ := big.Nearest([]int64{math.MaxInt64 - 1}); !slices.Equal(got, []int64{math.MaxInt64}) {
		t.Fatalf("Nearest near MaxInt64 = %v", got)
	}
}

func TestNearestInfinity(t *testing.T) {
	// Regression: Inf - Inf is NaN, so a stored infinite point was never at
	// distance 0 from an equal query and Nearest returned [0] here.
	inf := math.Inf(1)
	tr := NewKDTree(1, []float64{0}, []float64{inf}, []float64{-1})
	if got, ok := tr.Nearest([]float64{inf}); !ok || !slices.Equal(got, []float64{inf}) {
		t.Fatalf("Nearest([+Inf]) = %v, %v, want [+Inf], true", got, ok)
	}
	if got := tr.KNearest([]float64{inf}, 1); !slices.EqualFunc(got, [][]float64{{inf}}, slices.Equal) {
		t.Fatalf("KNearest([+Inf], 1) = %v, want [[+Inf]]", got)
	}
	tr = NewKDTree(2, []float64{inf, 5}, []float64{-inf, 0}, []float64{inf, 1}, []float64{0, 0})
	if got := tr.KNearest([]float64{inf, 0}, 2); !slices.EqualFunc(got, [][]float64{{inf, 1}, {inf, 5}}, slices.Equal) {
		t.Fatalf("KNearest([+Inf 0], 2) = %v, want [[+Inf 1] [+Inf 5]]", got)
	}
}

func TestKNearest(t *testing.T) {
	tr := wiki()
	tests := []struct {
		query []int
		n     int
		want  [][]int
	}{
		{[]int{9, 2}, 0, nil},
		{[]int{9, 2}, 1, [][]int{{8, 1}}},
		{[]int{9, 2}, 3, [][]int{{8, 1}, {7, 2}, {9, 6}}},
		{[]int{4, 6}, 3, [][]int{{4, 7}, {5, 4}, {2, 3}}},
		{[]int{0, 1}, 6, [][]int{{2, 3}, {5, 4}, {7, 2}, {4, 7}, {8, 1}, {9, 6}}},
		{[]int{0, 1}, 100, [][]int{{2, 3}, {5, 4}, {7, 2}, {4, 7}, {8, 1}, {9, 6}}},
	}
	for _, tt := range tests {
		if got := tr.KNearest(tt.query, tt.n); !slices.EqualFunc(got, tt.want, slices.Equal) {
			t.Errorf("KNearest(%v, %d) = %v, want %v", tt.query, tt.n, got, tt.want)
		}
	}
}

func TestRange(t *testing.T) {
	tr := wiki()
	tests := []struct {
		name   string
		lo, hi []int
		want   [][]int
	}{
		{"inclusive bounds", []int{2, 1}, []int{8, 4}, [][]int{{2, 3}, {5, 4}, {7, 2}, {8, 1}}},
		{"single point", []int{5, 4}, []int{5, 4}, [][]int{{5, 4}}},
		{"everything", []int{0, 0}, []int{9, 9}, [][]int{{2, 3}, {4, 7}, {5, 4}, {7, 2}, {8, 1}, {9, 6}}},
		{"empty area", []int{0, 8}, []int{9, 9}, nil},
		{"inverted box", []int{8, 4}, []int{2, 1}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sortPoints(slices.Collect(tr.Range(tt.lo, tt.hi)))
			if !slices.EqualFunc(got, tt.want, slices.Equal) {
				t.Errorf("Range(%v, %v) = %v, want %v", tt.lo, tt.hi, got, tt.want)
			}
		})
	}
}

func TestIteratorsStopEarly(t *testing.T) {
	tr := wiki()
	for name, seq := range map[string]func(func([]int) bool){
		"All":   tr.All(),
		"Range": tr.Range([]int{0, 0}, []int{9, 9}),
	} {
		for stop := range 6 {
			n := 0
			for range seq {
				if n == stop {
					break
				}
				n++
			}
			if n != stop {
				t.Errorf("%s: stopped after %d points, want %d", name, n, stop)
			}
		}
	}
}

func TestClearReuse(t *testing.T) {
	tr := wiki()
	tr.Clear()
	checkInvariants(t, tr)
	if tr.Len() != 0 || tr.String() != "[]" || tr.Contains([]int{7, 2}) {
		t.Fatalf("after Clear: Len() = %d, String() = %q", tr.Len(), tr.String())
	}
	tr.Insert([]int{1, 2})
	if tr.Len() != 1 || tr.String() != "[[1 2]]" {
		t.Fatalf("reuse after Clear: Len() = %d, String() = %q", tr.Len(), tr.String())
	}
	mustPanic(t, func() { tr.Insert([]int{1}) }) // the dimension survives Clear
}
