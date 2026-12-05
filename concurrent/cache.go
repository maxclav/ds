package concurrent

import (
	"sync"

	"github.com/maxclav/ds/cache"
)

// Cache makes any cache.Cache safe for concurrent use by guarding it with one
// sync.Mutex: each method locks it, calls the wrapped cache and unlocks.
//
// It is a Mutex and not a sync.RWMutex because a cache Get is a write: LRU
// moves the entry to the front of its list, LFU raises its use count, Sieve
// marks it visited. Under a shared read lock, two Gets could relink the same
// list at once and corrupt it.
//
// Each method is atomic, but a sequence is not: a Get that misses, then a
// Put, lets several goroutines miss the same key and all compute its value.
//
// ponytail: one lock serializes every call, Gets included; split keys over
// several Caches by hash, as ShardedMap does, if that lock shows in profiles,
// accepting that each part then evicts only among its own keys.
//
// The zero value is not usable: create one with NewCache.
type Cache[K comparable, V any] struct {
	mu    sync.Mutex
	inner cache.Cache[K, V]
}

var _ cache.Cache[int, int] = (*Cache[int, int])(nil)

// NewCache returns a Cache guarding inner, which the caller must not use
// directly afterwards. It panics if inner is nil. NewCache runs in O(1).
func NewCache[K comparable, V any](inner cache.Cache[K, V]) *Cache[K, V] {
	if inner == nil {
		panic("concurrent: nil cache")
	}
	return &Cache[K, V]{inner: inner}
}

// Get returns the value stored for key and records the use, as the wrapped
// cache does. Get runs in the time of the wrapped Get, plus the wait for the
// lock.
func (c *Cache[K, V]) Get(key K) (value V, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.inner.Get(key)
}

// Put stores value for key, evicting an entry if the wrapped cache is full.
// Put runs in the time of the wrapped Put, plus the wait for the lock.
func (c *Cache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.inner.Put(key, value)
}

// Remove deletes key and reports whether it was present. Remove runs in the
// time of the wrapped Remove, plus the wait for the lock.
func (c *Cache[K, V]) Remove(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.inner.Remove(key)
}

// Len returns the number of entries. Len runs in the time of the wrapped Len,
// plus the wait for the lock.
func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.inner.Len()
}

// Clear removes every entry. Clear runs in the time of the wrapped Clear,
// plus the wait for the lock.
func (c *Cache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.inner.Clear()
}

// String returns the wrapped cache's String, made under the lock. String runs
// in the time of the wrapped String, plus the wait for the lock.
func (c *Cache[K, V]) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.inner.String()
}
