package rangeset

import (
	"math/rand/v2"
	"testing"
)

const benchSize = 10_000

// benchRanges returns benchSize random ranges of length 1 to 32 in
// [0, 64*benchSize), so a set built from them keeps thousands of ranges
// after merging.
func benchRanges() [][2]int {
	rng := rand.New(rand.NewPCG(1, 2))
	rs := make([][2]int, benchSize)
	for i := range rs {
		s := rng.IntN(64 * benchSize)
		rs[i] = [2]int{s, s + 1 + rng.IntN(32)}
	}
	return rs
}

func filled(rs [][2]int) *RangeSet[int] {
	r := NewRangeSet[int]()
	for _, p := range rs {
		r.Add(p[0], p[1])
	}
	return r
}

// BenchmarkAdd measures building a set from benchSize random ranges.
func BenchmarkAdd(b *testing.B) {
	rs := benchRanges()
	b.ReportAllocs()
	for b.Loop() {
		filled(rs)
	}
}

// BenchmarkRemove measures a Remove that splits a range in two, paired with
// the Add that merges it back, so the set keeps its size from one iteration
// to the next.
func BenchmarkRemove(b *testing.B) {
	r := NewRangeSet[int]()
	for i := range benchSize {
		r.Add(10*i, 10*i+5)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		k := 10 * (i % benchSize)
		r.Remove(k+2, k+3)
		r.Add(k+2, k+3)
		i++
	}
}

// BenchmarkAddRemove measures random Adds and Removes on a set that stays
// at a steady size.
func BenchmarkAddRemove(b *testing.B) {
	rs := benchRanges()
	r := filled(rs)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		p := rs[i%len(rs)]
		if i%2 == 0 {
			r.Remove(p[0], p[1])
		} else {
			r.Add(p[0], p[1])
		}
		i++
	}
}

func BenchmarkContains(b *testing.B) {
	r := filled(benchRanges())
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		r.Contains(i % (64 * benchSize))
		i += 7919
	}
}

func BenchmarkContainsRange(b *testing.B) {
	r := filled(benchRanges())
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s := i % (64 * benchSize)
		r.ContainsRange(s, s+8)
		i += 7919
	}
}

func BenchmarkAll(b *testing.B) {
	r := filled(benchRanges())
	b.ReportAllocs()
	for b.Loop() {
		for range r.All() {
		}
	}
}
