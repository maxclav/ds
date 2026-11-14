package kdtree

import (
	"math/rand/v2"
	"testing"
)

// FuzzKDTree decodes data into a header byte (dimension k from 1 to 3 and a
// number of initial points), the initial points (k bytes each, built with
// NewKDTree), then 7-byte operations: an opcode and two points p and q. Each
// operation is checked against the brute-force model, and the invariants after
// every step (the full contents every 16 steps and at the end). Coordinates
// are small so duplicates and ties are common. Only the first 200 operations
// are used, which keeps each run fast enough for the fuzzer to minimize.
func FuzzKDTree(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{1, 0, 1, 2, 3, 4, 5, 6, 2, 1, 2, 0, 0, 0, 0, 3, 1, 2, 0, 0, 0, 0})
	rng := rand.New(rand.NewPCG(1, 2))
	for k := range 3 {
		seed := make([]byte, 1+3*30+7*120)
		for i := range seed {
			seed[i] = byte(rng.Uint32())
		}
		seed[0] = byte(k + 3*30)
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}
		k, n := int(data[0])%3+1, int(data[0])/3
		data = data[1:]
		point := func(b []byte) []int {
			p := make([]int, k)
			for i := range p {
				p[i] = int(b[i] % 16)
			}
			return p
		}
		initial := make([][]int, min(n, len(data)/k))
		for i := range initial {
			initial[i] = point(data[i*k:])
		}
		// Cap the operations so a large mutated input cannot stall the fuzzer.
		data = data[len(initial)*k:][:min(len(data)-len(initial)*k, 7*200)]
		h := newHarness(k, initial)
		h.check(t)
		h.checkAll(t)
		for step := 0; len(data) >= 7; data, step = data[7:], step+1 {
			op, p, q := data[0], point(data[1:]), point(data[4:])
			switch op % 6 {
			case 0, 1:
				h.insert(t, p)
			case 2:
				if op&8 != 0 && len(h.model) > 0 {
					h.delete(t, h.model[int(data[1])%len(h.model)])
				} else {
					h.delete(t, p)
				}
			case 3:
				h.contains(t, p)
				h.nearest(t, p)
			case 4:
				h.kNearest(t, p, int(op>>3)%10)
			case 5:
				// q holds the box extents; 15 makes that axis inverted.
				hi := make([]int, k)
				for i := range hi {
					hi[i] = p[i] + q[i]%8
					if q[i] == 15 {
						hi[i] = p[i] - 1
					}
				}
				h.rangeQuery(t, p, hi)
			}
			h.check(t)
			if step%16 == 0 {
				h.checkAll(t)
			}
		}
		h.checkAll(t)
	})
}
