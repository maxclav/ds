package disjointset

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// naive is the reference model of the differential tests. It keeps every
// successful union as an edge of a graph and answers each question by
// searching that graph, so it shares no idea with the real implementations.
type naive struct {
	adj   [][]int // adj[x] lists the elements x was merged with directly
	count int     // number of groups
}

// newNaive returns a model of n singletons.
func newNaive(n int) *naive {
	m := &naive{}
	for range n {
		m.add()
	}
	return m
}

func (m *naive) add() int {
	m.adj = append(m.adj, nil)
	m.count++
	return len(m.adj) - 1
}

// components labels every element with the number of its group, numbering
// the groups in the order of their smallest element, by depth-first search.
func (m *naive) components() []int {
	label := make([]int, len(m.adj))
	for x := range label {
		label[x] = -1
	}
	next := 0
	for x := range m.adj {
		if label[x] >= 0 {
			continue
		}
		label[x] = next
		stack := []int{x}
		for len(stack) > 0 {
			y := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, z := range m.adj[y] {
				if label[z] < 0 {
					label[z] = next
					stack = append(stack, z)
				}
			}
		}
		next++
	}
	return label
}

func (m *naive) connected(a, b int) bool {
	label := m.components()
	return label[a] == label[b]
}

func (m *naive) union(a, b int) bool {
	if m.connected(a, b) {
		return false
	}
	m.adj[a] = append(m.adj[a], b)
	m.adj[b] = append(m.adj[b], a)
	m.count--
	return true
}

// String formats the groups with fmt, independently of groupsString.
func (m *naive) String() string {
	var groups [][]int
	for x, l := range m.components() {
		if l == len(groups) {
			groups = append(groups, nil)
		}
		groups[l] = append(groups[l], x)
	}
	return fmt.Sprint(groups)
}

// invariantChecker is implemented, in the _test files, by every
// implementation: checkInvariants verifies its internal structure.
type invariantChecker interface {
	checkInvariants() error
}

// checkInvariants fails t if ds reports a broken internal structure.
func checkInvariants(t *testing.T, ds DisjointSet) {
	t.Helper()
	if c, ok := ds.(invariantChecker); ok {
		if err := c.checkInvariants(); err != nil {
			t.Fatalf("broken invariant: %v", err)
		}
	}
}

// step runs one operation on ds and on the model m and fails t when they
// disagree. op picks the operation; a and b, which must not be negative, are
// reduced to existing elements. On an empty set every operation is an Add.
func step(t *testing.T, ds DisjointSet, m *naive, op, a, b int) {
	t.Helper()
	n := len(m.adj)
	if n == 0 {
		op = 0
	} else {
		a, b = a%n, b%n
	}
	switch op % 6 {
	case 0:
		if got, want := ds.Add(), m.add(); got != want {
			t.Fatalf("Add() = %d, want %d", got, want)
		}
	case 1, 2:
		if got, want := ds.Union(a, b), m.union(a, b); got != want {
			t.Fatalf("Union(%d, %d) = %t, want %t", a, b, got, want)
		}
	case 3:
		label := m.components()
		r := ds.Find(a)
		if r < 0 || r >= n || label[r] != label[a] {
			t.Fatalf("Find(%d) = %d, not in the group of %d", a, r, a)
		}
		for y, l := range label {
			if l == label[a] {
				if got := ds.Find(y); got != r {
					t.Fatalf("Find(%d) = %d, but Find(%d) = %d in the same group", y, got, a, r)
				}
			}
		}
	case 4:
		if got, want := ds.Connected(a, b), m.connected(a, b); got != want {
			t.Fatalf("Connected(%d, %d) = %t, want %t", a, b, got, want)
		}
	case 5:
		if got, want := ds.String(), m.String(); got != want {
			t.Fatalf("String() = %s, want %s", got, want)
		}
	}
	if got, want := ds.Len(), len(m.adj); got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}
	if got, want := ds.Count(), m.count; got != want {
		t.Fatalf("Count() = %d, want %d", got, want)
	}
	checkInvariants(t, ds)
}

// testDifferential runs steps random operations on ds, which must hold only
// singletons, and checks each result against the naive model.
func testDifferential(t *testing.T, ds DisjointSet, rng *rand.Rand, steps int) {
	t.Helper()
	m := newNaive(ds.Len())
	checkInvariants(t, ds)
	for range steps {
		step(t, ds, m, rng.IntN(6), rng.IntN(1<<10), rng.IntN(1<<10))
	}
	if got, want := ds.String(), m.String(); got != want {
		t.Fatalf("String() = %s, want %s", got, want)
	}
}

// testZeroValue checks that the zero value ds is an empty set ready to use.
func testZeroValue(t *testing.T, ds DisjointSet) {
	t.Helper()
	if ds.Len() != 0 || ds.Count() != 0 || ds.String() != "[]" {
		t.Fatalf("zero value: Len %d, Count %d, String %s, want 0, 0, []", ds.Len(), ds.Count(), ds)
	}
	for want := range 3 {
		if got := ds.Add(); got != want {
			t.Fatalf("Add() = %d, want %d", got, want)
		}
	}
	if !ds.Union(2, 0) || !ds.Connected(0, 2) || ds.Connected(0, 1) {
		t.Fatal("Union(2, 0) did not merge exactly 0 and 2")
	}
	if got, want := ds.String(), "[[0 2] [1]]"; got != want {
		t.Fatalf("String() = %s, want %s", got, want)
	}
	checkInvariants(t, ds)
}

// mustPanic fails t unless f panics with the message want.
func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		if got := recover(); got != want {
			t.Errorf("panic = %v, want %q", got, want)
		}
	}()
	f()
}

// testDisjointSet checks the whole DisjointSet contract on the sets returned
// by newDisjointSet(n), which must hold the singletons 0 to n-1.
func testDisjointSet(t *testing.T, newDisjointSet func(n int) DisjointSet) {
	t.Run("Empty", func(t *testing.T) {
		ds := newDisjointSet(0)
		if ds.Len() != 0 || ds.Count() != 0 {
			t.Fatalf("Len %d, Count %d, want 0, 0", ds.Len(), ds.Count())
		}
		if got := ds.String(); got != "[]" {
			t.Fatalf("String() = %s, want []", got)
		}
		checkInvariants(t, ds)
	})

	t.Run("Singletons", func(t *testing.T) {
		for _, n := range []int{1, 2, 5, 100} {
			ds := newDisjointSet(n)
			if ds.Len() != n || ds.Count() != n {
				t.Fatalf("n=%d: Len %d, Count %d", n, ds.Len(), ds.Count())
			}
			for x := range n {
				if got := ds.Find(x); got != x {
					t.Fatalf("n=%d: Find(%d) = %d, want %d", n, x, got, x)
				}
				if !ds.Connected(x, x) {
					t.Fatalf("n=%d: Connected(%d, %d) = false", n, x, x)
				}
				if x > 0 && ds.Connected(x-1, x) {
					t.Fatalf("n=%d: Connected(%d, %d) = true", n, x-1, x)
				}
			}
			checkInvariants(t, ds)
		}
		if got, want := newDisjointSet(3).String(), "[[0] [1] [2]]"; got != want {
			t.Fatalf("String() = %s, want %s", got, want)
		}
	})

	t.Run("Add", func(t *testing.T) {
		ds := newDisjointSet(3)
		ds.Union(0, 2)
		for want := 3; want < 6; want++ {
			if got := ds.Add(); got != want {
				t.Fatalf("Add() = %d, want %d", got, want)
			}
			if ds.Find(want) != want || ds.Connected(0, want) {
				t.Fatalf("added element %d is not alone", want)
			}
		}
		if ds.Len() != 6 || ds.Count() != 5 {
			t.Fatalf("Len %d, Count %d, want 6, 5", ds.Len(), ds.Count())
		}
		if !ds.Union(5, 2) || !ds.Connected(0, 5) {
			t.Fatal("added element did not join an old group")
		}
		checkInvariants(t, ds)
	})

	t.Run("Union", func(t *testing.T) {
		tests := []struct {
			name   string
			n      int
			unions [][2]int
			want   []bool  // results of the unions
			groups [][]int // groups at the end, by smallest element
		}{
			{"none", 3, nil, nil, [][]int{{0}, {1}, {2}}},
			{"pair", 3, [][2]int{{0, 1}}, []bool{true}, [][]int{{0, 1}, {2}}},
			{"repeat", 3, [][2]int{{0, 1}, {0, 1}, {1, 0}}, []bool{true, false, false}, [][]int{{0, 1}, {2}}},
			{"self", 2, [][2]int{{1, 1}}, []bool{false}, [][]int{{0}, {1}}},
			{"transitive", 4, [][2]int{{0, 1}, {1, 2}, {0, 2}}, []bool{true, true, false}, [][]int{{0, 1, 2}, {3}}},
			{"interleaved", 5, [][2]int{{0, 3}, {4, 2}}, []bool{true, true}, [][]int{{0, 3}, {1}, {2, 4}}},
			{"two groups merge", 6, [][2]int{{0, 4}, {1, 5}, {5, 4}, {0, 1}}, []bool{true, true, true, false}, [][]int{{0, 1, 4, 5}, {2}, {3}}},
			{"chain up", 4, [][2]int{{0, 1}, {1, 2}, {2, 3}}, []bool{true, true, true}, [][]int{{0, 1, 2, 3}}},
			{"chain down", 4, [][2]int{{3, 2}, {2, 1}, {1, 0}}, []bool{true, true, true}, [][]int{{0, 1, 2, 3}}},
			{"star", 5, [][2]int{{1, 0}, {2, 0}, {0, 3}, {4, 2}}, []bool{true, true, true, true}, [][]int{{0, 1, 2, 3, 4}}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				ds := newDisjointSet(tt.n)
				for i, u := range tt.unions {
					if got := ds.Union(u[0], u[1]); got != tt.want[i] {
						t.Fatalf("Union(%d, %d) = %t, want %t", u[0], u[1], got, tt.want[i])
					}
					checkInvariants(t, ds)
				}
				if ds.Len() != tt.n || ds.Count() != len(tt.groups) {
					t.Fatalf("Len %d, Count %d, want %d, %d", ds.Len(), ds.Count(), tt.n, len(tt.groups))
				}
				if got, want := ds.String(), fmt.Sprint(tt.groups); got != want {
					t.Fatalf("String() = %s, want %s", got, want)
				}
				group := make([]int, tt.n)
				for i, g := range tt.groups {
					for _, x := range g {
						group[x] = i
					}
				}
				for a := range tt.n {
					for b := range tt.n {
						if got, want := ds.Connected(a, b), group[a] == group[b]; got != want {
							t.Fatalf("Connected(%d, %d) = %t, want %t", a, b, got, want)
						}
					}
					r := ds.Find(a)
					if group[r] != group[a] || ds.Find(r) != r {
						t.Fatalf("Find(%d) = %d, which does not represent its group", a, r)
					}
				}
				checkInvariants(t, ds)
			})
		}
	})

	t.Run("Panics", func(t *testing.T) {
		const outOfRange = "disjointset: element out of range"
		tests := []struct {
			name string
			n    int
			f    func(DisjointSet)
		}{
			{"Find on empty", 0, func(ds DisjointSet) { ds.Find(0) }},
			{"Find negative", 3, func(ds DisjointSet) { ds.Find(-1) }},
			{"Find too big", 3, func(ds DisjointSet) { ds.Find(3) }},
			{"Union first", 3, func(ds DisjointSet) { ds.Union(3, 0) }},
			{"Union second", 3, func(ds DisjointSet) { ds.Union(0, -1) }},
			{"Union same", 3, func(ds DisjointSet) { ds.Union(5, 5) }},
			{"Connected first", 3, func(ds DisjointSet) { ds.Connected(-1, 0) }},
			{"Connected second", 3, func(ds DisjointSet) { ds.Connected(0, 3) }},
			{"Connected same", 3, func(ds DisjointSet) { ds.Connected(3, 3) }},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				ds := newDisjointSet(tt.n)
				mustPanic(t, outOfRange, func() { tt.f(ds) })
				if ds.Len() != tt.n || ds.Count() != tt.n {
					t.Fatalf("after the panic: Len %d, Count %d, want %d, %d", ds.Len(), ds.Count(), tt.n, tt.n)
				}
				checkInvariants(t, ds)
			})
		}
		mustPanic(t, "disjointset: negative size", func() { newDisjointSet(-1) })
	})

	t.Run("Random", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		for _, n := range []int{0, 1, 10, 50} {
			testDifferential(t, newDisjointSet(n), rng, 1000)
		}
	})
}
