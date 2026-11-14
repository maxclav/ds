package rtree

import (
	"cmp"
	"fmt"
	"iter"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkInvariants verifies the R-tree properties: every inner entry's rect is
// the tight bounding box of its child, every node except the root holds
// between min and max entries, an inner root has at least two children, all
// leaves sit at the same depth and Len matches the number of leaf entries.
func checkInvariants[T Number, V comparable](tb testing.TB, t *RTree[T, V]) {
	tb.Helper()
	if t.root == nil {
		if t.size != 0 || t.height != 0 {
			tb.Fatalf("nil root with size %d, height %d", t.size, t.height)
		}
		return
	}
	count := 0
	var walk func(n *node[T, V], level int, isRoot bool)
	walk = func(n *node[T, V], level int, isRoot bool) {
		switch k := len(n.entries); {
		case k > t.maxEntries:
			tb.Fatalf("node at level %d has %d entries, max %d", level, k, t.maxEntries)
		case !isRoot && k < t.minEntries:
			tb.Fatalf("node at level %d has %d entries, min %d", level, k, t.minEntries)
		case isRoot && level > 0 && k < 2:
			tb.Fatalf("inner root has %d children", k)
		}
		for _, e := range n.entries {
			if !e.rect.valid() {
				tb.Fatalf("invalid rect %v", e.rect)
			}
			if level == 0 {
				if e.child != nil {
					tb.Fatal("leaf entry has a child: leaves are not all at the same depth")
				}
				count++
				continue
			}
			if e.child == nil {
				tb.Fatalf("entry at level %d has no child: leaves are not all at the same depth", level)
			}
			walk(e.child, level-1, false)
			if got := e.child.bounds(); got != e.rect {
				tb.Fatalf("entry rect %v is not the tight bounding box %v of its child", e.rect, got)
			}
		}
	}
	walk(t.root, t.height, true)
	if count != t.Len() {
		tb.Fatalf("Len() = %d, but leaves hold %d entries", t.Len(), count)
	}
}

// item is one entry of the brute-force reference model.
type item struct {
	r Rect[int]
	v int
}

func compareItems(a, b item) int {
	return cmp.Or(
		cmp.Compare(a.r.MinX, b.r.MinX), cmp.Compare(a.r.MinY, b.r.MinY),
		cmp.Compare(a.r.MaxX, b.r.MaxX), cmp.Compare(a.r.MaxY, b.r.MaxY),
		cmp.Compare(a.v, b.v),
	)
}

// sortedItems collects seq and sorts it so tree order does not matter.
func sortedItems(seq iter.Seq2[Rect[int], int]) []item {
	var items []item
	for r, v := range seq {
		items = append(items, item{r, v})
	}
	slices.SortFunc(items, compareItems)
	return items
}

// harness drives an RTree and a brute-force slice side by side and fails on
// the first disagreement.
type harness struct {
	tree  *RTree[int, int]
	model []item
}

func (h *harness) insert(tb testing.TB, r Rect[int], v int) {
	tb.Helper()
	h.tree.Insert(r, v)
	h.model = append(h.model, item{r, v})
}

func (h *harness) delete(tb testing.TB, r Rect[int], v int) {
	tb.Helper()
	i := slices.Index(h.model, item{r, v})
	if i >= 0 {
		h.model = slices.Delete(h.model, i, i+1)
	}
	if got, want := h.tree.Delete(r, v), i >= 0; got != want {
		tb.Fatalf("Delete(%v, %d) = %t, want %t", r, v, got, want)
	}
}

func (h *harness) search(tb testing.TB, q Rect[int]) {
	tb.Helper()
	var want []item
	for _, it := range h.model {
		if it.r.Intersects(q) {
			want = append(want, it)
		}
	}
	slices.SortFunc(want, compareItems)
	if got := sortedItems(h.tree.Search(q)); !slices.Equal(got, want) {
		tb.Fatalf("Search(%v) = %v, want %v", q, got, want)
	}
}

func (h *harness) check(tb testing.TB) {
	tb.Helper()
	checkInvariants(tb, h.tree)
	want := slices.SortedFunc(slices.Values(h.model), compareItems)
	if got := sortedItems(h.tree.All()); !slices.Equal(got, want) {
		tb.Fatalf("All() = %v, want %v", got, want)
	}
}

// randomRect returns a rect inside [0, span+size) on both axes, at most size wide.
func randomRect(rng *rand.Rand, span, size int) Rect[int] {
	x, y := rng.IntN(span), rng.IntN(span)
	return Rect[int]{x, y, x + rng.IntN(size), y + rng.IntN(size)}
}

func TestRTreeRandom(t *testing.T) {
	for _, s := range [][2]int{{2, 4}, {2, 5}, {3, 6}, {3, 8}, {4, 16}} {
		t.Run(fmt.Sprintf("min%d_max%d", s[0], s[1]), func(t *testing.T) {
			rng := rand.New(rand.NewPCG(1, 2))
			h := harness{tree: NewRTreeSize[int, int](s[0], s[1])}
			for range 1500 {
				switch op := rng.IntN(10); {
				case op < 5:
					h.insert(t, randomRect(rng, 64, 8), rng.IntN(4))
				case op < 7 && len(h.model) > 0:
					it := h.model[rng.IntN(len(h.model))]
					h.delete(t, it.r, it.v)
				case op < 8:
					h.delete(t, randomRect(rng, 64, 8), rng.IntN(4))
				default:
					h.search(t, randomRect(rng, 64, 32))
				}
				h.check(t)
			}
			for len(h.model) > 0 {
				it := h.model[rng.IntN(len(h.model))]
				h.delete(t, it.r, it.v)
				h.check(t)
			}
			if h.tree.height != 0 {
				t.Errorf("height = %d after deleting everything, want 0", h.tree.height)
			}
		})
	}
}

func TestRect(t *testing.T) {
	a := Rect[int]{0, 0, 4, 4}
	tests := []struct {
		name                 string
		o                    Rect[int]
		intersects, contains bool
	}{
		{"same", a, true, true},
		{"inside", Rect[int]{1, 1, 2, 2}, true, true},
		{"point on corner", Rect[int]{4, 4, 4, 4}, true, true},
		{"overlap", Rect[int]{3, 3, 6, 6}, true, false},
		{"touching edge", Rect[int]{4, 0, 8, 4}, true, false},
		{"covers", Rect[int]{-1, -1, 5, 5}, true, false},
		{"right of", Rect[int]{5, 0, 6, 4}, false, false},
		{"above", Rect[int]{0, 5, 4, 6}, false, false},
		{"diagonal", Rect[int]{5, 5, 6, 6}, false, false},
	}
	for _, tt := range tests {
		if got := a.Intersects(tt.o); got != tt.intersects {
			t.Errorf("%s: Intersects = %t, want %t", tt.name, got, tt.intersects)
		}
		if got := tt.o.Intersects(a); got != tt.intersects {
			t.Errorf("%s: Intersects is not symmetric", tt.name)
		}
		if got := a.Contains(tt.o); got != tt.contains {
			t.Errorf("%s: Contains = %t, want %t", tt.name, got, tt.contains)
		}
	}
}

func TestArea(t *testing.T) {
	tests := []struct {
		name      string
		got, want float64
	}{
		{"int", Rect[int]{1, 2, 4, 6}.Area(), 12},
		{"point", Rect[int]{3, 3, 3, 3}.Area(), 0},
		{"int8 full range", Rect[int8]{-128, -128, 127, 127}.Area(), 255 * 255},
		{"uint8 full range", Rect[uint8]{0, 0, 255, 255}.Area(), 255 * 255},
		{"int64 extremes", Rect[int64]{math.MinInt64, 0, math.MaxInt64, 1}.Area(), math.Exp2(64)},
		{"float64", Rect[float64]{0.5, 0, 1, 0.5}.Area(), 0.25},
		{"point at infinity", Rect[float64]{math.Inf(1), math.Inf(1), math.Inf(1), math.Inf(1)}.Area(), 0},
		{"infinite segment", Rect[float64]{math.Inf(-1), 0, math.Inf(1), 0}.Area(), 0},
		{"infinite plane", Rect[float64]{math.Inf(-1), math.Inf(-1), math.Inf(1), math.Inf(1)}.Area(), math.Inf(1)},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: Area = %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

func mustPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", name)
		}
	}()
	f()
}

func TestNewRTreeSize(t *testing.T) {
	for _, s := range [][2]int{{0, 4}, {-1, 8}, {3, 5}, {5, 8}, {1, 1}, {1, 0}, {1, 2}, {1, 8}, {2, 3}} {
		mustPanic(t, fmt.Sprintf("NewRTreeSize(%d, %d)", s[0], s[1]), func() { NewRTreeSize[int, int](s[0], s[1]) })
	}
	for _, s := range [][2]int{{2, 4}, {2, 5}, {3, 7}, {50, 100}} {
		tr := NewRTreeSize[int, int](s[0], s[1])
		for i := range 200 {
			tr.Insert(Rect[int]{i % 17, i % 13, i%17 + 1, i%13 + 2}, i)
		}
		checkInvariants(t, tr)
	}
}

func TestInvalidRect(t *testing.T) {
	ints := []Rect[int]{{1, 0, 0, 0}, {0, 1, 0, 0}, {5, 5, 4, 4}}
	for _, r := range ints {
		mustPanic(t, fmt.Sprintf("Insert(%v)", r), func() { NewRTree[int, int]().Insert(r, 0) })
		mustPanic(t, fmt.Sprintf("Search(%v)", r), func() { NewRTree[int, int]().Search(r) })
		if NewRTree[int, int]().Delete(r, 0) {
			t.Errorf("Delete(%v) = true on an empty tree", r)
		}
	}
	nan := math.NaN()
	for _, r := range []Rect[float64]{{nan, 0, 1, 1}, {0, 0, 1, nan}} {
		mustPanic(t, fmt.Sprintf("Insert(%v)", r), func() { NewRTree[float64, int]().Insert(r, 0) })
	}
}

func TestZeroValue(t *testing.T) {
	var tr RTree[int, string]
	if tr.Len() != 0 || tr.String() != "map[]" || tr.Delete(Rect[int]{}, "") {
		t.Fatal("zero value is not an empty tree")
	}
	for range tr.Search(Rect[int]{0, 0, 9, 9}) {
		t.Fatal("Search on the zero value yielded an entry")
	}
	for i := range 100 {
		tr.Insert(Rect[int]{i, i, i + 1, i + 1}, fmt.Sprint(i))
	}
	checkInvariants(t, &tr)
	if tr.minEntries != defaultMinEntries || tr.maxEntries != defaultMaxEntries || tr.Len() != 100 {
		t.Fatalf("zero value got bounds %d..%d and Len %d", tr.minEntries, tr.maxEntries, tr.Len())
	}
}

func TestDelete(t *testing.T) {
	r := Rect[int]{1, 1, 2, 2}
	tests := []struct {
		name   string
		insert []item
		del    item
		want   bool
		left   int
	}{
		{"empty", nil, item{r, 1}, false, 0},
		{"present", []item{{r, 1}}, item{r, 1}, true, 0},
		{"wrong value", []item{{r, 1}}, item{r, 2}, false, 1},
		{"wrong rect", []item{{r, 1}}, item{Rect[int]{1, 1, 2, 3}, 1}, false, 1},
		{"one of two duplicates", []item{{r, 1}, {r, 1}}, item{r, 1}, true, 1},
		{"same rect, other value kept", []item{{r, 1}, {r, 2}}, item{r, 2}, true, 1},
	}
	for _, tt := range tests {
		tr := NewRTree[int, int]()
		for _, it := range tt.insert {
			tr.Insert(it.r, it.v)
		}
		if got := tr.Delete(tt.del.r, tt.del.v); got != tt.want || tr.Len() != tt.left {
			t.Errorf("%s: Delete = %t with Len %d, want %t with Len %d", tt.name, got, tr.Len(), tt.want, tt.left)
		}
		checkInvariants(t, tr)
	}
}

func TestGrowAndShrink(t *testing.T) {
	tr := NewRTree[int, int]()
	for i := range 1000 {
		tr.Insert(Rect[int]{i % 40, i / 40, i%40 + 1, i/40 + 1}, i)
	}
	checkInvariants(t, tr)
	if tr.height < 2 {
		t.Fatalf("height = %d after 1000 inserts, want at least 2", tr.height)
	}
	for i := range 1000 {
		if !tr.Delete(Rect[int]{i % 40, i / 40, i%40 + 1, i/40 + 1}, i) {
			t.Fatalf("Delete(%d) = false", i)
		}
		checkInvariants(t, tr)
	}
	if tr.Len() != 0 || tr.height != 0 {
		t.Fatalf("Len %d, height %d after deleting everything", tr.Len(), tr.height)
	}
}

// TestDuplicatesStayBalanced is a regression test: NewRTreeSize used to
// accept a minimum of 1, and with (1, 2) every split left a single-child
// node, so 2000 equal rects built a tree of height 1998. With m >= 2 entries
// per node the height is at most log_m(n/2).
func TestDuplicatesStayBalanced(t *testing.T) {
	const n = 2000
	for _, s := range [][2]int{{2, 4}, {2, 5}, {3, 8}} {
		for _, name := range []string{"equal", "sorted"} {
			tr := NewRTreeSize[int, int](s[0], s[1])
			for i := range n {
				r := Rect[int]{5, 5, 5, 5}
				if name == "sorted" {
					r = Rect[int]{i, i, i, i}
				}
				tr.Insert(r, i)
			}
			checkInvariants(t, tr)
			limit := int(math.Log(n/2) / math.Log(float64(s[0])))
			if tr.height > limit {
				t.Errorf("%v %s: height %d after %d inserts, want at most %d", s, name, tr.height, n, limit)
			}
			for i := range n {
				r := Rect[int]{5, 5, 5, 5}
				if name == "sorted" {
					r = Rect[int]{i, i, i, i}
				}
				if !tr.Delete(r, i) {
					t.Fatalf("%v %s: Delete(%v, %d) = false", s, name, r, i)
				}
			}
			checkInvariants(t, tr)
			if tr.Len() != 0 || tr.height != 0 {
				t.Errorf("%v %s: Len %d, height %d after deleting everything", s, name, tr.Len(), tr.height)
			}
		}
	}
}

func TestEarlyBreak(t *testing.T) {
	tr := NewRTree[int, int]()
	for i := range 100 {
		tr.Insert(Rect[int]{i, 0, i, 0}, i)
	}
	seqs := map[string]iter.Seq2[Rect[int], int]{
		"All":    tr.All(),
		"Search": tr.Search(Rect[int]{0, 0, 99, 0}),
	}
	for name, seq := range seqs {
		for _, stop := range []int{1, 3, 50} {
			n := 0
			for range seq {
				n++
				if n == stop {
					break
				}
			}
			if n != stop {
				t.Errorf("%s stopped after %d entries, want %d", name, n, stop)
			}
		}
	}
}

func TestClear(t *testing.T) {
	tr := NewRTreeSize[int, int](2, 4)
	for i := range 50 {
		tr.Insert(Rect[int]{i, i, i, i}, i)
	}
	tr.Clear()
	if tr.Len() != 0 || tr.root != nil || tr.String() != "map[]" {
		t.Fatalf("after Clear: Len %d, %s", tr.Len(), tr)
	}
	checkInvariants(t, tr)
	tr.Insert(Rect[int]{1, 1, 2, 2}, 7)
	if tr.maxEntries != 4 || tr.String() != "map[{1 1 2 2}:7]" {
		t.Fatalf("reuse after Clear: max %d, %s", tr.maxEntries, tr)
	}
}

func TestString(t *testing.T) {
	tr := NewRTree[int, string]()
	tr.Insert(Rect[int]{0, 0, 1, 1}, "a")
	tr.Insert(Rect[int]{2, 2, 3, 3}, "b")
	if got, want := tr.String(), "map[{0 0 1 1}:a {2 2 3 3}:b]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

// extremeRun inserts rects, checks every Search window against a brute-force
// scan, then deletes everything, checking the invariants after each step.
func extremeRun[T Number](t *testing.T, rects, windows []Rect[T]) {
	t.Helper()
	tr := NewRTreeSize[T, int](2, 4)
	for i, r := range rects {
		tr.Insert(r, i)
		checkInvariants(t, tr)
	}
	for _, w := range windows {
		var got, want []int
		for _, v := range tr.Search(w) {
			got = append(got, v)
		}
		for i, r := range rects {
			if r.Intersects(w) {
				want = append(want, i)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("Search(%v) = %v, want %v", w, got, want)
		}
	}
	for i, r := range rects {
		if !tr.Delete(r, i) {
			t.Fatalf("Delete(%v, %d) = false", r, i)
		}
		checkInvariants(t, tr)
	}
}

func TestExtremeCoordinates(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	t.Run("int8", func(t *testing.T) {
		var rects []Rect[int8]
		for range 300 {
			a, b, c, d := int8(rng.Uint32()), int8(rng.Uint32()), int8(rng.Uint32()), int8(rng.Uint32())
			rects = append(rects, Rect[int8]{min(a, b), min(c, d), max(a, b), max(c, d)})
		}
		extremeRun(t, rects, []Rect[int8]{{-128, -128, 127, 127}, {-128, -128, -128, -128}, {0, 0, 10, 10}})
	})
	t.Run("float64 infinities", func(t *testing.T) {
		inf := math.Inf(1)
		var rects []Rect[float64]
		for range 300 {
			x := rng.Float64()
			rects = append(rects, [...]Rect[float64]{
				{inf, inf, inf, inf}, {-inf, -inf, inf, inf}, {-inf, 0, -inf, 0}, {x, x, x + 1, x},
			}[rng.IntN(4)])
		}
		extremeRun(t, rects, []Rect[float64]{{-inf, -inf, inf, inf}, {0, 0, 1, 1}, {inf, inf, inf, inf}})
	})
}

func TestFloatPoints(t *testing.T) {
	tr := NewRTree[float64, string]()
	pts := map[string][2]float64{"a": {0.5, 0.5}, "b": {1.5, 0.25}, "c": {-2, 3}, "d": {1, 1}}
	for name, p := range pts {
		tr.Insert(Rect[float64]{p[0], p[1], p[0], p[1]}, name)
	}
	var got []string
	for _, name := range tr.Search(Rect[float64]{0, 0, 1, 1}) {
		got = append(got, name)
	}
	slices.Sort(got)
	if want := []string{"a", "d"}; !slices.Equal(got, want) {
		t.Errorf("Search = %v, want %v", got, want)
	}
}
