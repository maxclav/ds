package rtree

import (
	"math/rand/v2"
	"testing"
)

const benchSize = 10_000

func benchRects(n int) []Rect[float64] {
	rng := rand.New(rand.NewPCG(1, 2))
	rects := make([]Rect[float64], n)
	for i := range rects {
		x, y := rng.Float64()*1000, rng.Float64()*1000
		rects[i] = Rect[float64]{x, y, x + rng.Float64()*5, y + rng.Float64()*5}
	}
	return rects
}

func benchTree(rects []Rect[float64]) *RTree[float64, int] {
	tr := NewRTree[float64, int]()
	for i, r := range rects {
		tr.Insert(r, i)
	}
	return tr
}

func BenchmarkInsert(b *testing.B) {
	rects := benchRects(benchSize)
	b.ReportAllocs()
	for b.Loop() {
		benchTree(rects)
	}
}

func BenchmarkSearch(b *testing.B) {
	tr := benchTree(benchRects(benchSize))
	queries := benchRects(1024)
	for i, q := range queries {
		queries[i] = Rect[float64]{q.MinX, q.MinY, q.MinX + 20, q.MinY + 20}
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		for range tr.Search(queries[i%len(queries)]) {
		}
		i++
	}
}

func BenchmarkDeleteInsert(b *testing.B) {
	rects := benchRects(benchSize)
	tr := benchTree(rects)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		j := i % len(rects)
		if !tr.Delete(rects[j], j) {
			b.Fatal("Delete missed an entry")
		}
		tr.Insert(rects[j], j)
		i++
	}
}

func BenchmarkAll(b *testing.B) {
	tr := benchTree(benchRects(benchSize))
	b.ReportAllocs()
	for b.Loop() {
		for range tr.All() {
		}
	}
}
