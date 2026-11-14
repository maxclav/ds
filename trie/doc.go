// Package trie provides the Trie abstract data type: a set of strings that
// answers prefix queries. ArrayTrie is the classic trie with 26 child slots
// per node (a to z only), RadixTree compresses chains of single children into
// string-labelled edges, and TernarySearchTree stores one byte per node in a
// binary search tree of siblings.
package trie
