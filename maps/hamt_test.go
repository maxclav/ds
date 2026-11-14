package maps

import (
	"errors"
	"fmt"
	stdmaps "maps"
	"math/bits"
	"math/rand/v2"
	"strconv"
	"sync"
	"testing"
)

func (m *HAMT[K, V]) checkInvariants() error { return m.checkTrie(true) }

// checkTrie checks the trie: one slot per bitmap bit, every leaf on the
// path its hash spells, no node past the last level, every node below the
// root holding at least two entries and never a lone leaf, and size
// counting the entries. With rehash it also checks each leaf's hash
// against the hasher.
func (m *HAMT[K, V]) checkTrie(rehash bool) error {
	if m.root != nil && len(m.root.slots) == 0 {
		return errors.New("empty root node, want nil")
	}
	n, err := m.checkNode(m.root, 0, 0, rehash)
	if err != nil {
		return err
	}
	if n != m.size {
		return fmt.Errorf("trie holds %d entries, size is %d", n, m.size)
	}
	return nil
}

// checkNode checks the node at shift whose path spells prefix, and returns
// the number of entries below it.
func (m *HAMT[K, V]) checkNode(n *hamtNode[K, V], shift uint, prefix uint64, rehash bool) (int, error) {
	if n == nil {
		return 0, nil
	}
	if shift >= 64 {
		return 0, fmt.Errorf("node at shift %d, past the 64-bit hash", shift)
	}
	if got := bits.OnesCount32(n.bitmap); got != len(n.slots) {
		return 0, fmt.Errorf("node %#x: %d bitmap bits for %d slots", prefix, got, len(n.slots))
	}
	if shift > 0 && len(n.slots) == 1 && n.slots[0].child == nil {
		return 0, fmt.Errorf("node %#x holds a lone leaf, which belongs in its parent", prefix)
	}
	count, pos := 0, 0
	for i := range uint64(hamtWidth) {
		if n.bitmap&(1<<i) == 0 {
			continue
		}
		s := &n.slots[pos]
		pos++
		path := prefix | i<<shift
		if s.child != nil {
			if len(s.entries) != 0 {
				return 0, fmt.Errorf("slot %#x holds a child and entries", path)
			}
			c, err := m.checkNode(s.child, shift+hamtBits, path, rehash)
			if err != nil {
				return 0, err
			}
			if c < 2 {
				return 0, fmt.Errorf("sub-trie %#x holds %d entries, want at least 2", path, c)
			}
			count += c
			continue
		}
		if len(s.entries) == 0 {
			return 0, fmt.Errorf("empty leaf at %#x", path)
		}
		if mask := uint64(1)<<(shift+hamtBits) - 1; s.hash&mask != path {
			return 0, fmt.Errorf("leaf with hash %#x on path %#x", s.hash, path)
		}
		if rehash {
			for _, e := range s.entries {
				if h := hashKey(m.hasher, m.seed, e.key); h != s.hash {
					return 0, fmt.Errorf("key %v in leaf %#x hashes to %#x", e.key, s.hash, h)
				}
			}
		}
		count += len(s.entries)
	}
	return count, nil
}

// depth returns the number of levels down to the deepest leaf, the root
// being level 1, or 0 for an empty trie.
func (n *hamtNode[K, V]) depth() int {
	if n == nil {
		return 0
	}
	d := 1
	for _, s := range n.slots {
		if s.child != nil {
			d = max(d, 1+s.child.depth())
		}
	}
	return d
}

// craftedHash spreads the low 6 bits of key over a 64-bit hash, so that
// keys part ways at the first level (hash bits 0 and 1), at the seventh
// (bits 30 and 31) or at the last (bit 62), and key and key^1 share the
// whole hash.
func craftedHash(key int) uint64 {
	k := uint64(key)
	return k>>4&3 | (k>>2&3)<<30 | (k>>1&1)<<62
}

// craftedHAMT drives a HAMT with craftedHash instead of its hasher, so the
// tests reach long shared prefixes and full collisions on demand.
type craftedHAMT struct{ *HAMT[int, string] }

func (m craftedHAMT) Put(key int, value string)  { m.put(craftedHash(key), key, value) }
func (m craftedHAMT) Get(key int) (string, bool) { return m.get(craftedHash(key), key) }
func (m craftedHAMT) Remove(key int) bool        { return m.remove(craftedHash(key), key) }
func (m craftedHAMT) checkInvariants() error     { return m.checkTrie(false) }
func (m craftedHAMT) Contains(key int) bool {
	_, ok := m.Get(key)
	return ok
}

func TestHAMT(t *testing.T) {
	testMap(t, func() Map[int, string] { return NewHAMT[int, string]() })
}

func TestHAMTCraftedHashes(t *testing.T) {
	testMap(t, func() Map[int, string] { return craftedHAMT{NewHAMT[int, string]()} })
}

func TestHAMTShape(t *testing.T) {
	// Key i gets hashes[i]. Every case puts the keys in order, then
	// removes them in order, checking the trie after each step.
	tests := []struct {
		name   string
		hashes []uint64
		depth  int // levels down to the deepest leaf once all keys are in
	}{
		{"one key", []uint64{42}, 1},
		{"different first chunks", []uint64{0, 1, 31}, 1},
		{"shared first chunk", []uint64{0, 32}, 2},
		{"shared first two chunks", []uint64{3, 3 | 1<<10, 3 | 2<<10}, 3},
		{"differ in the last 4 bits only", []uint64{0, 1 << 60}, 13},
		{"differ in the top bit only", []uint64{5, 5 | 1<<63}, 13},
		{"full collision", []uint64{7, 7, 7}, 1},
		{"collision pushed down", []uint64{0, 0, 1 << 60}, 13},
		{"collision then split at the root", []uint64{9, 9, 10}, 1},
		{"mixed", []uint64{0, 1 << 60, 32, 1, 1, 1<<63 | 1}, 13},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewHAMT[int, string]()
			for k, h := range tt.hashes {
				m.put(h, k, strconv.Itoa(k))
				if err := m.checkTrie(false); err != nil {
					t.Fatalf("after put %d: %v", k, err)
				}
			}
			if d := m.root.depth(); d != tt.depth {
				t.Errorf("depth = %d, want %d", d, tt.depth)
			}
			for k, h := range tt.hashes {
				if v, ok := m.get(h, k); v != strconv.Itoa(k) || !ok {
					t.Errorf("get(%#x, %d) = (%q, %v), want (%q, true)", h, k, v, ok, strconv.Itoa(k))
				}
				// A key that is absent but shares the hash.
				if v, ok := m.get(h, -1); ok {
					t.Errorf("get(%#x, -1) = (%q, true), want absent", h, v)
				}
			}
			for k, h := range tt.hashes {
				if !m.remove(h, k) {
					t.Fatalf("remove(%#x, %d) = false", h, k)
				}
				if m.remove(h, k) {
					t.Fatalf("remove(%#x, %d) = true twice", h, k)
				}
				if err := m.checkTrie(false); err != nil {
					t.Fatalf("after remove %d: %v", k, err)
				}
				for k2 := k + 1; k2 < len(tt.hashes); k2++ {
					if _, ok := m.get(tt.hashes[k2], k2); !ok {
						t.Fatalf("after remove %d: key %d lost", k, k2)
					}
				}
				// A lone key goes back up to the root.
				if m.Len() == 1 && m.root.depth() != 1 {
					t.Errorf("one key left at depth %d, want 1", m.root.depth())
				}
			}
			if m.root != nil || m.Len() != 0 {
				t.Errorf("after removing every key: root %v, Len %d", m.root, m.Len())
			}
		})
	}
}

func TestHAMTClone(t *testing.T) {
	empty := NewHAMT[int, string]()
	c := empty.Clone()
	c.Put(1, "a")
	mustEqual(t, empty, map[int]string{})
	mustEqual(t, c, map[int]string{1: "a"})

	m := NewHAMT[int, string]()
	for k := range 100 {
		m.Put(k, strconv.Itoa(k))
	}
	want := make(map[int]string)
	for k, v := range m.All() {
		want[k] = v
	}
	c = m.Clone()
	m.Clear()
	mustValid(t, c)
	mustEqual(t, c, want)
	mustEqual(t, m, map[int]string{})

	// A clone can be read on another goroutine while the original keeps
	// changing: they share only nodes that nobody modifies (run with -race).
	m = c.Clone()
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 20 {
			if err := sameMap(c, want); err != nil {
				t.Error(err)
				return
			}
		}
	})
	for k := range 200 {
		m.Put(k, "new")
		m.Remove(k / 2)
	}
	wg.Wait()
}

func TestHAMTAllIsSnapshot(t *testing.T) {
	m := NewHAMT[int, string]()
	want := map[int]string{}
	for k := range 50 {
		m.Put(k, strconv.Itoa(k))
		want[k] = strconv.Itoa(k)
	}
	got := map[int]string{}
	for k, v := range m.All() {
		got[k] = v
		m.Remove(k)
		m.Put(k+1000, "new")
	}
	if !stdmaps.Equal(got, want) {
		t.Errorf("All yielded %v while the map changed, want the map as it was: %v", got, want)
	}
	mustValid(t, m)
}

func TestHAMTRandom(t *testing.T) {
	// A differential test against a Go map, with crafted hashes for deep
	// paths and collisions. Before each step it clones the map, and after
	// the step it checks that the clone still holds the old contents: path
	// copying must never modify a node in place.
	rng := rand.New(rand.NewPCG(1, 2))
	m, want := craftedHAMT{NewHAMT[int, string]()}, map[int]string{}
	for i := range 3000 {
		old, oldWant := craftedHAMT{m.Clone()}, stdmaps.Clone(want)
		k := rng.IntN(64)
		if rng.IntN(100) < 55 {
			m.Put(k, strconv.Itoa(i))
			want[k] = strconv.Itoa(i)
		} else {
			_, present := want[k]
			if got := m.Remove(k); got != present {
				t.Fatalf("step %d: Remove(%d) = %v, want %v", i, k, got, present)
			}
			delete(want, k)
		}
		mustValid(t, m)
		if err := sameMap(m, want); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		if err := sameMap(old, oldWant); err != nil {
			t.Fatalf("step %d changed the clone taken before it: %v", i, err)
		}
	}
}
