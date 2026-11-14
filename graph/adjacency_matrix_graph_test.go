package graph

import (
	"slices"
	"testing"
)

func TestAdjacencyMatrixGraph(t *testing.T) {
	t.Run("New", func(t *testing.T) {
		testGraph(t, func(n int) Graph[int] { return NewAdjacencyMatrixGraph[int](n) })
	})
	t.Run("ZeroValue", func(t *testing.T) {
		testGraph(t, func(n int) Graph[int] {
			var g AdjacencyMatrixGraph[int]
			for range n {
				g.AddVertex()
			}
			return &g
		})
	})
}

func TestNewAdjacencyMatrixGraph(t *testing.T) {
	for _, n := range []int{0, 1, 7} {
		g := NewAdjacencyMatrixGraph[int](n)
		if got := g.Len(); got != n {
			t.Errorf("NewAdjacencyMatrixGraph(%d).Len() = %d", n, got)
		}
		if got := g.EdgeCount(); got != 0 {
			t.Errorf("NewAdjacencyMatrixGraph(%d).EdgeCount() = %d, want 0", n, got)
		}
		if g.capacity != n {
			t.Errorf("NewAdjacencyMatrixGraph(%d) capacity = %d, want %d", n, g.capacity, n)
		}
		g.checkInvariants(t)
	}
	mustPanic(t, "NewAdjacencyMatrixGraph(-1)", "graph: negative vertex count", func() { NewAdjacencyMatrixGraph[int](-1) })
}

func TestAdjacencyMatrixGraphNeighborsOrder(t *testing.T) {
	tests := []struct {
		name  string
		edges []edge // added to a graph of 5 vertices
		v     int
		want  []pair
	}{
		{"ascending whatever the insertion order", []edge{{0, 3, 1}, {0, 1, 2}, {0, 4, 3}, {0, 2, 4}}, 0, []pair{{1, 2}, {2, 4}, {3, 1}, {4, 3}}},
		{"self loop in its place", []edge{{2, 4, 1}, {2, 2, 2}, {2, 0, 3}}, 2, []pair{{0, 3}, {2, 2}, {4, 1}}},
		{"replaced weight", []edge{{1, 3, 1}, {1, 0, 2}, {1, 3, 7}}, 1, []pair{{0, 2}, {3, 7}}},
		{"other rows ignored", []edge{{0, 1, 1}, {1, 0, 2}, {4, 4, 3}}, 3, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewAdjacencyMatrixGraph[int](5)
			for _, e := range tt.edges {
				g.AddEdge(e.from, e.to, e.weight)
			}
			if got := neighbors(g, tt.v); !slices.Equal(got, tt.want) {
				t.Errorf("Neighbors(%d) = %v, want %v", tt.v, got, tt.want)
			}
			g.checkInvariants(t)
		})
	}
}

func TestAdjacencyMatrixGraphGrowth(t *testing.T) {
	// From the zero value, the capacity doubles each time the matrix is full.
	var g AdjacencyMatrixGraph[int]
	wantCapacity := []int{1, 2, 4, 4, 8, 8, 8, 8, 16}
	for i, want := range wantCapacity {
		v := g.AddVertex()
		if g.capacity != want {
			t.Fatalf("after %d AddVertex: capacity = %d, want %d", i+1, g.capacity, want)
		}
		// Link the new vertex to every older one, both ways, so each growth
		// has edges to copy.
		for u := range v {
			g.AddEdge(u, v, 10*u+v)
			g.AddEdge(v, u, 10*v+u)
		}
		g.checkInvariants(t)
	}
	n := len(wantCapacity)
	for u := range n {
		for v := range n {
			if got, want := g.HasEdge(u, v), u != v; got != want {
				t.Fatalf("HasEdge(%d, %d) = %t, want %t", u, v, got, want)
			}
		}
		want := make([]pair, 0, n-1)
		for v := range n {
			if v != u {
				want = append(want, pair{v, 10*u + v})
			}
		}
		if got := neighbors(&g, u); !slices.Equal(got, want) {
			t.Fatalf("Neighbors(%d) = %v, want %v", u, got, want)
		}
	}
	if got, want := g.EdgeCount(), n*(n-1); got != want {
		t.Errorf("EdgeCount() = %d, want %d", got, want)
	}

	// A graph built with n vertices grows from capacity n, and keeps its edges.
	h := NewAdjacencyMatrixGraph[int](3)
	h.AddEdge(0, 2, 1)
	h.AddEdge(2, 1, 2)
	h.AddEdge(2, 2, 3)
	h.AddVertex()
	if h.capacity != 6 {
		t.Errorf("capacity after NewAdjacencyMatrixGraph(3) and AddVertex = %d, want 6", h.capacity)
	}
	h.checkInvariants(t)
	checkAgainst(t, h, graphModel{{2: 1}, {}, {1: 2, 2: 3}, {}})
}

func TestAdjacencyMatrixGraphEdgeCount(t *testing.T) {
	g := NewAdjacencyMatrixGraph[int](3)
	steps := []struct {
		name string
		do   func()
		want int
	}{
		{"new", func() {}, 0},
		{"AddEdge", func() { g.AddEdge(0, 1, 1) }, 1},
		{"AddEdge in the other direction", func() { g.AddEdge(1, 0, 1) }, 2},
		{"AddEdge self loop", func() { g.AddEdge(2, 2, 1) }, 3},
		{"AddEdge with a zero weight", func() { g.AddEdge(2, 0, 0) }, 4},
		{"AddEdge replacing a weight", func() { g.AddEdge(0, 1, 5) }, 4},
		{"RemoveEdge", func() { g.RemoveEdge(0, 1) }, 3},
		{"RemoveEdge of a missing edge", func() { g.RemoveEdge(0, 1) }, 3},
		{"AddVertex", func() { g.AddVertex() }, 3},
		{"Clear", func() { g.Clear() }, 0},
	}
	for _, s := range steps {
		s.do()
		if n := g.EdgeCount(); n != s.want {
			t.Fatalf("after %s: EdgeCount() = %d, want %d", s.name, n, s.want)
		}
		g.checkInvariants(t)
	}
}

func TestAdjacencyMatrixGraphString(t *testing.T) {
	g := NewAdjacencyMatrixGraph[int](3)
	g.AddEdge(0, 2, 1)
	g.AddEdge(0, 1, 2)
	g.AddEdge(2, 0, 3)
	if got, want := g.String(), "map[0:map[1:2 2:1] 1:map[] 2:map[0:3]]"; got != want {
		t.Errorf("String() = %q, want %q (neighbors in ascending order)", got, want)
	}

	labels := NewAdjacencyMatrixGraph[string](2)
	labels.AddEdge(0, 1, "road")
	labels.AddEdge(1, 0, "rail")
	if got, want := labels.String(), "map[0:map[1:road] 1:map[0:rail]]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestAdjacencyMatrixGraphDropsReferences(t *testing.T) {
	g := NewAdjacencyMatrixGraph[*int](2)
	g.AddEdge(0, 1, new(int))
	g.RemoveEdge(0, 1)
	if c := g.cells[1]; c != (matrixCell[*int]{}) {
		t.Errorf("cell after RemoveEdge = %+v, want zero", c)
	}
	g.AddEdge(1, 1, new(int))
	g.Clear()
	if g.cells != nil || g.capacity != 0 {
		t.Errorf("after Clear: cells = %v, capacity = %d, want nil and 0", g.cells, g.capacity)
	}
}

func TestAdjacencyMatrixGraphRandom(t *testing.T) {
	g := NewAdjacencyMatrixGraph[int](0)
	runGraphOps(t, g, randomOps(1<<15), matrixGraphCheck(t, g))
}

// matrixGraphCheck returns a runGraphOps check that verifies the invariants of
// g, its EdgeCount and its String, which lists every edge in ascending order.
func matrixGraphCheck(t *testing.T, g *AdjacencyMatrixGraph[int]) func(graphModel) {
	return func(m graphModel) {
		t.Helper()
		g.checkInvariants(t)
		if got, want := g.EdgeCount(), m.edgeCount(); got != want {
			t.Fatalf("EdgeCount() = %d, want %d", got, want)
		}
		if got, want := g.String(), m.String(); got != want {
			t.Fatalf("String() = %q, want %q", got, want)
		}
	}
}

// checkInvariants fails the test unless the matrix is capacity x capacity with
// room for the n vertices, edges counts the present cells, and every cell that
// holds no edge is zero (so a new vertex starts with no edges and a removed
// weight is not kept alive). W must be comparable.
func (g *AdjacencyMatrixGraph[W]) checkInvariants(t testing.TB) {
	t.Helper()
	if len(g.cells) != g.capacity*g.capacity {
		t.Fatalf("%d cells, want capacity² = %d", len(g.cells), g.capacity*g.capacity)
	}
	if g.n < 0 || g.n > g.capacity {
		t.Fatalf("%d vertices for a capacity of %d", g.n, g.capacity)
	}
	edges := 0
	for i, c := range g.cells {
		from, to := i/g.capacity, i%g.capacity
		switch {
		case !c.present && any(c) != any(matrixCell[W]{}):
			t.Fatalf("cell (%d, %d) holds no edge but is %+v, want zero", from, to, c)
		case c.present && (from >= g.n || to >= g.n):
			t.Fatalf("edge %d -> %d is outside the %d vertices", from, to, g.n)
		case c.present:
			edges++
		}
	}
	if edges != g.edges {
		t.Fatalf("edges = %d, but the matrix holds %d", g.edges, edges)
	}
}
