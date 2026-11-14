package rtree

import (
	"math/rand/v2"
	"testing"
)

// maxFuzzOps caps the operations decoded per input so every execution stays fast.
const maxFuzzOps = 256

// FuzzRTree decodes data into a node size followed by up to maxFuzzOps
// 5-byte operations (insert, delete or search), checks each result against
// the brute-force model and the tree invariants after every step, and
// compares the full contents at the end.
func FuzzRTree(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 1, 2, 3, 4, 2, 1, 2, 3, 4, 3, 0, 0, 31, 31})
	rng := rand.New(rand.NewPCG(1, 2))
	for size := range 3 {
		seed := make([]byte, 1+5*100)
		for i := range seed {
			seed[i] = byte(rng.Uint32())
		}
		seed[0] = byte(size)
		f.Add(seed)
	}
	sizes := [][2]int{{2, 4}, {2, 5}, {3, 8}}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}
		s := sizes[int(data[0])%len(sizes)]
		h := harness{tree: NewRTreeSize[int, int](s[0], s[1])}
		data = data[1:min(len(data), 1+5*maxFuzzOps)]
		for ; len(data) >= 5; data = data[5:] {
			op, b := data[0], data[1:5]
			x, y := int(b[0]%32), int(b[1]%32)
			r := Rect[int]{x, y, x + int(b[2]%8), y + int(b[3]%8)}
			v := int(op>>3) % 4
			switch op % 4 {
			case 0, 1:
				h.insert(t, r, v)
			case 2:
				if op&4 != 0 && len(h.model) > 0 {
					it := h.model[int(b[0])%len(h.model)]
					h.delete(t, it.r, it.v)
				} else {
					h.delete(t, r, v)
				}
			case 3:
				h.search(t, r)
			}
			checkInvariants(t, h.tree)
		}
		h.check(t)
	})
}
