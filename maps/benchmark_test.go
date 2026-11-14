package maps

import (
	"math/rand/v2"
	"testing"
)

const benchSize = 10_000

var benchMaps = []struct {
	name string
	new  func() Map[int, int]
}{
	{"HashMap", func() Map[int, int] { return NewHashMap[int, int]() }},
	{"LinkedHashMap", func() Map[int, int] { return NewLinkedHashMap[int, int]() }},
	{"TreeMap", func() Map[int, int] { return NewTreeMap[int, int]() }},
	{"HAMT", func() Map[int, int] { return NewHAMT[int, int]() }},
}

// benchKeys returns 0 to benchSize-1 in a fixed random order.
func benchKeys() []int {
	return rand.New(rand.NewPCG(1, 2)).Perm(benchSize)
}

func filled(newMap func() Map[int, int], keys []int) Map[int, int] {
	m := newMap()
	for _, k := range keys {
		m.Put(k, k)
	}
	return m
}

// BenchmarkPut measures building a map of benchSize keys.
func BenchmarkPut(b *testing.B) {
	keys := benchKeys()
	for _, bm := range benchMaps {
		b.Run(bm.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				filled(bm.new, keys)
			}
		})
	}
}

func BenchmarkGet(b *testing.B) {
	keys := benchKeys()
	for _, bm := range benchMaps {
		b.Run(bm.name, func(b *testing.B) {
			m := filled(bm.new, keys)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				m.Get(keys[i%benchSize])
				i++
			}
		})
	}
}

// BenchmarkRemovePut removes a key and puts it back, so the map keeps
// benchSize keys.
func BenchmarkRemovePut(b *testing.B) {
	keys := benchKeys()
	for _, bm := range benchMaps {
		b.Run(bm.name, func(b *testing.B) {
			m := filled(bm.new, keys)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				k := keys[i%benchSize]
				m.Remove(k)
				m.Put(k, k)
				i++
			}
		})
	}
}

func BenchmarkAll(b *testing.B) {
	keys := benchKeys()
	for _, bm := range benchMaps {
		b.Run(bm.name, func(b *testing.B) {
			m := filled(bm.new, keys)
			b.ReportAllocs()
			for b.Loop() {
				for range m.All() {
				}
			}
		})
	}
}

// BenchmarkHAMTClone measures a Clone followed by a Put on the clone: the
// Clone is free, the Put pays for copying one path.
func BenchmarkHAMTClone(b *testing.B) {
	keys := benchKeys()
	m := NewHAMT[int, int]()
	for _, k := range keys {
		m.Put(k, k)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		c := m.Clone()
		c.Put(keys[i%benchSize], i)
		i++
	}
}
