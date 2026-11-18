// Package suffixarray implements SuffixArray, a substring index of a string:
// its suffix array, built by prefix doubling in O(n log n), and its LCP
// array, built by Kasai's algorithm in O(n). Lookup and Count find a pattern
// of m bytes in O(m log n), and the LCP array answers the classic questions
// about repeated substrings in O(n): LongestRepeatedSubstring (LeetCode 1044)
// and DistinctSubstrings (LeetCode 1698).
//
// For substring search alone, the standard library's index/suffixarray is
// the better fit: it indexes a []byte, builds in O(n) with SA-IS, matches
// regular expressions and serializes the index. It does not expose the
// suffix array or an LCP array, which is what this package adds.
package suffixarray
