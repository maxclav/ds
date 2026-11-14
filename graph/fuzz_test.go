package graph

import "testing"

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
