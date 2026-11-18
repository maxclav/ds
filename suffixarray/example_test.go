package suffixarray

import "fmt"

func ExampleNewSuffixArray() {
	a := NewSuffixArray("banana")
	fmt.Println(a)
	fmt.Println(a.LCP())
	// Output:
	// [5 3 1 0 4 2]
	// [0 1 3 0 0 2]
}

func ExampleSuffixArray_Lookup() {
	a := NewSuffixArray("mississippi")
	fmt.Println(a.Lookup("issi")) // overlapping matches
	fmt.Println(a.Count("s"))
	fmt.Println(a.Lookup("x"))
	// Output:
	// [1 4]
	// 4
	// []
}

// LeetCode 1044 "Longest Duplicate Substring".
func ExampleSuffixArray_LongestRepeatedSubstring() {
	fmt.Println(NewSuffixArray("banana").LongestRepeatedSubstring())
	fmt.Printf("%q\n", NewSuffixArray("abcd").LongestRepeatedSubstring())
	// Output:
	// ana
	// ""
}

// LeetCode 1698 "Number of Distinct Substrings in a String".
func ExampleSuffixArray_DistinctSubstrings() {
	fmt.Println(NewSuffixArray("aabbaba").DistinctSubstrings())
	fmt.Println(NewSuffixArray("abcdefg").DistinctSubstrings())
	// Output:
	// 21
	// 28
}

// The longest common substring of two strings is the longest common prefix
// of two neighboring suffixes that start on different sides of a separator
// byte that occurs in neither string.
func ExampleSuffixArray_longestCommonSubstring() {
	s, t := "xabcdey", "zbcdabw"
	a := NewSuffixArray(s + "\x00" + t)
	sa, lcp := a.Suffixes(), a.LCP()
	best, at := 0, 0
	for i := 1; i < len(sa); i++ {
		if (sa[i-1] < len(s)) != (sa[i] < len(s)) && lcp[i] > best {
			best, at = lcp[i], sa[i]
		}
	}
	fmt.Println((s + "\x00" + t)[at : at+best])
	// Output: bcd
}
