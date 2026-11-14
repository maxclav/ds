package maps

import (
	"cmp"
	"fmt"
	"hash/maphash"
	"strings"
)

func ExampleNewHashMap() {
	m := NewHashMap[string, int]()
	m.Put("apple", 3)
	m.Put("banana", 5)
	m.Put("apple", 4) // replaces the value
	fmt.Println(m.Len())
	fmt.Println(m.Get("apple"))
	fmt.Println(m.Get("cherry"))
	fmt.Println(m.Remove("banana"), m.Len())
	// Output:
	// 2
	// 4 true
	// 0 false
	// true 1
}

// caseInsensitive is a maphash.Hasher for strings that ignores letter case.
type caseInsensitive struct{}

func (caseInsensitive) Hash(h *maphash.Hash, s string) { h.WriteString(strings.ToLower(s)) }
func (caseInsensitive) Equal(x, y string) bool         { return strings.ToLower(x) == strings.ToLower(y) } //nolint:staticcheck // EqualFold would match "ſ" and "S", which Hash keeps apart

func ExampleNewHashMapFunc() {
	// Header names are case-insensitive.
	headers := NewHashMapFunc[string, string](caseInsensitive{})
	headers.Put("Content-Type", "text/plain")
	headers.Put("content-type", "text/html") // the same key
	fmt.Println(headers.Len(), headers)
	fmt.Println(headers.Get("CONTENT-TYPE"))
	// Output:
	// 1 map[Content-Type:text/html]
	// text/html true
}

func ExampleNewLinkedHashMap() {
	m := NewLinkedHashMap[string, int]()
	m.Put("c", 3)
	m.Put("a", 1)
	m.Put("b", 2)
	m.Put("c", 30) // keeps its place
	fmt.Println(m)
	m.Remove("a")
	m.Put("a", 10) // back in, at the end
	fmt.Println(m)
	// Output:
	// map[c:30 a:1 b:2]
	// map[c:30 b:2 a:10]
}

func ExampleLinkedHashMap_Backward() {
	m := NewLinkedHashMap[string, int]()
	for i, k := range []string{"first", "second", "third"} {
		m.Put(k, i)
	}
	for k, v := range m.Backward() {
		fmt.Println(k, v)
	}
	// Output:
	// third 2
	// second 1
	// first 0
}

func ExampleNewTreeMap() {
	m := NewTreeMap[int, string]()
	m.Put(30, "c")
	m.Put(10, "a")
	m.Put(20, "b")
	fmt.Println(m)
	fmt.Println(m.Min())
	fmt.Println(m.Max())
	// Output:
	// map[10:a 20:b 30:c]
	// 10 a true
	// 30 c true
}

func ExampleNewTreeMapFunc() {
	// Longest words first, ties in alphabetical order.
	m := NewTreeMapFunc[string, int](func(a, b string) int {
		return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b))
	})
	for _, w := range []string{"go", "rust", "c", "zig", "java"} {
		m.Put(w, len(w))
	}
	fmt.Println(m)
	// Output: map[java:4 rust:4 zig:3 go:2 c:1]
}

func ExampleTreeMap_Floor() {
	// Tax brackets: the rate applies from its threshold up.
	rates := NewTreeMap[int, float64]()
	rates.Put(0, 0.10)
	rates.Put(10_000, 0.20)
	rates.Put(50_000, 0.30)
	for _, income := range []int{5_000, 10_000, 75_000} {
		_, rate, _ := rates.Floor(income)
		fmt.Println(income, rate)
	}
	// Output:
	// 5000 0.1
	// 10000 0.2
	// 75000 0.3
}

func ExampleTreeMap_Ceiling() {
	m := NewTreeMap[int, string]()
	m.Put(10, "ten")
	m.Put(20, "twenty")
	fmt.Println(m.Ceiling(15))
	fmt.Println(m.Ceiling(25))
	// Output:
	// 20 twenty true
	// 0  false
}

func ExampleTreeMap_Rank() {
	m := NewTreeMap[string, int]()
	for i, k := range []string{"d", "b", "a", "c"} {
		m.Put(k, i)
	}
	fmt.Println(m.Rank("c"))   // a and b come before c
	fmt.Println(m.Select(0))   // the smallest key
	fmt.Println(m.Rank("zzz")) // every key is smaller
	// Output:
	// 2
	// a 2 true
	// 4
}

func ExampleTreeMap_Backward() {
	m := NewTreeMap[int, string]()
	for _, k := range []int{2, 3, 1} {
		m.Put(k, fmt.Sprint("v", k))
	}
	for k, v := range m.Backward() {
		fmt.Println(k, v)
	}
	// Output:
	// 3 v3
	// 2 v2
	// 1 v1
}

func ExampleNewHAMT() {
	m := NewHAMT[string, int]()
	m.Put("one", 1)
	m.Put("two", 2)
	fmt.Println(m.Len())
	fmt.Println(m.Get("two"))
	fmt.Println(m.Contains("three"))
	// Output:
	// 2
	// 2 true
	// false
}

func ExampleHAMT_Clone() {
	config := NewHAMT[string, string]()
	config.Put("mode", "fast")
	snapshot := config.Clone() // O(1): shares every node
	config.Put("mode", "safe")
	config.Put("retries", "3")
	fmt.Println(snapshot)
	fmt.Println(config.Get("mode"))
	// Output:
	// map[mode:fast]
	// safe true
}
