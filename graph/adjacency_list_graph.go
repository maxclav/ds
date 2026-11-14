package graph

import (
	"iter"
	"slices"

	"github.com/maxclav/ds/container"
)

var _ Graph[int] = (*AdjacencyListGraph[int])(nil)

// AdjacencyListGraph is a Graph that keeps, for each vertex, the list of the
// edges leaving it: the vertex each one leads to and its weight. It uses
// O(V + E) memory and walks the neighbors of a vertex in O(degree), which
// suits sparse graphs, but finding one edge scans its source's whole list.
// The zero value is an empty graph ready to use.
type AdjacencyListGraph[W any] struct {
	adj   [][]listEdge[W] // adj[v] holds the edges leaving v, in insertion order
	edges int
}

// listEdge is one entry of an adjacency list: the edge to vertex to.
type listEdge[W any] struct {
	to     int
	weight W
}

// NewAdjacencyListGraph returns a graph of n vertices, numbered 0 to n-1, and
// no edges. It panics when n is negative. It runs in O(n).
func NewAdjacencyListGraph[W any](n int) *AdjacencyListGraph[W] {
	if n < 0 {
		panic("graph: negative vertex count")
	}
	return &AdjacencyListGraph[W]{adj: make([][]listEdge[W], n)}
}

// Len returns the number of vertices. It runs in O(1).
func (g *AdjacencyListGraph[W]) Len() int { return len(g.adj) }

// EdgeCount returns the number of edges. It runs in O(1).
func (g *AdjacencyListGraph[W]) EdgeCount() int { return g.edges }

// Clear removes every vertex and edge. It runs in O(1).
func (g *AdjacencyListGraph[W]) Clear() {
	g.adj = nil
	g.edges = 0
}

// AddVertex adds a vertex with no edges and returns its number, which is the
// previous Len. It runs in amortized O(1).
func (g *AdjacencyListGraph[W]) AddVertex() int {
	g.adj = append(g.adj, nil)
	return len(g.adj) - 1
}

// AddEdge adds the edge from -> to with weight, or replaces the weight of
// that edge when it exists. It panics when from or to is not a vertex. It
// runs in O(degree(from)): the list is scanned for an existing edge.
func (g *AdjacencyListGraph[W]) AddEdge(from, to int, weight W) {
	if i := g.index(from, to); i >= 0 {
		g.adj[from][i].weight = weight
		return
	}
	g.adj[from] = append(g.adj[from], listEdge[W]{to, weight})
	g.edges++
}

// RemoveEdge removes the edge from -> to and reports whether it was present.
// The other edges leaving from keep their order. It panics when from or to is
// not a vertex. It runs in O(degree(from)).
func (g *AdjacencyListGraph[W]) RemoveEdge(from, to int) bool {
	i := g.index(from, to)
	if i < 0 {
		return false
	}
	// slices.Delete also zeroes the slot freed at the end, so the GC can
	// collect what the removed weight referenced.
	g.adj[from] = slices.Delete(g.adj[from], i, i+1)
	g.edges--
	return true
}

// HasEdge reports whether the edge from -> to exists. It panics when from or
// to is not a vertex. It runs in O(degree(from)).
func (g *AdjacencyListGraph[W]) HasEdge(from, to int) bool { return g.index(from, to) >= 0 }

// Neighbors yields each vertex that an edge leaves v for, with that edge's
// weight, in the order the edges were added (replacing a weight keeps the
// edge's place). It panics when v is not a vertex, both when it is called and
// when a walk starts (Clear may have removed v since). A full walk runs in
// O(degree(v)). The graph must not change during the walk.
func (g *AdjacencyListGraph[W]) Neighbors(v int) iter.Seq2[int, W] {
	g.check(v)
	return func(yield func(int, W) bool) {
		g.check(v)
		for _, e := range g.adj[v] {
			if !yield(e.to, e.weight) {
				return
			}
		}
	}
}

// String lists each vertex with its neighbors and weights, like fmt prints a
// map[int]map[int]W but with the neighbors in insertion order:
// map[0:map[1:5 2:3] 1:map[] 2:map[0:3]]. It runs in O(V + E).
func (g *AdjacencyListGraph[W]) String() string {
	return container.String2(func(yield func(int, string) bool) {
		for v := range g.adj {
			if !yield(v, container.String2(g.Neighbors(v))) {
				return
			}
		}
	})
}

// index returns the position of the edge from -> to in from's list, or -1
// when there is no such edge. It panics when from or to is not a vertex.
func (g *AdjacencyListGraph[W]) index(from, to int) int {
	g.check(from)
	g.check(to)
	return slices.IndexFunc(g.adj[from], func(e listEdge[W]) bool { return e.to == to })
}

// check panics when v is not a vertex.
func (g *AdjacencyListGraph[W]) check(v int) {
	if v < 0 || v >= len(g.adj) {
		panic("graph: vertex out of range")
	}
}
