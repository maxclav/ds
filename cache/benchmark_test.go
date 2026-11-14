package cache

import (
	"math/rand/v2"
	"testing"
)

var policies = []struct {
	name string
	new  func(capacity int) Cache[int, int]
}{
	{"FIFO", func(n int) Cache[int, int] { return NewFIFO[int, int](n) }},
	{"LIFO", func(n int) Cache[int, int] { return NewLIFO[int, int](n) }},
	{"LRU", func(n int) Cache[int, int] { return NewLRU[int, int](n) }},
	{"MRU", func(n int) Cache[int, int] { return NewMRU[int, int](n) }},
	{"LFU", func(n int) Cache[int, int] { return NewLFU[int, int](n) }},
	{"MFU", func(n int) Cache[int, int] { return NewMFU[int, int](n) }},
	{"SLRU", func(n int) Cache[int, int] { return NewSLRU[int, int](n) }},
	{"TwoQueue", func(n int) Cache[int, int] { return NewTwoQueue[int, int](n) }},
	{"ARC", func(n int) Cache[int, int] { return NewARC[int, int](n) }},
	{"Sieve", func(n int) Cache[int, int] { return NewSieve[int, int](n) }},
}

const benchCap = 1024

// BenchmarkPut cycles over four times more keys than fit, so most Puts evict.
func BenchmarkPut(b *testing.B) {
	for _, p := range policies {
		b.Run(p.name, func(b *testing.B) {
			c := p.new(benchCap)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				c.Put(i%(4*benchCap), i)
				i++
			}
		})
	}
}

// BenchmarkGet reads keys that are all cached.
func BenchmarkGet(b *testing.B) {
	for _, p := range policies {
		b.Run(p.name, func(b *testing.B) {
			c := p.new(benchCap)
			for k := range benchCap {
				c.Put(k, k)
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				c.Get(i % benchCap)
				i++
			}
		})
	}
}

// BenchmarkZipf reads skewed keys, as real workloads do, and Puts on a miss.
func BenchmarkZipf(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 2))
	z := rand.NewZipf(r, 1.1, 1, 1<<16-1)
	keys := make([]int, 1<<16)
	for i := range keys {
		keys[i] = int(z.Uint64())
	}
	for _, p := range policies {
		b.Run(p.name, func(b *testing.B) {
			c := p.new(benchCap)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				k := keys[i%len(keys)]
				if _, ok := c.Get(k); !ok {
					c.Put(k, k)
				}
				i++
			}
		})
	}
}

// BenchmarkRemove removes and puts back cached keys.
func BenchmarkRemove(b *testing.B) {
	for _, p := range policies {
		b.Run(p.name, func(b *testing.B) {
			c := p.new(benchCap)
			for k := range benchCap {
				c.Put(k, k)
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				k := i % benchCap
				c.Remove(k)
				c.Put(k, k)
				i++
			}
		})
	}
}
