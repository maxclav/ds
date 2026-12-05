package merkle

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Known answers from two sources independent of this package.
//
// The Certificate Transparency test vectors are copied from
// github.com/transparency-dev/merkle at tag v0.0.2: the leaves, roots and
// proofs from proof/verify_test.go (whose leaf indexes are 1-based; they are
// 0-based here, and its invalid {0, 0} inclusion row is left out), and the
// node hashes a to k of the RFC 9162 section 2.1.5 example from NodeHashes in
// testonly/constants.go. Node l, which those files do not list, was computed
// with Python's hashlib; the root built from it matches the published 7-leaf
// root.
//
// testdata/rfc9162.golden comes from testdata/rfc9162.py, a transcription of
// the RFC's recursive definitions in Python with hashlib.

// ctLeaves are the eight leaves, in hex.
var ctLeaves = []string{"", "00", "10", "2021", "3031", "40414243", "5051525354555657", "606162636465666768696a6b6c6d6e6f"}

// ctRoots[n] is the root of the tree over the first n leaves.
var ctRoots = []string{
	"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
	"6e340b9cffb37a989ca544e6bb780a2c78901d3fb33738768511a30617afa01d",
	"fac54203e7cc696cf0dfcb42c92a1d9dbaf70ad9e621f4bd8d98662f00e3c125",
	"aeb6bcfe274b70a14fb067a5e5578264db0fa9b51af5e0ba159158f329e06e77",
	"d37ee418976dd95753c1c73862b9398fa2a2cf9b4ff0fdfe8b30cd95209614b7",
	"4e3bbb1f7b478dcfe71fb631631519a3bca12c9aefca1612bfce4c13a86264d4",
	"76e67dadbcdf1e10e1b74ddc608abd2f98dfb16fbce75277b5232a127f2087ef",
	"ddb89be403809e325750d3d263cd78929c2942b7942a34b77e122c9594a74c8c",
	"5dc9da79a70659a9ad559cb701ded9a2ab9d823aad2f4960cfe370eff4604328",
}

var ctInclusion = []struct {
	index, size int
	proof       []string
}{
	{0, 1, nil},
	{0, 8, []string{
		"96a296d224f285c67bee93c30f8a309157f0daa35dc5b87e410b78630a09cfc7",
		"5f083f0a1a33ca076a95279832580db3e0ef4584bdff1f54c8a360f50de3031e",
		"6b47aaf29ee3c2af9af889bc1fb9254dabd31177f16232dd6aab035ca39bf6e4",
	}},
	{5, 8, []string{
		"bc1a0643b12e4d2d7c77918f44e0f4f79a838b6cf9ec5b5c283e1f4d88599e6b",
		"ca854ea128ed050b41b35ffc1b87b8eb2bde461e9e3b5596ece6b9d5975a0ae0",
		"d37ee418976dd95753c1c73862b9398fa2a2cf9b4ff0fdfe8b30cd95209614b7",
	}},
	{2, 3, []string{
		"fac54203e7cc696cf0dfcb42c92a1d9dbaf70ad9e621f4bd8d98662f00e3c125",
	}},
	{1, 5, []string{
		"6e340b9cffb37a989ca544e6bb780a2c78901d3fb33738768511a30617afa01d",
		"5f083f0a1a33ca076a95279832580db3e0ef4584bdff1f54c8a360f50de3031e",
		"bc1a0643b12e4d2d7c77918f44e0f4f79a838b6cf9ec5b5c283e1f4d88599e6b",
	}},
}

var ctConsistency = []struct {
	oldSize, newSize int
	proof            []string
}{
	{1, 1, nil},
	{1, 8, []string{
		"96a296d224f285c67bee93c30f8a309157f0daa35dc5b87e410b78630a09cfc7",
		"5f083f0a1a33ca076a95279832580db3e0ef4584bdff1f54c8a360f50de3031e",
		"6b47aaf29ee3c2af9af889bc1fb9254dabd31177f16232dd6aab035ca39bf6e4",
	}},
	{6, 8, []string{
		"0ebc5d3437fbe2db158b9f126a1d118e308181031d0a949f8dededebc558ef6a",
		"ca854ea128ed050b41b35ffc1b87b8eb2bde461e9e3b5596ece6b9d5975a0ae0",
		"d37ee418976dd95753c1c73862b9398fa2a2cf9b4ff0fdfe8b30cd95209614b7",
	}},
	{2, 5, []string{
		"5f083f0a1a33ca076a95279832580db3e0ef4584bdff1f54c8a360f50de3031e",
		"bc1a0643b12e4d2d7c77918f44e0f4f79a838b6cf9ec5b5c283e1f4d88599e6b",
	}},
	{6, 7, []string{
		"0ebc5d3437fbe2db158b9f126a1d118e308181031d0a949f8dededebc558ef6a",
		"b08693ec2e721597130641e8211e7eedccb4c26413963eee6c1e2ed16ffb1a5f",
		"d37ee418976dd95753c1c73862b9398fa2a2cf9b4ff0fdfe8b30cd95209614b7",
	}},
}

// ctTree returns the tree over the first n CT leaves.
func ctTree(t *testing.T, n int) *Tree {
	t.Helper()
	data := make([][]byte, n)
	for i := range data {
		data[i] = unhex(t, ctLeaves[i])
	}
	return NewTree(data...)
}

// unhex decodes a hex string.
func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// digest decodes a hex SHA-256 digest.
func digest(t *testing.T, s string) [32]byte {
	t.Helper()
	b := unhex(t, s)
	if len(b) != 32 {
		t.Fatalf("digest %q has %d bytes, want 32", s, len(b))
	}
	return [32]byte(b)
}

// digests decodes a list of hex SHA-256 digests.
func digests(t *testing.T, s []string) [][32]byte {
	t.Helper()
	var out [][32]byte
	for _, x := range s {
		out = append(out, digest(t, x))
	}
	return out
}

func TestCTRoots(t *testing.T) {
	for n, want := range ctRoots {
		if got := ctTree(t, n).Root(); got != digest(t, want) {
			t.Errorf("root of %d CT leaves = %x, want %s", n, got, want)
		}
	}
}

func TestCTInclusionProofs(t *testing.T) {
	for _, tt := range ctInclusion {
		want := digests(t, tt.proof)
		got := ctTree(t, tt.size).InclusionProof(tt.index)
		if !slices.Equal(got, want) {
			t.Errorf("InclusionProof(%d) in %d leaves = %x, want %x", tt.index, tt.size, got, want)
		}
		if !VerifyInclusion(unhex(t, ctLeaves[tt.index]), tt.index, tt.size, want, digest(t, ctRoots[tt.size])) {
			t.Errorf("VerifyInclusion(%d, %d) = false for the published proof", tt.index, tt.size)
		}
	}
}

func TestCTConsistencyProofs(t *testing.T) {
	for _, tt := range ctConsistency {
		want := digests(t, tt.proof)
		got := ctTree(t, tt.newSize).ConsistencyProof(tt.oldSize)
		if !slices.Equal(got, want) {
			t.Errorf("ConsistencyProof(%d) in %d leaves = %x, want %x", tt.oldSize, tt.newSize, got, want)
		}
		if !VerifyConsistency(tt.oldSize, tt.newSize, want, digest(t, ctRoots[tt.oldSize]), digest(t, ctRoots[tt.newSize])) {
			t.Errorf("VerifyConsistency(%d, %d) = false for the published proof", tt.oldSize, tt.newSize)
		}
	}
}

// TestRFCExample checks the example of RFC 9162 section 2.1.5, a tree of 7
// leaves, with its node names: a to f and j are leaf hashes, g, h, i, k and l
// interior nodes.
func TestRFCExample(t *testing.T) {
	node := map[string][32]byte{
		"a": digest(t, "6e340b9cffb37a989ca544e6bb780a2c78901d3fb33738768511a30617afa01d"),
		"b": digest(t, "96a296d224f285c67bee93c30f8a309157f0daa35dc5b87e410b78630a09cfc7"),
		"c": digest(t, "0298d122906dcfc10892cb53a73992fc5b9f493ea4c9badb27b791b4127a7fe7"),
		"d": digest(t, "07506a85fd9dd2f120eb694f86011e5bb4662e5c415a62917033d4a9624487e7"),
		"e": digest(t, "bc1a0643b12e4d2d7c77918f44e0f4f79a838b6cf9ec5b5c283e1f4d88599e6b"),
		"f": digest(t, "4271a26be0d8a84f0bd54c8c302e7cb3a3b5d1fa6780a40bcce2873477dab658"),
		"j": digest(t, "b08693ec2e721597130641e8211e7eedccb4c26413963eee6c1e2ed16ffb1a5f"),
		"g": digest(t, "fac54203e7cc696cf0dfcb42c92a1d9dbaf70ad9e621f4bd8d98662f00e3c125"),
		"h": digest(t, "5f083f0a1a33ca076a95279832580db3e0ef4584bdff1f54c8a360f50de3031e"),
		"i": digest(t, "0ebc5d3437fbe2db158b9f126a1d118e308181031d0a949f8dededebc558ef6a"),
		"k": digest(t, "d37ee418976dd95753c1c73862b9398fa2a2cf9b4ff0fdfe8b30cd95209614b7"),
		"l": digest(t, "837dbb152e9b079010717e84e865da4ebc0fa198a806d59d31bf15accef22d0e"),
	}
	names := func(s string) [][32]byte {
		var out [][32]byte
		for _, name := range strings.Fields(s) {
			out = append(out, node[name])
		}
		return out
	}
	tree := ctTree(t, 7)
	for index, want := range map[int]string{0: "b h l", 3: "c g l", 4: "f j k", 6: "i k"} {
		if got := tree.InclusionProof(index); !slices.Equal(got, names(want)) {
			t.Errorf("inclusion proof for d%d = %x, want [%s]", index, got, want)
		}
	}
	for oldSize, want := range map[int]string{3: "c d g l", 4: "l", 6: "i j k"} {
		if got := tree.ConsistencyProof(oldSize); !slices.Equal(got, names(want)) {
			t.Errorf("PROOF(%d, D[7]) = %x, want [%s]", oldSize, got, want)
		}
	}
}

// TestGolden grows one tree by Append to 300 leaves and, at every size,
// compares the root and every inclusion and consistency proof with
// testdata/rfc9162.golden, and verifies every proof.
func TestGolden(t *testing.T) {
	golden, err := os.ReadFile("testdata/rfc9162.golden")
	if err != nil {
		t.Fatal(err)
	}

	var tree Tree
	var roots [][32]byte // roots[n] is the root at size n
	for line := range strings.Lines(string(golden)) {
		fields := strings.Fields(line)
		if len(fields) != 4 {
			t.Fatalf("malformed golden line %q", line)
		}
		n, err := strconv.Atoi(fields[0])
		if err != nil || n != len(roots) {
			t.Fatalf("golden line for size %q, want size %d", fields[0], len(roots))
		}
		if n > 0 {
			tree.Append(leaf(n - 1))
		}
		root := tree.Root()
		roots = append(roots, root)
		if want := fields[1]; fmt.Sprintf("%x", root) != want {
			t.Fatalf("size %d: root %x, want %s", n, root, want)
		}

		paths := sha256.New()
		for i := range n {
			proof := tree.InclusionProof(i)
			writeProof(paths, proof)
			if !VerifyInclusion(leaf(i), i, n, proof, root) {
				t.Fatalf("size %d: VerifyInclusion(%d) = false", n, i)
			}
		}
		if got, want := fmt.Sprintf("%x", paths.Sum(nil)), fields[2]; got != want {
			t.Fatalf("size %d: inclusion proofs digest %s, want %s", n, got, want)
		}

		proofs := sha256.New()
		for m := 1; m < n; m++ {
			proof := tree.ConsistencyProof(m)
			writeProof(proofs, proof)
			if !VerifyConsistency(m, n, proof, roots[m], root) {
				t.Fatalf("size %d: VerifyConsistency(%d) = false", n, m)
			}
		}
		if got, want := fmt.Sprintf("%x", proofs.Sum(nil)), fields[3]; got != want {
			t.Fatalf("size %d: consistency proofs digest %s, want %s", n, got, want)
		}
	}
	if len(roots) != 301 {
		t.Fatalf("golden file covers sizes 0 to %d, want 0 to 300", len(roots)-1)
	}
}

// writeProof writes a proof to h as testdata/rfc9162.py digests it: one byte
// with its length, then its hashes.
func writeProof(h hash.Hash, proof [][32]byte) {
	h.Write([]byte{byte(len(proof))})
	for _, p := range proof {
		h.Write(p[:])
	}
}
