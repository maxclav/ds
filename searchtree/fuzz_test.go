package searchtree

import (
	"math/rand/v2"
	"strconv"
	"testing"
)

// fuzzSearchTree reads data as (operation, key) byte pairs, applies each
// operation to tree and to the sorted slice model, and fails on the first
// difference or broken invariant. Keys are taken modulo 64 so inserts and
// deletes keep hitting each other.
func fuzzSearchTree(t *testing.T, tree SearchTree[int, string], data []byte) {
	m := &model{}
	for i := 0; i+1 < len(data); i += 2 {
		op, key := decodeOp(data[i]), int(data[i+1])%64
		if err := applyOp(tree, m, op, key, strconv.Itoa(i)); err != nil {
			t.Fatalf("pair %d: %v", i/2, err)
		}
		if err := checkStep(tree, m); err != nil {
			t.Fatalf("pair %d (op %d, key %d): %v", i/2, op, key, err)
		}
	}
	if err := sameContents(tree, m); err != nil {
		t.Fatal(err)
	}
}

// addSeeds gives every fuzz target the same seed corpus: no operation, a
// short hand-written sequence, ascending inserts then deletes, and a long
// pseudo-random sequence.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 5, 0, 3, 0, 8, 140, 4, 175, 6, 190, 6, 205, 5, 220, 1, 100, 5, 240, 0, 250, 0, 255, 0, 0, 1})
	var sorted []byte
	for k := range byte(40) {
		sorted = append(sorted, 0, k)
	}
	for k := range byte(40) {
		sorted = append(sorted, 100, k, 220, k)
	}
	f.Add(sorted)
	rng := rand.New(rand.NewPCG(1, 2))
	random := make([]byte, 2000)
	for i := range random {
		random[i] = byte(rng.IntN(255))
	}
	f.Add(random)
}

func FuzzBST(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) { fuzzSearchTree(t, NewBST[int, string](), data) })
}

func FuzzAVLTree(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) { fuzzSearchTree(t, NewAVLTree[int, string](), data) })
}

func FuzzRedBlackTree(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) { fuzzSearchTree(t, NewRedBlackTree[int, string](), data) })
}

func FuzzSplayTree(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) { fuzzSearchTree(t, NewSplayTree[int, string](), data) })
}

func FuzzTreap(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) { fuzzSearchTree(t, NewTreap[int, string](), data) })
}

// FuzzBTree also lets the input pick the minimum degree, from 2 to 5.
func FuzzBTree(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		degree := 2
		if len(data)%2 == 1 {
			degree += int(data[0] % 4)
			data = data[1:]
		}
		fuzzSearchTree(t, NewBTree[int, string](degree), data)
	})
}

// FuzzBPlusTree also lets the input pick the order, from 3 to 8.
func FuzzBPlusTree(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		order := 3
		if len(data)%2 == 1 {
			order += int(data[0] % 6)
			data = data[1:]
		}
		fuzzSearchTree(t, NewBPlusTree[int, string](order), data)
	})
}
