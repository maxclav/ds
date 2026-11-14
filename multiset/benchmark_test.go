package multiset

import (
	"math/rand/v2"
	"testing"
)

// benchSize is the number of values each benchmark multiset holds, drawn
// from benchSize/4 distinct values so most have several copies.
const benchSize = 10_000

var benchMultisets = []struct {
	name string
	new  func() Multiset[int]
}{
	{"HashMultiset", func() Multiset[int] { return NewHashMultiset[int]() }},
	{"TreeMultiset", func() Multiset[int] { return NewTreeMultiset[int]() }},
}

// benchValues returns benchSize values in [0, benchSize/4), in a fixed
// random order.
func benchValues() []int {
	r := rand.New(rand.NewPCG(1, 2))
	vs := make([]int, benchSize)
	for i := range vs {
		vs[i] = r.IntN(benchSize / 4)
	}
	return vs
}

func filled(newMultiset func() Multiset[int], values []int) Multiset[int] {
	m := newMultiset()
	for _, v := range values {
		m.Add(v)
	}
	return m
}

// BenchmarkAdd measures building a multiset of benchSize values.
func BenchmarkAdd(b *testing.B) {
	values := benchValues()
	for _, bm := range benchMultisets {
		b.Run(bm.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				filled(bm.new, values)
			}
		})
	}
}

// BenchmarkCount measures benchSize lookups, half of them misses.
func BenchmarkCount(b *testing.B) {
	values := benchValues()
	for _, bm := range benchMultisets {
		b.Run(bm.name, func(b *testing.B) {
			m := filled(bm.new, values)
			b.ReportAllocs()
			for b.Loop() {
				for i := range benchSize {
					m.Count(i / 2)
				}
			}
		})
	}
}

// BenchmarkAddRemove measures benchSize Add and Remove pairs on a full
// multiset, so its size stays the same.
func BenchmarkAddRemove(b *testing.B) {
	values := benchValues()
	for _, bm := range benchMultisets {
		b.Run(bm.name, func(b *testing.B) {
			m := filled(bm.new, values)
			b.ReportAllocs()
			for b.Loop() {
				for _, v := range values {
					m.Remove(v)
					m.Add(v)
				}
			}
		})
	}
}

// BenchmarkAll measures a full walk over benchSize values.
func BenchmarkAll(b *testing.B) {
	values := benchValues()
	for _, bm := range benchMultisets {
		b.Run(bm.name, func(b *testing.B) {
			m := filled(bm.new, values)
			b.ReportAllocs()
			for b.Loop() {
				for range m.All() {
				}
			}
		})
	}
}
