package filter

import "testing"

const benchSize = 1 << 16

func BenchmarkBloomFilterAdd(b *testing.B) {
	f := NewBloomFilter[int](benchSize, 0.01)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		f.Add(i)
		i++
	}
}

func BenchmarkBloomFilterMayContain(b *testing.B) {
	f := NewBloomFilter[int](benchSize, 0.01)
	for i := range benchSize {
		f.Add(i)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		f.MayContain(i) // half present, half absent
		i = (i + 1) % (2 * benchSize)
	}
}

func BenchmarkCountingBloomFilterAdd(b *testing.B) {
	f := NewCountingBloomFilter[int](benchSize, 0.01)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		f.Add(i)
		i++
	}
}

func BenchmarkCountingBloomFilterMayContain(b *testing.B) {
	f := NewCountingBloomFilter[int](benchSize, 0.01)
	for i := range benchSize {
		f.Add(i)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		f.MayContain(i)
		i = (i + 1) % (2 * benchSize)
	}
}

func BenchmarkCountingBloomFilterRemove(b *testing.B) {
	f := NewCountingBloomFilter[int](benchSize, 0.01)
	for i := range benchSize {
		f.Add(i)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		f.Remove(i) // then put it back to keep the filter full
		f.Add(i)
		i = (i + 1) % benchSize
	}
}

func BenchmarkCuckooFilterTryAdd(b *testing.B) {
	f := NewCuckooFilter[int](benchSize)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		// Measures insertion over the whole fill, kicks included.
		if !f.TryAdd(i) || f.Len() == benchSize {
			f = NewCuckooFilter[int](benchSize)
		}
		i++
	}
}

func BenchmarkCuckooFilterMayContain(b *testing.B) {
	f := NewCuckooFilter[int](benchSize)
	for i := range benchSize {
		f.Add(i)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		f.MayContain(i)
		i = (i + 1) % (2 * benchSize)
	}
}

func BenchmarkCuckooFilterRemove(b *testing.B) {
	f := NewCuckooFilter[int](benchSize)
	for i := range benchSize {
		f.Add(i)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		f.Remove(i) // then put it back to keep the filter full
		f.Add(i)
		i = (i + 1) % benchSize
	}
}
