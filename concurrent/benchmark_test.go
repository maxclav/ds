package concurrent

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/maxclav/ds/cache"
)

const benchKeys = 1 << 16

// benchMap is what BenchmarkMapParallel needs from each map it compares.
type benchMap interface {
	Get(key int) (int, bool)
	Put(key, value int)
}

// lockedMap is the simplest thread-safe map: one built-in map behind one
// sync.RWMutex.
type lockedMap struct {
	mu sync.RWMutex
	m  map[int]int
}

func (l *lockedMap) Get(key int) (int, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	v, ok := l.m[key]
	return v, ok
}

func (l *lockedMap) Put(key, value int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.m[key] = value
}

// syncMap adapts sync.Map to benchMap.
type syncMap struct{ m sync.Map }

func (s *syncMap) Get(key int) (int, bool) {
	v, ok := s.m.Load(key)
	if !ok {
		return 0, false
	}
	return v.(int), true
}

func (s *syncMap) Put(key, value int) { s.m.Store(key, value) }

// BenchmarkMapParallel compares ShardedMap with one RWMutex map and sync.Map
// under GOMAXPROCS goroutines, with mostly reads and with as many writes as
// reads, over random keys of a full map.
func BenchmarkMapParallel(b *testing.B) {
	impls := []struct {
		name string
		new  func() benchMap
	}{
		{"ShardedMap", func() benchMap { return NewShardedMap[int, int](64) }},
		{"RWMutexMap", func() benchMap { return &lockedMap{m: map[int]int{}} }},
		{"SyncMap", func() benchMap { return &syncMap{} }},
	}
	for _, writePercent := range []int{10, 50} {
		for _, impl := range impls {
			b.Run(fmt.Sprintf("writes=%d%%/impl=%s", writePercent, impl.name), func(b *testing.B) {
				m := impl.new()
				for k := range benchKeys {
					m.Put(k, k)
				}
				b.ReportAllocs()
				b.ResetTimer() // RunParallel does not skip the fill above, unlike b.Loop
				b.RunParallel(func(pb *testing.PB) {
					for pb.Next() {
						k := rand.IntN(benchKeys)
						if rand.IntN(100) < writePercent {
							m.Put(k, k)
						} else {
							m.Get(k)
						}
					}
				})
			})
		}
	}
}

func BenchmarkShardedMapUpdate(b *testing.B) {
	m := NewShardedMap[int, int](64)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			m.Update(rand.IntN(benchKeys), func(old int, _ bool) (int, bool) { return old + 1, true })
		}
	})
}

func BenchmarkShardedMapAll(b *testing.B) {
	m := NewShardedMap[int, int](64)
	for k := range benchKeys {
		m.Put(k, k)
	}
	b.ReportAllocs()
	for b.Loop() {
		for range m.All() {
		}
	}
}

// BenchmarkQueueParallel compares BlockingQueue with a buffered channel: each
// goroutine puts a value, then takes one. The capacity exceeds GOMAXPROCS on
// any common machine, so Put rarely waits.
func BenchmarkQueueParallel(b *testing.B) {
	const capacity = 1024
	b.Run("impl=BlockingQueue", func(b *testing.B) {
		q := NewBlockingQueue[int](capacity)
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				q.Put(1)
				q.Take()
			}
		})
	})
	b.Run("impl=chan", func(b *testing.B) {
		ch := make(chan int, capacity)
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				ch <- 1
				<-ch
			}
		})
	})
}

func BenchmarkCacheParallel(b *testing.B) {
	c := NewCache(cache.NewLRU[int, int](benchKeys / 2))
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			k := rand.IntN(benchKeys)
			if _, ok := c.Get(k); !ok {
				c.Put(k, k)
			}
		}
	})
}
