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

// sink keeps lookup results alive, so the compiler cannot drop a lookup whose
// result is unused.
var sink int

// BenchmarkVsStdlibHashSet runs the same workloads on HashSet (impl=ds) and
// map[int]struct{} (impl=stdlib). Compare them with benchstat -col /impl.
func BenchmarkVsStdlibHashSet(b *testing.B) {
	values := benchValues()
	present := values[:benchSize/2]
	b.Run("Add/impl=ds", func(b *testing.B) { // build a set of benchSize values
		b.ReportAllocs()
		for b.Loop() {
			s := NewHashSet[int]()
			for _, v := range values {
				s.Add(v)
			}
		}
	})
	b.Run("Add/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			s := map[int]struct{}{}
			for _, v := range values {
				s[v] = struct{}{}
			}
		}
	})
	b.Run("Contains/impl=ds", func(b *testing.B) { // half of the lookups hit
		s := NewHashSet(present...)
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			if s.Contains(values[i%benchSize]) {
				n++
			}
			i++
		}
		sink = n
	})
	b.Run("Contains/impl=stdlib", func(b *testing.B) {
		s := map[int]struct{}{}
		for _, v := range present {
			s[v] = struct{}{}
		}
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			if _, ok := s[values[i%benchSize]]; ok {
				n++
			}
			i++
		}
		sink = n
	})
}

// addBool sets s[v], growing s as a Bitset grows its words.
func addBool(s []bool, v int) []bool {
	if v >= len(s) {
		s = append(s, make([]bool, v+1-len(s))...)
	}
	s[v] = true
	return s
}

// BenchmarkVsStdlibBitset runs the same workloads on a Bitset (impl=ds),
// map[int]struct{} (impl=map) and a []bool indexed by value (impl=bools), all
// on the dense small integers 0 to benchSize-1. Compare them with
// benchstat -col /impl.
func BenchmarkVsStdlibBitset(b *testing.B) {
	values := benchValues()
	present := values[:benchSize/2]
	b.Run("Add/impl=ds", func(b *testing.B) { // build a set of benchSize values
		b.ReportAllocs()
		for b.Loop() {
			s := NewBitset()
			for _, v := range values {
				s.Add(v)
			}
		}
	})
	b.Run("Add/impl=map", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			s := map[int]struct{}{}
			for _, v := range values {
				s[v] = struct{}{}
			}
		}
	})
	b.Run("Add/impl=bools", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var s []bool
			for _, v := range values {
				s = addBool(s, v)
			}
		}
	})
	b.Run("Contains/impl=ds", func(b *testing.B) { // half of the lookups hit
		s := NewBitset(present...)
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			if s.Contains(values[i%benchSize]) {
				n++
			}
			i++
		}
		sink = n
	})
	b.Run("Contains/impl=map", func(b *testing.B) {
		s := map[int]struct{}{}
		for _, v := range present {
			s[v] = struct{}{}
		}
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			if _, ok := s[values[i%benchSize]]; ok {
				n++
			}
			i++
		}
		sink = n
	})
	b.Run("Contains/impl=bools", func(b *testing.B) {
		var s []bool
		for _, v := range present {
			s = addBool(s, v)
		}
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			if v := values[i%benchSize]; v < len(s) && s[v] {
				n++
			}
			i++
		}
		sink = n
	})
}
