package graph

import (
	"cmp"
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"
	"testing"
)

const outOfRange = "graph: vertex out of range"

// maxOpsVertices caps the vertices runGraphOps adds.
const maxOpsVertices = 64

// pair is one neighbor as Neighbors yields it.
type pair struct{ to, weight int }

// edge is one edge to add in a test.
type edge struct{ from, to, weight int }

// comparePairs orders pairs by vertex.
func comparePairs(a, b pair) int { return cmp.Compare(a.to, b.to) }

// neighbors returns what g.Neighbors(v) yields, in order.
func neighbors(g Graph[int], v int) []pair {
	var got []pair
	for to, w := range g.Neighbors(v) {
		got = append(got, pair{to, w})
	}
	return got
}

// sortedNeighbors returns what g.Neighbors(v) yields, sorted by vertex.
func sortedNeighbors(g Graph[int], v int) []pair { return sortedPairs(g.Neighbors(v)) }

// sortedPairs walks seq and returns its pairs sorted by vertex.
func sortedPairs(seq iter.Seq2[int, int]) []pair {
	var got []pair
	for to, w := range seq {
		got = append(got, pair{to, w})
	}
	slices.SortFunc(got, comparePairs)
	return got
}

// panicValue runs f and returns what it panicked with, or nil.
func panicValue(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return nil
}

// mustPanic fails unless f panics with want.
func mustPanic(t *testing.T, name string, want string, f func()) {
	t.Helper()
	if r := panicValue(f); r != want {
		t.Errorf("%s: panic value %v, want %q", name, r, want)
	}
}

// graphModel is the reference the differential tests compare against: the
// edges leaving each vertex, as a map from target vertex to weight.
type graphModel []map[int]int

// neighbors returns the edges leaving v, sorted by vertex.
func (m graphModel) neighbors(v int) []pair {
	var want []pair
	for to, w := range m[v] {
		want = append(want, pair{to, w})
	}
	slices.SortFunc(want, comparePairs)
	return want
}

// edgeCount returns the number of edges.
func (m graphModel) edgeCount() int {
	n := 0
	for _, out := range m {
		n += len(out)
	}
	return n
}

// String prints the model with fmt, which sorts map keys: this is what
// String of an AdjacencyMatrixGraph must return.
func (m graphModel) String() string {
	nested := make(map[int]map[int]int, len(m))
	for v, out := range m {
		nested[v] = out
	}
	return fmt.Sprint(nested)
}

// checkAgainst fails unless g holds exactly the edges of m.
func checkAgainst(t *testing.T, g Graph[int], m graphModel) {
	t.Helper()
	if n := g.Len(); n != len(m) {
		t.Fatalf("Len() = %d, want %d", n, len(m))
	}
	for v := range m {
		if got, want := sortedNeighbors(g, v), m.neighbors(v); !slices.Equal(got, want) {
			t.Fatalf("Neighbors(%d) = %v, want %v", v, got, want)
		}
		for to := range m {
			_, want := m[v][to]
			if got := g.HasEdge(v, to); got != want {
				t.Fatalf("HasEdge(%d, %d) = %t, want %t", v, to, got, want)
			}
		}
	}
}

// testGraph checks the Graph contract. newGraph returns a graph of n vertices
// and no edges.
func testGraph(t *testing.T, newGraph func(n int) Graph[int]) {
	t.Helper()

	t.Run("Empty", func(t *testing.T) {
		g := newGraph(0)
		if n := g.Len(); n != 0 {
			t.Errorf("Len() = %d, want 0", n)
		}
		if s := g.String(); s != "map[]" {
			t.Errorf("String() = %q, want %q", s, "map[]")
		}
		mustPanic(t, "HasEdge(0, 0)", outOfRange, func() { g.HasEdge(0, 0) })
		mustPanic(t, "Neighbors(0)", outOfRange, func() { g.Neighbors(0) })
		for want := range 3 {
			if got := g.AddVertex(); got != want {
				t.Errorf("AddVertex() = %d, want %d", got, want)
			}
		}
		checkAgainst(t, g, graphModel{{}, {}, {}})
	})

	t.Run("NewWithVertices", func(t *testing.T) {
		for _, n := range []int{1, 2, 5} {
			g := newGraph(n)
			checkAgainst(t, g, make(graphModel, n).init())
			if got := g.AddVertex(); got != n {
				t.Errorf("AddVertex() on %d vertices = %d, want %d", n, got, n)
			}
		}
	})

	t.Run("Edges", func(t *testing.T) {
		tests := []struct {
			name  string
			n     int
			edges []edge
			want  graphModel
		}{
			{"directed", 2, []edge{{0, 1, 5}}, graphModel{{1: 5}, {}}},
			{"undirected", 2, []edge{{0, 1, 5}, {1, 0, 5}}, graphModel{{1: 5}, {0: 5}}},
			{"self loop", 1, []edge{{0, 0, 3}}, graphModel{{0: 3}}},
			{"replace weight", 2, []edge{{0, 1, 5}, {0, 1, 7}}, graphModel{{1: 7}, {}}},
			{"zero weight", 2, []edge{{0, 1, 0}}, graphModel{{1: 0}, {}}},
			{"negative weight", 2, []edge{{1, 0, -4}}, graphModel{{}, {0: -4}}},
			{"both directions differ", 2, []edge{{0, 1, 1}, {1, 0, 2}}, graphModel{{1: 1}, {0: 2}}},
			{
				"several", 4,
				[]edge{{0, 3, 1}, {0, 1, 2}, {2, 0, 3}, {1, 2, 4}, {0, 2, 5}, {3, 3, 6}},
				graphModel{{1: 2, 2: 5, 3: 1}, {2: 4}, {0: 3}, {3: 6}},
			},
			{"complete", 3, []edge{
				{0, 0, 0}, {0, 1, 1}, {0, 2, 2}, {1, 0, 3}, {1, 1, 4}, {1, 2, 5}, {2, 0, 6}, {2, 1, 7}, {2, 2, 8},
			}, graphModel{{0: 0, 1: 1, 2: 2}, {0: 3, 1: 4, 2: 5}, {0: 6, 1: 7, 2: 8}}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				g := newGraph(tt.n)
				for _, e := range tt.edges {
					g.AddEdge(e.from, e.to, e.weight)
				}
				checkAgainst(t, g, tt.want)
			})
		}
	})

	t.Run("RemoveEdge", func(t *testing.T) {
		g := newGraph(3)
		g.AddEdge(0, 1, 5)
		g.AddEdge(1, 0, 6)
		g.AddEdge(2, 2, 7)
		g.AddEdge(0, 2, 8)
		steps := []struct {
			from, to int
			want     bool
		}{
			{0, 1, true},
			{0, 1, false}, // already removed
			{1, 2, false}, // never there
			{2, 2, true},  // self loop
			{1, 0, true},
		}
		for _, s := range steps {
			if got := g.RemoveEdge(s.from, s.to); got != s.want {
				t.Errorf("RemoveEdge(%d, %d) = %t, want %t", s.from, s.to, got, s.want)
			}
		}
		checkAgainst(t, g, graphModel{{2: 8}, {}, {}})
		g.AddEdge(0, 1, 9) // an edge can come back, with a new weight
		checkAgainst(t, g, graphModel{{1: 9, 2: 8}, {}, {}})
	})

	t.Run("Len", func(t *testing.T) {
		g := newGraph(2)
		steps := []struct {
			name string
			do   func()
			want int
		}{
			{"new", func() {}, 2},
			{"AddEdge", func() { g.AddEdge(0, 1, 1) }, 2},
			{"AddVertex", func() { g.AddVertex() }, 3},
			{"AddEdge to the new vertex", func() { g.AddEdge(2, 0, 1) }, 3},
			{"RemoveEdge", func() { g.RemoveEdge(0, 1) }, 3},
			{"AddVertex", func() { g.AddVertex() }, 4},
			{"String", func() { _ = g.String() }, 4},
			{"Clear", func() { g.Clear() }, 0},
			{"AddVertex after Clear", func() { g.AddVertex() }, 1},
		}
		for _, s := range steps {
			s.do()
			if n := g.Len(); n != s.want {
				t.Fatalf("after %s: Len() = %d, want %d", s.name, n, s.want)
			}
		}
	})

	t.Run("OutOfRange", func(t *testing.T) {
		for _, n := range []int{0, 1, 3} {
			g := newGraph(n)
			if n > 0 {
				g.AddEdge(0, 0, 1)
			}
			for _, bad := range []int{-1, n, n + 1} {
				name := func(method string, args ...int) string {
					return fmt.Sprintf("n=%d: %s%v", n, method, args)
				}
				mustPanic(t, name("AddEdge", bad, 0), outOfRange, func() { g.AddEdge(bad, 0, 2) })
				mustPanic(t, name("AddEdge", 0, bad), outOfRange, func() { g.AddEdge(0, bad, 2) })
				mustPanic(t, name("RemoveEdge", bad, 0), outOfRange, func() { g.RemoveEdge(bad, 0) })
				mustPanic(t, name("RemoveEdge", 0, bad), outOfRange, func() { g.RemoveEdge(0, bad) })
				mustPanic(t, name("HasEdge", bad, 0), outOfRange, func() { g.HasEdge(bad, 0) })
				mustPanic(t, name("HasEdge", 0, bad), outOfRange, func() { g.HasEdge(0, bad) })
				mustPanic(t, name("Neighbors", bad), outOfRange, func() { g.Neighbors(bad) })
			}
			// A call that panics leaves the graph unchanged.
			want := make(graphModel, n).init()
			if n > 0 {
				want[0][0] = 1
			}
			checkAgainst(t, g, want)
		}
	})

	t.Run("ClearThenReuse", func(t *testing.T) {
		g := newGraph(3)
		g.AddEdge(0, 1, 1)
		g.AddEdge(1, 2, 2)
		g.AddEdge(2, 2, 3)
		g.Clear()
		if n := g.Len(); n != 0 {
			t.Errorf("Len() after Clear = %d, want 0", n)
		}
		if s := g.String(); s != "map[]" {
			t.Errorf("String() after Clear = %q, want %q", s, "map[]")
		}
		mustPanic(t, "HasEdge(0, 1) after Clear", outOfRange, func() { g.HasEdge(0, 1) })
		g.Clear() // clearing an empty graph is fine
		for want := range 3 {
			if got := g.AddVertex(); got != want {
				t.Errorf("AddVertex() after Clear = %d, want %d", got, want)
			}
		}
		// The new vertices must not inherit the edges of the old ones.
		checkAgainst(t, g, graphModel{{}, {}, {}})
		g.AddEdge(2, 0, 4)
		checkAgainst(t, g, graphModel{{}, {}, {0: 4}})
	})

	t.Run("NeighborsEarlyBreak", func(t *testing.T) {
		g := newGraph(4)
		for to := range 4 {
			g.AddEdge(1, to, 10*to)
		}
		all := sortedNeighbors(g, 1)
		for limit := 1; limit <= 4; limit++ {
			var got []pair
			for to, w := range g.Neighbors(1) {
				got = append(got, pair{to, w})
				if len(got) == limit {
					break
				}
			}
			if len(got) != limit {
				t.Fatalf("break after %d: got %v", limit, got)
			}
			slices.SortFunc(got, comparePairs)
			if len(slices.Compact(slices.Clone(got))) != len(got) || slices.ContainsFunc(got, func(p pair) bool { return !slices.Contains(all, p) }) {
				t.Errorf("break after %d: yielded %v, want distinct edges of %v", limit, got, all)
			}
		}
		// The sequence can be walked again.
		seq := g.Neighbors(1)
		for range 2 {
			n := 0
			for range seq {
				n++
			}
			if n != 4 {
				t.Errorf("walk of Neighbors(1) yielded %d pairs, want 4", n)
			}
		}
	})

	t.Run("NeighborsIsLazy", func(t *testing.T) {
		g := newGraph(3)
		g.AddEdge(0, 1, 1)
		first, last := g.Neighbors(0), g.Neighbors(2)
		// A walk sees the graph as it is when the walk starts.
		g.AddEdge(0, 2, 2)
		g.AddEdge(2, 2, 3)
		if got, want := sortedPairs(first), []pair{{1, 1}, {2, 2}}; !slices.Equal(got, want) {
			t.Errorf("walk of Neighbors(0) after AddEdge = %v, want %v", got, want)
		}
		if got, want := sortedPairs(last), []pair{{2, 3}}; !slices.Equal(got, want) {
			t.Errorf("walk of Neighbors(2) after AddEdge = %v, want %v", got, want)
		}
		// A vertex removed by Clear is out of range when the walk starts.
		g.Clear()
		mustPanic(t, "walk of Neighbors(0) after Clear", outOfRange, func() { sortedPairs(first) })
		g.AddVertex()
		if got := sortedPairs(first); len(got) != 0 {
			t.Errorf("walk of Neighbors(0) after Clear and AddVertex = %v, want none", got)
		}
		mustPanic(t, "walk of Neighbors(2) after Clear and AddVertex", outOfRange, func() { sortedPairs(last) })
	})

	t.Run("String", func(t *testing.T) {
		tests := []struct {
			n     int
			edges []edge
			want  string
		}{
			{0, nil, "map[]"},
			{1, nil, "map[0:map[]]"},
			{3, nil, "map[0:map[] 1:map[] 2:map[]]"},
			{1, []edge{{0, 0, 7}}, "map[0:map[0:7]]"},
			// Edges added in ascending order print the same in every implementation.
			{3, []edge{{0, 1, 5}, {0, 2, 7}, {1, 1, -1}, {2, 0, 0}}, "map[0:map[1:5 2:7] 1:map[1:-1] 2:map[0:0]]"},
		}
		for _, tt := range tests {
			g := newGraph(tt.n)
			for _, e := range tt.edges {
				g.AddEdge(e.from, e.to, e.weight)
			}
			if got := g.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
			if got := fmt.Sprint(g); got != tt.want {
				t.Errorf("fmt.Sprint = %q, want %q", got, tt.want)
			}
		}
	})

	t.Run("RandomDifferential", func(t *testing.T) {
		runGraphOps(t, newGraph(0), randomOps(1<<14), nil)
	})
}

// init gives every vertex of m an empty map and returns m.
func (m graphModel) init() graphModel {
	for v := range m {
		m[v] = map[int]int{}
	}
	return m
}

// randomOps returns n pseudo-random bytes for runGraphOps.
func randomOps(n int) []byte {
	rng := rand.New(rand.NewPCG(1, 2))
	ops := make([]byte, n)
	for i := range ops {
		ops[i] = byte(rng.Uint32())
	}
	return ops
}

// runGraphOps decodes data into operations, runs each on g, an empty graph,
// and on a graphModel, and fails at the first result that differs. Each
// operation is an opcode byte followed by its arguments. A vertex argument is
// a byte modulo Len+1, so that it is sometimes out of range, and then the
// operation must panic and leave g unchanged. After each step Len is compared,
// then check runs when it is not nil. AddVertex is skipped once g has
// maxOpsVertices vertices: the checks walk the whole graph after every step,
// in O(V²) for a matrix, and small graphs already reach every case.
func runGraphOps(t *testing.T, g Graph[int], data []byte, check func(m graphModel)) {
	t.Helper()
	var m graphModel
	next := func() byte {
		if len(data) == 0 {
			return 0
		}
		b := data[0]
		data = data[1:]
		return b
	}
	vertex := func() int { return int(next()) % (len(m) + 1) }
	valid := func(vs ...int) bool {
		return !slices.ContainsFunc(vs, func(v int) bool { return v >= len(m) })
	}
	for step := 0; len(data) > 0; step++ {
		switch op := next() % 16; {
		case op < 4:
			if len(m) == maxOpsVertices {
				break
			}
			if got := g.AddVertex(); got != len(m) {
				t.Fatalf("step %d: AddVertex() = %d, want %d", step, got, len(m))
			}
			m = append(m, map[int]int{})
		case op < 9:
			from, to, w := vertex(), vertex(), int(int8(next()))
			if !valid(from, to) {
				mustPanic(t, fmt.Sprintf("step %d: AddEdge(%d, %d)", step, from, to), outOfRange, func() { g.AddEdge(from, to, w) })
				break
			}
			g.AddEdge(from, to, w)
			m[from][to] = w
		case op < 11:
			from, to := vertex(), vertex()
			if !valid(from, to) {
				mustPanic(t, fmt.Sprintf("step %d: RemoveEdge(%d, %d)", step, from, to), outOfRange, func() { g.RemoveEdge(from, to) })
				break
			}
			_, want := m[from][to]
			delete(m[from], to)
			if got := g.RemoveEdge(from, to); got != want {
				t.Fatalf("step %d: RemoveEdge(%d, %d) = %t, want %t", step, from, to, got, want)
			}
		case op < 13:
			from, to := vertex(), vertex()
			if !valid(from, to) {
				mustPanic(t, fmt.Sprintf("step %d: HasEdge(%d, %d)", step, from, to), outOfRange, func() { g.HasEdge(from, to) })
				break
			}
			if _, want := m[from][to]; g.HasEdge(from, to) != want {
				t.Fatalf("step %d: HasEdge(%d, %d) = %t, want %t", step, from, to, !want, want)
			}
		case op < 15:
			v, limit := vertex(), int(next()%8) // limit 0 walks every neighbor
			if !valid(v) {
				mustPanic(t, fmt.Sprintf("step %d: Neighbors(%d)", step, v), outOfRange, func() { g.Neighbors(v) })
				break
			}
			var got []pair
			for to, w := range g.Neighbors(v) {
				got = append(got, pair{to, w})
				if len(got) == limit {
					break
				}
			}
			want := m.neighbors(v)
			if limit > 0 {
				// Only some neighbors were yielded: each must be a distinct edge.
				for i, p := range got {
					if w, ok := m[v][p.to]; !ok || w != p.weight || slices.ContainsFunc(got[:i], func(q pair) bool { return q.to == p.to }) {
						t.Fatalf("step %d: Neighbors(%d) stopped after %d yielded %v, edges are %v", step, v, limit, got, want)
					}
				}
				want = want[:min(limit, len(want))]
			}
			slices.SortFunc(got, comparePairs)
			if len(got) != len(want) || (limit == 0 && !slices.Equal(got, want)) {
				t.Fatalf("step %d: Neighbors(%d) with limit %d = %v, want %v", step, v, limit, got, want)
			}
		default:
			if next()%4 == 0 { // Clear undoes everything: keep it rare
				g.Clear()
				m = nil
			}
		}
		if n := g.Len(); n != len(m) {
			t.Fatalf("step %d: Len() = %d, want %d", step, n, len(m))
		}
		if check != nil {
			check(m)
		}
	}
	checkAgainst(t, g, m)
}
