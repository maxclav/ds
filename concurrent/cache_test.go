package concurrent

import (
	"sync"
	"testing"

	"github.com/maxclav/ds/cache"
)

func TestNewCachePanics(t *testing.T) {
	mustPanic(t, "concurrent: nil cache", func() { NewCache[int, int](nil) })
}

func TestCache(t *testing.T) {
	c := NewCache(cache.NewLRU[string, int](2))
	c.Put("a", 1)
	c.Put("b", 2)
	if v, ok := c.Get("a"); v != 1 || !ok { // a becomes the most recently used
		t.Fatalf("Get(a) = (%d, %v), want (1, true)", v, ok)
	}
	c.Put("c", 3) // evicts b
	if _, ok := c.Get("b"); ok {
		t.Fatal("b survived eviction: Get did not reach the LRU")
	}
	if s := c.String(); s != "map[c:3 a:1]" {
		t.Fatalf("String() = %q, want map[c:3 a:1]", s)
	}
	if !c.Remove("a") || c.Remove("a") {
		t.Fatal("Remove(a) twice: want true, then false")
	}
	if n := c.Len(); n != 1 {
		t.Fatalf("Len() = %d, want 1", n)
	}
	c.Clear()
	if n := c.Len(); n != 0 {
		t.Fatalf("Len() after Clear = %d", n)
	}
}

// TestCacheConcurrent hammers wrapped caches whose Get changes their state.
// Run it with -race: with a read lock for Get, the race detector would flag
// two Gets relinking the same list.
func TestCacheConcurrent(t *testing.T) {
	const capacity, keys = 32, 128
	for name, inner := range map[string]cache.Cache[int, int]{
		"LRU":   cache.NewLRU[int, int](capacity),
		"LFU":   cache.NewLFU[int, int](capacity),
		"Sieve": cache.NewSieve[int, int](capacity),
	} {
		c := NewCache(inner)
		var wg sync.WaitGroup
		for g := range 8 {
			wg.Go(func() {
				for i := range 2000 {
					k := (g*7 + i) % keys
					if v, ok := c.Get(k); ok && v != k*10 {
						t.Errorf("%s: Get(%d) = %d, want %d", name, k, v, k*10)
					}
					c.Put(k, k*10)
					if i%50 == 0 {
						c.Remove(k)
						_ = c.Len()
					}
				}
			})
		}
		wg.Wait()
		if n := c.Len(); n > capacity {
			t.Fatalf("%s: Len() = %d, above capacity %d", name, n, capacity)
		}
	}
}
