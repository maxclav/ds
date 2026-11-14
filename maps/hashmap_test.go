package maps

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

// checkInvariants checks the table: its size is 0 or a power of two of at
// least minBuckets, the load factor is at most 0.75, every entry caches its
// true hash and sits in the bucket that hash picks, and size counts the
// entries.
func (m *HashMap[K, V]) checkInvariants() error {
	b := len(m.buckets)
	if b != 0 && (b < minBuckets || b&(b-1) != 0) {
		return fmt.Errorf("%d buckets, want 0 or a power of two >= %d", b, minBuckets)
	}
	if 4*m.size > 3*b {
		return fmt.Errorf("%d entries in %d buckets: load factor above 0.75", m.size, b)
	}
	n := 0
	for i, e := range m.buckets {
		for ; e != nil; e = e.next {
			if h := hashKey(m.hasher, m.seed, e.key); e.hash != h {
				return fmt.Errorf("key %v caches hash %#x, want %#x", e.key, e.hash, h)
			}
			if j := int(e.hash & uint64(b-1)); j != i {
				return fmt.Errorf("key %v in bucket %d, want %d", e.key, i, j)
			}
			if n++; n > m.size {
				return fmt.Errorf("more entries than size %d (a cycle?)", m.size)
			}
		}
	}
	if n != m.size {
		return fmt.Errorf("%d entries, size is %d", n, m.size)
	}
	return nil
}

func TestHashMap(t *testing.T) {
	testMap(t, func() Map[int, string] { return NewHashMap[int, string]() })
}

func TestHashMapGrowth(t *testing.T) {
	// The table doubles when a Put would take the load factor past 0.75.
	tests := []struct{ n, buckets int }{
		{0, 0},
		{1, 8},
		{6, 8},
		{7, 16},
		{12, 16},
		{13, 32},
		{24, 32},
		{25, 64},
		{100, 256},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.n), func(t *testing.T) {
			m := NewHashMap[int, int]()
			for k := range tt.n {
				m.Put(k, k)
			}
			mustValid(t, m)
			if b := len(m.buckets); b != tt.buckets {
				t.Errorf("%d entries in %d buckets, want %d", tt.n, b, tt.buckets)
			}
			for k := range tt.n {
				m.Remove(k)
			}
			mustValid(t, m)
			if b := len(m.buckets); b != tt.buckets {
				t.Errorf("Remove shrank the table to %d buckets, want %d", b, tt.buckets)
			}
			m.Clear()
			if m.buckets != nil {
				t.Error("Clear kept the table")
			}
		})
	}
}

func TestHashMapRemoveWhileIterating(t *testing.T) {
	m := NewHashMap[int, string]()
	for k := range 100 {
		m.Put(k, strconv.Itoa(k))
	}
	var seen []int
	for k := range m.All() {
		seen = append(seen, k)
		if k%2 == 0 {
			m.Remove(k)
		}
	}
	slices.Sort(seen)
	if len(seen) != 100 {
		t.Fatalf("All yielded %d keys, want 100", len(seen))
	}
	for i, k := range seen {
		if k != i {
			t.Fatalf("All yielded %v, want every key from 0 to 99 once", seen)
		}
	}
	mustValid(t, m)
	for k := range 100 {
		if m.Contains(k) != (k%2 == 1) {
			t.Errorf("Contains(%d) = %v after removing the even keys", k, m.Contains(k))
		}
	}
}

func TestHashMapRandom(t *testing.T) {
	// Phases of mostly puts then mostly removes over a wide key range, so
	// the table grows several times and then runs sparse, against a Go map.
	rng := rand.New(rand.NewPCG(1, 2))
	m, want := NewHashMap[int, string](), map[int]string{}
	for phase := range 6 {
		putShare := 80
		if phase%2 == 1 {
			putShare = 20
		}
		for i := range 2000 {
			k := rng.IntN(5000)
			if rng.IntN(100) < putShare {
				m.Put(k, strconv.Itoa(i))
				want[k] = strconv.Itoa(i)
			} else {
				_, present := want[k]
				if got := m.Remove(k); got != present {
					t.Fatalf("phase %d step %d: Remove(%d) = %v, want %v", phase, i, k, got, present)
				}
				delete(want, k)
			}
			if i%50 == 0 {
				mustValid(t, m)
			}
		}
		mustValid(t, m)
		mustEqual(t, m, want)
	}
}
