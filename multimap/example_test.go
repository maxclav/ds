package multimap

import (
	"cmp"
	"fmt"
	"hash/maphash"
	"slices"
	"strings"
)

func ExampleNewHashMultimap() {
	tags := NewHashMultimap[string, string]()
	tags.Put("post-1", "go")
	tags.Put("post-1", "generics")
	tags.Put("post-2", "go")
	tags.Put("post-1", "go") // duplicates are kept
	fmt.Println(tags.Len())
	fmt.Println(slices.Collect(tags.Get("post-1")))
	fmt.Println(slices.Collect(tags.Get("post-3")))
	fmt.Println(slices.Sorted(tags.Keys()))
	// Output:
	// 4
	// [go generics go]
	// []
	// [post-1 post-2]
}

// headerHasher is a maphash.Hasher for header names, which ignore case.
type headerHasher struct{}

func (headerHasher) Hash(h *maphash.Hash, s string) { h.WriteString(strings.ToLower(s)) }
func (headerHasher) Equal(x, y string) bool         { return strings.EqualFold(x, y) }

func ExampleNewHashMultimapFunc() {
	// HTTP header names ignore case, and a header can repeat.
	headers := NewHashMultimapFunc(headerHasher{}, func(a, b string) bool { return a == b })
	headers.Put("Accept", "text/html")
	headers.Put("accept", "application/json") // the same key
	fmt.Println(headers.Len(), headers)
	fmt.Println(slices.Collect(headers.Get("ACCEPT")))
	// Output:
	// 2 map[Accept:text/html Accept:application/json]
	// [text/html application/json]
}

func ExampleHashMultimap_Remove() {
	m := NewHashMultimap[string, int]()
	m.Put("a", 1)
	m.Put("a", 2)
	m.Put("a", 1)
	fmt.Println(m.Remove("a", 1), m) // only the first 1 goes
	fmt.Println(m.Remove("a", 3), m)
	m.Remove("a", 2)
	m.Remove("a", 1)
	fmt.Println(m.Len(), slices.Collect(m.Keys())) // the last value took the key
	// Output:
	// true map[a:2 a:1]
	// false map[a:2 a:1]
	// 0 []
}

func ExampleNewTreeMultimap() {
	scores := NewTreeMultimap[string, int]()
	scores.Put("bob", 7)
	scores.Put("alice", 9)
	scores.Put("bob", 5)
	scores.Put("carol", 8)
	fmt.Println(scores)
	scores.RemoveAll("bob")
	fmt.Println(scores, scores.Len())
	// Output:
	// map[alice:9 bob:7 bob:5 carol:8]
	// map[alice:9 carol:8] 2
}

func ExampleNewTreeMultimapFunc() {
	// Words grouped by length, longest first.
	byLength := NewTreeMultimapFunc(func(a, b int) int { return cmp.Compare(b, a) }, strings.EqualFold)
	for _, w := range strings.Fields("the quick brown fox jumps over the lazy dog") {
		byLength.Put(len(w), w)
	}
	for n := range byLength.Keys() {
		fmt.Println(n, slices.Collect(byLength.Get(n)))
	}
	// Output:
	// 5 [quick brown jumps]
	// 4 [over lazy]
	// 3 [the fox the dog]
}

func ExampleTreeMultimap_All() {
	m := NewTreeMultimap[int, string]()
	m.Put(2, "b")
	m.Put(1, "a")
	m.Put(2, "c")
	for k, v := range m.All() {
		fmt.Println(k, v)
	}
	// Output:
	// 1 a
	// 2 b
	// 2 c
}
