// Package cache implements the Cache abstract data type: a key-value map of
// bounded size that evicts one entry, chosen by a replacement policy, when a
// new key arrives and it is full. The policies are FIFO, LIFO, LRU, MRU, LFU,
// MFU, SLRU (segmented LRU), TwoQueue (2Q), ARC (adaptive replacement) and
// Sieve.
package cache
