package merkle

// VerifyInclusion reports whether proof shows that leaf is the leaf at index
// in the tree of size leaves whose root is root, following RFC 9162 section
// 2.1.3.2. It needs no tree: fn is the index of the current node within its
// level and sn the index of the last node there, and the proof is consumed
// deepest first. It returns false, never panics, on any malformed input.
//
// Take root and size from a trusted source, such as a signed tree head: a
// proof's shape comes from (index, size), and different pairs can share a
// shape. Leaf 0's proof in a 5-leaf tree also passes with size 6 against the
// 5-leaf root. VerifyInclusion runs in O(log size).
func VerifyInclusion(leaf []byte, index, size int, proof [][32]byte, root [32]byte) bool {
	if index < 0 || index >= size {
		return false
	}
	fn, sn := index, size-1
	r := leafHash(leaf)
	for _, p := range proof {
		if sn == 0 {
			return false // r is already the root: too many hashes
		}
		if fn&1 == 1 || fn == sn {
			// r is a right child, or the last node of its level, which
			// rises unpaired until it is one: p is its left sibling.
			r = nodeHash(p, r)
			for fn&1 == 0 && fn != 0 {
				fn >>= 1
				sn >>= 1
			}
		} else {
			r = nodeHash(r, p) // r is a left child, p its right sibling
		}
		fn >>= 1
		sn >>= 1
	}
	return sn == 0 && r == root
}

// VerifyConsistency reports whether proof shows that the tree of newSize
// leaves with root newRoot extends the tree of oldSize leaves with root
// oldRoot, following RFC 9162 section 2.1.4.2: it rebuilds both roots from
// the proof. Like Tree.ConsistencyProof, it expects an empty proof when the
// sizes are equal, and then the roots must be equal, and when oldSize is 0:
// every tree extends the empty tree, so neither root is checked. These two
// cases follow transparency-dev/merkle v0.0.2, since the RFC covers only
// 0 < oldSize < newSize. It returns false, never panics, on any
// malformed input. As with VerifyInclusion, take both roots and both sizes
// from trusted tree heads. VerifyConsistency runs in O(log newSize).
func VerifyConsistency(oldSize, newSize int, proof [][32]byte, oldRoot, newRoot [32]byte) bool {
	switch {
	case oldSize < 0 || oldSize > newSize:
		return false
	case oldSize == newSize:
		return len(proof) == 0 && oldRoot == newRoot
	case oldSize == 0:
		return len(proof) == 0
	case len(proof) == 0:
		return false
	}
	// When oldSize is a power of two, the old tree is a complete subtree of
	// the new one and the proof leaves out its root: start from oldRoot.
	first, rest := proof[0], proof[1:]
	if oldSize&(oldSize-1) == 0 {
		first, rest = oldRoot, proof
	}
	fn, sn := oldSize-1, newSize-1
	for fn&1 == 1 {
		fn >>= 1
		sn >>= 1
	}
	fr, sr := first, first // the old and new roots being rebuilt
	for _, c := range rest {
		if sn == 0 {
			return false // too many hashes
		}
		if fn&1 == 1 || fn == sn {
			// c is a left sibling, part of both trees.
			fr = nodeHash(c, fr)
			sr = nodeHash(c, sr)
			for fn&1 == 0 && fn != 0 {
				fn >>= 1
				sn >>= 1
			}
		} else {
			sr = nodeHash(sr, c) // c is a right sibling: only the new tree has it
		}
		fn >>= 1
		sn >>= 1
	}
	return sn == 0 && fr == oldRoot && sr == newRoot
}
