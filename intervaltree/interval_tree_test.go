package intervaltree

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"
)

// model is the brute-force reference: a slice of intervals kept sorted by
// start, then end. Queries scan the whole slice.
type model struct{ ivs []Interval[int, int] }

func (m *model) find(start, end int) (int, bool) {
	return slices.BinarySearchFunc(m.ivs, Interval[int, int]{Start: start, End: end},
		func(a, b Interval[int, int]) int {
			return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(a.End, b.End))
		})
}

func (m *model) insert(start, end, value int) {
	if i, ok := m.find(start, end); ok {
		m.ivs[i].Value = value
	} else {
		m.ivs = slices.Insert(m.ivs, i, Interval[int, int]{Start: start, End: end, Value: value})
	}
}

func (m *model) delete(start, end int) bool {
	i, ok := m.find(start, end)
	if ok {
		m.ivs = slices.Delete(m.ivs, i, i+1)
	}
	return ok
}

func (m *model) get(start, end int) (int, bool) {
	if i, ok := m.find(start, end); ok {
		return m.ivs[i].Value, true
	}
	return 0, false
}

// overlapping keeps the intervals whose intersection with [start, end) is
// not empty, which also rejects empty and inverted queries.
func (m *model) overlapping(start, end int) []Interval[int, int] {
	var out []Interval[int, int]
	for _, iv := range m.ivs {
		if max(iv.Start, start) < min(iv.End, end) {
			out = append(out, iv)
		}
	}
	return out
}

func (m *model) stab(point int) []Interval[int, int] {
	var out []Interval[int, int]
	for _, iv := range m.ivs {
		if iv.Start <= point && point < iv.End {
			out = append(out, iv)
		}
	}
	return out
}

// exercise decodes one operation from op, a and b (any non-negative ints),
// applies it to both tr and m, and fails on any difference. op%8 picks the
// operation and a nonzero op/8 makes Overlapping and Stab break early after
// that many results. The random test and the fuzz test share it.
func exercise(t testing.TB, tr *IntervalTree[int, int], m *model, op, a, b, value int) {
	t.Helper()
	start := a % 48
	switch op % 8 {
	case 0, 1, 2:
		end := start + 1 + b%12
		tr.Insert(start, end, value)
		m.insert(start, end, value)
	case 3:
		end := start + b%13 // b%13 == 0 asks for an empty interval, never stored
		if got, want := tr.Delete(start, end), m.delete(start, end); got != want {
			t.Fatalf("Delete(%d, %d) = %v, want %v", start, end, got, want)
		}
	case 4:
		end := start + b%13
		gotV, gotOK := tr.Get(start, end)
		wantV, wantOK := m.get(start, end)
		if gotV != wantV || gotOK != wantOK {
			t.Fatalf("Get(%d, %d) = (%d, %v), want (%d, %v)", start, end, gotV, gotOK, wantV, wantOK)
		}
	case 5:
		qs := a%56 - 4
		qe := qs + b%20 - 2 // sometimes empty or inverted
		if got, want := collectUpTo(tr.Overlapping(qs, qe), m.overlapping(qs, qe), op/8); !slices.Equal(got, want) {
			t.Fatalf("Overlapping(%d, %d) (limit %d) = %v, want %v", qs, qe, op/8, got, want)
		}
	case 6:
		p := a%56 - 4
		if got, want := collectUpTo(tr.Stab(p), m.stab(p), op/8); !slices.Equal(got, want) {
			t.Fatalf("Stab(%d) (limit %d) = %v, want %v", p, op/8, got, want)
		}
	case 7:
		if a == 0 && b%4 == 0 {
			tr.Clear()
			m.ivs = nil
			break
		}
		limit := b % 8
		got := collectN(tr.All(), limit)
		if want := m.ivs[:min(limit, len(m.ivs))]; !slices.Equal(got, want) {
			t.Fatalf("first %d of All() = %v, want %v", limit, got, want)
		}
	}
	if tr.Len() != len(m.ivs) {
		t.Fatalf("Len() = %d, want %d", tr.Len(), len(m.ivs))
	}
	checkInvariants(t, tr)
}

// collectN collects at most n values of seq, breaking out of it early.
func collectN[T any](seq func(func(T) bool), n int) []T {
	var out []T
	if n == 0 {
		return out
	}
	for v := range seq {
		out = append(out, v)
		if len(out) == n {
			break
		}
	}
	return out
}

// collectUpTo collects seq, breaking out of it after limit values when limit
// is positive, and returns what it got with the matching prefix of want.
func collectUpTo[T any](seq func(func(T) bool), want []T, limit int) (got, wantPrefix []T) {
	if limit <= 0 {
		return slices.Collect(seq), want
	}
	return collectN(seq, limit), want[:min(limit, len(want))]
}

// checkInvariants verifies that the nodes are in strictly increasing (start,
// end) order, that every interval is non-empty, that every node is AVL
// balanced with a correct height and max end, and that the size matches.
func checkInvariants[K, V any](t testing.TB, tr *IntervalTree[K, V]) {
	t.Helper()
	if n := checkNode(t, tr, tr.root); n != tr.size {
		t.Fatalf("tree holds %d nodes, size says %d", n, tr.size)
	}
	ivs := slices.Collect(tr.All())
	for i := 1; i < len(ivs); i++ {
		a, b := ivs[i-1], ivs[i]
		if cmp.Or(tr.compare(a.Start, b.Start), tr.compare(a.End, b.End)) >= 0 {
			t.Fatalf("BST order broken: %v before %v", a, b)
		}
	}
}

// checkNode checks the subtree rooted at n and returns its node count. It
// skips t.Helper, which costs a stack walk per node.
func checkNode[K, V any](t testing.TB, tr *IntervalTree[K, V], n *node[K, V]) int {
	if n == nil {
		return 0
	}
	if tr.compare(n.Start, n.End) >= 0 {
		t.Fatalf("empty interval %v stored", n.Interval)
	}
	if b := n.left.h() - n.right.h(); b < -1 || b > 1 {
		t.Fatalf("node %v has balance factor %d", n.Interval, b)
	}
	if want := 1 + max(n.left.h(), n.right.h()); n.height != want {
		t.Fatalf("node %v has height %d, want %d", n.Interval, n.height, want)
	}
	want := n.End
	for _, c := range []*node[K, V]{n.left, n.right} {
		if c != nil && tr.compare(c.maxEnd, want) > 0 {
			want = c.maxEnd
		}
	}
	if tr.compare(n.maxEnd, want) != 0 {
		t.Fatalf("node %v has max end %v, want %v", n.Interval, n.maxEnd, want)
	}
	return 1 + checkNode(t, tr, n.left) + checkNode(t, tr, n.right)
}

func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := recover(); got != want {
			t.Errorf("panic = %v, want %q", got, want)
		}
	}()
	f()
}

type iv = Interval[int, string]

// sampleTree holds [1,3) [2,6) [5,8) [8,10) [12,15), inserted out of order.
func sampleTree() *IntervalTree[int, string] {
	tr := NewIntervalTree[int, string]()
	tr.Insert(8, 10, "d")
	tr.Insert(1, 3, "a")
	tr.Insert(12, 15, "e")
	tr.Insert(5, 8, "c")
	tr.Insert(2, 6, "b")
	return tr
}

func TestIntervalTreeEmpty(t *testing.T) {
	tr := NewIntervalTree[int, string]()
	if tr.Len() != 0 {
		t.Errorf("Len() = %d, want 0", tr.Len())
	}
	if v, ok := tr.Get(1, 2); ok || v != "" {
		t.Errorf("Get(1, 2) = (%q, %v), want (\"\", false)", v, ok)
	}
	if tr.Delete(1, 2) {
		t.Error("Delete(1, 2) = true on an empty tree")
	}
	for name, seq := range map[string]func(func(iv) bool){
		"All": tr.All(), "Overlapping": tr.Overlapping(-100, 100), "Stab": tr.Stab(0),
	} {
		if got := slices.Collect(seq); len(got) != 0 {
			t.Errorf("%s yields %v on an empty tree", name, got)
		}
	}
	if got := tr.String(); got != "[]" {
		t.Errorf("String() = %q, want \"[]\"", got)
	}
	checkInvariants(t, tr)
}

func TestIntervalTreeOrderAndString(t *testing.T) {
	tr := sampleTree()
	tr.Insert(1, 2, "f") // same start as [1,3), smaller end: sorts first
	want := []iv{{1, 2, "f"}, {1, 3, "a"}, {2, 6, "b"}, {5, 8, "c"}, {8, 10, "d"}, {12, 15, "e"}}
	if got := slices.Collect(tr.All()); !slices.Equal(got, want) {
		t.Errorf("All() = %v, want %v", got, want)
	}
	if tr.Len() != len(want) {
		t.Errorf("Len() = %d, want %d", tr.Len(), len(want))
	}
	if got, want := tr.String(), "[{1 2 f} {1 3 a} {2 6 b} {5 8 c} {8 10 d} {12 15 e}]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	checkInvariants(t, tr)
}

func TestIntervalTreeInsertReplaces(t *testing.T) {
	tr := sampleTree()
	tr.Insert(2, 6, "B")
	if tr.Len() != 5 {
		t.Errorf("Len() = %d after replacing, want 5", tr.Len())
	}
	if v, ok := tr.Get(2, 6); !ok || v != "B" {
		t.Errorf("Get(2, 6) = (%q, %v), want (\"B\", true)", v, ok)
	}
	checkInvariants(t, tr)
}

func TestIntervalTreeInsertPanics(t *testing.T) {
	tests := []struct {
		name       string
		start, end int
	}{
		{"empty", 3, 3},
		{"inverted", 5, 2},
		{"negative inverted", -1, -4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewIntervalTree[int, string]()
			mustPanic(t, "intervaltree: start must be less than end", func() { tr.Insert(tt.start, tt.end, "x") })
			if tr.Len() != 0 {
				t.Errorf("Len() = %d after a rejected Insert", tr.Len())
			}
		})
	}
}

func TestNewIntervalTreeFuncNilPanics(t *testing.T) {
	mustPanic(t, "intervaltree: nil compare function", func() { NewIntervalTreeFunc[int, string](nil) })
}

func TestIntervalTreeGetDelete(t *testing.T) {
	tests := []struct {
		name       string
		start, end int
		want       string
		ok         bool
	}{
		{"present", 5, 8, "c", true},
		{"smallest", 1, 3, "a", true},
		{"largest", 12, 15, "e", true},
		{"same start other end", 5, 9, "", false},
		{"same end other start", 4, 8, "", false},
		{"absent", 20, 30, "", false},
		{"empty interval", 5, 5, "", false},
		{"inverted interval", 8, 5, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := sampleTree()
			if v, ok := tr.Get(tt.start, tt.end); v != tt.want || ok != tt.ok {
				t.Errorf("Get(%d, %d) = (%q, %v), want (%q, %v)", tt.start, tt.end, v, ok, tt.want, tt.ok)
			}
			if got := tr.Delete(tt.start, tt.end); got != tt.ok {
				t.Errorf("Delete(%d, %d) = %v, want %v", tt.start, tt.end, got, tt.ok)
			}
			wantLen := 5
			if tt.ok {
				wantLen = 4
			}
			if tr.Len() != wantLen {
				t.Errorf("Len() = %d, want %d", tr.Len(), wantLen)
			}
			if _, ok := tr.Get(tt.start, tt.end); ok {
				t.Errorf("Get(%d, %d) still finds the interval after Delete", tt.start, tt.end)
			}
			if tr.Delete(tt.start, tt.end) {
				t.Errorf("second Delete(%d, %d) = true", tt.start, tt.end)
			}
			checkInvariants(t, tr)
		})
	}
}

func TestIntervalTreeOverlapping(t *testing.T) {
	tr := sampleTree()
	tests := []struct {
		start, end int
		want       []iv
	}{
		{0, 1, nil}, // touches [1,3) at 1
		{0, 2, []iv{{1, 3, "a"}}},
		{3, 5, []iv{{2, 6, "b"}}}, // touches [1,3) and [5,8)
		{6, 8, []iv{{5, 8, "c"}}},
		{10, 12, nil}, // the gap between [8,10) and [12,15)
		{9, 13, []iv{{8, 10, "d"}, {12, 15, "e"}}},
		{2, 3, []iv{{1, 3, "a"}, {2, 6, "b"}}},
		{0, 100, []iv{{1, 3, "a"}, {2, 6, "b"}, {5, 8, "c"}, {8, 10, "d"}, {12, 15, "e"}}},
		{14, 100, []iv{{12, 15, "e"}}},
		{15, 100, nil},
		{4, 4, nil}, // empty query
		{7, 3, nil}, // inverted query
	}
	for _, tt := range tests {
		if got := slices.Collect(tr.Overlapping(tt.start, tt.end)); !slices.Equal(got, tt.want) {
			t.Errorf("Overlapping(%d, %d) = %v, want %v", tt.start, tt.end, got, tt.want)
		}
	}
}

func TestIntervalTreeStab(t *testing.T) {
	tr := sampleTree()
	tests := []struct {
		point int
		want  []iv
	}{
		{0, nil},
		{1, []iv{{1, 3, "a"}}}, // start is included
		{2, []iv{{1, 3, "a"}, {2, 6, "b"}}},
		{3, []iv{{2, 6, "b"}}}, // end is excluded
		{5, []iv{{2, 6, "b"}, {5, 8, "c"}}},
		{8, []iv{{8, 10, "d"}}},
		{10, nil},
		{11, nil},
		{14, []iv{{12, 15, "e"}}},
		{15, nil},
	}
	for _, tt := range tests {
		if got := slices.Collect(tr.Stab(tt.point)); !slices.Equal(got, tt.want) {
			t.Errorf("Stab(%d) = %v, want %v", tt.point, got, tt.want)
		}
	}
}

func TestIntervalTreeEarlyBreak(t *testing.T) {
	tr := sampleTree()
	tests := []struct {
		name string
		seq  func(func(iv) bool)
		want []iv
	}{
		{"All", tr.All(), []iv{{1, 3, "a"}, {2, 6, "b"}}},
		{"Overlapping", tr.Overlapping(2, 9), []iv{{1, 3, "a"}, {2, 6, "b"}}},
		{"Stab", tr.Stab(5), []iv{{2, 6, "b"}, {5, 8, "c"}}},
	}
	for _, tt := range tests {
		for n := range len(tt.want) + 1 {
			if got := collectN(tt.seq, n); !slices.Equal(got, tt.want[:n]) {
				t.Errorf("%s: first %d = %v, want %v", tt.name, n, got, tt.want[:n])
			}
		}
	}
}

func TestIntervalTreeClear(t *testing.T) {
	tr := sampleTree()
	tr.Clear()
	if tr.Len() != 0 || tr.root != nil {
		t.Fatalf("after Clear: Len() = %d, root = %v", tr.Len(), tr.root)
	}
	if got := tr.String(); got != "[]" {
		t.Errorf("String() = %q after Clear, want \"[]\"", got)
	}
	tr.Insert(4, 7, "x")
	tr.Insert(1, 2, "y")
	want := []iv{{1, 2, "y"}, {4, 7, "x"}}
	if got := slices.Collect(tr.All()); !slices.Equal(got, want) {
		t.Errorf("All() after Clear and reuse = %v, want %v", got, want)
	}
	if got := slices.Collect(tr.Stab(5)); !slices.Equal(got, want[1:]) {
		t.Errorf("Stab(5) after Clear and reuse = %v, want %v", got, want[1:])
	}
	checkInvariants(t, tr)
}

func TestNewIntervalTreeFunc(t *testing.T) {
	// Descending order: "start < end" now means start is numerically larger.
	tr := NewIntervalTreeFunc[int, string](func(a, b int) int { return cmp.Compare(b, a) })
	tr.Insert(10, 5, "a") // the points 10, 9, 8, 7, 6
	tr.Insert(7, 0, "b")  // the points 7 down to 1
	tr.Insert(20, 12, "c")
	mustPanic(t, "intervaltree: start must be less than end", func() { tr.Insert(5, 10, "x") })
	tests := []struct {
		point int
		want  []iv
	}{
		{6, []iv{{10, 5, "a"}, {7, 0, "b"}}},
		{10, []iv{{10, 5, "a"}}},
		{5, []iv{{7, 0, "b"}}},
		{0, nil},
		{11, nil},
	}
	for _, tt := range tests {
		if got := slices.Collect(tr.Stab(tt.point)); !slices.Equal(got, tt.want) {
			t.Errorf("Stab(%d) = %v, want %v", tt.point, got, tt.want)
		}
	}
	want := []iv{{20, 12, "c"}, {10, 5, "a"}, {7, 0, "b"}}
	if got := slices.Collect(tr.All()); !slices.Equal(got, want) {
		t.Errorf("All() = %v, want %v", got, want)
	}
	if got := slices.Collect(tr.Overlapping(12, 9)); !slices.Equal(got, want[1:2]) {
		t.Errorf("Overlapping(12, 9) = %v, want %v", got, want[1:2])
	}
	checkInvariants(t, tr)
}

func TestIntervalTreeStrings(t *testing.T) {
	tr := NewIntervalTree[string, int]()
	tr.Insert("a", "m", 1)
	tr.Insert("m", "z", 2)
	if got := slices.Collect(tr.Stab("m")); len(got) != 1 || got[0].Value != 2 {
		t.Errorf("Stab(\"m\") = %v, want only the second half", got)
	}
	if got := slices.Collect(tr.Overlapping("k", "n")); len(got) != 2 {
		t.Errorf("Overlapping(\"k\", \"n\") = %v, want both halves", got)
	}
	checkInvariants(t, tr)
}

// TestIntervalTreeSequential inserts and deletes sorted runs, the worst case
// for an unbalanced tree, and checks the height stays logarithmic.
func TestIntervalTreeSequential(t *testing.T) {
	const n = 1 << 10
	tr := NewIntervalTree[int, int]()
	for i := range n {
		tr.Insert(i, i+n, i) // every interval contains n-1
	}
	checkInvariants(t, tr)
	if h := tr.root.h(); h > 15 { // 1.44 log2(n+2) is about 14.4
		t.Errorf("height %d after %d sorted inserts", h, n)
	}
	if got := len(slices.Collect(tr.Stab(n - 1))); got != n {
		t.Errorf("Stab(%d) yields %d intervals, want %d", n-1, got, n)
	}
	for i := n - 1; i >= 0; i -= 2 {
		if !tr.Delete(i, i+n) {
			t.Fatalf("Delete(%d, %d) = false", i, i+n)
		}
		checkInvariants(t, tr)
	}
	if tr.Len() != n/2 {
		t.Errorf("Len() = %d, want %d", tr.Len(), n/2)
	}
}

// TestIntervalTreeDrain builds trees from distinct random intervals and
// deletes them all in random order. Deleting from big trees reaches both
// mirrored rebalance cases where the taller child is itself balanced (a
// single rotation is needed there, never a double one), which the narrow key
// range of TestIntervalTreeRandom rarely produces.
func TestIntervalTreeDrain(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 3 {
		tr := NewIntervalTree[int, int]()
		var m model
		for i, s := range r.Perm(500) {
			e := s + 1 + r.IntN(50)
			tr.Insert(s, e, i)
			m.insert(s, e, i)
		}
		checkInvariants(t, tr)
		for _, i := range r.Perm(len(m.ivs)) {
			iv := m.ivs[i]
			if !tr.Delete(iv.Start, iv.End) {
				t.Fatalf("Delete(%d, %d) = false", iv.Start, iv.End)
			}
			checkInvariants(t, tr)
		}
		if tr.Len() != 0 || tr.root != nil {
			t.Fatalf("after deleting everything: Len() = %d, root = %v", tr.Len(), tr.root)
		}
	}
}

func TestIntervalTreeRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	tr := NewIntervalTree[int, int]()
	var m model
	const steps = 6000
	for step := range steps {
		if step == steps/2 {
			tr.Clear()
			m.ivs = nil
		}
		exercise(t, tr, &m, r.IntN(64), r.IntN(256), r.IntN(256), step) // op/8 caps Overlapping and Stab
	}
	if got := slices.Collect(tr.All()); !slices.Equal(got, m.ivs) {
		t.Errorf("All() = %v, want %v", got, m.ivs)
	}
}
