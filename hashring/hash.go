package hashring

import "strconv"

// FNV-1a 64 parameters, as in hash/fnv.
const (
	fnvOffset64 = 14695981039346656037
	fnvPrime64  = 1099511628211
)

// hash returns the 64-bit hash behind every placement in the package:
// fmix64(fnv1a(s)). It is part of the compatibility contract (see the package
// documentation), so changing it moves keys between nodes.
func hash(s string) uint64 {
	return fmix64(fnv1a(s))
}

// fnv1a returns the FNV-1a 64 hash of s, the same as hash/fnv's New64a
// without its allocation.
func fnv1a(s string) uint64 {
	h := uint64(fnvOffset64)
	for i := range len(s) {
		h ^= uint64(s[i])
		h *= fnvPrime64
	}
	return h
}

// fmix64 is the 64-bit finalizer of MurmurHash3 (Appleby 2011): a bijection
// in which every input bit flips each output bit with a probability close to
// one half. FNV-1a needs it because a multiplication only carries changes
// toward the high bits: alone, it puts strings that differ in their last
// bytes, like "node-1#0" and "node-1#1", at evenly spaced positions instead
// of random ones, which clumps a ring's points.
func fmix64(h uint64) uint64 {
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	return h
}

// pointHash returns the position of the i-th point of node on a Ring.
func pointHash(node string, i int) uint64 {
	return hash(node + "#" + strconv.Itoa(i))
}

// weight returns the Rendezvous weight of the node whose name hashes to
// nodeHash for the key that hashes to keyHash.
func weight(nodeHash, keyHash uint64) uint64 {
	return fmix64(nodeHash ^ keyHash)
}
