package concurrent

import (
	"maps"
	"sync"
	"testing"
)

// mustPanic fails t unless f panics with the message want.
func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != want {
			t.Errorf("panic = %v, want %q", r, want)
		}
	}()
	f()
}

// collect returns the entries m.All yields, failing t if a key repeats.
func collect[K comparable, V any](t *testing.T, m *ShardedMap[K, V]) map[K]V {
	t.Helper()
	got := map[K]V{}
	for k, v := range m.All() {
		if _, dup := got[k]; dup {
			t.Fatalf("All yielded key %v twice", k)
		}
		got[k] = v
	}
	return got
}

func TestNewShardedMapPanics(t *testing.T) {
	for _, n := range []int{-1, 0, 3, 6, 12} {
		mustPanic(t, "concurrent: shard count must be a power of two", func() { NewShardedMap[int, int](n) })
	}
	var zero ShardedMap[int, int]
	mustPanic(t, "concurrent: ShardedMap must be created with NewShardedMap", func() { zero.Get(1) })
}

func TestShardedMap(t *testing.T) {
	for _, shards := range []int{1, 2, 8} {
		m := NewShardedMap[int, string](shards)
		if n := m.Len(); n != 0 {
			t.Fatalf("shards=%d: empty Len() = %d", shards, n)
		}
		want := map[int]string{}
		for i := range 100 {
			m.Put(i, "v")
			want[i] = "v"
		}
		m.Put(7, "seven") // replaces
		want[7] = "seven"
		if v, ok := m.Get(7); v != "seven" || !ok {
			t.Fatalf("Get(7) = (%q, %v), want (seven, true)", v, ok)
		}
		if v, ok := m.Get(1000); v != "" || ok {
			t.Fatalf(`Get(1000) = (%q, %v), want ("", false)`, v, ok)
		}
		if !m.Remove(3) || m.Remove(3) {
			t.Fatal("Remove(3) twice: want true, then false")
		}
		delete(want, 3)
		if n := m.Len(); n != len(want) {
			t.Fatalf("Len() = %d, want %d", n, len(want))
		}
		if got := collect(t, m); !maps.Equal(got, want) {
			t.Fatalf("All() = %v, want %v", got, want)
		}
		m.Clear()
		if n := m.Len(); n != 0 {
			t.Fatalf("Len() after Clear = %d", n)
		}
	}
}

func TestShardedMapUpdate(t *testing.T) {
	m := NewShardedMap[string, int](4)
	increment := func(old int, _ bool) (int, bool) { return old + 1, true }
	m.Update("a", func(old int, present bool) (int, bool) {
		if old != 0 || present {
			t.Errorf("Update on absent key saw (%d, %v), want (0, false)", old, present)
		}
		return old, false
	})
	if v, ok := m.Update("a", increment); v != 1 || !ok {
		t.Fatalf("Update on absent key = (%d, %v), want (1, true)", v, ok)
	}
	if v, ok := m.Update("a", increment); v != 2 || !ok {
		t.Fatalf("Update on present key = (%d, %v), want (2, true)", v, ok)
	}
	var sawPresent bool
	v, ok := m.Update("a", func(old int, present bool) (int, bool) {
		sawPresent = present
		return 0, false
	})
	if v != 0 || ok || !sawPresent {
		t.Fatalf("removing Update = (%d, %v), saw present %v; want (0, false), true", v, ok, sawPresent)
	}
	if _, ok := m.Get("a"); ok {
		t.Fatal("key still present after Update returned keep false")
	}
	m.Update("b", func(int, bool) (int, bool) { return 5, false }) // absent and not kept
	if n := m.Len(); n != 0 {
		t.Fatalf("Len() = %d, want 0", n)
	}
}

func TestShardedMapAll(t *testing.T) {
	m := NewShardedMap[int, int](4)
	for i := range 50 {
		m.Put(i, i*i)
	}
	n := 0
	for range m.All() {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("All yielded %d entries after break, want 1", n)
	}
	// No lock is held while yielding, so the body can change the map.
	for k := range m.All() {
		m.Remove(k)
		m.Put(k+1000, k)
	}
	if got := m.Len(); got < 50 {
		t.Fatalf("Len() = %d after moving keys inside All, want at least 50", got)
	}
}

func TestShardedMapString(t *testing.T) {
	m := NewShardedMap[string, int](2)
	if s := m.String(); s != "map[]" {
		t.Fatalf("String() = %q, want map[]", s)
	}
	m.Put("a", 1)
	if s := m.String(); s != "map[a:1]" {
		t.Fatalf("String() = %q, want map[a:1]", s)
	}
}

// TestShardedMapConcurrent runs goroutines that increment counters through
// Update while others read, walk and count the map. Run it with -race. No
// increment may be lost, so the counters must sum exactly.
func TestShardedMapConcurrent(t *testing.T) {
	const (
		writers    = 8
		increments = 2000
		keys       = 16
	)
	m := NewShardedMap[int, int](4)
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			for i := range increments {
				m.Update((w+i)%keys, func(old int, _ bool) (int, bool) { return old + 1, true })
			}
		})
	}
	for range 4 {
		wg.Go(func() {
			for i := range 500 {
				m.Get(i % keys)
				m.Len()
				for k, v := range m.All() {
					if v < 1 { // counters only grow, other keys hold 1
						t.Errorf("All yielded (%d, %d)", k, v)
					}
				}
			}
		})
	}
	wg.Go(func() { // Put and Remove keys the counters never use
		for i := range 2000 {
			m.Put(keys+i, 1)
			m.Remove(keys + i)
		}
	})
	wg.Wait()
	sum := 0
	for k, v := range m.All() {
		if k >= keys {
			t.Errorf("key %d left behind by Put then Remove", k)
		}
		sum += v
	}
	if sum != writers*increments {
		t.Fatalf("counters sum to %d, want %d: an increment was lost", sum, writers*increments)
	}
}
