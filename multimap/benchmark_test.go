package multimap

import (
	"math/rand/v2"
	"testing"
)

const (
	benchKeys   = 1000
	benchPerKey = 10 // values under each key
)

var benchMultimaps = []struct {
	name string
	new  func() Multimap[int, int]
}{
	{"HashMultimap", func() Multimap[int, int] { return NewHashMultimap[int, int]() }},
	{"TreeMultimap", func() Multimap[int, int] { return NewTreeMultimap[int, int]() }},
}

// benchPairs returns benchKeys*benchPerKey keys, each of 0 to benchKeys-1
// benchPerKey times, in a fixed random order.
func benchPairs() []int {
	ks := make([]int, 0, benchKeys*benchPerKey)
	for k := range benchKeys {
		for range benchPerKey {
			ks = append(ks, k)
		}
	}
	rand.New(rand.NewPCG(1, 2)).Shuffle(len(ks), func(i, j int) { ks[i], ks[j] = ks[j], ks[i] })
	return ks
}

func filled(newMultimap func() Multimap[int, int], keys []int) Multimap[int, int] {
	m := newMultimap()
	for i, k := range keys {
		m.Put(k, i)
	}
	return m
}

// BenchmarkPut measures building a multimap of benchKeys keys with
// benchPerKey values each.
func BenchmarkPut(b *testing.B) {
	keys := benchPairs()
	for _, bm := range benchMultimaps {
		b.Run(bm.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				filled(bm.new, keys)
			}
		})
	}
}

// BenchmarkGet measures looking a key up and walking its values.
func BenchmarkGet(b *testing.B) {
	keys := benchPairs()
	for _, bm := range benchMultimaps {
		b.Run(bm.name, func(b *testing.B) {
			m := filled(bm.new, keys)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				for range m.Get(keys[i%len(keys)]) {
				}
				i++
			}
		})
	}
}

// BenchmarkRemove measures removing the last value of a key, then putting it
// back so the multimap keeps its size.
func BenchmarkRemove(b *testing.B) {
	keys := benchPairs()
	for _, bm := range benchMultimaps {
		b.Run(bm.name, func(b *testing.B) {
			m := filled(bm.new, keys)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				k := keys[i%len(keys)]
				m.Put(k, -1)
				m.Remove(k, -1)
				i++
			}
		})
	}
}

// BenchmarkRemoveAll measures removing a key with its values, then putting
// one value back.
func BenchmarkRemoveAll(b *testing.B) {
	keys := benchPairs()
	for _, bm := range benchMultimaps {
		b.Run(bm.name, func(b *testing.B) {
			m := filled(bm.new, keys)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				k := keys[i%len(keys)]
				m.RemoveAll(k)
				m.Put(k, i)
				i++
			}
		})
	}
}

// BenchmarkAll measures a full walk of every pair.
func BenchmarkAll(b *testing.B) {
	keys := benchPairs()
	for _, bm := range benchMultimaps {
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
