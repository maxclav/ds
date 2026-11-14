package kdtree

import (
	"math/rand/v2"
	"testing"
)

const benchSize = 10_000

// benchPoints returns n random 2D points in [0, 1000)^2.
func benchPoints(n int, seed uint64) [][]float64 {
	rng := rand.New(rand.NewPCG(seed, 2))
	pts := make([][]float64, n)
	for i := range pts {
		pts[i] = []float64{rng.Float64() * 1000, rng.Float64() * 1000}
	}
	return pts
}

func BenchmarkNewKDTree(b *testing.B) {
	pts := benchPoints(benchSize, 1)
	b.ReportAllocs()
	for b.Loop() {
		NewKDTree(2, pts...)
	}
}

func BenchmarkInsert(b *testing.B) {
	pts := benchPoints(benchSize, 1)
	b.ReportAllocs()
	for b.Loop() {
		tr := NewKDTree[float64](2)
		for _, p := range pts {
			tr.Insert(p)
		}
	}
}

func BenchmarkContains(b *testing.B) {
	pts := benchPoints(benchSize, 1)
	tr := NewKDTree(2, pts...)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		if !tr.Contains(pts[i%len(pts)]) {
			b.Fatal("Contains missed a point")
		}
		i++
	}
}

func BenchmarkDeleteInsert(b *testing.B) {
	pts := benchPoints(benchSize, 1)
	tr := NewKDTree(2, pts...)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		p := pts[i%len(pts)]
		if !tr.Delete(p) {
			b.Fatal("Delete missed a point")
		}
		tr.Insert(p)
		i++
	}
}

func BenchmarkNearest(b *testing.B) {
	tr := NewKDTree(2, benchPoints(benchSize, 1)...)
	queries := benchPoints(1024, 3)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		tr.Nearest(queries[i%len(queries)])
		i++
	}
}

func BenchmarkKNearest(b *testing.B) {
	tr := NewKDTree(2, benchPoints(benchSize, 1)...)
	queries := benchPoints(1024, 3)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		tr.KNearest(queries[i%len(queries)], 10)
		i++
	}
}

func BenchmarkRange(b *testing.B) {
	tr := NewKDTree(2, benchPoints(benchSize, 1)...)
	queries := benchPoints(1024, 3)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		lo := queries[i%len(queries)]
		for range tr.Range(lo, []float64{lo[0] + 20, lo[1] + 20}) {
		}
		i++
	}
}

func BenchmarkAll(b *testing.B) {
	tr := NewKDTree(2, benchPoints(benchSize, 1)...)
	b.ReportAllocs()
	for b.Loop() {
		for range tr.All() {
		}
	}
}
