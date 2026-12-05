package concurrent

import (
	"fmt"
	"hash/maphash"
	"iter"
	"maps"
	"sync"
)

// ShardedMap is a map that many goroutines can use at once. It splits the keys
// over a fixed number of shards, each a built-in map behind its own
// sync.RWMutex, and finds a key's shard from its hash. Goroutines working on
// keys in different shards never wait for each other, so it scales better
// under concurrent writes than one map behind one lock. This is lock
// striping, the design of Java's ConcurrentHashMap up to Java 7 (Herlihy and
// Shavit, "The Art of Multiprocessor Programming", 2008, chapter 13).
//
// Get, Put, Remove and Update lock only the shard holding their key, for the
// whole call, so each of them is atomic. A sequence of calls is not: Get then
// Put can overwrite a value another goroutine stored in between. Use Update
// for a read-modify-write.
//
// Len, Clear, All and String lock one shard at a time, so under concurrent
// writes they need not reflect a single instant: see All.
//
// The zero value is not usable: create one with NewShardedMap.
type ShardedMap[K comparable, V any] struct {
	seed   maphash.Seed
	shards []shard[K, V] // a power of two of them
}

// shard is one part of the map and the lock that guards it.
// ponytail: shards sit side by side in memory, so neighbors share a cache line
// and a write to one slows readers of the other (false sharing); pad shard to
// the cache line size if that shows in profiles.
type shard[K comparable, V any] struct {
	mu sync.RWMutex
	m  map[K]V
}

// entry is a key-value pair copied out of a shard.
type entry[K, V any] struct {
	key   K
	value V
}

// NewShardedMap returns an empty map split over the given number of shards.
// More shards mean fewer goroutines waiting on the same lock, at the cost of
// slower Len, Clear and All; a few times runtime.GOMAXPROCS(0) is a good
// start. It panics unless shards is a power of two (1, 2, 4, ...), which lets
// a key's hash pick its shard with a bit mask instead of a division.
// NewShardedMap runs in O(shards).
func NewShardedMap[K comparable, V any](shards int) *ShardedMap[K, V] {
	if shards < 1 || shards&(shards-1) != 0 {
		panic("concurrent: shard count must be a power of two")
	}
	m := &ShardedMap[K, V]{seed: maphash.MakeSeed(), shards: make([]shard[K, V], shards)}
	for i := range m.shards {
		m.shards[i].m = make(map[K]V)
	}
	return m
}

// shardFor returns the shard holding key. The shard count n is a power of
// two, so hash & (n-1) keeps the low bits of the hash and equals hash % n.
func (m *ShardedMap[K, V]) shardFor(key K) *shard[K, V] {
	if len(m.shards) == 0 {
		panic("concurrent: ShardedMap must be created with NewShardedMap")
	}
	hash := maphash.Comparable(m.seed, key)
	return &m.shards[hash&uint64(len(m.shards)-1)]
}

// Get returns the value stored for key. It takes the shard's read lock, so
// Gets on the same shard run in parallel. Get runs in O(1) expected time.
func (m *ShardedMap[K, V]) Get(key K) (value V, ok bool) {
	s := m.shardFor(key)
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok = s.m[key]
	return value, ok
}

// Put stores value for key, replacing any previous value. Put runs in O(1)
// expected time.
func (m *ShardedMap[K, V]) Put(key K, value V) {
	s := m.shardFor(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = value
}

// Remove deletes key and reports whether it was present. Remove runs in O(1)
// expected time.
func (m *ShardedMap[K, V]) Remove(key K) bool {
	s := m.shardFor(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.m[key]
	delete(s.m, key)
	return ok
}

// Update atomically replaces the value stored for key with the result of f,
// and returns that result. f receives the current value (zero if absent) and
// whether key is present; it returns the new value and whether to keep key,
// so returning keep false removes key.
//
// Update fixes the check-then-act race: two goroutines incrementing a counter
// with Get then Put can both read 1 and both store 2, losing an increment.
// Update holds the shard's write lock from the read to the write, so no other
// goroutine can use that shard in between.
//
// f runs while that lock is held: keep it short, and do not call methods of
// m from it, or it deadlocks (the lock is not reentrant). Update runs in O(1)
// expected time plus the time of f.
func (m *ShardedMap[K, V]) Update(key K, f func(old V, present bool) (value V, keep bool)) (value V, ok bool) {
	s := m.shardFor(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	old, present := s.m[key]
	value, ok = f(old, present)
	if ok {
		s.m[key] = value
	} else {
		delete(s.m, key)
	}
	return value, ok
}

// Len returns the number of entries. It counts one shard at a time, so under
// concurrent writes the total may not match any single instant. Len runs in
// O(s) for s shards.
func (m *ShardedMap[K, V]) Len() int {
	n := 0
	for i := range m.shards {
		s := &m.shards[i]
		s.mu.RLock()
		n += len(s.m)
		s.mu.RUnlock()
	}
	return n
}

// Clear removes every entry, one shard at a time: an entry stored in a shard
// already cleared survives. Clear runs in O(n + s) for s shards.
func (m *ShardedMap[K, V]) Clear() {
	for i := range m.shards {
		s := &m.shards[i]
		s.mu.Lock()
		clear(s.m)
		s.mu.Unlock()
	}
}

// All yields every entry, shard after shard, in unspecified order. It copies
// one shard's entries under its read lock, then yields them with no lock
// held, so the loop body can call any method of m, even one that changes it,
// without deadlocking. It stops when the loop breaks.
//
// The walk is weakly consistent, like ranging over a sync.Map: no key is
// yielded twice, and a key present and unchanged for the whole walk is
// yielded with its value, but a change made during the walk may or may not
// be seen, so the entries yielded need not have been in the map together at
// any instant. A full walk runs in O(n + s) for s shards and holds a copy of
// one shard at a time.
func (m *ShardedMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var batch []entry[K, V] // reused from shard to shard
		for i := range m.shards {
			batch = m.shards[i].appendEntries(batch[:0])
			for _, e := range batch {
				if !yield(e.key, e.value) {
					return
				}
			}
		}
	}
}

// appendEntries appends the shard's entries to dst under its read lock.
func (s *shard[K, V]) appendEntries(dst []entry[K, V]) []entry[K, V] {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for k, v := range s.m {
		dst = append(dst, entry[K, V]{k, v})
	}
	return dst
}

// String formats the entries like a map, with keys sorted when they are
// ordered, like map[a:1 b:2]. It copies them with All first, so under
// concurrent writes it is weakly consistent like All. String runs in
// O(n log n + s) for s shards.
func (m *ShardedMap[K, V]) String() string { return fmt.Sprint(maps.Collect(m.All())) }
