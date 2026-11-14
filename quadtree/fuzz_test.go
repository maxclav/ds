package quadtree

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"testing"
)

// maxFuzzOps caps the operations decoded per input so every execution stays fast.
const maxFuzzOps = 256

// FuzzQuadtree decodes data into up to maxFuzzOps 5-byte operations (insert,
// remove, contains, range or nearest) on a 16x16 integer box, with
// coordinates reaching a little outside it, checks each result against the
// brute-force model and the tree invariants after every step, and compares
// the full contents at the end.
func FuzzQuadtree(f *testing.F) {
	f.Add([]byte{})
	// Six copies of one point (past the depth cap), then removals.
	f.Add([]byte{
		0, 5, 5, 0, 0, 0, 5, 5, 0, 0, 0, 5, 5, 0, 0, 0, 5, 5, 0, 0, 0, 5, 5, 0, 0, 0, 5, 5, 0, 0,
		4, 0, 0, 19, 19, 5, 6, 6, 0, 0, 2, 5, 5, 0, 0, 2, 5, 5, 0, 0, 2, 5, 5, 0, 0,
	})
	rng := rand.New(rand.NewPCG(1, 2))
	for range 3 {
		seed := make([]byte, 5*200)
		for i := range seed {
			seed[i] = byte(rng.Uint32())
		}
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		h := newHarness(0, 0, 15, 15)
		data = data[:min(len(data), 5*maxFuzzOps)]
		for ; len(data) >= 5; data = data[5:] {
			op := data[0]
			p := Point[int]{int(data[1]%20) - 2, int(data[2]%20) - 2}
			q := Point[int]{int(data[3]%20) - 2, int(data[4]%20) - 2}
			switch op % 6 {
			case 0, 1:
				h.insert(t, p)
			case 2:
				if op&8 != 0 && len(h.model) > 0 {
					p = h.model[int(data[1])%len(h.model)]
				}
				h.remove(t, p)
			case 3:
				h.contains(t, p)
			case 4:
				h.rangeQuery(t, p, q) // may be inverted: then it must yield nothing
			case 5:
				h.nearest(t, p)
			}
			checkInvariants(t, h.tree)
		}
		h.check(t)
	})
}

// FuzzQuadtreeFloat64 decodes data into up to maxFuzzOps 33-byte operations
// whose four coordinates are raw float64 bit patterns (any magnitude,
// subnormals, infinities, NaN, -0) on the full float64 box, and checks each
// result against the brute-force model and the tree invariants.
func FuzzQuadtreeFloat64(f *testing.F) {
	f.Add([]byte{})
	rng := rand.New(rand.NewPCG(1, 2))
	for range 3 {
		seed := make([]byte, 33*100)
		for i := range seed {
			seed[i] = byte(rng.Uint32())
		}
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		const m = math.MaxFloat64
		h := newHarness(-m, -m, m, m)
		data = data[:min(len(data), 33*maxFuzzOps)]
		for ; len(data) >= 33; data = data[33:] {
			var c [4]float64
			for i := range c {
				c[i] = math.Float64frombits(binary.LittleEndian.Uint64(data[1+8*i:]))
			}
			p, q := Point[float64]{c[0], c[1]}, Point[float64]{c[2], c[3]}
			switch op := data[0]; op % 6 {
			case 0, 1:
				h.insert(t, p)
			case 2:
				if op&8 != 0 && len(h.model) > 0 {
					p = h.model[int(data[1])%len(h.model)]
				}
				h.remove(t, p)
			case 3:
				h.contains(t, p)
			case 4:
				h.rangeQuery(t, p, q)
			case 5:
				if math.IsNaN(p.X) || math.IsNaN(p.Y) { // no distance to check against
					if _, ok := h.tree.Nearest(p); ok != (len(h.model) > 0) {
						t.Fatalf("Nearest(%v) ok = %v with %d points", p, ok, len(h.model))
					}
					break
				}
				h.nearest(t, p)
			}
			checkInvariants(t, h.tree)
		}
		h.check(t)
	})
}
