package sequence

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// FuzzImplicitTreap mirrors every operation on a slice. The input is read as
// triples of bytes: an opcode, then x and y, which are scaled to positions in
// [0, Len] or used as the value. Opcode 255 clears the sequence; otherwise
// opcode%6 picks Insert, Delete, At, Set, Reverse or Append. Every result is
// compared with the slice as it comes; the contents and the treap invariants
// are checked after each step.
func FuzzImplicitTreap(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 1, 0, 255, 2, 0, 128, 3, 4, 0, 255, 2, 0, 0})
	f.Add([]byte{5, 1, 1, 5, 2, 2, 5, 3, 3, 4, 0, 255, 4, 64, 192, 1, 128, 0, 255, 0, 0, 5, 9, 9})
	r := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{64, 256, 1024} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(r.IntN(256))
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		s := NewImplicitTreap[int]()
		var model []int
		for ; len(data) >= 3; data = data[3:] {
			op, x, y := data[0], int(data[1]), int(data[2])
			n := len(model)
			i, j := x*n/255, y*n/255 // positions in [0, n]
			switch {
			case op == 255:
				s.Clear()
				model = nil
			case op%6 == 0:
				s.Insert(i, y)
				model = slices.Insert(model, i, y)
			case op%6 == 1 && i < n:
				if got := s.Delete(i); got != model[i] {
					t.Fatalf("Delete(%d) = %d, want %d", i, got, model[i])
				}
				model = slices.Delete(model, i, i+1)
			case op%6 == 2 && i < n:
				if got := s.At(i); got != model[i] {
					t.Fatalf("At(%d) = %d, want %d", i, got, model[i])
				}
			case op%6 == 3 && i < n:
				s.Set(i, y)
				model[i] = y
			case op%6 == 4:
				l, r := min(i, j), max(i, j)
				s.Reverse(l, r)
				slices.Reverse(model[l:r])
			case op%6 == 5:
				s.Append(x, y)
				model = append(model, x, y)
			}
			check(t, s, model)
		}
	})
}
