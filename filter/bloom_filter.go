package filter

import (
	"fmt"
	"hash/maphash"
	"math"
)

// BloomFilter is a Bloom filter (Bloom 1970): an array of m bits and k hash
// functions. Add sets the k bits a value hashes to and MayContain reports
// whether they are all set, so a value that was added is always found, while
// an absent value is wrongly found with a probability close to the false
// positive rate chosen at construction (once n values are in). Values cannot
// be removed: see CountingBloomFilter and CuckooFilter for that.
//
// The k positions come from a single 64-bit hash by double hashing (Kirsch
// and Mitzenmacher 2006): position i is h1 + i*h2 mod m, where h1 and h2 are
// the two 32-bit halves of the hash. Every position is then below k*2^32, so
// a filter of more than 2^32 bits (512 MiB) no longer spreads values over all
// its bits and has a higher false positive rate than planned.
//
// The zero value is not usable: create one with NewBloomFilter or
// NewBloomFilterFunc.
type BloomFilter[T any] struct {
	bits   []uint64 // m bits, 64 per word
	m      uint64   // number of bits
	k      int      // number of hash functions
	hasher maphash.Hasher[T]
	seed   maphash.Seed
}

var _ Filter[int] = (*BloomFilter[int])(nil)

// NewBloomFilter returns an empty Bloom filter sized to hold n values with the
// given false positive rate, comparing values with ==. It uses
// m = ceil(-n ln p / (ln 2)^2) bits and k = round(m/n ln 2) hash functions (at
// least 1). It panics if n < 1 or the rate is not in (0, 1).
// NewBloomFilter runs in O(m).
func NewBloomFilter[T comparable](n int, falsePositiveRate float64) *BloomFilter[T] {
	return NewBloomFilterFunc(n, falsePositiveRate, maphash.ComparableHasher[T]{})
}

// NewBloomFilterFunc is like NewBloomFilter but hashes values with hasher,
// for types that are not comparable or need another notion of equality.
// NewBloomFilterFunc runs in O(m).
func NewBloomFilterFunc[T any](n int, falsePositiveRate float64, hasher maphash.Hasher[T]) *BloomFilter[T] {
	mustHasher(hasher)
	m, k := bloomSize(n, falsePositiveRate)
	return &BloomFilter[T]{
		bits:   make([]uint64, (m+63)/64),
		m:      m,
		k:      k,
		hasher: hasher,
		seed:   maphash.MakeSeed(),
	}
}

// Add sets the k bits value hashes to. Add runs in O(k).
func (f *BloomFilter[T]) Add(value T) {
	h1, h2 := doubleHash(hash64(f.hasher, f.seed, value))
	for i := range uint64(f.k) {
		pos := (h1 + i*h2) % f.m
		f.bits[pos/64] |= 1 << (pos % 64)
	}
}

// MayContain reports whether value may have been added: false means it
// certainly was not. MayContain runs in O(k).
func (f *BloomFilter[T]) MayContain(value T) bool {
	h1, h2 := doubleHash(hash64(f.hasher, f.seed, value))
	for i := range uint64(f.k) {
		pos := (h1 + i*h2) % f.m
		if f.bits[pos/64]&(1<<(pos%64)) == 0 {
			return false
		}
	}
	return true
}

// String returns the size of the filter, like BloomFilter{bits: 9586, hashes: 7}.
// String runs in O(1).
func (f *BloomFilter[T]) String() string {
	return fmt.Sprintf("BloomFilter{bits: %d, hashes: %d}", f.m, f.k)
}

// bloomSize returns the optimal number of bits m = ceil(-n ln p / (ln 2)^2)
// and of hash functions k = round(m/n ln 2), at least 1, for n values and a
// false positive rate p. It panics on invalid arguments.
func bloomSize(n int, p float64) (m uint64, k int) {
	if n < 1 {
		panic("filter: n must be at least 1")
	}
	if !(p > 0 && p < 1) { // also rejects NaN
		panic("filter: false positive rate must be in (0, 1)")
	}
	bits := math.Ceil(-float64(n) * math.Log(p) / (math.Ln2 * math.Ln2))
	if bits > math.MaxInt {
		panic("filter: filter too large")
	}
	return uint64(bits), max(1, int(math.Round(bits/float64(n)*math.Ln2)))
}

// doubleHash splits a 64-bit hash into the two 32-bit halves used by double
// hashing. The second half is forced odd so that it is never zero, which
// would make all k positions the same.
// ponytail: 32-bit halves cap useful filters at 2^32 bits; past that, derive
// h1 and h2 from two 64-bit hashes.
func doubleHash(x uint64) (h1, h2 uint64) {
	return x & math.MaxUint32, x>>32 | 1
}

// hash64 hashes value with hasher under seed.
// ponytail: h escapes to the heap through the Hasher interface, one small
// allocation per call; keep a per-filter hash func if that shows in profiles.
func hash64[T any](hasher maphash.Hasher[T], seed maphash.Seed, value T) uint64 {
	var h maphash.Hash
	h.SetSeed(seed)
	hasher.Hash(&h, value)
	return h.Sum64()
}
