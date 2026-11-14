package maps

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// checkInvariants checks the index and the list: prev links mirror next
// links, tail is the last entry, every listed entry is the one the index
// holds for its key, and the list and the index have the same length.
func (m *LinkedHashMap[K, V]) checkInvariants() error {
	if err := m.index.checkInvariants(); err != nil {
		return fmt.Errorf("index: %w", err)
	}
	n := 0
	var prev *linkedEntry[K, V]
	for e := m.head; e != nil; e = e.next {
		if e.prev != prev {
			return fmt.Errorf("entry %d (key %v): prev link does not point back", n, e.key)
		}
		if got, ok := m.index.Get(e.key); !ok || got != e {
			return fmt.Errorf("entry %d (key %v) is not the indexed one", n, e.key)
		}
		prev = e
		if n++; n > m.index.Len() {
			return fmt.Errorf("list longer than the index's %d entries (a cycle?)", m.index.Len())
		}
	}
	if m.tail != prev {
		return fmt.Errorf("tail is not the last entry")
	}
	if n != m.index.Len() {
		return fmt.Errorf("list has %d entries, index %d", n, m.index.Len())
	}
	return nil
}

// mustOrder fails t unless m walks want forward and backward.
func mustOrder(t *testing.T, m *LinkedHashMap[int, string], want []int) {
	t.Helper()
	if got := keys(m.All()); !slices.Equal(got, want) {
		t.Fatalf("All keys = %v, want %v", got, want)
	}
	backward := slices.Clone(want)
	slices.Reverse(backward)
	if got := keys(m.Backward()); !slices.Equal(got, backward) {
		t.Fatalf("Backward keys = %v, want %v", got, backward)
	}
}

func TestLinkedHashMap(t *testing.T) {
	testMap(t, func() Map[int, string] { return NewLinkedHashMap[int, string]() })
}

func TestLinkedHashMapOrder(t *testing.T) {
	// ops is a list of "+k" (put k) and "-k" (remove k); each put stores
	// the op's index as the value.
	tests := []struct {
		name string
		ops  string
		want []int
	}{
		{"insertion order", "+3 +1 +2", []int{3, 1, 2}},
		{"re-put keeps position", "+1 +2 +3 +1", []int{1, 2, 3}},
		{"remove head", "+1 +2 +3 -1", []int{2, 3}},
		{"remove middle", "+1 +2 +3 -2", []int{1, 3}},
		{"remove tail", "+1 +2 +3 -3", []int{1, 2}},
		{"remove then put moves to back", "+1 +2 +3 -1 +1", []int{2, 3, 1}},
		{"remove absent", "+1 -5", []int{1}},
		{"remove all", "+1 +2 -2 -1", nil},
		{"refill after empty", "+1 -1 +2 +1", []int{2, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, want := NewLinkedHashMap[int, string](), map[int]string{}
			for i, op := range strings.Fields(tt.ops) {
				k, _ := strconv.Atoi(op[1:])
				if op[0] == '+' {
					m.Put(k, strconv.Itoa(i))
					want[k] = strconv.Itoa(i)
				} else {
					m.Remove(k)
					delete(want, k)
				}
				mustValid(t, m)
			}
			mustOrder(t, m, tt.want)
			mustEqual(t, m, want)
		})
	}
}

func TestLinkedHashMapString(t *testing.T) {
	m := NewLinkedHashMap[string, int]()
	for i, k := range []string{"c", "a", "b"} {
		m.Put(k, i)
	}
	if got, want := m.String(), "map[c:0 a:1 b:2]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestLinkedHashMapEarlyBreak(t *testing.T) {
	m := NewLinkedHashMap[int, string]()
	for k := range 10 {
		m.Put(k, strconv.Itoa(k))
	}
	for _, tt := range []struct {
		name string
		seq  func() []int
		want []int
	}{
		{"All", func() []int {
			var got []int
			for k := range m.All() {
				if k == 3 {
					break
				}
				got = append(got, k)
			}
			return got
		}, []int{0, 1, 2}},
		{"Backward", func() []int {
			var got []int
			for k := range m.Backward() {
				if k == 6 {
					break
				}
				got = append(got, k)
			}
			return got
		}, []int{9, 8, 7}},
	} {
		if got := tt.seq(); !slices.Equal(got, tt.want) {
			t.Errorf("%s with break = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestLinkedHashMapRemoveWhileIterating(t *testing.T) {
	for _, backward := range []bool{false, true} {
		m := NewLinkedHashMap[int, string]()
		for k := range 10 {
			m.Put(k, strconv.Itoa(k))
		}
		seq, want := m.All(), []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
		if backward {
			seq, want = m.Backward(), []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0}
		}
		var seen []int
		for k := range seq {
			seen = append(seen, k)
			if k%2 == 0 {
				m.Remove(k)
			}
		}
		if !slices.Equal(seen, want) {
			t.Errorf("backward=%v: yielded %v, want %v", backward, seen, want)
		}
		mustValid(t, m)
		mustOrder(t, m, []int{1, 3, 5, 7, 9})
	}
}

func TestLinkedHashMapRandom(t *testing.T) {
	// A differential test against a Go map plus a slice of keys in
	// insertion order.
	rng := rand.New(rand.NewPCG(1, 2))
	m, want := NewLinkedHashMap[int, string](), map[int]string{}
	var order []int
	for i := range 4000 {
		k := rng.IntN(100)
		_, present := want[k]
		switch op := rng.IntN(100); {
		case op < 55:
			m.Put(k, strconv.Itoa(i))
			want[k] = strconv.Itoa(i)
			if !present {
				order = append(order, k)
			}
		case op < 99:
			if got := m.Remove(k); got != present {
				t.Fatalf("step %d: Remove(%d) = %v, want %v", i, k, got, present)
			}
			delete(want, k)
			if j := slices.Index(order, k); j >= 0 {
				order = slices.Delete(order, j, j+1)
			}
		default:
			m.Clear()
			clear(want)
			order = nil
		}
		mustValid(t, m)
		if i%20 == 0 {
			mustOrder(t, m, order)
			mustEqual(t, m, want)
		}
	}
	mustOrder(t, m, order)
	mustEqual(t, m, want)
}
