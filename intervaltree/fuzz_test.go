package intervaltree

import (
	"slices"
	"testing"
)

// FuzzIntervalTree reads the input three bytes at a time as (operation, a,
// b), applies each operation to an IntervalTree and to the brute-force model,
// and compares every result and the structural invariants after each step.
func FuzzIntervalTree(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 1, 2, 0, 3, 4, 5, 1, 2, 3, 1, 3, 6, 1, 0})
	f.Add([]byte{0, 10, 5, 1, 11, 5, 2, 12, 5, 0, 13, 5, 1, 14, 5, 3, 12, 6, 5, 9, 9, 6, 13, 0})
	f.Add([]byte{0, 0, 0, 0, 1, 1, 0, 2, 2, 0, 3, 3, 7, 0, 0, 0, 5, 5, 4, 5, 6, 7, 1, 7})
	f.Add([]byte("interval trees overlap and stab, with deletes and gets in between"))
	f.Fuzz(func(t *testing.T, data []byte) {
		tr := NewIntervalTree[int, int]()
		var m model
		step := 0
		for c := range slices.Chunk(data, 3) {
			if len(c) < 3 {
				break
			}
			exercise(t, tr, &m, int(c[0]), int(c[1]), int(c[2]), step)
			step++
		}
		if got := slices.Collect(tr.All()); !slices.Equal(got, m.ivs) {
			t.Fatalf("All() = %v, want %v", got, m.ivs)
		}
	})
}
