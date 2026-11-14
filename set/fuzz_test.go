package set

import (
	"errors"
	"math/rand/v2"
	"testing"
)

// maxOps caps the operations decoded from one input. Every code path is
// reachable well within the cap, and the fuzzer minimizes each new input in
// time quadratic in its length, so longer inputs would only slow it down.
// The Test*Random tests cover long runs.
const maxOps = 64

// decodeOps turns each (op, value) byte pair of data into an op on a value
// below limit. Of the 256 op bytes, 100 mean Add, 70 Remove, 50 Contains,
// 30 the target's own operation and 6 Clear.
func decodeOps(data []byte, limit int) []op {
	data = data[:min(len(data), 2*maxOps)]
	ops := make([]op, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		o := op{value: int(data[i+1]) % limit}
		switch b := data[i]; {
		case b < 100:
			o.kind = opAdd
		case b < 170:
			o.kind = opRemove
		case b < 220:
			o.kind = opContains
		case b < 250:
			o.kind = opExtra
		default:
			o.kind = opClear
		}
		ops = append(ops, o)
	}
	return ops
}

// addSeeds gives every fuzz target the same seed corpus: no operation, a
// short hand-written sequence, ascending adds then removes, and a
// pseudo-random sequence.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 5, 0, 3, 0, 70, 220, 4, 100, 3, 170, 3, 0, 3, 220, 200, 0, 5, 100, 8, 170, 5, 250, 0, 0, 1, 221, 1})
	var sorted []byte
	for v := range byte(70) {
		sorted = append(sorted, 0, 3*v)
	}
	sorted = append(sorted, 220, 0, 221, 130)
	for v := range byte(70) {
		sorted = append(sorted, 100, 3*v)
	}
	f.Add(sorted)
	rng := rand.New(rand.NewPCG(1, 2))
	random := make([]byte, 2*maxOps)
	for i := range random {
		random[i] = byte(rng.IntN(256))
	}
	f.Add(random)
}

// FuzzHashSet runs the operations on a HashSet with the default hasher and
// on one where every value collides.
func FuzzHashSet(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		ss := []Set[int]{NewHashSet[int](), NewHashSetFunc[int](constHasher[int]{})}
		replay(t, decodeOps(data, 64), ss, nil)
	})
}

// FuzzLinkedHashSet also checks the insertion order after every step, with
// both hashers.
func FuzzLinkedHashSet(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		a, b := NewLinkedHashSet[int](), NewLinkedHashSetFunc[int](constHasher[int]{})
		checkA, checkB := orderChecker(a), orderChecker(b)
		replay(t, decodeOps(data, 64), []Set[int]{a, b}, func(o op, want map[int]bool) error {
			return errors.Join(checkA(o, want), checkB(o, want))
		})
	})
}

// FuzzTreeSet also checks the order queries at every op's value against a
// sorted slice.
func FuzzTreeSet(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		s := NewTreeSet[int]()
		replay(t, decodeOps(data, 64), []Set[int]{s}, sortedChecker(s))
	})
}

// FuzzBitset spreads the values over four words and mixes in UnionWith,
// IntersectWith and DifferenceWith.
func FuzzBitset(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		b := new(Bitset)
		replay(t, decodeOps(data, 256), []Set[int]{b}, wordOpChecker(b))
	})
}
