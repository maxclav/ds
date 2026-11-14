package disjointset

import "testing"

// maxFuzzOps caps the operations decoded from one input, so that a huge input
// does not make the quadratic model and invariant checks crawl.
const maxFuzzOps = 512

// fuzzDisjointSet decodes data into operations and runs them against the
// naive model. The first byte, mod 16, is the number of singletons to start
// with; then every three bytes are an operation code and its two operands, as
// step reads them.
func fuzzDisjointSet(t *testing.T, newDisjointSet func(n int) DisjointSet, data []byte) {
	n := 0
	if len(data) > 0 {
		n, data = int(data[0]%16), data[1:]
	}
	ds, m := newDisjointSet(n), newNaive(n)
	checkInvariants(t, ds)
	for i := 0; i+3 <= len(data) && i < 3*maxFuzzOps; i += 3 {
		step(t, ds, m, int(data[i]), int(data[i+1]), int(data[i+2]))
	}
}

// addSeeds gives every fuzz target the same seed corpus.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0})
	f.Add([]byte{0, 1, 0, 0, 3, 0, 0, 5, 0, 0})
	f.Add([]byte{5, 1, 0, 3, 2, 4, 2, 4, 2, 4, 5, 0, 0, 3, 3, 0})
	f.Add([]byte{8, 1, 0, 1, 1, 2, 3, 1, 4, 5, 1, 6, 7, 1, 0, 2, 1, 4, 6, 1, 0, 4, 3, 7, 0, 5, 0, 0})
	f.Add([]byte{3, 0, 0, 0, 1, 3, 0, 2, 1, 4, 4, 2, 1, 3, 3, 4, 5, 0, 0})
}

func FuzzQuickFind(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		fuzzDisjointSet(t, func(n int) DisjointSet { return NewQuickFind(n) }, data)
	})
}

func FuzzQuickUnion(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		fuzzDisjointSet(t, func(n int) DisjointSet { return NewQuickUnion(n) }, data)
	})
}

func FuzzWeightedQuickUnion(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		fuzzDisjointSet(t, func(n int) DisjointSet { return NewWeightedQuickUnion(n) }, data)
	})
}
