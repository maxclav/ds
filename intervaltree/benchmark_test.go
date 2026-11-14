package intervaltree

import (
	"math/rand/v2"
	"testing"
)

const (
	benchN    = 1 << 14 // intervals in the prebuilt tree
	benchSpan = 1 << 20 // starts are drawn from [0, benchSpan)
	benchLen  = 1000    // lengths are drawn from [1, benchLen]
)

// benchIntervals returns benchN random intervals; a query of width benchLen
// overlaps about 23 of them.
func benchIntervals() []Interval[int, int] {
	r := rand.New(rand.NewPCG(1, 2))
	ivs := make([]Interval[int, int], benchN)
	for i := range ivs {
		s := r.IntN(benchSpan)
		ivs[i] = Interval[int, int]{Start: s, End: s + 1 + r.IntN(benchLen), Value: i}
	}
	return ivs
}

func benchTree(ivs []Interval[int, int]) *IntervalTree[int, int] {
	tr := NewIntervalTree[int, int]()
	for _, iv := range ivs {
		tr.Insert(iv.Start, iv.End, iv.Value)
	}
	return tr
}

// BenchmarkIntervalTreeInsert inserts into a tree that grows to benchN
// intervals and is then cleared.
func BenchmarkIntervalTreeInsert(b *testing.B) {
	ivs := benchIntervals()
	tr := NewIntervalTree[int, int]()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		if i%benchN == 0 {
			tr.Clear()
		}
		iv := ivs[i%benchN]
		tr.Insert(iv.Start, iv.End, iv.Value)
		i++
	}
}

// BenchmarkIntervalTreeDelete deletes one interval and inserts it back, so
// the tree keeps benchN intervals.
func BenchmarkIntervalTreeDelete(b *testing.B) {
	ivs := benchIntervals()
	tr := benchTree(ivs)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		iv := ivs[i%benchN]
		tr.Delete(iv.Start, iv.End)
		tr.Insert(iv.Start, iv.End, iv.Value)
		i++
	}
}

func BenchmarkIntervalTreeGet(b *testing.B) {
	ivs := benchIntervals()
	tr := benchTree(ivs)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		iv := ivs[i%benchN]
		tr.Get(iv.Start, iv.End)
		i++
	}
}

func BenchmarkIntervalTreeOverlapping(b *testing.B) {
	tr := benchTree(benchIntervals())
	r := rand.New(rand.NewPCG(3, 4))
	b.ReportAllocs()
	for b.Loop() {
		q := r.IntN(benchSpan)
		for range tr.Overlapping(q, q+benchLen) {
		}
	}
}

func BenchmarkIntervalTreeStab(b *testing.B) {
	tr := benchTree(benchIntervals())
	r := rand.New(rand.NewPCG(3, 4))
	b.ReportAllocs()
	for b.Loop() {
		for range tr.Stab(r.IntN(benchSpan)) {
		}
	}
}

func BenchmarkIntervalTreeAll(b *testing.B) {
	tr := benchTree(benchIntervals())
	b.ReportAllocs()
	for b.Loop() {
		for range tr.All() {
		}
	}
}
