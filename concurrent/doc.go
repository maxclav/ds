// Package concurrent answers the interview follow-up "now make it
// thread-safe" with plain sync primitives:
//
//   - ShardedMap splits a map over shards, each a built-in map behind its own
//     sync.RWMutex (lock striping), and adds Update, an atomic
//     read-modify-write.
//   - BlockingQueue is a bounded FIFO queue built from one sync.Mutex and two
//     sync.Cond: Put waits while it is full, Take while it is empty.
//   - Cache wraps any cache.Cache behind one sync.Mutex.
//
// # Why they are correct
//
// Every field shared between goroutines is read and written only while
// holding the lock that guards it, so no two goroutines touch it at once (no
// data race). Each method also holds that lock from its first read to its
// last write, so other goroutines see it happen all at once or not at all:
// each method that works on one key or value is atomic. ShardedMap's Len,
// Clear and All lock one shard at a time, so they are not. A sequence of
// calls is not atomic either: between a Get and a Put, another goroutine can
// run. That is why ShardedMap has Update, which does the read and the write
// under one lock.
//
// No lock here is reentrant: code that runs under one, such as Update's
// function or the cache that Cache wraps, must not call back into the same
// structure, or it deadlocks.
//
// # Use the standard library instead
//
// These types exist to learn how such structures are built. In real code:
//
//   - For a map, start with a built-in map behind one sync.Mutex or
//     sync.RWMutex, and move on only when a profile shows that lock is
//     contended. sync.Map is built for keys written once and read many times
//     (a cache that only grows) and for goroutines working on disjoint keys,
//     and has LoadOrStore, CompareAndSwap and similar atomic updates.
//   - For a bounded blocking queue, use a buffered channel, make(chan T, n).
//     It is built in and, unlike BlockingQueue, works with select, so a send
//     or receive can also stop on a context.Context or a timer.
package concurrent
