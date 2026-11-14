package graph

import (
	"iter"

	"github.com/maxclav/ds/container"
)

var _ Graph[int] = (*AdjacencyMatrixGraph[int])(nil)

// AdjacencyMatrixGraph is a Graph stored as a V x V matrix: the cell at row
// from, column to holds the weight of the edge from -> to and a flag saying
// whether that edge exists. Finding, adding or removing an edge is O(1), but
// the matrix uses O(V²) memory and walking the neighbors of a vertex scans its
// whole row in O(V), which suits dense graphs. The zero value is an empty
// graph ready to use.
type AdjacencyMatrixGraph[W any] struct {
	// cells is a capacity x capacity matrix stored row by row: the cell of the
	// edge from -> to is at from*capacity + to. Only the top-left n x n block
	// is in use; the cells outside it stay zero, so a new vertex has no edges.
	cells    []matrixCell[W]
	capacity int
	n        int // number of vertices
	edges    int
}

// matrixCell is one entry of the matrix: the edge's weight, and whether the
// edge exists (a zero weight alone could not tell).
type matrixCell[W any] struct {
	weight  W
	present bool
}

// NewAdjacencyMatrixGraph returns a graph of n vertices, numbered 0 to n-1,
// and no edges. It panics when n is negative. It runs in O(n²).
func NewAdjacencyMatrixGraph[W any](n int) *AdjacencyMatrixGraph[W] {
	if n < 0 {
		panic("graph: negative vertex count")
	}
	g := &AdjacencyMatrixGraph[W]{}
	g.grow(n)
	g.n = n
	return g
}

// Len returns the number of vertices. It runs in O(1).
func (g *AdjacencyMatrixGraph[W]) Len() int { return g.n }

// EdgeCount returns the number of edges. It runs in O(1).
func (g *AdjacencyMatrixGraph[W]) EdgeCount() int { return g.edges }

// Clear removes every vertex and edge and frees the matrix. It runs in O(1).
func (g *AdjacencyMatrixGraph[W]) Clear() {
	*g = AdjacencyMatrixGraph[W]{}
}

// AddVertex adds a vertex with no edges and returns its number, which is the
// previous Len. When the matrix is full it is copied into one twice as wide,
// in O(V²); that happens once every V additions, so AddVertex runs in
// amortized O(V).
func (g *AdjacencyMatrixGraph[W]) AddVertex() int {
	if g.n == g.capacity {
		g.grow(max(1, 2*g.capacity))
	}
	g.n++
	return g.n - 1
}

// AddEdge adds the edge from -> to with weight, or replaces the weight of
// that edge when it exists. It panics when from or to is not a vertex. It
// runs in O(1).
func (g *AdjacencyMatrixGraph[W]) AddEdge(from, to int, weight W) {
	c := g.cell(from, to)
	if !c.present {
		g.edges++
	}
	*c = matrixCell[W]{weight, true}
}

// RemoveEdge removes the edge from -> to and reports whether it was present.
// It panics when from or to is not a vertex. It runs in O(1).
func (g *AdjacencyMatrixGraph[W]) RemoveEdge(from, to int) bool {
	c := g.cell(from, to)
	if !c.present {
		return false
	}
	*c = matrixCell[W]{} // the zero weight lets the GC collect what it referenced
	g.edges--
	return true
}

// HasEdge reports whether the edge from -> to exists. It panics when from or
// to is not a vertex. It runs in O(1).
func (g *AdjacencyMatrixGraph[W]) HasEdge(from, to int) bool { return g.cell(from, to).present }

// Neighbors yields each vertex that an edge leaves v for, with that edge's
// weight, in ascending vertex order. It panics when v is not a vertex, both
// when it is called and when a walk starts (Clear may have removed v since). A
// full walk runs in O(V), whatever the degree of v: the whole row is scanned.
// The graph must not change during the walk.
func (g *AdjacencyMatrixGraph[W]) Neighbors(v int) iter.Seq2[int, W] {
	g.check(v)
	return func(yield func(int, W) bool) {
		g.check(v)
		row := g.cells[v*g.capacity : v*g.capacity+g.n]
		for to, c := range row {
			if c.present && !yield(to, c.weight) {
				return
			}
		}
	}
}

// String lists each vertex with its neighbors and weights, like fmt prints a
// map[int]map[int]W: map[0:map[1:5 2:3] 1:map[] 2:map[0:3]]. It runs in
// O(V²).
func (g *AdjacencyMatrixGraph[W]) String() string {
	return container.String2(func(yield func(int, string) bool) {
		for v := range g.n {
			if !yield(v, container.String2(g.Neighbors(v))) {
				return
			}
		}
	})
}

// grow copies the matrix into a new one of the given capacity, which must be
// at least n, and leaves the new cells zero.
func (g *AdjacencyMatrixGraph[W]) grow(capacity int) {
	cells := make([]matrixCell[W], capacity*capacity)
	for from := range g.n {
		copy(cells[from*capacity:], g.cells[from*g.capacity:from*g.capacity+g.n])
	}
	g.cells, g.capacity = cells, capacity
}

// cell returns the cell of the edge from -> to. It panics when from or to is
// not a vertex.
func (g *AdjacencyMatrixGraph[W]) cell(from, to int) *matrixCell[W] {
	g.check(from)
	g.check(to)
	return &g.cells[from*g.capacity+to]
}

// check panics when v is not a vertex.
func (g *AdjacencyMatrixGraph[W]) check(v int) {
	if v < 0 || v >= g.n {
		panic("graph: vertex out of range")
	}
}
