package suffixarray

import (
	"strings"
	"testing"
)

// maxFuzzText caps the text, since the naive models are cubic in its length.
const maxFuzzText = 128

// FuzzSuffixArray compares a SuffixArray with naive models: sorting every
// suffix, comparing neighbors byte by byte, trying a pattern at every offset
// and enumerating every substring. Random bytes rarely repeat, so each input
// is also checked folded onto a three-letter alphabet, where long repeats
// and many doubling rounds are common.
func FuzzSuffixArray(f *testing.F) {
	f.Add("", "")
	f.Add("banana", "ana")
	f.Add("mississippi", "issi")
	f.Add(strings.Repeat("a", 100), "aaa")
	f.Add(strings.Repeat("abaab", 20), "baab")
	f.Add("\x00\xff\x00\xff\x7f", "\xff")
	f.Fuzz(func(t *testing.T, text, pattern string) {
		text = text[:min(len(text), maxFuzzText)]
		fuzzCheck(t, text, pattern)
		fuzzCheck(t, fold(text), fold(pattern))
	})
}

func fuzzCheck(t *testing.T, text, pattern string) {
	a := NewSuffixArray(text)
	checkModel(t, text, a)
	checkLookup(t, text, a, pattern)
	if text != "" && pattern != "" {
		// A substring of the text, so the lookup hits.
		i := int(pattern[0]) % len(text)
		checkLookup(t, text, a, text[i:min(len(text), i+len(pattern))])
	}
}

// fold maps every byte to a, b or c.
func fold(s string) string {
	b := []byte(s)
	for i := range b {
		b[i] = 'a' + b[i]%3
	}
	return string(b)
}
