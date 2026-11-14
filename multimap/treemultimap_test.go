package multimap

import (
	"cmp"
	"fmt"
	stdmaps "maps"
	"slices"
	"strings"
	"testing"
)

// checkInvariants checks that the keys come strictly increasing under
// compare, that no key holds an empty slice, that size counts the values
// under all keys, and that All yields as many keys as the tree holds.
func (m *TreeMultimap[K, V]) checkInvariants() error {
	keys, pairs := 0, 0
	var prev K
	for k, vs := range m.m.All() {
		if keys > 0 && m.compare(prev, k) >= 0 {
			return fmt.Errorf("key %v follows %v", k, prev)
		}
		if len(vs) == 0 {
			return fmt.Errorf("key %v holds no value", k)
		}
		prev = k
		keys++
		pairs += len(vs)
	}
	if keys != m.m.Len() {
		return fmt.Errorf("the tree yielded %d keys, its Len() = %d", keys, m.m.Len())
	}
	if pairs != m.size {
		return fmt.Errorf("the keys hold %d values, size = %d", pairs, m.size)
	}
	return nil
}

func reverse(a, b int) int { return cmp.Compare(b, a) }

func TestTreeMultimap(t *testing.T) {
	testMultimap(t, func() Multimap[int, int] { return NewTreeMultimap[int, int]() })
}

func TestTreeMultimapReverseOrder(t *testing.T) {
	testMultimap(t, func() Multimap[int, int] { return NewTreeMultimapFunc(reverse, equalOf[int]) })
}

func TestTreeMultimapOrder(t *testing.T) {
	tests := []struct {
		name  string
		m     *TreeMultimap[int, int]
		pairs [][2]int
		keys  []int
		str   string
	}{
		{
			name:  "increasing",
			m:     NewTreeMultimap[int, int](),
			pairs: [][2]int{{3, 1}, {1, 9}, {2, 5}, {1, 8}, {3, 0}, {1, 9}},
			keys:  []int{1, 2, 3},
			str:   "map[1:9 1:8 1:9 2:5 3:1 3:0]",
		},
		{
			name:  "reverse",
			m:     NewTreeMultimapFunc(reverse, equalOf[int]),
			pairs: [][2]int{{3, 1}, {1, 9}, {2, 5}, {1, 8}, {3, 0}, {1, 9}},
			keys:  []int{3, 2, 1},
			str:   "map[3:1 3:0 2:5 1:9 1:8 1:9]",
		},
		{
			name:  "negative keys",
			m:     NewTreeMultimap[int, int](),
			pairs: [][2]int{{0, 0}, {-5, 1}, {5, 2}, {-1, 3}},
			keys:  []int{-5, -1, 0, 5},
			str:   "map[-5:1 -1:3 0:0 5:2]",
		},
		{
			name: "empty",
			m:    NewTreeMultimap[int, int](),
			str:  "map[]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, p := range tt.pairs {
				tt.m.Put(p[0], p[1])
			}
			mustValid(t, tt.m)
			if got := slices.Collect(tt.m.Keys()); !slices.Equal(got, tt.keys) {
				t.Errorf("Keys yielded %v, want %v", got, tt.keys)
			}
			if got := tt.m.String(); got != tt.str {
				t.Errorf("String() = %q, want %q", got, tt.str)
			}
		})
	}
}

func TestTreeMultimapFunc(t *testing.T) {
	// Case-insensitive keys in alphabetical order, and values equal when
	// they match ignoring case.
	compare := func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) }
	m := NewTreeMultimapFunc(compare, strings.EqualFold)
	m.Put("beta", "x")
	m.Put("Alpha", "y")
	m.Put("BETA", "Z")
	m.Put("alpha", "Y")
	mustValid(t, m)
	if got, want := m.String(), "map[Alpha:y Alpha:Y beta:x beta:Z]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if !m.Remove("ALPHA", "Y") { // the first match, "y"
		t.Fatal(`Remove("ALPHA", "Y") = false`)
	}
	if got := slices.Collect(m.Get("alpha")); !slices.Equal(got, []string{"Y"}) {
		t.Errorf(`Get("alpha") yielded %q, want ["Y"]`, got)
	}
	if m.Remove("beta", "w") {
		t.Error(`Remove("beta", "w") = true`)
	}
	m.RemoveAll("Beta")
	mustValid(t, m)
	if got, want := m.String(), "map[Alpha:Y]"; got != want || m.Len() != 1 {
		t.Errorf("String() = %q and Len() = %d, want %q and 1", got, m.Len(), want)
	}
}

func TestTreeMultimapPanics(t *testing.T) {
	tests := []struct {
		name, want string
		f          func()
	}{
		{"nil compare", "multimap: nil compare function", func() { NewTreeMultimapFunc[int](nil, equalOf[int]) }},
		{"nil equal", "multimap: nil equal function", func() { NewTreeMultimapFunc[int, int](reverse, nil) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { mustPanic(t, tt.want, tt.f) })
	}
}

func TestTreeMultimapRandom(t *testing.T) {
	// A differential test on top of the one in testMultimap: Keys and All
	// must walk the model's keys in sorted order after every step.
	m := NewTreeMultimap[int, int]()
	randomOps(t, m, 7, 5000, func(want model) error {
		wk := slices.Sorted(stdmaps.Keys(want))
		if got := slices.Collect(m.Keys()); !slices.Equal(got, wk) {
			return fmt.Errorf("Keys yielded %v, want %v", got, wk)
		}
		var order []int
		for k := range m.All() {
			if len(order) == 0 || order[len(order)-1] != k {
				order = append(order, k)
			}
		}
		if !slices.Equal(order, wk) {
			return fmt.Errorf("All walked the keys %v, want %v", order, wk)
		}
		return nil
	})
}
