// Package merkle implements the Merkle tree of RFC 9162 (Certificate
// Transparency 2.0, section 2.1) with SHA-256: a Tree that commits to an
// ordered list of leaves with one 32-byte root, grows by Append, and produces
// inclusion proofs (a leaf is in the tree) and consistency proofs (a newer
// tree extends an older one). VerifyInclusion and VerifyConsistency check
// those proofs without the tree, and Diff finds the leaves where two
// replicas differ by descending only into subtrees whose hashes differ.
package merkle
