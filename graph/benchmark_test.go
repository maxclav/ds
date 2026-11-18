package graph

import (
	"math/rand/v2"
	"testing"
)

const (
	benchSize   = 1 << 10 // vertices
	benchDegree = 8       // edges leaving each vertex
)

// benchmarkGraph measures the Graph operations on a sparse graph of benchSize
// vertices with benchDegree random edges each. newGraph returns a graph of n
// vertices and no edges.
func benchmarkGraph(b *testing.B, newGraph func(n int) Graph[int]) {
	rng := rand.New(rand.NewPCG(1, 2))
	pairs := make([][2]int, benchSize)
	for i := range pairs {
		pairs[i] = [2]int{rng.IntN(benchSize), rng.IntN(benchSize)}
	}
	build := func() Graph[int] {
		g := newGraph(benchSize)
		for v := range benchSize {
			for range benchDegree {
				g.AddEdge(v, rng.IntN(benchSize), rng.IntN(100))
			}
		}
		return g
	}

	b.Run("AddVertex", func(b *testing.B) {
		b.ReportAllocs()
		g := newGraph(0)
		for b.Loop() {
			if g.Len() == benchSize {
				g.Clear()
			}
			g.AddVertex()
		}
	})
	b.Run("AddRemoveEdge", func(b *testing.B) { // at a steady edge count
		b.ReportAllocs()
		g := build()
		i := 0
		for b.Loop() {
			p := pairs[i%benchSize]
			if !g.RemoveEdge(p[0], p[1]) {
				g.AddEdge(p[0], p[1], i)
			}
			i++
		}
	})
	b.Run("HasEdge", func(b *testing.B) {
		b.ReportAllocs()
		g := build()
		i := 0
		for b.Loop() {
			p := pairs[i%benchSize]
			g.HasEdge(p[0], p[1])
			i++
		}
	})
	b.Run("Neighbors", func(b *testing.B) {
		b.ReportAllocs()
		g := build()
		i := 0
		for b.Loop() {
			for range g.Neighbors(i % benchSize) {
			}
			i++
		}
	})
	b.Run("BreadthFirstSearch", func(b *testing.B) {
		b.ReportAllocs()
		g := build()
		seen := make([]bool, benchSize)
		queue := make([]int, 0, benchSize)
		for b.Loop() {
			clear(seen)
			seen[0] = true
			queue = append(queue[:0], 0)
			for head := 0; head < len(queue); head++ {
				for to := range g.Neighbors(queue[head]) {
					if !seen[to] {
						seen[to] = true
						queue = append(queue, to)
					}
				}
			}
		}
	})
	b.Run("BFS", func(b *testing.B) {
		b.ReportAllocs()
		g := build()
		for b.Loop() {
			for range BFS(g, 0) {
			}
		}
	})
	b.Run("DFS", func(b *testing.B) {
		b.ReportAllocs()
		g := build()
		for b.Loop() {
			for range DFS(g, 0) {
			}
		}
	})
	b.Run("TopologicalSort", func(b *testing.B) {
		b.ReportAllocs()
		// A random acyclic graph: every edge leads to a higher vertex.
		g := newGraph(benchSize)
		for v := range benchSize - 1 {
			for range benchDegree {
				g.AddEdge(v, v+1+rng.IntN(benchSize-v-1), 1)
			}
		}
		for b.Loop() {
			if _, ok := TopologicalSort(g); !ok {
				b.Fatal("TopologicalSort found a cycle in an acyclic graph")
			}
		}
	})
}

func BenchmarkAdjacencyListGraph(b *testing.B) {
	benchmarkGraph(b, func(n int) Graph[int] { return NewAdjacencyListGraph[int](n) })
}

func BenchmarkAdjacencyMatrixGraph(b *testing.B) {
	benchmarkGraph(b, func(n int) Graph[int] { return NewAdjacencyMatrixGraph[int](n) })
}
