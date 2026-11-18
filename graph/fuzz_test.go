package graph

import (
	"math/rand/v2"
	"testing"
)

// maxFuzzInput caps the bytes a fuzz input is read from. The checks walk the
// whole graph after every step (the whole matrix for AdjacencyMatrixGraph),
// so long inputs cost quadratic time or worse, and a thousand bytes already
// reach maxOpsVertices.
const maxFuzzInput = 1 << 10

// fuzzOps returns data cut to maxFuzzInput bytes.
func fuzzOps(data []byte) []byte { return data[:min(len(data), maxFuzzInput)] }

// addFuzzSeeds gives the fuzz targets short programs that reach every
// operation of runGraphOps, so the targets also run as normal tests. The
// opcodes used are 0 AddVertex, 4 AddEdge from to weight, 9 RemoveEdge from
// to, 11 HasEdge from to, 13 Neighbors v limit and 15 Clear (when its
// argument is 0).
func addFuzzSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{
		0, 0, 0, // three vertices
		4, 0, 1, 5, 4, 0, 2, 255, 4, 0, 1, 7, 4, 1, 1, 9, // edges, a replaced weight, a self loop
		11, 0, 1, 11, 1, 0, // HasEdge both ways
		13, 0, 0, 13, 0, 1, // Neighbors, all then stopped after one
		9, 0, 1, 9, 0, 1, // RemoveEdge twice
		4, 0, 3, 1, 13, 3, 0, 11, 3, 3, 9, 1, 3, // vertex 3 is out of range
		15, 0, 0, 11, 0, 0, // Clear, then reuse
	})
	f.Add([]byte{0, 4, 0, 0, 0, 0, 0, 0, 4, 3, 2, 1, 0, 4, 0, 3, 8, 13, 0, 2, 15, 1, 13, 0, 0}) // growth with edges
	f.Add(randomOps(512))
}

func FuzzAdjacencyListGraph(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		g := NewAdjacencyListGraph[int](0)
		runGraphOps(t, g, fuzzOps(data), listGraphCheck(t, g))
	})
}

func FuzzAdjacencyMatrixGraph(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		g := NewAdjacencyMatrixGraph[int](0)
		runGraphOps(t, g, fuzzOps(data), matrixGraphCheck(t, g))
	})
}

const (
	// maxTraversalVertices caps the vertices of a decoded traversalCase:
	// small graphs already reach every case, and stay dense.
	maxTraversalVertices = 24
	// maxTraversalEdges caps the edge byte pairs read from one input.
	maxTraversalEdges = 96
)

// Shapes of the graph a traversalCase is decoded into.
const (
	shapeDirected   = iota // each edge as decoded
	shapeUndirected        // each edge also added the other way
	shapeShuffled          // acyclic: edges lead forward in a shuffled vertex order
	shapeAscending         // acyclic: edges lead to a higher vertex
)

// decodeTraversal turns data into a traversalCase. Byte 0 gives the vertex
// count, from 0 to maxTraversalVertices; byte 1 the start, which is out of
// range one time in n+1; byte 2 the limit, from 0 to 7; byte 3 the shape, and
// for shapeShuffled the order. Each following pair of bytes is an edge, its
// vertices taken modulo n; the acyclic shapes drop self loops.
func decodeTraversal(data []byte) traversalCase {
	at := func(i int) int {
		if i < len(data) {
			return int(data[i])
		}
		return 0
	}
	c := traversalCase{n: at(0) % (maxTraversalVertices + 1)}
	c.start, c.limit = at(1)%(c.n+1), at(2)%8
	shape := at(3) % 4
	rank := make([]int, c.n) // the acyclic shapes lead edges to a higher rank
	for v := range rank {
		rank[v] = v
	}
	if shape == shapeShuffled {
		rand.New(rand.NewPCG(uint64(at(3)), 0)).Shuffle(c.n, func(i, j int) { rank[i], rank[j] = rank[j], rank[i] })
	}
	for i := 4; c.n > 0 && i+1 < len(data) && i < 4+2*maxTraversalEdges; i += 2 {
		from, to := int(data[i])%c.n, int(data[i+1])%c.n
		switch {
		case shape == shapeUndirected:
			c.edges = append(c.edges, [2]int{from, to}, [2]int{to, from})
		case shape == shapeDirected:
			c.edges = append(c.edges, [2]int{from, to})
		case from != to:
			c.edges = append(c.edges, [2]int{rank[min(from, to)], rank[max(from, to)]})
		}
	}
	return c
}

// addTraversalSeeds gives the traversal fuzz targets short inputs of every
// shape (see decodeTraversal), so the targets also run as normal tests, and
// long pseudo-random ones.
func addTraversalSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{1, 0, 0, shapeDirected})                                                          // one vertex, no edge
	f.Add([]byte{3, 3, 0, shapeDirected, 0, 1})                                                    // start out of range
	f.Add([]byte{6, 0, 0, shapeDirected, 0, 1, 0, 2, 1, 3, 2, 4, 3, 5, 1, 2, 4, 4, 5, 0})          // a self loop, a cycle
	f.Add([]byte{6, 2, 3, shapeUndirected, 0, 1, 1, 2, 3, 4, 2, 2})                                // two components, stopped after 3
	f.Add([]byte{7, 0, 0, shapeShuffled + 4, 0, 1, 0, 2, 1, 3, 3, 4, 5, 1, 6, 6, 2, 3})            // acyclic
	f.Add([]byte{6, 1, 2, shapeAscending, 5, 0, 4, 1, 3, 2, 0, 1, 0, 1, 2, 5})                     // acyclic, a repeated edge
	f.Add([]byte{3, 0, 0, shapeDirected, 0, 1, 1, 0, 1, 2, 2, 2, 0, 2, 2, 1, 1, 1, 0, 0, 2, 0, 1}) // complete
	for shape := range byte(4) {
		data := randomOps(4 + 2*maxTraversalEdges)
		data[0], data[3] = maxTraversalVertices, shape
		f.Add(data)
	}
}

func FuzzBFS(f *testing.F) {
	addTraversalSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) { checkBFS(t, decodeTraversal(data)) })
}

func FuzzDFS(f *testing.F) {
	addTraversalSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) { checkDFS(t, decodeTraversal(data)) })
}

func FuzzTopologicalSort(f *testing.F) {
	addTraversalSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) { checkTopologicalSort(t, decodeTraversal(data)) })
}
