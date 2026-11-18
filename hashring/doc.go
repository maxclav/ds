// Package hashring maps keys to nodes so that adding or removing a node moves
// few keys, as sharding and replica placement need: Ring (consistent hashing
// with virtual nodes, Karger et al. 1997), Rendezvous (highest random weight
// hashing, Thaler and Ravishankar 1998) and Jump (jump consistent hashing,
// Lamping and Veach 2014). Keys and node names are strings.
//
// Ring looks up by binary search but needs many virtual nodes per node to
// balance well. Rendezvous balances well with none but looks up in O(n).
// Jump is the fastest and balances best, but its nodes are the numbers 0 to
// n-1 and only the last one can be removed.
//
// # Compatibility
//
// Placement depends only on the strings, never on the process, machine or Go
// version, so servers that hold the same nodes agree on where each key goes.
// The hash functions are part of this package's compatibility contract and
// will not change:
//
//   - the hash of a string s is fmix64(fnv1a(s)): FNV-1a 64 (as in hash/fnv)
//     followed by the 64-bit finalizer of MurmurHash3;
//   - the i-th point of node on a Ring, for i from 0, is at the hash of node,
//     "#" and i in decimal, like "cache-1#0";
//   - the Rendezvous weight of node for key is fmix64(hash(node) xor
//     hash(key));
//   - JumpString(key, n) is Jump(hash(key), n), and Jump is the paper's
//     algorithm.
//
// # Concurrency
//
// Get and GetN only read, so they can run concurrently with each other, but
// not with Add, Remove or Clear.
package hashring
