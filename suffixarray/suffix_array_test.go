package suffixarray

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func TestSuffixArray(t *testing.T) {
	tests := []struct {
		text     string
		suffixes []int
		lcp      []int
		repeated string
		distinct int
	}{
		{"", []int{}, []int{}, "", 0},
		{"a", []int{0}, []int{0}, "", 1},
		{"aaaa", []int{3, 2, 1, 0}, []int{0, 1, 2, 3}, "aaa", 4},
		{"abcd", []int{0, 1, 2, 3}, []int{0, 0, 0, 0}, "", 10},
		{"banana", []int{5, 3, 1, 0, 4, 2}, []int{0, 1, 3, 0, 0, 2}, "ana", 15},
		{"mississippi", []int{10, 7, 4, 1, 0, 9, 8, 6, 3, 5, 2}, []int{0, 1, 1, 4, 0, 0, 1, 0, 2, 1, 3}, "issi", 53},
		{"abab", []int{2, 0, 3, 1}, []int{0, 2, 0, 1}, "ab", 7},
		{"\xff\x00\xff\x00", []int{3, 1, 2, 0}, []int{0, 1, 0, 2}, "\xff\x00", 7},
	}
	for _, tt := range tests {
		a := NewSuffixArray(tt.text)
		if got := a.Suffixes(); !slices.Equal(got, tt.suffixes) {
			t.Errorf("%q: Suffixes() = %v, want %v", tt.text, got, tt.suffixes)
		}
		if got := a.LCP(); !slices.Equal(got, tt.lcp) {
			t.Errorf("%q: LCP() = %v, want %v", tt.text, got, tt.lcp)
		}
		if got := a.LongestRepeatedSubstring(); got != tt.repeated {
			t.Errorf("%q: LongestRepeatedSubstring() = %q, want %q", tt.text, got, tt.repeated)
		}
		if got := a.DistinctSubstrings(); got != tt.distinct {
			t.Errorf("%q: DistinctSubstrings() = %d, want %d", tt.text, got, tt.distinct)
		}
		if got := a.Len(); got != len(tt.text) {
			t.Errorf("%q: Len() = %d, want %d", tt.text, got, len(tt.text))
		}
		checkModel(t, tt.text, a)
	}
}

func TestLookup(t *testing.T) {
	a := NewSuffixArray("mississippi")
	tests := []struct {
		pattern string
		want    []int
	}{
		{"", nil},
		{"i", []int{1, 4, 7, 10}},
		{"issi", []int{1, 4}}, // overlapping
		{"ss", []int{2, 5}},
		{"mississippi", []int{0}},
		{"mississippix", nil},
		{"x", nil},
		{"a", nil}, // before every suffix
		{"z", nil}, // after every suffix
		{"pi", []int{9}},
	}
	for _, tt := range tests {
		if got := a.Lookup(tt.pattern); !slices.Equal(got, tt.want) {
			t.Errorf("Lookup(%q) = %v, want %v", tt.pattern, got, tt.want)
		}
		if got := a.Count(tt.pattern); got != len(tt.want) {
			t.Errorf("Count(%q) = %d, want %d", tt.pattern, got, len(tt.want))
		}
	}
}

func TestZeroValue(t *testing.T) {
	var a SuffixArray
	if a.Len() != 0 || a.Lookup("a") != nil || a.Count("a") != 0 ||
		a.LongestRepeatedSubstring() != "" || a.DistinctSubstrings() != 0 ||
		len(a.Suffixes()) != 0 || len(a.LCP()) != 0 || a.String() != "[]" {
		t.Errorf("zero SuffixArray is not an index of the empty string: %v", &a)
	}
}

func TestCopies(t *testing.T) {
	a := NewSuffixArray("banana")
	a.Suffixes()[0] = 99
	a.LCP()[0] = 99
	a.Lookup("a")[0] = 99
	if got := a.String(); got != "[5 3 1 0 4 2]" {
		t.Errorf("String() = %s after modifying copies", got)
	}
	if got := a.LCP(); got[0] != 0 {
		t.Errorf("LCP()[0] = %d after modifying a copy", got[0])
	}
	if got := a.Lookup("a"); !slices.Equal(got, []int{1, 3, 5}) {
		t.Errorf("Lookup(\"a\") = %v after modifying a result", got)
	}
}

// TestLongRandom checks long texts over small alphabets, which need many
// doubling rounds and have long repeats.
func TestLongRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, alphabet := range []int{1, 2, 4, 256} {
		b := make([]byte, 2000)
		for i := range b {
			b[i] = byte(r.IntN(alphabet))
		}
		text := string(b)
		a := NewSuffixArray(text)
		if got, want := a.Suffixes(), naiveSuffixes(text); !slices.Equal(got, want) {
			t.Fatalf("alphabet %d: Suffixes() differs from the naive sort", alphabet)
		}
		if got, want := a.LCP(), naiveLCP(text, a.sa); !slices.Equal(got, want) {
			t.Fatalf("alphabet %d: LCP() differs from the naive one", alphabet)
		}
		for range 20 {
			i := r.IntN(len(text))
			p := text[i:min(len(text), i+1+r.IntN(8))]
			if got, want := a.Lookup(p), naiveLookup(text, p); !slices.Equal(got, want) {
				t.Fatalf("alphabet %d: Lookup(%q) = %v, want %v", alphabet, p, got, want)
			}
		}
	}
}

// checkModel compares every query on a with the naive models of text,
// including the cubic ones, so text must be short.
func checkModel(t *testing.T, text string, a *SuffixArray) {
	t.Helper()
	sa := naiveSuffixes(text)
	if got := a.Suffixes(); !slices.Equal(got, sa) {
		t.Fatalf("%q: Suffixes() = %v, want %v", text, got, sa)
	}
	if got, want := a.LCP(), naiveLCP(text, sa); !slices.Equal(got, want) {
		t.Fatalf("%q: LCP() = %v, want %v", text, got, want)
	}
	if got, want := a.LongestRepeatedSubstring(), naiveRepeated(text); got != want {
		t.Fatalf("%q: LongestRepeatedSubstring() = %q, want %q", text, got, want)
	}
	if got, want := a.DistinctSubstrings(), naiveDistinct(text); got != want {
		t.Fatalf("%q: DistinctSubstrings() = %d, want %d", text, got, want)
	}
}

// checkLookup compares Lookup and Count for pattern with a brute-force scan.
func checkLookup(t *testing.T, text string, a *SuffixArray, pattern string) {
	t.Helper()
	want := naiveLookup(text, pattern)
	if got := a.Lookup(pattern); !slices.Equal(got, want) {
		t.Fatalf("%q: Lookup(%q) = %v, want %v", text, pattern, got, want)
	}
	if got := a.Count(pattern); got != len(want) {
		t.Fatalf("%q: Count(%q) = %d, want %d", text, pattern, got, len(want))
	}
}

// naiveSuffixes sorts the suffixes of text by comparing them as strings.
func naiveSuffixes(text string) []int {
	sa := make([]int, len(text))
	for i := range sa {
		sa[i] = i
	}
	slices.SortFunc(sa, func(i, j int) int { return strings.Compare(text[i:], text[j:]) })
	return sa
}

// naiveLCP compares each pair of neighbors in sa byte by byte.
func naiveLCP(text string, sa []int) []int {
	lcp := make([]int, len(sa))
	for i := 1; i < len(sa); i++ {
		x, y := text[sa[i-1]:], text[sa[i]:]
		for lcp[i] < min(len(x), len(y)) && x[lcp[i]] == y[lcp[i]] {
			lcp[i]++
		}
	}
	return lcp
}

// naiveLookup tries pattern at every offset; an empty pattern matches nothing.
func naiveLookup(text, pattern string) []int {
	var offsets []int
	for i := 0; pattern != "" && i+len(pattern) <= len(text); i++ {
		if text[i:i+len(pattern)] == pattern {
			offsets = append(offsets, i)
		}
	}
	return offsets
}

// naiveRepeated tries every length from the longest down and returns the
// smallest substring of that length that occurs twice.
func naiveRepeated(text string) string {
	for n := len(text) - 1; n > 0; n-- {
		seen := map[string]bool{}
		var repeated []string
		for i := 0; i+n <= len(text); i++ {
			s := text[i : i+n]
			if seen[s] {
				repeated = append(repeated, s)
			}
			seen[s] = true
		}
		if len(repeated) > 0 {
			return slices.Min(repeated)
		}
	}
	return ""
}

// naiveDistinct counts the distinct non-empty substrings with a set.
func naiveDistinct(text string) int {
	seen := map[string]bool{}
	for i := range len(text) {
		for j := i + 1; j <= len(text); j++ {
			seen[text[i:j]] = true
		}
	}
	return len(seen)
}
