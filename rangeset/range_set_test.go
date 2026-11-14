package rangeset

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// mustPanic fails t unless f panics with the message want.
func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != want {
			t.Errorf("panic = %v, want %q", r, want)
		}
	}()
	f()
}

// checkInvariants fails tb unless every range of r is non-empty (start <
// end), the ranges come in increasing order, no two of them overlap or touch
// (each ends strictly before the next starts), and Len counts them.
func checkInvariants[T any](tb testing.TB, r *RangeSet[T]) {
	tb.Helper()
	n := 0
	var prevEnd T
	for s, e := range r.All() {
		if r.compare(s, e) >= 0 {
			tb.Fatalf("range [%v %v) is empty or reversed in %v", s, e, r)
		}
		if n > 0 && r.compare(prevEnd, s) >= 0 {
			tb.Fatalf("range ending at %v overlaps or touches [%v %v) in %v", prevEnd, s, e, r)
		}
		prevEnd = e
		n++
	}
	if r.Len() != n {
		tb.Fatalf("Len() = %d, but All yields %d ranges in %v", r.Len(), n, r)
	}
}

// modelSize bounds the values of the reference model: 0 to modelSize-1.
const modelSize = 64

// model is the reference RangeSet: one bool per value.
type model [modelSize]bool

func (m *model) set(start, end int, v bool) {
	for x := start; x < end; x++ {
		m[x] = v
	}
}

func (m *model) contains(x int) bool { return x >= 0 && x < modelSize && m[x] }

func (m *model) containsRange(start, end int) bool {
	for x := start; x < end; x++ {
		if !m.contains(x) {
			return false
		}
	}
	return true
}

// ranges returns the maximal runs of true values as [start, end) pairs.
func (m *model) ranges() [][2]int {
	var rs [][2]int
	for x := 0; x < modelSize; {
		if !m[x] {
			x++
			continue
		}
		start := x
		for x < modelSize && m[x] {
			x++
		}
		rs = append(rs, [2]int{start, x})
	}
	return rs
}

// checkModel checks the invariants of r and that it holds exactly the values
// of m.
func checkModel(tb testing.TB, r *RangeSet[int], m *model) {
	tb.Helper()
	checkInvariants(tb, r)
	var got [][2]int
	for s, e := range r.All() {
		got = append(got, [2]int{s, e})
	}
	if want := m.ranges(); !slices.Equal(got, want) {
		tb.Fatalf("ranges = %v, want %v", got, want)
	}
	for x := -1; x <= modelSize; x++ {
		if got, want := r.Contains(x), m.contains(x); got != want {
			tb.Fatalf("Contains(%d) = %v, want %v in %v", x, got, want, r)
		}
	}
}

// newSet returns a RangeSet holding the given [start, end) pairs.
func newSet(pairs ...[2]int) *RangeSet[int] {
	r := NewRangeSet[int]()
	for _, p := range pairs {
		r.Add(p[0], p[1])
	}
	return r
}

func TestEmpty(t *testing.T) {
	r := NewRangeSet[int]()
	checkInvariants(t, r)
	if n := r.Len(); n != 0 {
		t.Errorf("Len() = %d, want 0", n)
	}
	if s := r.String(); s != "[]" {
		t.Errorf("String() = %q, want %q", s, "[]")
	}
	if r.Contains(0) {
		t.Error("Contains(0) = true on an empty set")
	}
	if r.ContainsRange(0, 1) {
		t.Error("ContainsRange(0, 1) = true on an empty set")
	}
	if !r.ContainsRange(4, 4) {
		t.Error("ContainsRange(4, 4) = false, want true for the empty range")
	}
	for s, e := range r.All() {
		t.Errorf("All yielded [%d %d) on an empty set", s, e)
	}
	r.Remove(0, 10) // removing from an empty set is a no-op
	if n := r.Len(); n != 0 {
		t.Errorf("Len() after Remove = %d, want 0", n)
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		adds [][2]int
		want string
		len  int
	}{
		{"single", [][2]int{{1, 3}}, "[[1 3)]", 1},
		{"empty range is a no-op", [][2]int{{4, 4}}, "[]", 0},
		{"empty range next to a range", [][2]int{{1, 3}, {3, 3}}, "[[1 3)]", 1},
		{"disjoint in order", [][2]int{{1, 3}, {5, 7}}, "[[1 3) [5 7)]", 2},
		{"disjoint out of order", [][2]int{{5, 7}, {1, 3}}, "[[1 3) [5 7)]", 2},
		{"touching on the right", [][2]int{{1, 3}, {3, 5}}, "[[1 5)]", 1},
		{"touching on the left", [][2]int{{3, 5}, {1, 3}}, "[[1 5)]", 1},
		{"overlapping on the right", [][2]int{{1, 4}, {3, 6}}, "[[1 6)]", 1},
		{"overlapping on the left", [][2]int{{3, 6}, {1, 4}}, "[[1 6)]", 1},
		{"same start, longer", [][2]int{{1, 3}, {1, 5}}, "[[1 5)]", 1},
		{"same start, shorter", [][2]int{{1, 5}, {1, 3}}, "[[1 5)]", 1},
		{"inside an existing range", [][2]int{{1, 10}, {3, 5}}, "[[1 10)]", 1},
		{"covering several ranges", [][2]int{{2, 3}, {5, 6}, {8, 9}, {1, 10}}, "[[1 10)]", 1},
		{"bridging two ranges", [][2]int{{1, 3}, {5, 7}, {3, 5}}, "[[1 7)]", 1},
		{"bridging with overlap", [][2]int{{1, 3}, {5, 7}, {2, 6}}, "[[1 7)]", 1},
		{"merging some, not all", [][2]int{{1, 2}, {4, 5}, {7, 8}, {10, 11}, {4, 8}}, "[[1 2) [4 8) [10 11)]", 3},
		{"one apart stays apart", [][2]int{{1, 3}, {4, 6}}, "[[1 3) [4 6)]", 2},
		{"negative values", [][2]int{{-5, -2}, {-2, 0}, {3, 4}}, "[[-5 0) [3 4)]", 2},
		{"duplicate", [][2]int{{1, 3}, {1, 3}}, "[[1 3)]", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newSet(tt.adds...)
			checkInvariants(t, r)
			if got := r.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
			if got := r.Len(); got != tt.len {
				t.Errorf("Len() = %d, want %d", got, tt.len)
			}
		})
	}
}

func TestRemove(t *testing.T) {
	start := [][2]int{{1, 5}, {10, 15}, {20, 25}}
	tests := []struct {
		name    string
		removes [][2]int
		want    string
	}{
		{"empty range is a no-op", [][2]int{{3, 3}}, "[[1 5) [10 15) [20 25)]"},
		{"in a gap", [][2]int{{6, 9}}, "[[1 5) [10 15) [20 25)]"},
		{"touching both neighbours", [][2]int{{5, 10}}, "[[1 5) [10 15) [20 25)]"},
		{"before everything", [][2]int{{-10, 0}}, "[[1 5) [10 15) [20 25)]"},
		{"after everything", [][2]int{{30, 40}}, "[[1 5) [10 15) [20 25)]"},
		{"exact range", [][2]int{{10, 15}}, "[[1 5) [20 25)]"},
		{"trim the left end", [][2]int{{10, 12}}, "[[1 5) [12 15) [20 25)]"},
		{"trim the right end", [][2]int{{13, 15}}, "[[1 5) [10 13) [20 25)]"},
		{"trim from a gap", [][2]int{{8, 12}}, "[[1 5) [12 15) [20 25)]"},
		{"trim into a gap", [][2]int{{13, 18}}, "[[1 5) [10 13) [20 25)]"},
		{"split in the middle", [][2]int{{11, 13}}, "[[1 5) [10 11) [13 15) [20 25)]"},
		{"split a single value out", [][2]int{{12, 13}}, "[[1 5) [10 12) [13 15) [20 25)]"},
		{"across two ranges", [][2]int{{3, 12}}, "[[1 3) [12 15) [20 25)]"},
		{"across three ranges", [][2]int{{3, 22}}, "[[1 3) [22 25)]"},
		{"swallowing a whole range", [][2]int{{6, 16}}, "[[1 5) [20 25)]"},
		{"everything", [][2]int{{0, 100}}, "[]"},
		{"everything, exactly", [][2]int{{1, 25}}, "[]"},
		{"twice", [][2]int{{11, 13}, {11, 13}}, "[[1 5) [10 11) [13 15) [20 25)]"},
		{"piece by piece", [][2]int{{1, 2}, {2, 3}, {3, 4}, {4, 5}}, "[[10 15) [20 25)]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newSet(start...)
			for _, p := range tt.removes {
				r.Remove(p[0], p[1])
				checkInvariants(t, r)
			}
			if got := r.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestContains(t *testing.T) {
	r := newSet([2]int{1, 3}, [2]int{5, 7})
	tests := []struct {
		x    int
		want bool
	}{
		{0, false}, {1, true}, {2, true}, {3, false}, {4, false},
		{5, true}, {6, true}, {7, false}, {100, false}, {-100, false},
	}
	for _, tt := range tests {
		if got := r.Contains(tt.x); got != tt.want {
			t.Errorf("Contains(%d) = %v, want %v in %v", tt.x, got, tt.want, r)
		}
	}
}

func TestContainsRange(t *testing.T) {
	r := newSet([2]int{1, 5}, [2]int{7, 10})
	tests := []struct {
		start, end int
		want       bool
	}{
		{1, 5, true},
		{2, 4, true},
		{1, 2, true},
		{4, 5, true},
		{0, 2, false},  // starts before the range
		{4, 6, false},  // runs past the end
		{3, 8, false},  // spans the gap
		{1, 10, false}, // spans the gap
		{5, 7, false},  // the gap itself
		{7, 10, true},
		{10, 11, false},
		{3, 3, true},   // empty, inside
		{6, 6, true},   // empty, in the gap
		{-9, -9, true}, // empty, outside
	}
	for _, tt := range tests {
		if got := r.ContainsRange(tt.start, tt.end); got != tt.want {
			t.Errorf("ContainsRange(%d, %d) = %v, want %v in %v", tt.start, tt.end, got, tt.want, r)
		}
	}
}

func TestClear(t *testing.T) {
	r := newSet([2]int{1, 3}, [2]int{5, 7})
	r.Clear()
	checkInvariants(t, r)
	if n := r.Len(); n != 0 {
		t.Errorf("Len() after Clear = %d, want 0", n)
	}
	if s := r.String(); s != "[]" {
		t.Errorf("String() after Clear = %q, want %q", s, "[]")
	}
	if r.Contains(1) {
		t.Error("Contains(1) = true after Clear")
	}
	// The set is usable again.
	r.Add(2, 4)
	r.Add(4, 6)
	checkInvariants(t, r)
	if s := r.String(); s != "[[2 6)]" {
		t.Errorf("String() after reuse = %q, want %q", s, "[[2 6)]")
	}
}

func TestAll(t *testing.T) {
	r := newSet([2]int{7, 9}, [2]int{1, 3}, [2]int{4, 5})
	var got [][2]int
	for s, e := range r.All() {
		got = append(got, [2]int{s, e})
	}
	if want := [][2]int{{1, 3}, {4, 5}, {7, 9}}; !slices.Equal(got, want) {
		t.Errorf("All() = %v, want %v", got, want)
	}

	// The loop stops cleanly on break.
	got = got[:0]
	for s, e := range r.All() {
		got = append(got, [2]int{s, e})
		if len(got) == 2 {
			break
		}
	}
	if want := [][2]int{{1, 3}, {4, 5}}; !slices.Equal(got, want) {
		t.Errorf("All() with break = %v, want %v", got, want)
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		r    *RangeSet[int]
		want string
	}{
		{newSet(), "[]"},
		{newSet([2]int{1, 3}), "[[1 3)]"},
		{newSet([2]int{1, 3}, [2]int{5, 7}), "[[1 3) [5 7)]"},
	}
	for _, tt := range tests {
		if got := tt.r.String(); got != tt.want {
			t.Errorf("String() = %q, want %q", got, tt.want)
		}
	}
	f := NewRangeSet[float64]()
	f.Add(0.5, 1.25)
	if got, want := f.String(), "[[0.5 1.25)]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

// TestNewRangeSetFunc runs a RangeSet under the reverse order, where a
// range [start, end) holds the values from start down to end+1.
func TestNewRangeSetFunc(t *testing.T) {
	r := NewRangeSetFunc(func(a, b int) int { return cmp.Compare(b, a) })
	r.Add(10, 5) // 10, 9, 8, 7, 6
	r.Add(5, 3)  // touches: 5, 4
	checkInvariants(t, r)
	if got, want := r.String(), "[[10 3)]"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	for x, want := range map[int]bool{11: false, 10: true, 4: true, 3: false} {
		if got := r.Contains(x); got != want {
			t.Errorf("Contains(%d) = %v, want %v", x, got, want)
		}
	}
	r.Remove(8, 7) // removes 8
	r.Add(20, 15)
	checkInvariants(t, r)
	if got, want := r.String(), "[[20 15) [10 8) [7 3)]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if !r.ContainsRange(7, 3) || r.ContainsRange(10, 7) {
		t.Errorf("ContainsRange is wrong under the reverse order in %v", r)
	}
	mustPanic(t, "rangeset: start greater than end", func() { r.Add(3, 7) })
}

func TestPanics(t *testing.T) {
	const msg = "rangeset: start greater than end"
	r := newSet([2]int{1, 5})
	mustPanic(t, msg, func() { r.Add(5, 1) })
	mustPanic(t, msg, func() { r.Remove(5, 1) })
	mustPanic(t, msg, func() { r.ContainsRange(5, 1) })
	mustPanic(t, "rangeset: nil compare function", func() { NewRangeSetFunc[int](nil) })
	// The failed calls left the set alone.
	if got, want := r.String(), "[[1 5)]"; got != want {
		t.Errorf("String() after panics = %q, want %q", got, want)
	}
}

// TestRangeModule replays the example of LeetCode 715 (Range Module).
func TestRangeModule(t *testing.T) {
	r := NewRangeSet[int]()
	r.Add(10, 20)
	r.Remove(14, 16)
	checkInvariants(t, r)
	tests := []struct {
		start, end int
		want       bool
	}{
		{10, 14, true},
		{13, 15, false},
		{16, 17, true},
	}
	for _, tt := range tests {
		if got := r.ContainsRange(tt.start, tt.end); got != tt.want {
			t.Errorf("queryRange(%d, %d) = %v, want %v", tt.start, tt.end, got, tt.want)
		}
	}
}

// TestDataStream replays the example of LeetCode 352 (Data Stream as
// Disjoint Intervals): adding the number v is Add(v, v+1), and the closed
// interval [s, e] is the range [s, e+1).
func TestDataStream(t *testing.T) {
	steps := []struct {
		v    int
		want string
	}{
		{1, "[[1 1]]"},
		{3, "[[1 1] [3 3]]"},
		{7, "[[1 1] [3 3] [7 7]]"},
		{2, "[[1 3] [7 7]]"},
		{6, "[[1 3] [6 7]]"},
	}
	r := NewRangeSet[int]()
	for _, st := range steps {
		r.Add(st.v, st.v+1)
		checkInvariants(t, r)
		var got [][]int
		for s, e := range r.All() {
			got = append(got, []int{s, e - 1})
		}
		if s := fmt.Sprint(got); s != st.want {
			t.Errorf("after addNum(%d): getIntervals() = %s, want %s", st.v, s, st.want)
		}
	}
}

// randomRange returns a random range [start, end) with
// 0 <= start <= end <= modelSize, often short so that ranges stay apart and
// sometimes empty.
func randomRange(rng *rand.Rand) (start, end int) {
	start = rng.IntN(modelSize + 1)
	length := rng.IntN(8)
	if rng.IntN(4) == 0 {
		length = rng.IntN(modelSize + 1)
	}
	return start, min(start+length, modelSize)
}

// TestRandom runs random operations against a RangeSet and the bool array
// model, checking every result and the invariants after each step.
func TestRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	r := NewRangeSet[int]()
	var m model
	for step := range 5000 {
		start, end := randomRange(rng)
		switch op := rng.IntN(100); {
		case op < 45:
			r.Add(start, end)
			m.set(start, end, true)
		case op < 85:
			r.Remove(start, end)
			m.set(start, end, false)
		case op < 99:
			if got, want := r.ContainsRange(start, end), m.containsRange(start, end); got != want {
				t.Fatalf("step %d: ContainsRange(%d, %d) = %v, want %v in %v", step, start, end, got, want, r)
			}
		default:
			r.Clear()
			m = model{}
		}
		checkModel(t, r, &m)
	}
}
