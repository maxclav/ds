package merkle

import (
	"bytes"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func TestZeroValue(t *testing.T) {
	var tree Tree
	if tree.Len() != 0 || tree.Root() != emptyRoot {
		t.Fatalf("zero Tree: Len %d, Root %x, want 0 and the empty root", tree.Len(), tree.Root())
	}
	if got, want := tree.String(), "Tree{len: 0, root: e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855}"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got := Diff(&tree, NewTree()); got != nil {
		t.Fatalf("Diff of two empty trees = %v, want nil", got)
	}
	tree.Append(leaf(0))
	if tree.Len() != 1 || tree.Root() != leafHash(leaf(0)) {
		t.Fatalf("after one Append: Len %d, Root %x, want 1 and the leaf hash", tree.Len(), tree.Root())
	}
}

func TestString(t *testing.T) {
	want := "Tree{len: 8, root: 5dc9da79a70659a9ad559cb701ded9a2ab9d823aad2f4960cfe370eff4604328}"
	if got := ctTree(t, 8).String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

// TestAppendMatchesNewTree checks that every level of a tree grown by Append
// equals a fresh build at each size: replaced and appended last nodes, and
// the level added when the size passes a power of two. TestGolden checks the
// roots and proofs of a grown tree up to 300 leaves.
func TestAppendMatchesNewTree(t *testing.T) {
	data := leaves(130)
	var grown Tree
	for n := 0; n <= len(data); n++ {
		if n > 0 {
			grown.Append(data[n-1])
		}
		if built := NewTree(data[:n]...); !reflect.DeepEqual(grown.levels, built.levels) {
			t.Fatalf("size %d: Append built different levels than NewTree", n)
		}
	}
}

// TestTreeAgainstReference compares the root and every proof with the RFC's
// recursive definitions, and checks the proof lengths.
func TestTreeAgainstReference(t *testing.T) {
	for n := 0; n <= 70; n++ {
		data := leaves(n)
		tree := NewTree(data...)
		if got, want := tree.Root(), refRoot(data); got != want {
			t.Fatalf("size %d: Root %x, want %x", n, got, want)
		}
		for i := range n {
			proof := tree.InclusionProof(i)
			if want := refPath(i, data); !slices.Equal(proof, want) {
				t.Fatalf("size %d: InclusionProof(%d) = %x, want %x", n, i, proof, want)
			}
			if len(proof) > ceilLog2(n) {
				t.Fatalf("size %d: InclusionProof(%d) has %d hashes, want at most %d", n, i, len(proof), ceilLog2(n))
			}
		}
		if n > 0 && len(tree.InclusionProof(0)) != ceilLog2(n) {
			t.Fatalf("size %d: leaf 0's proof has %d hashes, want %d", n, len(tree.InclusionProof(0)), ceilLog2(n))
		}
		for m := 0; m <= n; m++ {
			proof := tree.ConsistencyProof(m)
			if want := refProof(m, data); !slices.Equal(proof, want) {
				t.Fatalf("size %d: ConsistencyProof(%d) = %x, want %x", n, m, proof, want)
			}
			if len(proof) > ceilLog2(n)+1 {
				t.Fatalf("size %d: ConsistencyProof(%d) has %d hashes, want at most %d", n, m, len(proof), ceilLog2(n)+1)
			}
		}
	}
}

// TestOddSizesNoDuplication checks the CVE-2012-2459 case: duplicating the
// last leaves of an odd level gives Bitcoin-style trees the same root for
// [1..6] and [1..6, 5, 6]. The RFC tree never duplicates a node.
func TestOddSizesNoDuplication(t *testing.T) {
	six := NewTree(leaves(6)...)
	eight := NewTree(append(leaves(6), leaf(4), leaf(5))...)
	if six.Root() == eight.Root() {
		t.Fatal("6 leaves and the same 6 with the last two repeated share a root")
	}
	// A level carries an unpaired node up unchanged: the root of 5 leaves is
	// node(root of the first 4, leaf 4).
	five := NewTree(leaves(5)...)
	if want := nodeHash(NewTree(leaves(4)...).Root(), leafHash(leaf(4))); five.Root() != want {
		t.Fatalf("root of 5 leaves = %x, want node(root of 4, leaf 4) = %x", five.Root(), want)
	}
}

func TestInclusionProofPanics(t *testing.T) {
	tree := NewTree(leaves(5)...)
	for _, index := range []int{-1, 5, 6} {
		mustPanic(t, "merkle: index out of range", func() { tree.InclusionProof(index) })
	}
	mustPanic(t, "merkle: index out of range", func() { new(Tree).InclusionProof(0) })
}

func TestConsistencyProofPanics(t *testing.T) {
	tree := NewTree(leaves(5)...)
	for _, oldSize := range []int{-1, 6} {
		mustPanic(t, "merkle: old size out of range", func() { tree.ConsistencyProof(oldSize) })
	}
}

// TestDiff compares Diff with a leaf by leaf comparison for every size up to
// 100 and for none, one, a few, half and all leaves changed.
func TestDiff(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for n := 0; n <= 100; n++ {
		for _, changes := range []int{0, 1, 3, n / 2, n} {
			a := leaves(n)
			b := leaves(n)
			for _, i := range r.Perm(n)[:min(changes, n)] {
				b[i] = append(b[i], '!')
			}
			want := bruteDiff(a, b)
			ta, tb := NewTree(a...), NewTree(b...)
			if got := Diff(ta, tb); !slices.Equal(got, want) {
				t.Fatalf("size %d: Diff = %v, want %v", n, got, want)
			}
			if got := Diff(tb, ta); !slices.Equal(got, want) {
				t.Fatalf("size %d: Diff with the trees swapped = %v, want %v", n, got, want)
			}
		}
	}
}

// bruteDiff returns the indexes where a and b differ, one by one.
func bruteDiff(a, b [][]byte) []int {
	var out []int
	for i := range a {
		if !bytes.Equal(a[i], b[i]) {
			out = append(out, i)
		}
	}
	return out
}

// TestDiffAppendedTree checks that a tree grown by Append and one built at
// once from the same leaves have no differences.
func TestDiffAppendedTree(t *testing.T) {
	var grown Tree
	for i := range 37 {
		grown.Append(leaf(i))
	}
	if got := Diff(&grown, NewTree(leaves(37)...)); got != nil {
		t.Fatalf("Diff = %v, want nil", got)
	}
}

func TestDiffPanics(t *testing.T) {
	mustPanic(t, "merkle: Diff of trees with different sizes", func() {
		Diff(NewTree(leaves(3)...), NewTree(leaves(4)...))
	})
}
