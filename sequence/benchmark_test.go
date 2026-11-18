package sequence

import (
	"math/rand/v2"
	"slices"
	"testing"
)

const benchSize = 1 << 16

// benchIndexes returns 1024 random indexes in [0, benchSize).
func benchIndexes() []int {
	r := rand.New(rand.NewPCG(1, 2))
	indexes := make([]int, 1024)
	for i := range indexes {
		indexes[i] = r.IntN(benchSize)
	}
	return indexes
}

func benchTreap() *ImplicitTreap[int] {
	s := NewImplicitTreap[int]()
	for i := range benchSize {
		s.Append(i)
	}
	return s
}

// BenchmarkInsertDelete inserts at a random index and deletes at another, so
// the sequence keeps benchSize values. The slice is the O(n) baseline.
func BenchmarkInsertDelete(b *testing.B) {
	indexes := benchIndexes()
	b.Run("ImplicitTreap", func(b *testing.B) {
		s := benchTreap()
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			s.Insert(indexes[i%len(indexes)], i)
			s.Delete(indexes[(i+1)%len(indexes)])
			i++
		}
	})
	b.Run("slice", func(b *testing.B) {
		s := make([]int, benchSize)
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			s = slices.Insert(s, indexes[i%len(indexes)], i)
			j := indexes[(i+1)%len(indexes)]
			s = slices.Delete(s, j, j+1)
			i++
		}
	})
}

func BenchmarkAt(b *testing.B) {
	indexes := benchIndexes()
	s := benchTreap()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.At(indexes[i%len(indexes)])
		i++
	}
}

// BenchmarkReverse reverses a random range, half the sequence on average.
func BenchmarkReverse(b *testing.B) {
	indexes := benchIndexes()
	s := benchTreap()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		x, y := indexes[i%len(indexes)], indexes[(i+1)%len(indexes)]
		s.Reverse(min(x, y), max(x, y))
		i++
	}
}

func BenchmarkAll(b *testing.B) {
	s := benchTreap()
	b.ReportAllocs()
	for b.Loop() {
		for range s.All() {
		}
	}
}
