package filter

import (
	"fmt"
	"hash/maphash"
	"math/bits"
	"math/rand/v2"
	"slices"
)

const (
	bucketSize = 4    // fingerprints per bucket
	maxKicks   = 500  // relocations before an insertion gives up
	maxLoad    = 0.96 // highest planned share of occupied slots at capacity
)

// bucket holds up to bucketSize fingerprints. 0 marks an empty slot, so a
// fingerprint is never 0.
type bucket [bucketSize]uint16

// slot locates one fingerprint in the table.
type slot struct {
	bucket uint64
	index  int
}

// CuckooFilter is a cuckoo filter (Fan, Andersen, Kaminsky and Mitzenmacher
// 2014): a cuckoo hash table that stores a 16-bit fingerprint of each value
// instead of the value. A value can live in two buckets of 4 slots,
// i1 = hash(value) and i2 = i1 xor hash(fingerprint). This partial-key cuckoo
// hashing lets a fingerprint move to its other bucket without knowing the
// value it came from, since either bucket xor hash(fingerprint) gives the
// other one. The bucket count is a power of two so that xor stays in range.
//
// Unlike a Bloom filter it supports Remove. A lookup compares 8 slots, so the
// false positive rate is at most 8/65535 (about 0.012%). Insertion can fail
// once the table is nearly full (around 95% of the slots): TryAdd then
// reports false and leaves the filter unchanged.
//
// The zero value is not usable: create one with NewCuckooFilter or
// NewCuckooFilterFunc.
type CuckooFilter[T any] struct {
	buckets []bucket
	count   int // stored fingerprints
	hash    func(T) uint64
}

var _ Filter[int] = (*CuckooFilter[int])(nil)

// NewCuckooFilter returns an empty cuckoo filter sized for capacity values,
// comparing values with ==. It picks the smallest power-of-two number of
// buckets that keeps the table at most 96% full at capacity. That is a target,
// not a guarantee: an insertion can still fail before capacity values are in,
// most often in small tables (a few buckets, where a value's two buckets
// often coincide) or when capacity is close to 96% of the slots. It panics if
// capacity < 1. NewCuckooFilter runs in O(capacity).
func NewCuckooFilter[T comparable](capacity int) *CuckooFilter[T] {
	return newCuckooFilter(capacity, comparableHash[T]())
}

// NewCuckooFilterFunc is like NewCuckooFilter but hashes values with hasher.
// It also panics if hasher is nil. NewCuckooFilterFunc runs in O(capacity).
func NewCuckooFilterFunc[T any](capacity int, hasher maphash.Hasher[T]) *CuckooFilter[T] {
	return newCuckooFilter(capacity, hasherHash(hasher))
}

func newCuckooFilter[T any](capacity int, hash func(T) uint64) *CuckooFilter[T] {
	if capacity < 1 {
		panic("filter: capacity must be at least 1")
	}
	need := uint64(capacity+bucketSize-1) / bucketSize
	n := uint64(1) << bits.Len64(need-1) // next power of two >= need
	if float64(capacity) > maxLoad*float64(n*bucketSize) {
		n *= 2
	}
	return &CuckooFilter[T]{buckets: make([]bucket, n), hash: hash}
}

// Add adds value. It panics with "filter: cuckoo filter is full" when there
// is no room for it (see TryAdd). Add runs in expected O(1).
func (f *CuckooFilter[T]) Add(value T) {
	if !f.TryAdd(value) {
		panic("filter: cuckoo filter is full")
	}
}

// TryAdd adds value and reports whether it fit. When both candidate buckets
// are full, it moves a random fingerprint to its other bucket, which can push
// out another one, and so on, up to 500 times. If that finds no empty slot, it
// undoes every move, so a failed TryAdd loses nothing and leaves the filter
// unchanged. Adding a value twice stores two fingerprints (up to 8 copies).
// TryAdd runs in expected O(1) while the filter is not nearly full, and O(500)
// at worst.
func (f *CuckooFilter[T]) TryAdd(value T) bool {
	i1, fp := f.locate(value)
	i2 := f.altIndex(i1, fp)
	if f.buckets[i1].insert(fp) || f.buckets[i2].insert(fp) || f.relocate(i1, i2, fp) {
		f.count++
		return true
	}
	return false
}

// relocate makes room for fp when both its buckets i1 and i2 are full: it
// kicks a random victim out of one of them and carries it to its other
// bucket, which may kick out another victim, and so on. It remembers each
// swap so that, after maxKicks swaps without finding an empty slot, it can
// replay them backwards and put every victim back.
func (f *CuckooFilter[T]) relocate(i1, i2 uint64, fp uint16) bool {
	var path [maxKicks]slot
	i := i1
	if rand.IntN(2) == 1 {
		i = i2
	}
	for n := range maxKicks {
		s := rand.IntN(bucketSize)
		fp, f.buckets[i][s] = f.buckets[i][s], fp
		path[n] = slot{i, s}
		i = f.altIndex(i, fp)
		if f.buckets[i].insert(fp) {
			return true
		}
	}
	// No room: undo. fp ends up holding the new fingerprint again.
	for n := maxKicks - 1; n >= 0; n-- {
		p := path[n]
		fp, f.buckets[p.bucket][p.index] = f.buckets[p.bucket][p.index], fp
	}
	return false
}

// MayContain reports whether value may have been added: false means it
// certainly was not (or was removed). MayContain runs in O(1).
func (f *CuckooFilter[T]) MayContain(value T) bool {
	i1, fp := f.locate(value)
	return f.buckets[i1].contains(fp) || f.buckets[f.altIndex(i1, fp)].contains(fp)
}

// Remove removes one copy of value's fingerprint and reports whether there
// was one. Removing a value that was never added can delete the fingerprint
// of another value that collides with it, creating a false negative.
// Remove runs in O(1).
func (f *CuckooFilter[T]) Remove(value T) bool {
	i1, fp := f.locate(value)
	if f.buckets[i1].remove(fp) || f.buckets[f.altIndex(i1, fp)].remove(fp) {
		f.count--
		return true
	}
	return false
}

// Len returns the number of stored fingerprints, counting duplicates.
// Len runs in O(1).
func (f *CuckooFilter[T]) Len() int { return f.count }

// String returns the size of the filter, like
// CuckooFilter{buckets: 512, fingerprints: 3}. String runs in O(1).
func (f *CuckooFilter[T]) String() string {
	return fmt.Sprintf("CuckooFilter{buckets: %d, fingerprints: %d}", len(f.buckets), f.count)
}

// locate returns the first candidate bucket of value and its fingerprint:
// the low bits of the hash pick the bucket, the top 16 bits the fingerprint.
func (f *CuckooFilter[T]) locate(value T) (i uint64, fp uint16) {
	x := f.hash(value)
	fp = uint16(x >> 48)
	if fp == 0 {
		fp = 1 // 0 marks an empty slot
	}
	return x & f.mask(), fp
}

// altIndex returns the other candidate bucket of fingerprint fp stored in
// bucket i, i xor hash(fp). Applying it twice gives i back. The multiplier is
// MurmurHash2's, as in the authors' reference implementation.
func (f *CuckooFilter[T]) altIndex(i uint64, fp uint16) uint64 {
	return (i ^ uint64(fp)*0x5bd1e995) & f.mask()
}

// mask keeps a hash within the bucket range.
func (f *CuckooFilter[T]) mask() uint64 { return uint64(len(f.buckets) - 1) }

// insert stores fp in an empty slot and reports whether there was one.
func (b *bucket) insert(fp uint16) bool {
	if i := slices.Index(b[:], 0); i >= 0 {
		b[i] = fp
		return true
	}
	return false
}

// contains reports whether fp is stored in b.
func (b *bucket) contains(fp uint16) bool { return slices.Contains(b[:], fp) }

// remove deletes one copy of fp and reports whether there was one.
func (b *bucket) remove(fp uint16) bool {
	if i := slices.Index(b[:], fp); i >= 0 {
		b[i] = 0
		return true
	}
	return false
}
