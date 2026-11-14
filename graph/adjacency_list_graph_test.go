package graph

import (
	"slices"
	"testing"
)

func TestAdjacencyListGraph(t *testing.T) {
	t.Run("New", func(t *testing.T) {
		testGraph(t, func(n int) Graph[int] { return NewAdjacencyListGraph[int](n) })
	})
	t.Run("ZeroValue", func(t *testing.T) {
		testGraph(t, func(n int) Graph[int] {
			var g AdjacencyListGraph[int]
			for range n {
				g.AddVertex()
			}
			return &g
		})
	})
}

func TestNewAdjacencyListGraph(t *testing.T) {
	for _, n := range []int{0, 1, 7} {
		g := NewAdjacencyListGraph[int](n)
		if got := g.Len(); got != n {
			t.Errorf("NewAdjacencyListGraph(%d).Len() = %d", n, got)
		}
		if got := g.EdgeCount(); got != 0 {
			t.Errorf("NewAdjacencyListGraph(%d).EdgeCount() = %d, want 0", n, got)
		}
		g.checkInvariants(t)
	}
	mustPanic(t, "NewAdjacencyListGraph(-1)", "graph: negative vertex count", func() { NewAdjacencyListGraph[int](-1) })
}

func TestAdjacencyListGraphNeighborsOrder(t *testing.T) {
	tests := []struct {
		name    string
		edges   []edge // added to vertex 0 of a graph of 4 vertices
		removed []int  // then the edges from 0 to these are removed
		want    []pair
	}{
		{"insertion order", []edge{{0, 3, 1}, {0, 1, 2}, {0, 2, 3}}, nil, []pair{{3, 1}, {1, 2}, {2, 3}}},
		{"replacing keeps the place", []edge{{0, 3, 1}, {0, 1, 2}, {0, 3, 9}}, nil, []pair{{3, 9}, {1, 2}}},
		{"self loop", []edge{{0, 2, 1}, {0, 0, 2}, {0, 1, 3}}, nil, []pair{{2, 1}, {0, 2}, {1, 3}}},
		{"removing keeps the others' order", []edge{{0, 3, 1}, {0, 1, 2}, {0, 2, 3}}, []int{1}, []pair{{3, 1}, {2, 3}}},
		{"remove the first", []edge{{0, 3, 1}, {0, 1, 2}, {0, 2, 3}}, []int{3}, []pair{{1, 2}, {2, 3}}},
		{"remove the last", []edge{{0, 3, 1}, {0, 1, 2}, {0, 2, 3}}, []int{2}, []pair{{3, 1}, {1, 2}}},
		{"remove them all", []edge{{0, 3, 1}, {0, 1, 2}}, []int{1, 3}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewAdjacencyListGraph[int](4)
			for _, e := range tt.edges {
				g.AddEdge(e.from, e.to, e.weight)
			}
			for _, to := range tt.removed {
				if !g.RemoveEdge(0, to) {
					t.Fatalf("RemoveEdge(0, %d) = false, want true", to)
				}
			}
			if got := neighbors(g, 0); !slices.Equal(got, tt.want) {
				t.Errorf("Neighbors(0) = %v, want %v", got, tt.want)
			}
			if got := g.EdgeCount(); got != len(tt.want) {
				t.Errorf("EdgeCount() = %d, want %d", got, len(tt.want))
			}
			g.checkInvariants(t)
		})
	}

	// An edge removed then added again goes to the end of the list.
	g := NewAdjacencyListGraph[int](3)
	g.AddEdge(0, 1, 1)
	g.AddEdge(0, 2, 2)
	g.RemoveEdge(0, 1)
	g.AddEdge(0, 1, 3)
	if got, want := neighbors(g, 0), []pair{{2, 2}, {1, 3}}; !slices.Equal(got, want) {
		t.Errorf("Neighbors(0) after remove and add again = %v, want %v", got, want)
	}
}

func TestAdjacencyListGraphEdgeCount(t *testing.T) {
	g := NewAdjacencyListGraph[int](3)
	steps := []struct {
		name string
		do   func()
		want int
	}{
		{"new", func() {}, 0},
		{"AddEdge", func() { g.AddEdge(0, 1, 1) }, 1},
		{"AddEdge in the other direction", func() { g.AddEdge(1, 0, 1) }, 2},
		{"AddEdge self loop", func() { g.AddEdge(2, 2, 1) }, 3},
		{"AddEdge replacing a weight", func() { g.AddEdge(0, 1, 5) }, 3},
		{"RemoveEdge", func() { g.RemoveEdge(0, 1) }, 2},
		{"RemoveEdge of a missing edge", func() { g.RemoveEdge(0, 1) }, 2},
		{"AddVertex", func() { g.AddVertex() }, 2},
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

func TestAdjacencyListGraphString(t *testing.T) {
	g := NewAdjacencyListGraph[int](3)
	g.AddEdge(0, 2, 1)
	g.AddEdge(0, 1, 2)
	g.AddEdge(2, 0, 3)
	if got, want := g.String(), "map[0:map[2:1 1:2] 1:map[] 2:map[0:3]]"; got != want {
		t.Errorf("String() = %q, want %q (neighbors in insertion order)", got, want)
	}

	labels := NewAdjacencyListGraph[string](2)
	labels.AddEdge(0, 1, "road")
	labels.AddEdge(1, 0, "rail")
	if got, want := labels.String(), "map[0:map[1:road] 1:map[0:rail]]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestAdjacencyListGraphDropsReferences(t *testing.T) {
	a, b, c := new(int), new(int), new(int)
	g := NewAdjacencyListGraph[*int](4)
	g.AddEdge(0, 1, a)
	g.AddEdge(0, 2, b)
	g.AddEdge(0, 3, c)
	g.RemoveEdge(0, 1)
	// The slot freed at the end of the list must not keep c alive.
	if tail := g.adj[0][:3][2]; tail != (listEdge[*int]{}) {
		t.Errorf("slot freed by RemoveEdge = %+v, want zero", tail)
	}
	g.Clear()
	if g.adj != nil {
		t.Errorf("adjacency lists after Clear = %v, want nil", g.adj)
	}
}

func TestAdjacencyListGraphRandom(t *testing.T) {
	g := NewAdjacencyListGraph[int](0)
	runGraphOps(t, g, randomOps(1<<15), listGraphCheck(t, g))
}

// listGraphCheck returns a runGraphOps check that verifies the invariants of g
// and its EdgeCount.
func listGraphCheck(t *testing.T, g *AdjacencyListGraph[int]) func(graphModel) {
	return func(m graphModel) {
		t.Helper()
		g.checkInvariants(t)
		if got, want := g.EdgeCount(), m.edgeCount(); got != want {
			t.Fatalf("EdgeCount() = %d, want %d", got, want)
		}
	}
}

// checkInvariants fails the test unless every edge leads to a vertex, no list
// holds the same target twice, and edges counts the list entries.
func (g *AdjacencyListGraph[W]) checkInvariants(t testing.TB) {
	t.Helper()
	edges := 0
	for from, out := range g.adj {
		seen := make(map[int]bool, len(out))
		for _, e := range out {
			if e.to < 0 || e.to >= len(g.adj) {
				t.Fatalf("edge %d -> %d leads out of the %d vertices", from, e.to, len(g.adj))
			}
			if seen[e.to] {
				t.Fatalf("edge %d -> %d is listed twice", from, e.to)
			}
			seen[e.to] = true
		}
		edges += len(out)
	}
	if edges != g.edges {
		t.Fatalf("edges = %d, but the lists hold %d", g.edges, edges)
	}
}
