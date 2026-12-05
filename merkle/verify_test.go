package merkle

import (
	"math"
	"slices"
	"testing"
)

// TestVerifyInclusionTampering changes one byte of the leaf, of any proof
// hash or of the root, drops or adds a hash: every change must fail.
func TestVerifyInclusionTampering(t *testing.T) {
	for n := 1; n <= 16; n++ {
		tree := NewTree(leaves(n)...)
		root := tree.Root()
		for i := range n {
			proof := tree.InclusionProof(i)
			if !VerifyInclusion(leaf(i), i, n, proof, root) {
				t.Fatalf("size %d: genuine proof of leaf %d rejected", n, i)
			}
			for j := range proof {
				for b := range 32 {
					bad := slices.Clone(proof)
					bad[j][b] ^= 1
					if VerifyInclusion(leaf(i), i, n, bad, root) {
						t.Fatalf("size %d, leaf %d: proof with byte %d of hash %d flipped verified", n, i, b, j)
					}
				}
			}
			for b := range len(leaf(i)) {
				bad := leaf(i)
				bad[b] ^= 1
				if VerifyInclusion(bad, i, n, proof, root) {
					t.Fatalf("size %d, leaf %d: leaf with byte %d flipped verified", n, i, b)
				}
			}
			for b := range 32 {
				bad := root
				bad[b] ^= 1
				if VerifyInclusion(leaf(i), i, n, proof, bad) {
					t.Fatalf("size %d, leaf %d: root with byte %d flipped verified", n, i, b)
				}
			}
			if len(proof) > 0 && VerifyInclusion(leaf(i), i, n, proof[:len(proof)-1], root) {
				t.Fatalf("size %d, leaf %d: proof without its last hash verified", n, i)
			}
			if VerifyInclusion(leaf(i), i, n, append(slices.Clone(proof), root), root) {
				t.Fatalf("size %d, leaf %d: proof with an extra hash verified", n, i)
			}
		}
	}
}

// TestVerifyInclusionWrongIndexOrSize checks every proof against every other
// (index, size) pair with the same leaf and root. The verifier knows index
// and size only through the turns of the path, so a wrong pair must fail
// exactly when its turns differ. When they match, the proof passes: that is
// why the size must be trusted as much as the root.
func TestVerifyInclusionWrongIndexOrSize(t *testing.T) {
	for n := 1; n <= 20; n++ {
		tree := NewTree(leaves(n)...)
		root := tree.Root()
		for i := range n {
			proof := tree.InclusionProof(i)
			for size := 1; size <= 24; size++ {
				for index := range size {
					want := slices.Equal(turns(index, size), turns(i, n))
					if got := VerifyInclusion(leaf(i), index, size, proof, root); got != want {
						t.Fatalf("proof of leaf %d in %d leaves checked as (%d, %d): got %v, want %v", i, n, index, size, got, want)
					}
				}
			}
			for _, bad := range [][2]int{{-1, n}, {n, n}, {i, 0}, {i, -1}, {math.MinInt, n}, {i, math.MinInt}} {
				if VerifyInclusion(leaf(i), bad[0], bad[1], proof, root) {
					t.Fatalf("proof of leaf %d in %d leaves verified as (%d, %d)", i, n, bad[0], bad[1])
				}
			}
		}
	}
	// The trusted-size example: leaf 0's proof from 5 leaves passes with size
	// 6, since leaf 0 makes three left turns in both trees.
	five := NewTree(leaves(5)...)
	if !VerifyInclusion(leaf(0), 0, 6, five.InclusionProof(0), five.Root()) {
		t.Fatal("leaf 0's proof from 5 leaves should also pass with size 6")
	}
}

func TestVerifyInclusionSmallCases(t *testing.T) {
	one := leafHash(leaf(0))
	tests := []struct {
		name        string
		index, size int
		proof       [][32]byte
		root        [32]byte
		want        bool
	}{
		{"single leaf", 0, 1, nil, one, true},
		{"single leaf, wrong root", 0, 1, nil, emptyRoot, false},
		{"single leaf, extra hash", 0, 1, [][32]byte{one}, one, false},
		{"empty tree", 0, 0, nil, emptyRoot, false},
		{"index past size", 1, 1, nil, one, false},
		{"missing hashes", 0, 2, nil, one, false},
		{"huge size", 0, math.MaxInt, nil, one, false},
	}
	for _, tt := range tests {
		if got := VerifyInclusion(leaf(0), tt.index, tt.size, tt.proof, tt.root); got != tt.want {
			t.Errorf("%s: VerifyInclusion = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// TestVerifyConsistencyTampering changes one byte of any proof hash, drops
// or adds a hash, or passes wrong roots: every change must fail.
func TestVerifyConsistencyTampering(t *testing.T) {
	var tree Tree
	roots := [][32]byte{tree.Root()}
	for n := 1; n <= 16; n++ {
		tree.Append(leaf(n - 1))
		roots = append(roots, tree.Root())
		for m := 1; m < n; m++ {
			proof := tree.ConsistencyProof(m)
			if !VerifyConsistency(m, n, proof, roots[m], roots[n]) {
				t.Fatalf("genuine proof from %d to %d rejected", m, n)
			}
			for j := range proof {
				for b := range 32 {
					bad := slices.Clone(proof)
					bad[j][b] ^= 1
					if VerifyConsistency(m, n, bad, roots[m], roots[n]) {
						t.Fatalf("proof from %d to %d with byte %d of hash %d flipped verified", m, n, b, j)
					}
				}
			}
			for name, bad := range map[string][][32]byte{
				"without its first hash": proof[1:],
				"without its last hash":  proof[:len(proof)-1],
				"with an extra hash":     append(slices.Clone(proof), roots[n]),
				"reversed":               reversed(proof),
			} {
				if VerifyConsistency(m, n, bad, roots[m], roots[n]) && !slices.Equal(bad, proof) {
					t.Fatalf("proof from %d to %d %s verified", m, n, name)
				}
			}
			if VerifyConsistency(m, n, proof, roots[m-1], roots[n]) {
				t.Fatalf("proof from %d to %d verified with the root of %d leaves as the old root", m, n, m-1)
			}
			if VerifyConsistency(m, n, proof, roots[m], roots[n-1]) {
				t.Fatalf("proof from %d to %d verified with the root of %d leaves as the new root", m, n, n-1)
			}
			if VerifyConsistency(m, n, proof, roots[n], roots[m]) {
				t.Fatalf("proof from %d to %d verified with the roots swapped", m, n)
			}
		}
	}
}

// reversed returns a reversed copy of s.
func reversed(s [][32]byte) [][32]byte {
	out := slices.Clone(s)
	slices.Reverse(out)
	return out
}

// TestVerifyConsistencyWrongSizes checks every proof against every other
// pair of sizes, with the true roots for those sizes: it must pass exactly
// when it is also the genuine proof for that pair.
func TestVerifyConsistencyWrongSizes(t *testing.T) {
	const maxSize = 20
	roots := make([][32]byte, maxSize+1)
	proofs := make([][][][32]byte, maxSize+1) // proofs[n][m] is PROOF(m, D[0:n])
	for n := range proofs {
		prefix := NewTree(leaves(n)...)
		roots[n] = prefix.Root()
		for m := 0; m <= n; m++ {
			proofs[n] = append(proofs[n], prefix.ConsistencyProof(m))
		}
	}
	for n := 0; n <= maxSize; n++ {
		for m := 0; m <= n; m++ {
			proof := proofs[n][m]
			for newSize := 0; newSize <= maxSize; newSize++ {
				for oldSize := -1; oldSize <= maxSize; oldSize++ {
					want := oldSize >= 0 && oldSize <= newSize && slices.Equal(proof, proofs[newSize][oldSize])
					oldRoot := emptyRoot
					if oldSize >= 0 {
						oldRoot = roots[oldSize]
					}
					if got := VerifyConsistency(oldSize, newSize, proof, oldRoot, roots[newSize]); got != want {
						t.Fatalf("proof from %d to %d checked from %d to %d: got %v, want %v", m, n, oldSize, newSize, got, want)
					}
				}
			}
		}
	}
}

func TestVerifyConsistencySmallCases(t *testing.T) {
	a, b := leafHash(leaf(0)), leafHash(leaf(1))
	tests := []struct {
		name             string
		oldSize, newSize int
		proof            [][32]byte
		oldRoot, newRoot [32]byte
		want             bool
	}{
		{"equal sizes, equal roots", 3, 3, nil, a, a, true},
		{"equal sizes, different roots", 3, 3, nil, a, b, false},
		{"equal sizes, non-empty proof", 3, 3, [][32]byte{a}, a, a, false},
		{"from the empty tree", 0, 5, nil, emptyRoot, b, true},
		{"from the empty tree, non-empty proof", 0, 5, [][32]byte{a}, emptyRoot, b, false},
		{"both empty", 0, 0, nil, emptyRoot, emptyRoot, true},
		{"shrinking", 2, 1, nil, a, b, false},
		{"negative old size", -1, 1, nil, a, b, false},
		{"empty proof", 1, 2, nil, a, b, false},
		{"power of two, empty proof", 2, 3, nil, a, b, false},
		{"too many hashes", 1, 2, [][32]byte{b, b}, a, nodeHash(a, b), false},
		{"one leaf to two", 1, 2, [][32]byte{b}, a, nodeHash(a, b), true},
	}
	for _, tt := range tests {
		if got := VerifyConsistency(tt.oldSize, tt.newSize, tt.proof, tt.oldRoot, tt.newRoot); got != tt.want {
			t.Errorf("%s: VerifyConsistency = %v, want %v", tt.name, got, tt.want)
		}
	}
}
