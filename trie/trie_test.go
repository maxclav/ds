package trie

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// model is the reference implementation: a sorted slice of distinct words.
type model []string

func (m *model) insert(w string) {
	if i, found := slices.BinarySearch(*m, w); !found {
		*m = slices.Insert(*m, i, w)
	}
}

func (m *model) delete(w string) bool {
	i, found := slices.BinarySearch(*m, w)
	if found {
		*m = slices.Delete(*m, i, i+1)
	}
	return found
}

func (m model) search(w string) bool {
	_, found := slices.BinarySearch(m, w)
	return found
}

// withPrefix returns the words starting with p: in sorted order they form a
// run that begins where p would be inserted.
func (m model) withPrefix(p string) []string {
	i, _ := slices.BinarySearch(m, p)
	j := i
	for j < len(m) && strings.HasPrefix(m[j], p) {
		j++
	}
	return m[i:j]
}

// Operations decoded by step.
const (
	opInsert = iota
	opDelete
	opSearch
	opStartsWith
	opWithPrefix
	opAll
	opClear
	numOps
)

// step applies op with word to tr and to m and fails t on any difference.
func step(t *testing.T, tr Trie, m *model, op int, word string) {
	t.Helper()
	switch op {
	case opInsert:
		tr.Insert(word)
		m.insert(word)
	case opDelete:
		if got, want := tr.Delete(word), m.delete(word); got != want {
			t.Fatalf("Delete(%q) = %v, want %v", word, got, want)
		}
	case opSearch:
		if got, want := tr.Search(word), m.search(word); got != want {
			t.Fatalf("Search(%q) = %v, want %v", word, got, want)
		}
	case opStartsWith:
		if got, want := tr.StartsWith(word), len(m.withPrefix(word)) > 0; got != want {
			t.Fatalf("StartsWith(%q) = %v, want %v", word, got, want)
		}
	case opWithPrefix:
		want := m.withPrefix(word)
		if got := slices.Collect(tr.WithPrefix(word)); !slices.Equal(got, want) {
			t.Fatalf("WithPrefix(%q) = %q, want %q", word, got, want)
		}
		// Stop half way, which breaks out of the walk at some depth.
		var got []string
		for w := range tr.WithPrefix(word) {
			if len(got) == len(want)/2 {
				break
			}
			got = append(got, w)
		}
		if !slices.Equal(got, want[:len(want)/2]) {
			t.Fatalf("WithPrefix(%q) with break = %q, want %q", word, got, want[:len(want)/2])
		}
	case opAll:
		if got := slices.Collect(tr.All()); !slices.Equal(got, *m) {
			t.Fatalf("All() = %q, want %q", got, *m)
		}
	case opClear:
		tr.Clear()
		*m = nil
	}
	if got, want := tr.Len(), len(*m); got != want {
		t.Fatalf("Len() = %d, want %d after op %d(%q)", got, want, op, word)
	}
}

// randomWord returns a word of 0 to maxLen bytes drawn from alphabet.
func randomWord(rng *rand.Rand, alphabet string, maxLen int) string {
	b := make([]byte, rng.IntN(maxLen+1))
	for i := range b {
		b[i] = alphabet[rng.IntN(len(alphabet))]
	}
	return string(b)
}

// diffTrie runs random operations on tr, which must start empty, and on a
// model, with words over alphabet. check, if not nil, verifies the
// structural invariants of tr after each step.
func diffTrie(t *testing.T, tr Trie, alphabet string, check func(*testing.T)) {
	t.Helper()
	rng := rand.New(rand.NewPCG(1, 2))
	var m model
	for i := range 3000 {
		op := rng.IntN(opClear) // Clear is covered by the suite
		if i%1000 == 999 {
			op = opClear
		}
		step(t, tr, &m, op, randomWord(rng, alphabet, 6))
		if check != nil {
			check(t)
		}
	}
	step(t, tr, &m, opAll, "")
}

func collect(tr Trie) []string { return slices.Collect(tr.All()) }

// testTrie checks the Trie contract. newTrie must return an empty trie that
// accepts the words a to z.
func testTrie(t *testing.T, newTrie func() Trie) {
	words := []string{"to", "tea", "ted", "ten", "i", "in", "inn", "a", "tea"}
	sorted := []string{"a", "i", "in", "inn", "tea", "ted", "ten", "to"}

	t.Run("Empty", func(t *testing.T) {
		tr := newTrie()
		if tr.Len() != 0 {
			t.Errorf("Len() = %d, want 0", tr.Len())
		}
		for _, w := range []string{"", "a", "abc"} {
			if tr.Search(w) {
				t.Errorf("Search(%q) = true on empty trie", w)
			}
			if tr.StartsWith(w) {
				t.Errorf("StartsWith(%q) = true on empty trie", w)
			}
			if tr.Delete(w) {
				t.Errorf("Delete(%q) = true on empty trie", w)
			}
			if got := slices.Collect(tr.WithPrefix(w)); len(got) != 0 {
				t.Errorf("WithPrefix(%q) = %q on empty trie", w, got)
			}
		}
		if got := collect(tr); len(got) != 0 {
			t.Errorf("All() = %q on empty trie", got)
		}
		if got := tr.String(); got != "[]" {
			t.Errorf("String() = %q, want []", got)
		}
	})

	t.Run("InsertSearch", func(t *testing.T) {
		tr := newTrie()
		for _, w := range words {
			tr.Insert(w)
		}
		if tr.Len() != len(sorted) {
			t.Errorf("Len() = %d, want %d", tr.Len(), len(sorted))
		}
		tests := []struct {
			word             string
			search, startsOK bool
		}{
			{"", false, true},
			{"a", true, true},
			{"t", false, true},
			{"te", false, true},
			{"tea", true, true},
			{"teas", false, false},
			{"in", true, true},
			{"inn", true, true},
			{"inns", false, false},
			{"b", false, false},
			{"tz", false, false},
			{"z", false, false},
		}
		for _, tt := range tests {
			if got := tr.Search(tt.word); got != tt.search {
				t.Errorf("Search(%q) = %v, want %v", tt.word, got, tt.search)
			}
			if got := tr.StartsWith(tt.word); got != tt.startsOK {
				t.Errorf("StartsWith(%q) = %v, want %v", tt.word, got, tt.startsOK)
			}
		}
	})

	t.Run("EmptyWord", func(t *testing.T) {
		tr := newTrie()
		tr.Insert("")
		tr.Insert("")
		if !tr.Search("") || tr.Len() != 1 || !tr.StartsWith("") {
			t.Fatalf("after Insert(\"\"): Search=%v Len=%d StartsWith=%v", tr.Search(""), tr.Len(), tr.StartsWith(""))
		}
		tr.Insert("b")
		if got := collect(tr); !slices.Equal(got, []string{"", "b"}) {
			t.Errorf("All() = %q, want [\"\" b]", got)
		}
		if !tr.Delete("") || tr.Delete("") || tr.Search("") || tr.Len() != 1 {
			t.Errorf("deleting the empty word failed: Len=%d", tr.Len())
		}
		if !tr.StartsWith("") || !tr.Delete("b") || tr.StartsWith("") {
			t.Errorf("StartsWith(\"\") must follow Len() > 0")
		}
	})

	t.Run("Delete", func(t *testing.T) {
		tests := []struct {
			word string
			ok   bool
			want []string // remaining words
		}{
			{"te", false, sorted},
			{"teas", false, sorted},
			{"in", true, []string{"a", "i", "inn", "tea", "ted", "ten", "to"}},
			{"in", false, []string{"a", "i", "inn", "tea", "ted", "ten", "to"}},
			{"inn", true, []string{"a", "i", "tea", "ted", "ten", "to"}},
			{"to", true, []string{"a", "i", "tea", "ted", "ten"}},
			{"ted", true, []string{"a", "i", "tea", "ten"}},
			{"i", true, []string{"a", "tea", "ten"}},
			{"tea", true, []string{"a", "ten"}},
			{"ten", true, []string{"a"}},
			{"a", true, nil},
		}
		tr := newTrie()
		for _, w := range words {
			tr.Insert(w)
		}
		for _, tt := range tests {
			if got := tr.Delete(tt.word); got != tt.ok {
				t.Errorf("Delete(%q) = %v, want %v", tt.word, got, tt.ok)
			}
			if got := collect(tr); !slices.Equal(got, tt.want) {
				t.Errorf("after Delete(%q): All() = %q, want %q", tt.word, got, tt.want)
			}
			if tr.Len() != len(tt.want) {
				t.Errorf("after Delete(%q): Len() = %d, want %d", tt.word, tr.Len(), len(tt.want))
			}
			if tr.Search(tt.word) {
				t.Errorf("after Delete(%q): Search still true", tt.word)
			}
		}
		for _, p := range []string{"", "t", "te", "i"} {
			if tr.StartsWith(p) {
				t.Errorf("StartsWith(%q) = true after deleting every word", p)
			}
		}
	})

	t.Run("Order", func(t *testing.T) {
		tr := newTrie()
		for _, w := range []string{"b", "ab", "abc", "a", "ba", "", "aa", "c"} {
			tr.Insert(w)
		}
		want := []string{"", "a", "aa", "ab", "abc", "b", "ba", "c"}
		if got := collect(tr); !slices.Equal(got, want) {
			t.Errorf("All() = %q, want %q", got, want)
		}
	})

	t.Run("WithPrefix", func(t *testing.T) {
		tr := newTrie()
		for _, w := range words {
			tr.Insert(w)
		}
		tests := []struct {
			prefix string
			want   []string
		}{
			{"", sorted},
			{"t", []string{"tea", "ted", "ten", "to"}},
			{"te", []string{"tea", "ted", "ten"}},
			{"ten", []string{"ten"}},
			{"tens", nil},
			{"i", []string{"i", "in", "inn"}},
			{"inn", []string{"inn"}},
			{"x", nil},
		}
		for _, tt := range tests {
			if got := slices.Collect(tr.WithPrefix(tt.prefix)); !slices.Equal(got, tt.want) {
				t.Errorf("WithPrefix(%q) = %q, want %q", tt.prefix, got, tt.want)
			}
		}
	})

	t.Run("EarlyBreak", func(t *testing.T) {
		tr := newTrie()
		for _, w := range words {
			tr.Insert(w)
		}
		for _, n := range []int{1, 2, 4} {
			var got []string
			for w := range tr.All() {
				got = append(got, w)
				if len(got) == n {
					break
				}
			}
			if !slices.Equal(got, sorted[:n]) {
				t.Errorf("All() with break after %d = %q", n, got)
			}
			got = nil
			for w := range tr.WithPrefix("te") {
				got = append(got, w)
				if len(got) == n {
					break
				}
			}
			if want := []string{"tea", "ted", "ten"}[:min(n, 3)]; !slices.Equal(got, want) {
				t.Errorf("WithPrefix(te) with break after %d = %q, want %q", n, got, want)
			}
		}
	})

	t.Run("ClearReuse", func(t *testing.T) {
		tr := newTrie()
		for _, w := range words {
			tr.Insert(w)
		}
		tr.Clear()
		if tr.Len() != 0 || tr.Search("tea") || tr.StartsWith("") || len(collect(tr)) != 0 {
			t.Fatalf("Clear left words behind: %v", tr)
		}
		tr.Insert("tea")
		tr.Insert("to")
		if got := collect(tr); !slices.Equal(got, []string{"tea", "to"}) || tr.Len() != 2 {
			t.Errorf("after Clear and reuse: All() = %q, Len() = %d", got, tr.Len())
		}
	})

	t.Run("String", func(t *testing.T) {
		tr := newTrie()
		for _, w := range []string{"cat", "car", "a"} {
			tr.Insert(w)
		}
		if got, want := tr.String(), "[a car cat]"; got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	})

	t.Run("Random", func(t *testing.T) {
		diffTrie(t, newTrie(), "abc", nil)
	})
}
