package quadtree

import (
	"math/rand/v2"
	"testing"
)

const benchSize = 10_000

func benchPoints(n int) []Point[float64] {
	rng := rand.New(rand.NewPCG(1, 2))
	points := make([]Point[float64], n)
	for i := range points {
		points[i] = Point[float64]{rng.Float64() * 1000, rng.Float64() * 1000}
	}
	return points
}

func benchTree(points []Point[float64]) *Quadtree[float64] {
	tr := NewQuadtree(0.0, 0.0, 1000.0, 1000.0)
	for _, p := range points {
		tr.Insert(p)
	}
	return tr
}

func BenchmarkInsert(b *testing.B) {
	points := benchPoints(benchSize)
	b.ReportAllocs()
	for b.Loop() {
		benchTree(points)
	}
}

func BenchmarkContains(b *testing.B) {
	points := benchPoints(benchSize)
	tr := benchTree(points)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		if !tr.Contains(points[i%len(points)]) {
			b.Fatal("Contains missed a point")
		}
		i++
	}
}

func BenchmarkRemoveInsert(b *testing.B) {
	points := benchPoints(benchSize)
	tr := benchTree(points)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		p := points[i%len(points)]
		if !tr.Remove(p) {
			b.Fatal("Remove missed a point")
		}
		tr.Insert(p)
		i++
	}
}

func BenchmarkRange(b *testing.B) {
	tr := benchTree(benchPoints(benchSize))
	queries := benchPoints(1024)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		q := queries[i%len(queries)]
		for range tr.Range(q.X, q.Y, q.X+20, q.Y+20) {
		}
		i++
	}
}

func BenchmarkNearest(b *testing.B) {
	tr := benchTree(benchPoints(benchSize))
	queries := benchPoints(1024)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		tr.Nearest(queries[i%len(queries)])
		i++
	}
}

func BenchmarkAll(b *testing.B) {
	tr := benchTree(benchPoints(benchSize))
	b.ReportAllocs()
	for b.Loop() {
		for range tr.All() {
		}
	}
}
