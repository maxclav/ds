package rangetree

import (
	"math/rand/v2"
	"strconv"
	"testing"
)

var benchSizes = []int{1 << 10, 1 << 16}

// benchPoints returns n random points with coordinates in [0, n).
func benchPoints(n int) []Point[int] {
	rng := rand.New(rand.NewPCG(1, 2))
	pts := make([]Point[int], n)
	for i := range pts {
		pts[i] = Point[int]{rng.IntN(n), rng.IntN(n)}
	}
	return pts
}

func BenchmarkNewRangeTree(b *testing.B) {
	for _, n := range benchSizes {
		pts := benchPoints(n)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				NewRangeTree(pts...)
			}
		})
	}
}

// BenchmarkQuery reports the points in squares of side n/32, about n/1024
// points each.
func BenchmarkQuery(b *testing.B) {
	for _, n := range benchSizes {
		tr := NewRangeTree(benchPoints(n)...)
		side := n / 32
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			rng := rand.New(rand.NewPCG(3, 4))
			b.ReportAllocs()
			for b.Loop() {
				x, y := rng.IntN(n-side), rng.IntN(n-side)
				for range tr.Query(x, y, x+side, y+side) {
				}
			}
		})
	}
}

// BenchmarkCount counts the points in squares of side n/2, about n/4 points
// each.
func BenchmarkCount(b *testing.B) {
	for _, n := range benchSizes {
		tr := NewRangeTree(benchPoints(n)...)
		side := n / 2
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			rng := rand.New(rand.NewPCG(3, 4))
			b.ReportAllocs()
			for b.Loop() {
				x, y := rng.IntN(n-side), rng.IntN(n-side)
				tr.Count(x, y, x+side, y+side)
			}
		})
	}
}

func BenchmarkAll(b *testing.B) {
	for _, n := range benchSizes {
		tr := NewRangeTree(benchPoints(n)...)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for range tr.All() {
				}
			}
		})
	}
}
