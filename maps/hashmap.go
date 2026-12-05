package maps

import (
	"hash/maphash"
	"iter"

	"github.com/maxclav/ds/container"
)

// minBuckets is the table size the first Put allocates.
const minBuckets = 8

// HashMap is a hash table with separate chaining (LeetCode 706, Design
// HashMap): an array of buckets, each the head of a singly linked list of
// the entries whose hash lands in it. The number of buckets is a power of
// two, so a hash picks its bucket with a mask. The table doubles before the
// load factor (entries per bucket) passes 0.75, which keeps the chains
// short: Put, Get and Remove run in O(1) expected time. Each entry caches
// its 64-bit hash, so a resize relinks the entries without calling the
// hasher again. The table never shrinks; Clear releases it.
//
// Go's built-in map type is the standard library equivalent.
//
// The zero value is not usable: create a HashMap with NewHashMap or
// NewHashMapFunc.
type HashMap[K, V any] struct {
	buckets []*hashEntry[K, V] // len is 0 or a power of two
	size    int
	hash    func(K) uint64 // seeded hash, chosen by the constructor
	equal   func(a, b K) bool
}

type hashEntry[K, V any] struct {
	key   K
	value V
	hash  uint64
	next  *hashEntry[K, V]
}

var _ Map[int, string] = (*HashMap[int, string])(nil)

// NewHashMap returns an empty HashMap that compares keys with == and hashes
// them with maphash.Comparable, which does not allocate for keys without
// pointers (ints, strings, structs of those). Each HashMap gets its own
// random seed.
func NewHashMap[K comparable, V any]() *HashMap[K, V] {
	return &HashMap[K, V]{hash: comparableHash[K](), equal: equalOf[K]}
}

// NewHashMapFunc returns an empty HashMap whose keys are hashed and compared
// by hasher, so keys need not be comparable and equality can be custom (for
// example case-insensitive strings). Each HashMap gets its own random seed.
// It panics if hasher is nil.
func NewHashMapFunc[K, V any](hasher maphash.Hasher[K]) *HashMap[K, V] {
	mustHasher(hasher)
	return &HashMap[K, V]{hash: hasherHash(hasher), equal: hasher.Equal}
}

func mustHasher[K any](hasher maphash.Hasher[K]) {
	if hasher == nil {
		panic("maps: nil hasher")
	}
}

// comparableHash returns a hash function for comparable keys under a new
// random seed.
func comparableHash[K comparable]() func(K) uint64 {
	seed := maphash.MakeSeed()
	return func(key K) uint64 { return maphash.Comparable(seed, key) }
}

// hasherHash returns a hash function that feeds keys to hasher under a new
// random seed.
//
// ponytail: h escapes through the Hasher interface call, one 160-byte
// allocation per hash on the ...Func path. A scratch Hash kept in the map
// would remove it but make concurrent readers race; the comparable
// constructors avoid it with maphash.Comparable. Upgrade path: a constructor
// that takes a plain func(K) uint64, as the sketch package does (an API
// change).
func hasherHash[K any](hasher maphash.Hasher[K]) func(K) uint64 {
	seed := maphash.MakeSeed()
	return func(key K) uint64 {
		var h maphash.Hash
		h.SetSeed(seed)
		hasher.Hash(&h, key)
		return h.Sum64()
	}
}

// equalOf compares two keys with ==.
func equalOf[K comparable](a, b K) bool { return a == b }

// Len returns the number of entries. Len runs in O(1).
func (m *HashMap[K, V]) Len() int { return m.size }

// Clear removes every entry and releases the table. Clear runs in O(1).
func (m *HashMap[K, V]) Clear() {
	m.buckets = nil
	m.size = 0
}

// String formats the entries like a map, in unspecified order:
// map[a:1 b:2]. String runs in O(n + b) for b buckets.
func (m *HashMap[K, V]) String() string { return container.String2(m.All()) }

// Put sets the value for key. If an equal key is already present, only its
// value changes: the key stored first is kept. Put runs in O(1) amortized
// expected time: a Put that grows the table relinks every entry.
func (m *HashMap[K, V]) Put(key K, value V) {
	h := m.hash(key)
	if e := m.lookup(h, key); e != nil {
		e.value = value
		return
	}
	if 4*(m.size+1) > 3*len(m.buckets) { // load factor would pass 0.75
		m.resize(max(minBuckets, 2*len(m.buckets)))
	}
	i := h & uint64(len(m.buckets)-1)
	m.buckets[i] = &hashEntry[K, V]{key: key, value: value, hash: h, next: m.buckets[i]}
	m.size++
}

// resize moves every entry into a new table of n buckets.
func (m *HashMap[K, V]) resize(n int) {
	buckets := make([]*hashEntry[K, V], n)
	for _, e := range m.buckets {
		for e != nil {
			next := e.next
			i := e.hash & uint64(n-1)
			e.next = buckets[i]
			buckets[i] = e
			e = next
		}
	}
	m.buckets = buckets
}

// lookup returns the entry holding key, whose hash is h, or nil.
func (m *HashMap[K, V]) lookup(h uint64, key K) *hashEntry[K, V] {
	if m.size == 0 {
		return nil
	}
	for e := m.buckets[h&uint64(len(m.buckets)-1)]; e != nil; e = e.next {
		if e.hash == h && m.equal(e.key, key) {
			return e
		}
	}
	return nil
}

// Get returns the value for key, or the zero value and false if key is
// absent. Get runs in O(1) expected time.
func (m *HashMap[K, V]) Get(key K) (value V, ok bool) {
	if m.size == 0 {
		return value, false
	}
	if e := m.lookup(m.hash(key), key); e != nil {
		return e.value, true
	}
	return value, false
}

// Contains reports whether key is present. Contains runs in O(1) expected
// time.
func (m *HashMap[K, V]) Contains(key K) bool {
	_, ok := m.Get(key)
	return ok
}

// Remove deletes key and reports whether it was present. Remove runs in
// O(1) expected time.
func (m *HashMap[K, V]) Remove(key K) bool {
	_, ok := m.delete(key)
	return ok
}

// delete unlinks the entry for key and returns its value.
func (m *HashMap[K, V]) delete(key K) (value V, ok bool) {
	if m.size == 0 {
		return value, false
	}
	h := m.hash(key)
	// p points at the link to the current entry, so unlinking the head of
	// a chain needs no special case.
	for p := &m.buckets[h&uint64(len(m.buckets)-1)]; *p != nil; p = &(*p).next {
		if e := *p; e.hash == h && m.equal(e.key, key) {
			*p = e.next // e keeps its next link, so an All loop standing on e goes on
			m.size--
			return e.value, true
		}
	}
	return value, false
}

// All yields every entry in unspecified order. Removing the key just
// yielded is safe; any other change during the loop has unspecified
// results. A full walk runs in O(n + b) for b buckets.
func (m *HashMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, e := range m.buckets {
			for ; e != nil; e = e.next {
				if !yield(e.key, e.value) {
					return
				}
			}
		}
	}
}
