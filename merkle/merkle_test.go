package merkle

import (
	"fmt"
	"math/bits"
	"testing"
)

// leaf returns the data of leaf i in the tests, "leaf i", as in
// testdata/rfc9162.py. Distinct leaves matter for the tampering tests: two
// equal sibling leaves would let a swapped index verify.
func leaf(i int) []byte { return fmt.Appendf(nil, "leaf %d", i) }

// leaves returns leaf(0) to leaf(n-1).
func leaves(n int) [][]byte {
	out := make([][]byte, n)
	for i := range out {
		out[i] = leaf(i)
	}
	return out
}

// The reference model: the recursive definitions of RFC 9162 section 2.1,
// transcribed literally. They recompute subtrees, O(n) hashes per call, so
// the tests use them on small trees only.

// refRoot is MTH(d).
func refRoot(d [][]byte) [32]byte {
	switch len(d) {
	case 0:
		return emptyRoot
	case 1:
		return leafHash(d[0])
	}
	k := split(len(d))
	return nodeHash(refRoot(d[:k]), refRoot(d[k:]))
}

// refPath is PATH(m, d), the inclusion proof of d[m].
func refPath(m int, d [][]byte) [][32]byte {
	if len(d) == 1 {
		return nil
	}
	k := split(len(d))
	if m < k {
		return append(refPath(m, d[:k]), refRoot(d[k:]))
	}
	return append(refPath(m-k, d[k:]), refRoot(d[:k]))
}

// refProof is PROOF(m, d) for 0 < m < len(d), and empty when m is 0 or len(d).
func refProof(m int, d [][]byte) [][32]byte {
	if m == 0 || m == len(d) {
		return nil
	}
	return refSubproof(m, d, true)
}

// refSubproof is SUBPROOF(m, d, b).
func refSubproof(m int, d [][]byte, b bool) [][32]byte {
	if m == len(d) {
		if b {
			return nil
		}
		return [][32]byte{refRoot(d)}
	}
	k := split(len(d))
	if m <= k {
		return append(refSubproof(m, d[:k], b), refRoot(d[k:]))
	}
	return append(refSubproof(m-k, d[k:], false), refRoot(d[:k]))
}

// turns returns the shape of leaf index's path in a tree of size leaves,
// deepest first, following the recursion of PATH: true where the proof hash
// is a left sibling. A proof verifies for (index, size) exactly when its
// shape matches the one it was made for.
func turns(index, size int) []bool {
	if size == 1 {
		return nil
	}
	k := split(size)
	if index < k {
		return append(turns(index, k), false)
	}
	return append(turns(index-k, size-k), true)
}

// ceilLog2 returns ceil(log2 n) for n >= 1: the height of the RFC tree.
func ceilLog2(n int) int { return bits.Len(uint(n - 1)) }

// mustPanic checks that fn panics with the message want.
func mustPanic(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Fatalf("no panic, want %q", want)
		}
		if got := fmt.Sprint(r); got != want {
			t.Fatalf("panic %q, want %q", got, want)
		}
	}()
	fn()
}
