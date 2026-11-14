package skiplist

import (
	"math/rand/v2"
	"strconv"
	"testing"
)

// maxOps caps the operations decoded from one input. 128 operations on keys
// 0 to 63 reach every code path and a few levels, and the fuzzer minimizes
// inputs in time quadratic in their length. TestSkipListRandom covers long
// runs on more keys.
const maxOps = 128

// FuzzSkipList decodes each (op, key) byte pair into an operation (kindOf
// the op byte, on key byte % 64) and checks every result against a sorted
// slice, and the invariants after every step. seed reseeds the random
// levels, so the fuzzer also varies the shape of the list (seed 2 gives the
// levels of NewSkipList).
func FuzzSkipList(f *testing.F) {
	f.Add(uint64(2), []byte{})
	f.Add(uint64(2), []byte{0, 5, 0, 3, 0, 8, 140, 4, 90, 3, 165, 3, 180, 3, 195, 6, 210, 2, 225, 0, 235, 9, 245, 9, 254, 0, 0, 1})
	var sorted []byte // ascending puts, every query, then ascending removes
	for k := range byte(40) {
		sorted = append(sorted, 0, k)
	}
	for op := byte(140); op < 254; op += 15 {
		sorted = append(sorted, op, 17)
	}
	for k := range byte(40) {
		sorted = append(sorted, 90, k)
	}
	f.Add(uint64(2), sorted)
	f.Add(uint64(9), sorted)
	rng := rand.New(rand.NewPCG(1, 2))
	random := make([]byte, 2*maxOps)
	for i := range random {
		random[i] = byte(rng.IntN(256))
	}
	f.Add(uint64(2), random)
	f.Add(uint64(5), random)

	f.Fuzz(func(t *testing.T, seed uint64, data []byte) {
		data = data[:min(len(data), 2*maxOps)]
		l, m := NewSkipList[int, string](), &model{}
		l.rng.Seed(1, seed)
		for i := 0; i+1 < len(data); i += 2 {
			kind, key := kindOf(data[i]), int(data[i+1]%64)
			if err := apply(l, m, kind, key, strconv.Itoa(i/2)); err != nil {
				t.Fatalf("op %d (kind %d, key %d): %v", i/2, kind, key, err)
			}
		}
		if err := sameContents(l, *m); err != nil {
			t.Fatalf("at the end: %v", err)
		}
	})
}
