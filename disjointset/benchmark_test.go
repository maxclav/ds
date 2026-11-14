package disjointset

import (
	"math/rand/v2"
	"testing"
)

const benchSize = 1 << 10

// benchmarkDisjointSet measures the main operations on sets of benchSize
// elements merged by random pairs.
func benchmarkDisjointSet(b *testing.B, newDisjointSet func(n int) DisjointSet) {
	rng := rand.New(rand.NewPCG(1, 2))
	pairs := make([][2]int, benchSize)
	for i := range pairs {
		pairs[i] = [2]int{rng.IntN(benchSize), rng.IntN(benchSize)}
	}
	half := func() DisjointSet {
		ds := newDisjointSet(benchSize)
		for _, p := range pairs[:benchSize/2] {
			ds.Union(p[0], p[1])
		}
		return ds
	}

	// Union builds a fresh set and applies every random pair to it.
	b.Run("Union", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ds := newDisjointSet(benchSize)
			for _, p := range pairs {
				ds.Union(p[0], p[1])
			}
		}
	})
	b.Run("Find", func(b *testing.B) {
		ds := half()
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			ds.Find(pairs[i%benchSize][0])
			i++
		}
	})
	b.Run("Connected", func(b *testing.B) {
		ds := half()
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			p := pairs[i%benchSize]
			ds.Connected(p[0], p[1])
			i++
		}
	})
	b.Run("Add", func(b *testing.B) {
		ds := newDisjointSet(0)
		b.ReportAllocs()
		for b.Loop() {
			if ds.Len() == benchSize {
				ds = newDisjointSet(0)
			}
			ds.Add()
		}
	})
	b.Run("String", func(b *testing.B) {
		ds := half()
		b.ReportAllocs()
		for b.Loop() {
			_ = ds.String()
		}
	})
}

func BenchmarkQuickFind(b *testing.B) {
	benchmarkDisjointSet(b, func(n int) DisjointSet { return NewQuickFind(n) })
}

func BenchmarkQuickUnion(b *testing.B) {
	benchmarkDisjointSet(b, func(n int) DisjointSet { return NewQuickUnion(n) })
}

func BenchmarkWeightedQuickUnion(b *testing.B) {
	benchmarkDisjointSet(b, func(n int) DisjointSet { return NewWeightedQuickUnion(n) })
}
