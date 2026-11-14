package filter

import (
	"maps"
	"math/rand/v2"
	"testing"
)

// The fuzz targets decode their input as a size byte (see fuzzSize), then
// pairs of bytes: an operation, then a value in 0 to 255. The small value
// range makes duplicates and collisions common, and the small filters fill up
// quickly: the smallest Bloom filters have 5 bits for 3 hashes, so a value's
// positions often coincide and counters saturate, and the smallest cuckoo
// filters have one or two buckets, so a value's two buckets often coincide.
// Every result is compared with the model as it comes; the structure is
// checked once at the end.

// fuzzSize consumes the first byte of data, if any, as a filter size in 1 to 32.
func fuzzSize(data []byte) (int, []byte) {
	if len(data) == 0 {
		return 1, data
	}
	return 1 + int(data[0]%32), data[1:]
}

// addSeeds gives f a seed corpus: a few hand-written inputs and random ones.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 1, 1, 1, 2, 1, 1, 1})
	f.Add([]byte{0, 7, 0, 7, 0, 7, 1, 7, 1, 7, 1, 7, 1, 7})
	// Size 1, then 1000 adds of 4 values: tiny filters that saturate.
	saturate := []byte{0}
	for i := range 1000 {
		saturate = append(saturate, 0, byte(i%4))
	}
	f.Add(saturate)
	r := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{16, 64, 256, 1024} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(r.IntN(256))
		}
		f.Add(data)
	}
}

func FuzzBloomFilter(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		n, data := fuzzSize(data)
		bf := NewBloomFilter[int](n, 0.1)
		model := map[int]bool{}
		for ; len(data) >= 2; data = data[2:] {
			v := int(data[1])
			switch data[0] % 2 {
			case 0:
				bf.Add(v)
				model[v] = true
			case 1:
				if model[v] && !bf.MayContain(v) {
					t.Fatalf("false negative: MayContain(%d) = false", v)
				}
			}
		}
		bf.checkInvariants(t, maps.Keys(model))
	})
}

func FuzzCountingBloomFilter(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		n, data := fuzzSize(data)
		cf := NewCountingBloomFilter[int](n, 0.1)
		model := map[int]int{}
		for ; len(data) >= 2; data = data[2:] {
			v := int(data[1])
			switch data[0] % 3 {
			case 0:
				cf.Add(v)
				model[v]++
			case 1:
				countingRemove(cf, model, v)
			case 2:
				if model[v] > 0 && !cf.MayContain(v) {
					t.Fatalf("false negative: MayContain(%d) = false", v)
				}
			}
		}
		cf.checkInvariants(t, maps.All(model))
	})
}

func FuzzCuckooFilter(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		capacity, data := fuzzSize(data)
		cf := NewCuckooFilter[int](capacity) // 1 to 16 buckets
		model := map[int]int{}
		for ; len(data) >= 2; data = data[2:] {
			cuckooStep(t, cf, model, int(data[0]%4), int(data[1]))
		}
		cf.checkInvariants(t, maps.All(model))
	})
}
