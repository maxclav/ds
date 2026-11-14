package skiplist

import (
	"math/rand/v2"
	"testing"
)

const benchSize = 10_000

// benchKeys returns 0 to benchSize-1 in a fixed random order.
func benchKeys() []int {
	return rand.New(rand.NewPCG(1, 2)).Perm(benchSize)
}

func filled(keys []int) *SkipList[int, int] {
	l := NewSkipList[int, int]()
	for _, k := range keys {
		l.Put(k, k)
	}
	return l
}

// BenchmarkPut measures building a list of benchSize keys.
func BenchmarkPut(b *testing.B) {
	keys := benchKeys()
	b.ReportAllocs()
	for b.Loop() {
		filled(keys)
	}
}

func BenchmarkGet(b *testing.B) {
	keys := benchKeys()
	l := filled(keys)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		l.Get(keys[i%benchSize])
		i++
	}
}

// BenchmarkRemovePut removes a key and puts it back, so the size stays
// benchSize.
func BenchmarkRemovePut(b *testing.B) {
	keys := benchKeys()
	l := filled(keys)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		k := keys[i%benchSize]
		l.Remove(k)
		l.Put(k, k)
		i++
	}
}

func BenchmarkFloor(b *testing.B) {
	keys := benchKeys()
	l := filled(keys)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		l.Floor(keys[i%benchSize])
		i++
	}
}

func BenchmarkRank(b *testing.B) {
	keys := benchKeys()
	l := filled(keys)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		l.Rank(keys[i%benchSize])
		i++
	}
}

func BenchmarkSelect(b *testing.B) {
	keys := benchKeys()
	l := filled(keys)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		l.Select(keys[i%benchSize])
		i++
	}
}

// BenchmarkAll measures a full walk of benchSize keys.
func BenchmarkAll(b *testing.B) {
	l := filled(benchKeys())
	b.ReportAllocs()
	for b.Loop() {
		for range l.All() {
		}
	}
}

// BenchmarkBackward measures a full walk of benchSize keys from the end.
func BenchmarkBackward(b *testing.B) {
	l := filled(benchKeys())
	b.ReportAllocs()
	for b.Loop() {
		for range l.Backward() {
		}
	}
}
