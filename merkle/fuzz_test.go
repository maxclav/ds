package merkle

import (
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

// addSeeds gives f a seed corpus of byte strings: a few hand-written inputs
// and random ones.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 1, 0, 2, 0, 3, 1, 2, 2, 1, 3, 0, 0, 4, 2, 3, 1, 4})
	r := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{16, 64, 256, 1024} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(r.IntN(256))
		}
		f.Add(data)
	}
}

// FuzzTree decodes its input as pairs of bytes, an operation and a value,
// and grows a tree by Append next to a model, the plain list of leaves. Each
// leaf is one byte, so equal leaves are common. Every root and proof is
// compared with the RFC's recursive definitions as it comes.
func FuzzTree(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		var tree Tree
		var model [][]byte
		for ; len(data) >= 2; data = data[2:] {
			v := int(data[1])
			n := len(model)
			switch data[0] % 4 {
			case 0:
				tree.Append([]byte{byte(v)})
				model = append(model, []byte{byte(v)})
				if got, want := tree.Root(), refRoot(model); got != want {
					t.Fatalf("size %d: Root %x, want %x", n+1, got, want)
				}
			case 1:
				if n == 0 {
					break
				}
				i := v % n
				proof := tree.InclusionProof(i)
				if want := refPath(i, model); !slices.Equal(proof, want) {
					t.Fatalf("size %d: InclusionProof(%d) = %x, want %x", n, i, proof, want)
				}
				if !VerifyInclusion(model[i], i, n, proof, tree.Root()) {
					t.Fatalf("size %d: VerifyInclusion(%d) = false", n, i)
				}
			case 2:
				m := v % (n + 1)
				proof := tree.ConsistencyProof(m)
				if want := refProof(m, model); !slices.Equal(proof, want) {
					t.Fatalf("size %d: ConsistencyProof(%d) = %x, want %x", n, m, proof, want)
				}
				if !VerifyConsistency(m, n, proof, refRoot(model[:m]), tree.Root()) {
					t.Fatalf("size %d: VerifyConsistency(%d) = false", n, m)
				}
			case 3:
				if !reflect.DeepEqual(tree.levels, NewTree(model...).levels) {
					t.Fatalf("size %d: Append built different levels than NewTree", n)
				}
			}
		}
	})
}

// FuzzDiff decodes its input as a size byte (0 to 64 leaves), then pairs of
// bytes: a leaf index and a value v. Leaf i of the first replica is leaf(i),
// and the second replica sets that leaf to leaf(v), which may restore it.
func FuzzDiff(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}
		n := int(data[0]) % 65
		a, b := leaves(n), leaves(n)
		for data = data[1:]; len(data) >= 2 && n > 0; data = data[2:] {
			b[int(data[0])%n] = leaf(int(data[1]))
		}
		want := bruteDiff(a, b)
		ta, tb := NewTree(a...), NewTree(b...)
		if got := Diff(ta, tb); !slices.Equal(got, want) {
			t.Fatalf("Diff = %v, want %v", got, want)
		}
		if got := Diff(tb, ta); !slices.Equal(got, want) {
			t.Fatalf("Diff with the trees swapped = %v, want %v", got, want)
		}
	})
}

// FuzzVerify calls the verifiers with arbitrary indexes, sizes and proof
// bytes, cut into 32-byte hashes, against a fixed tree of 13 distinct
// leaves. They must never panic, and must accept exactly the genuine proofs:
// for inclusion, the proof of leaf index checked with any size whose path
// has the same turns as in the real tree; for consistency, the proof from
// oldSize to the real size, checked with the true roots.
func FuzzVerify(f *testing.F) {
	const n = 13
	tree := NewTree(leaves(n)...)
	roots := make([][32]byte, n+1)
	for m := range roots {
		roots[m] = NewTree(leaves(m)...).Root()
	}
	for i := range n + 1 {
		if i < n {
			f.Add(i, n, i, flatten(tree.InclusionProof(i)))
		}
		f.Add(i, n, i, flatten(tree.ConsistencyProof(i)))
	}
	f.Add(0, 16, 0, flatten(tree.InclusionProof(0))) // the same four left turns
	f.Add(-1, math.MinInt, math.MaxInt, []byte{})
	f.Fuzz(func(t *testing.T, index, size, oldSize int, raw []byte) {
		var proof [][32]byte
		for ; len(raw) >= 32; raw = raw[32:] {
			proof = append(proof, [32]byte(raw[:32]))
		}

		want := index >= 0 && index < n && index < size &&
			slices.Equal(turns(index, size), turns(index, n)) &&
			slices.Equal(proof, tree.InclusionProof(index))
		if got := VerifyInclusion(leaf(index), index, size, proof, tree.Root()); got != want {
			t.Fatalf("VerifyInclusion(index %d, size %d, %d hashes) = %v, want %v", index, size, len(proof), got, want)
		}

		oldRoot := emptyRoot
		if oldSize >= 0 && oldSize <= n {
			oldRoot = roots[oldSize]
		}
		want = oldSize >= 0 && oldSize <= n && slices.Equal(proof, tree.ConsistencyProof(oldSize))
		if got := VerifyConsistency(oldSize, n, proof, oldRoot, tree.Root()); got != want {
			t.Fatalf("VerifyConsistency(%d, %d, %d hashes) = %v, want %v", oldSize, n, len(proof), got, want)
		}
		VerifyConsistency(oldSize, size, proof, oldRoot, tree.Root()) // any sizes: must not panic
	})
}

// flatten concatenates the hashes of a proof.
func flatten(proof [][32]byte) []byte {
	var out []byte
	for _, p := range proof {
		out = append(out, p[:]...)
	}
	return out
}
