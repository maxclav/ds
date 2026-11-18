package suffixarray

import (
	std "index/suffixarray"
	"math/rand/v2"
	"testing"
)

const benchSize = 1 << 16

// benchText returns benchSize random bytes over a four-letter alphabet, like
// DNA, and 256 patterns of 8 bytes taken from it, so every lookup hits.
func benchText() (string, []string) {
	r := rand.New(rand.NewPCG(1, 2))
	b := make([]byte, benchSize)
	for i := range b {
		b[i] = "acgt"[r.IntN(4)]
	}
	text := string(b)
	patterns := make([]string, 256)
	for i := range patterns {
		j := r.IntN(benchSize - 8)
		patterns[i] = text[j : j+8]
	}
	return text, patterns
}

// BenchmarkNew compares construction with index/suffixarray, which uses
// SA-IS but builds no LCP array.
func BenchmarkNew(b *testing.B) {
	text, _ := benchText()
	b.Run("SuffixArray", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			NewSuffixArray(text)
		}
	})
	b.Run("stdlib", func(b *testing.B) {
		data := []byte(text)
		b.ReportAllocs()
		for b.Loop() {
			std.New(data)
		}
	})
}

// BenchmarkLookup compares finding every match with index/suffixarray.
// Lookup here also sorts the offsets; the standard library returns them
// unsorted.
func BenchmarkLookup(b *testing.B) {
	text, patterns := benchText()
	b.Run("SuffixArray", func(b *testing.B) {
		a := NewSuffixArray(text)
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			a.Lookup(patterns[i%len(patterns)])
			i++
		}
	})
	b.Run("stdlib", func(b *testing.B) {
		index := std.New([]byte(text))
		data := make([][]byte, len(patterns))
		for i, p := range patterns {
			data[i] = []byte(p)
		}
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			index.Lookup(data[i%len(data)], -1)
			i++
		}
	})
}

func BenchmarkCount(b *testing.B) {
	text, patterns := benchText()
	a := NewSuffixArray(text)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		a.Count(patterns[i%len(patterns)])
		i++
	}
}

func BenchmarkLongestRepeatedSubstring(b *testing.B) {
	text, _ := benchText()
	a := NewSuffixArray(text)
	b.ReportAllocs()
	for b.Loop() {
		a.LongestRepeatedSubstring()
	}
}
