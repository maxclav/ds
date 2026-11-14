package set

import (
	"math/rand/v2"
	"testing"
)

const benchSize = 10_000

// benchValues returns 0 to benchSize-1 in a fixed random order.
func benchValues() []int {
	return rand.New(rand.NewPCG(1, 2)).Perm(benchSize)
}

// BenchmarkAdd measures building a set of benchSize values.
func BenchmarkAdd(b *testing.B) {
	values := benchValues()
	for _, k := range impls {
		b.Run(k.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				k.new(values...)
			}
		})
	}
}

// BenchmarkContains looks up values half of which are present.
func BenchmarkContains(b *testing.B) {
	values := benchValues()
	for _, k := range impls {
		b.Run(k.name, func(b *testing.B) {
			s := k.new(values[:benchSize/2]...)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				s.Contains(values[i%benchSize])
				i++
			}
		})
	}
}

// BenchmarkRemoveAdd removes a present value and adds it back.
func BenchmarkRemoveAdd(b *testing.B) {
	values := benchValues()
	for _, k := range impls {
		b.Run(k.name, func(b *testing.B) {
			s := k.new(values...)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				v := values[i%benchSize]
				s.Remove(v)
				s.Add(v)
				i++
			}
		})
	}
}

// BenchmarkAll walks a set of benchSize values.
func BenchmarkAll(b *testing.B) {
	values := benchValues()
	for _, k := range impls {
		b.Run(k.name, func(b *testing.B) {
			s := k.new(values...)
			b.ReportAllocs()
			for b.Loop() {
				for range s.All() {
				}
			}
		})
	}
}

// BenchmarkIntersection walks the package function over two sets of
// benchSize/2 values that share half of them.
func BenchmarkIntersection(b *testing.B) {
	values := benchValues()
	for _, k := range impls {
		b.Run(k.name, func(b *testing.B) {
			x, y := k.new(values[:benchSize/2]...), k.new(values[benchSize/4:3*benchSize/4]...)
			b.ReportAllocs()
			for b.Loop() {
				for range Intersection(x, y) {
				}
			}
		})
	}
}

// BenchmarkBitsetWordOps combines two bitsets over benchSize values, 64 at
// a time: compare with BenchmarkIntersection.
func BenchmarkBitsetWordOps(b *testing.B) {
	values := benchValues()
	ops := []struct {
		name string
		f    func(b, other *Bitset)
	}{
		{"UnionWith", (*Bitset).UnionWith},
		{"IntersectWith", (*Bitset).IntersectWith},
		{"DifferenceWith", (*Bitset).DifferenceWith},
	}
	for _, o := range ops {
		b.Run(o.name, func(b *testing.B) {
			x, y := NewBitset(values[:benchSize/2]...), NewBitset(values[benchSize/4:3*benchSize/4]...)
			x.Add(benchSize) // keep x's words as long as y's after IntersectWith
			y.Add(benchSize)
			b.ReportAllocs()
			for b.Loop() {
				o.f(x, y)
			}
		})
	}
}
