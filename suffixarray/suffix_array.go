package suffixarray

import (
	"slices"
	"sort"
	"strings"

	"github.com/maxclav/ds/container"
)

// SuffixArray indexes a string by sorting its suffixes (Manber and Myers,
// 1993): the suffix array lists the start offset of every suffix in
// lexicographic order, so the suffixes that start with a pattern form one
// block that binary search finds. The LCP array (Kasai et al., 2001) holds
// the length of the longest common prefix of each pair of neighbors in that
// order, which answers questions about repeated substrings in O(n).
//
// NewSuffixArray sorts the suffixes by prefix doubling: round r ranks every
// suffix by its first 2^r bytes, and the ranks of round r+1 come from
// sorting the pairs of round r ranks at i and i+2^r with two passes of
// counting sort. Each round costs O(n), and after O(log n) rounds every rank
// is distinct, so construction runs in O(n log n).
//
// Offsets and lengths count bytes, so a match or a repeated substring can
// start or end inside a multibyte UTF-8 character. A SuffixArray never
// changes after construction and is safe for concurrent use.
//
// The zero value is an index of the empty string.
type SuffixArray struct {
	text string
	sa   []int // start offsets of the suffixes in lexicographic order
	lcp  []int // lcp[i]: longest common prefix of the suffixes at sa[i-1] and sa[i]; lcp[0] = 0
}

// NewSuffixArray returns the suffix array and LCP array of text. It runs in
// O(n log n) for a text of n bytes.
func NewSuffixArray(text string) *SuffixArray {
	sa := sortSuffixes(text)
	return &SuffixArray{text: text, sa: sa, lcp: kasai(text, sa)}
}

// sortSuffixes returns the start offsets of the suffixes of s in
// lexicographic order, by prefix doubling.
func sortSuffixes(s string) []int {
	n := len(s)
	sa := make([]int, n)
	rank := make([]int, n) // rank of each suffix by its first k bytes, from 1; 0 stands for past the end
	tmp := make([]int, n)

	// Round 0: counting sort by the first byte.
	var start [256]int
	for i := range n {
		start[s[i]]++
	}
	sum := 0
	for b, c := range start {
		start[b], sum = sum, sum+c
	}
	for i := range n {
		sa[start[s[i]]] = i
		start[s[i]]++
	}
	classes := 0
	for j, p := range sa {
		if j == 0 || s[p] != s[sa[j-1]] {
			classes++
		}
		rank[p] = classes
	}

	// The ranks cover the first k bytes. While two suffixes share a rank,
	// they share their first k bytes, so k < n here and n-k >= 1.
	count := make([]int, n+1)
	for k := 1; classes < n; k *= 2 {
		// Order by the second key, the rank at i+k: the suffixes with no
		// byte at i+k come first, then the others in the order of i+k.
		j := 0
		for i := n - k; i < n; i++ {
			tmp[j] = i
			j++
		}
		for _, p := range sa {
			if p >= k {
				tmp[j] = p - k
				j++
			}
		}
		// Stable counting sort by the first key, the rank at i.
		clear(count)
		for _, p := range tmp {
			count[rank[p]]++
		}
		sum = 0
		for r, c := range count {
			count[r], sum = sum, sum+c
		}
		for _, p := range tmp {
			sa[count[rank[p]]] = p
			count[rank[p]]++
		}
		// New ranks, by the first 2k bytes, into tmp.
		second := func(p int) int {
			if p+k < n {
				return rank[p+k]
			}
			return 0
		}
		classes = 0
		for j, p := range sa {
			if j == 0 || rank[p] != rank[sa[j-1]] || second(p) != second(sa[j-1]) {
				classes++
			}
			tmp[p] = classes
		}
		rank, tmp = tmp, rank
	}
	return sa
}

// kasai returns the LCP array of s, whose suffix array is sa, in O(n). It
// walks the suffixes in text order: if the suffix at i shares h bytes with
// its predecessor in sa, the suffix at i+1 shares at least h-1 bytes with
// its own, so h drops by at most one per step and grows at most n times in
// total.
func kasai(s string, sa []int) []int {
	n := len(s)
	rank := make([]int, n)
	for r, p := range sa {
		rank[p] = r
	}
	lcp := make([]int, n)
	h := 0
	for i := range n {
		if rank[i] == 0 {
			h = 0
			continue
		}
		j := sa[rank[i]-1]
		for i+h < n && j+h < n && s[i+h] == s[j+h] {
			h++
		}
		lcp[rank[i]] = h
		h = max(h-1, 0)
	}
	return lcp
}

// Len returns the length of the text in bytes. Len runs in O(1).
func (a *SuffixArray) Len() int { return len(a.text) }

// String formats the suffix array like a slice: [5 3 1 0 4 2] for "banana".
// String runs in O(n).
func (a *SuffixArray) String() string { return container.String(slices.Values(a.sa)) }

// Suffixes returns a copy of the suffix array: the start offsets of the
// suffixes of the text in lexicographic order. The caller may modify it.
// Suffixes runs in O(n).
func (a *SuffixArray) Suffixes() []int { return slices.Clone(a.sa) }

// LCP returns a copy of the LCP array: LCP()[i] is the length of the longest
// common prefix of the suffixes at Suffixes()[i-1] and Suffixes()[i], and
// LCP()[0] is 0. The caller may modify it. LCP runs in O(n).
func (a *SuffixArray) LCP() []int { return slices.Clone(a.lcp) }

// Lookup returns the start offset of every occurrence of pattern in the
// text, in ascending order, or nil if there is none. Occurrences may
// overlap. An empty pattern matches nothing, as in index/suffixarray.
// Lookup runs in O(m log n + k log k) for a pattern of m bytes and k
// occurrences: binary search finds the block of suffixes that start with
// pattern, and sorting their offsets into text order costs the k log k.
func (a *SuffixArray) Lookup(pattern string) []int {
	lo, hi := a.find(pattern)
	if lo == hi {
		return nil
	}
	offsets := slices.Clone(a.sa[lo:hi])
	slices.Sort(offsets)
	return offsets
}

// Count returns the number of occurrences of pattern in the text, overlaps
// included, without allocating. An empty pattern matches nothing. Count runs
// in O(m log n) for a pattern of m bytes.
func (a *SuffixArray) Count(pattern string) int {
	lo, hi := a.find(pattern)
	return hi - lo
}

// find returns the block sa[lo:hi] of suffixes that start with pattern. In
// sa[lo:], where every suffix is at least pattern, the ones that start with
// pattern come first.
func (a *SuffixArray) find(pattern string) (lo, hi int) {
	if pattern == "" {
		return 0, 0
	}
	lo = sort.Search(len(a.sa), func(i int) bool { return a.text[a.sa[i]:] >= pattern })
	hi = lo + sort.Search(len(a.sa)-lo, func(i int) bool {
		return !strings.HasPrefix(a.text[a.sa[lo+i]:], pattern)
	})
	return lo, hi
}

// LongestRepeatedSubstring returns the longest substring that occurs at
// least twice in the text, overlaps allowed, or "" if no byte repeats. Among
// several of the same length it returns the lexicographically smallest. It
// is the longest common prefix of two neighbors in the suffix array, the
// largest LCP value, so it runs in O(n).
func (a *SuffixArray) LongestRepeatedSubstring() string {
	if len(a.lcp) == 0 {
		return ""
	}
	best := 0
	for i, h := range a.lcp {
		if h > a.lcp[best] {
			best = i
		}
	}
	return a.text[a.sa[best] : a.sa[best]+a.lcp[best]]
}

// DistinctSubstrings returns the number of distinct non-empty substrings of
// the text. Each suffix at sa[i] contributes its prefixes, n-sa[i] of them,
// minus the lcp[i] it shares with its predecessor, so the count is
// n(n+1)/2 minus the sum of the LCP array. DistinctSubstrings runs in O(n).
func (a *SuffixArray) DistinctSubstrings() int {
	n := len(a.text)
	total := n * (n + 1) / 2
	for _, h := range a.lcp {
		total -= h
	}
	return total
}
