package trie

import (
	"math/rand/v2"
	"testing"
)

var benchImpls = []struct {
	name    string
	newTrie func() Trie
}{
	{"ArrayTrie", func() Trie { return new(ArrayTrie) }},
	{"RadixTree", func() Trie { return new(RadixTree) }},
	{"TernarySearchTree", func() Trie { return new(TernarySearchTree) }},
}

// benchWords returns 1000 random words of 3 to 10 letters.
func benchWords() []string {
	rng := rand.New(rand.NewPCG(1, 2))
	words := make([]string, 1000)
	for i := range words {
		b := make([]byte, 3+rng.IntN(8))
		for j := range b {
			b[j] = 'a' + byte(rng.IntN(26))
		}
		words[i] = string(b)
	}
	return words
}

// benchEach runs fn for each implementation on a trie filled with words.
func benchEach(b *testing.B, fn func(b *testing.B, tr Trie, words []string)) {
	words := benchWords()
	for _, impl := range benchImpls {
		b.Run(impl.name, func(b *testing.B) {
			tr := impl.newTrie()
			for _, w := range words {
				tr.Insert(w)
			}
			b.ReportAllocs()
			fn(b, tr, words)
		})
	}
}

func BenchmarkInsert(b *testing.B) {
	benchEach(b, func(b *testing.B, tr Trie, words []string) {
		for b.Loop() {
			tr.Clear()
			for _, w := range words {
				tr.Insert(w)
			}
		}
	})
}

func BenchmarkSearch(b *testing.B) {
	benchEach(b, func(b *testing.B, tr Trie, words []string) {
		i := 0
		for b.Loop() {
			tr.Search(words[i%len(words)])
			i++
		}
	})
}

func BenchmarkStartsWith(b *testing.B) {
	benchEach(b, func(b *testing.B, tr Trie, words []string) {
		i := 0
		for b.Loop() {
			tr.StartsWith(words[i%len(words)][:2])
			i++
		}
	})
}

func BenchmarkDeleteInsert(b *testing.B) {
	benchEach(b, func(b *testing.B, tr Trie, words []string) {
		i := 0
		for b.Loop() {
			w := words[i%len(words)]
			tr.Delete(w)
			tr.Insert(w)
			i++
		}
	})
}

func BenchmarkWithPrefix(b *testing.B) {
	benchEach(b, func(b *testing.B, tr Trie, words []string) {
		i := 0
		for b.Loop() {
			for range tr.WithPrefix(words[i%len(words)][:1]) {
			}
			i++
		}
	})
}

func BenchmarkAll(b *testing.B) {
	benchEach(b, func(b *testing.B, tr Trie, words []string) {
		for b.Loop() {
			for range tr.All() {
			}
		}
	})
}
