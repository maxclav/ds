package merkle

import (
	"crypto/sha256"
	"math/bits"
)

// The hashing rules of RFC 9162 section 2.1.1. The 0x00 and 0x01 prefixes
// keep a leaf hash from ever equaling a node hash (domain separation), so an
// interior node cannot be passed off as a leaf.

// emptyRoot is the root of the empty tree: the hash of the empty string.
var emptyRoot = sha256.Sum256(nil)

// leafHash is HASH(0x00 || data). It writes the prefix and the data
// separately, so a large leaf is not copied into a new slice.
func leafHash(data []byte) [32]byte {
	h := sha256.New()
	h.Write([]byte{0x00})
	h.Write(data)
	var out [32]byte
	h.Sum(out[:0]) // Sum appends the digest to out[:0]: it fills out, no allocation
	return out
}

// nodeHash is HASH(0x01 || left || right).
func nodeHash(left, right [32]byte) [32]byte {
	var buf [65]byte
	buf[0] = 0x01
	copy(buf[1:], left[:])
	copy(buf[33:], right[:])
	return sha256.Sum256(buf[:])
}

// split returns k, the largest power of two smaller than n, for n >= 2: the
// RFC tree over n leaves puts the first k in its left subtree.
func split(n int) int {
	return 1 << (bits.Len(uint(n-1)) - 1)
}
