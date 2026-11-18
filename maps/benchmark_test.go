package maps

import (
	"math/rand/v2"
	"slices"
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

// sink keeps lookup results alive, so the compiler cannot drop a lookup whose
// result is unused.
var sink int

// BenchmarkVsStdlibHashMap runs the same workloads on HashMap (impl=ds) and
// the built-in map (impl=stdlib), with benchSize keys. Compare them with
// benchstat -col /impl.
func BenchmarkVsStdlibHashMap(b *testing.B) {
	keys := benchKeys()
	newDS := func() *HashMap[int, int] {
		m := NewHashMap[int, int]()
		for _, k := range keys {
			m.Put(k, k)
		}
		return m
	}
	newStdlib := func() map[int]int {
		m := map[int]int{}
		for _, k := range keys {
			m[k] = k
		}
		return m
	}
	b.Run("Put/impl=ds", func(b *testing.B) { // build a map of benchSize keys
		b.ReportAllocs()
		for b.Loop() {
			newDS()
		}
	})
	b.Run("Put/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			newStdlib()
		}
	})
	b.Run("GetHit/impl=ds", func(b *testing.B) {
		m := newDS()
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			v, _ := m.Get(keys[i%benchSize])
			n += v
			i++
		}
		sink = n
	})
	b.Run("GetHit/impl=stdlib", func(b *testing.B) {
		m := newStdlib()
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			v := m[keys[i%benchSize]]
			n += v
			i++
		}
		sink = n
	})
	b.Run("GetMiss/impl=ds", func(b *testing.B) {
		m := newDS()
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			if _, ok := m.Get(keys[i%benchSize] + benchSize); ok {
				n++
			}
			i++
		}
		sink = n
	})
	b.Run("GetMiss/impl=stdlib", func(b *testing.B) {
		m := newStdlib()
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			if _, ok := m[keys[i%benchSize]+benchSize]; ok {
				n++
			}
			i++
		}
		sink = n
	})
	b.Run("RemovePut/impl=ds", func(b *testing.B) { // the map keeps benchSize keys
		m := newDS()
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			k := keys[i%benchSize]
			m.Remove(k)
			m.Put(k, k)
			i++
		}
	})
	b.Run("RemovePut/impl=stdlib", func(b *testing.B) {
		m := newStdlib()
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			k := keys[i%benchSize]
			delete(m, k)
			m[k] = k
			i++
		}
	})
}

// BenchmarkVsStdlibTreeMap runs static lookups on a TreeMap (impl=ds) and on
// a sorted slice searched with slices.BinarySearch (impl=stdlib). Both hold
// the benchSize keys 0, 2, 4 and so on, so Floor of an odd key lands between
// two keys. The slice has no O(log n) insert or remove: it only fits keys
// that are known up front.
func BenchmarkVsStdlibTreeMap(b *testing.B) {
	perm := benchKeys()
	m := NewTreeMap[int, int]()
	for _, k := range perm {
		m.Put(2*k, k)
	}
	sorted, values := make([]int, benchSize), make([]int, benchSize)
	for i := range benchSize {
		sorted[i], values[i] = 2*i, i
	}
	b.Run("Get/impl=ds", func(b *testing.B) {
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			v, _ := m.Get(2 * perm[i%benchSize])
			n += v
			i++
		}
		sink = n
	})
	b.Run("Get/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			if j, ok := slices.BinarySearch(sorted, 2*perm[i%benchSize]); ok {
				n += values[j]
			}
			i++
		}
		sink = n
	})
	b.Run("Floor/impl=ds", func(b *testing.B) {
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			if _, v, ok := m.Floor(2*perm[i%benchSize] + 1); ok {
				n += v
			}
			i++
		}
		sink = n
	})
	b.Run("Floor/impl=stdlib", func(b *testing.B) {
		b.ReportAllocs()
		n, i := 0, 0
		for b.Loop() {
			j, ok := slices.BinarySearch(sorted, 2*perm[i%benchSize]+1)
			if !ok {
				j-- // the largest key below the query
			}
			if j >= 0 {
				n += values[j]
			}
			i++
		}
		sink = n
	})
}
