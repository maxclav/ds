package merkle

import (
	"crypto/sha256"
	"testing"
)

// benchSize is not a power of two, so the trees have an uneven right edge.
const benchSize = 100_000

// benchLeaves returns benchSize leaves of 32 bytes, like the hashes of log
// entries.
func benchLeaves() [][]byte {
	out := make([][]byte, benchSize)
	for i := range out {
		d := sha256.Sum256(leaf(i))
		out[i] = d[:]
	}
	return out
}

func BenchmarkNewTree(b *testing.B) {
	data := benchLeaves()
	b.ReportAllocs()
	for b.Loop() {
		NewTree(data...)
	}
}

func BenchmarkTreeAppend(b *testing.B) {
	data := benchLeaves()
	var tree Tree
	b.ReportAllocs()
	for b.Loop() {
		if tree.Len() == benchSize {
			tree = Tree{} // start over to keep memory bounded
		}
		tree.Append(data[tree.Len()])
	}
}

func BenchmarkTreeInclusionProof(b *testing.B) {
	tree := NewTree(benchLeaves()...)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		tree.InclusionProof(i)
		i = (i + 1) % benchSize
	}
}

func BenchmarkVerifyInclusion(b *testing.B) {
	data := benchLeaves()
	tree := NewTree(data...)
	const index = benchSize / 3
	proof, root := tree.InclusionProof(index), tree.Root()
	b.ReportAllocs()
	for b.Loop() {
		VerifyInclusion(data[index], index, benchSize, proof, root)
	}
}

func BenchmarkTreeConsistencyProof(b *testing.B) {
	tree := NewTree(benchLeaves()...)
	b.ReportAllocs()
	m := 1
	for b.Loop() {
		tree.ConsistencyProof(m) // m from 1 to benchSize-1: never the empty proof
		m = m%(benchSize-1) + 1
	}
}

func BenchmarkVerifyConsistency(b *testing.B) {
	data := benchLeaves()
	const oldSize = benchSize / 3
	tree := NewTree(data...)
	oldRoot := NewTree(data[:oldSize]...).Root()
	proof, root := tree.ConsistencyProof(oldSize), tree.Root()
	b.ReportAllocs()
	for b.Loop() {
		VerifyConsistency(oldSize, benchSize, proof, oldRoot, root)
	}
}

// BenchmarkDiff compares two replicas that differ in one leaf.
func BenchmarkDiff(b *testing.B) {
	data := benchLeaves()
	x := NewTree(data...)
	data[benchSize/2] = []byte("changed")
	y := NewTree(data...)
	b.ReportAllocs()
	for b.Loop() {
		Diff(x, y)
	}
}
