package rangequery

import (
	"math"
	"math/rand/v2"
	"testing"
)

const benchSize = 1 << 12

// benchValues returns benchSize pseudo-random values.
func benchValues() []int {
	rng := rand.New(rand.NewPCG(1, 2))
	values := make([]int, benchSize)
	for i := range values {
		values[i] = rng.IntN(1 << 20)
	}
	return values
}

// benchRanges returns benchSize pseudo-random ranges of [0, benchSize].
func benchRanges() [][2]int {
	rng := rand.New(rand.NewPCG(3, 4))
	ranges := make([][2]int, benchSize)
	for i := range ranges {
		l, r := rng.IntN(benchSize+1), rng.IntN(benchSize+1)
		ranges[i] = [2]int{min(l, r), max(l, r)}
	}
	return ranges
}

// benchmarkRangeQuery measures the RangeQuery operations. newRangeQuery
// builds a sum query over values.
func benchmarkRangeQuery(b *testing.B, newRangeQuery func(values []int) RangeQuery[int]) {
	values := benchValues()
	ranges := benchRanges()
	b.Run("Build", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			newRangeQuery(values)
		}
	})
	b.Run("Update", func(b *testing.B) {
		b.ReportAllocs()
		rq := newRangeQuery(values)
		i := 0
		for b.Loop() {
			rq.Update(values[i%benchSize]%benchSize, i)
			i++
		}
	})
	b.Run("Query", func(b *testing.B) {
		b.ReportAllocs()
		rq := newRangeQuery(values)
		i := 0
		for b.Loop() {
			rg := ranges[i%benchSize]
			rq.Query(rg[0], rg[1])
			i++
		}
	})
}

func BenchmarkFenwickTree(b *testing.B) {
	benchmarkRangeQuery(b, func(values []int) RangeQuery[int] { return NewFenwickTree(values...) })
	values := benchValues()
	b.Run("Add", func(b *testing.B) {
		b.ReportAllocs()
		f := NewFenwickTree(values...)
		i := 0
		for b.Loop() {
			f.Add(values[i%benchSize]%benchSize, 1)
			i++
		}
	})
	b.Run("PrefixSum", func(b *testing.B) {
		b.ReportAllocs()
		f := NewFenwickTree(values...)
		i := 0
		for b.Loop() {
			f.PrefixSum(values[i%benchSize] % (benchSize + 1))
			i++
		}
	})
}

func BenchmarkSegmentTree(b *testing.B) {
	benchmarkRangeQuery(b, func(values []int) RangeQuery[int] { return NewSegmentTree(values, add, 0) })
}

func BenchmarkLazySegmentTree(b *testing.B) {
	times := func(a, b int) int { return a * b }
	benchmarkRangeQuery(b, func(values []int) RangeQuery[int] {
		return NewLazySegmentTree(values, add, 0, times, times, 1)
	})
	values := benchValues()
	ranges := benchRanges()
	b.Run("Apply", func(b *testing.B) {
		b.ReportAllocs()
		s := newAffineSum(values)
		i := 0
		for b.Loop() {
			rg := ranges[i%benchSize]
			s.Apply(rg[0], rg[1], affine{1, 1})
			i++
		}
	})
	b.Run("ApplyQuery", func(b *testing.B) {
		b.ReportAllocs()
		s := newAffineSum(values)
		i := 0
		for b.Loop() {
			rg := ranges[i%benchSize]
			s.Apply(rg[0], rg[1], affine{1, 1})
			rg = ranges[(i+1)%benchSize]
			s.Query(rg[0], rg[1])
			i++
		}
	})
}

func BenchmarkSparseTable(b *testing.B) {
	minimum := func(a, b int) int { return min(a, b) }
	values := benchValues()
	ranges := benchRanges()
	b.Run("Build", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			NewSparseTable(values, minimum, math.MaxInt)
		}
	})
	b.Run("Query", func(b *testing.B) {
		b.ReportAllocs()
		s := NewSparseTable(values, minimum, math.MaxInt)
		i := 0
		for b.Loop() {
			rg := ranges[i%benchSize]
			s.Query(rg[0], rg[1])
			i++
		}
	})
}

func BenchmarkPersistentSegmentTree(b *testing.B) {
	values := benchValues()
	ranges := benchRanges()
	b.Run("Build", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			NewPersistentSegmentTree(values, add, 0)
		}
	})
	b.Run("Update", func(b *testing.B) {
		b.ReportAllocs()
		s := NewPersistentSegmentTree(values, add, 0)
		i := 0
		for b.Loop() {
			if i%benchSize == 0 {
				s.roots = s.roots[:1] // drop old versions, so memory stays bounded
			}
			s.Update(s.Versions()-1, values[i%benchSize]%benchSize, i)
			i++
		}
	})
	b.Run("Query", func(b *testing.B) {
		b.ReportAllocs()
		s := NewPersistentSegmentTree(values, add, 0)
		for i := range benchSize {
			s.Update(i, values[i]%benchSize, i)
		}
		i := 0
		for b.Loop() {
			rg := ranges[i%benchSize]
			s.Query(i%s.Versions(), rg[0], rg[1])
			i++
		}
	})
}
