package filter

import (
	"fmt"
	"hash/maphash"
	"strings"
)

// caseInsensitive is a maphash.Hasher[string] whose equality ignores case.
type caseInsensitive struct{}

func (caseInsensitive) Hash(h *maphash.Hash, s string) { h.WriteString(strings.ToLower(s)) }
func (caseInsensitive) Equal(x, y string) bool         { return strings.ToLower(x) == strings.ToLower(y) } //nolint:staticcheck // EqualFold would match "ſ" and "S", which Hash keeps apart

func ExampleNewBloomFilter() {
	f := NewBloomFilter[string](1000, 0.01)
	f.Add("apple")
	f.Add("banana")
	fmt.Println(f.MayContain("apple"), f.MayContain("cherry"))
	fmt.Println(f)
	// Output:
	// true false
	// BloomFilter{bits: 9586, hashes: 7}
}

func ExampleNewBloomFilterFunc() {
	f := NewBloomFilterFunc(1000, 0.01, caseInsensitive{})
	f.Add("Gopher")
	fmt.Println(f.MayContain("GOPHER"))
	// Output: true
}

func ExampleNewCountingBloomFilter() {
	f := NewCountingBloomFilter[string](1000, 0.01)
	f.Add("apple")
	fmt.Println(f.MayContain("apple"))
	fmt.Println(f)
	// Output:
	// true
	// CountingBloomFilter{counters: 9586, hashes: 7}
}

func ExampleCountingBloomFilter_Remove() {
	f := NewCountingBloomFilter[string](1000, 0.01)
	f.Add("apple")
	f.Add("apple")
	f.Remove("apple")
	fmt.Println(f.MayContain("apple")) // added twice, removed once
	f.Remove("apple")
	fmt.Println(f.MayContain("apple"))
	// Output:
	// true
	// false
}

func ExampleNewCuckooFilter() {
	f := NewCuckooFilter[string](1000)
	f.Add("apple")
	f.Add("banana")
	fmt.Println(f.MayContain("apple"), f.MayContain("cherry"))
	fmt.Println(f)
	// Output:
	// true false
	// CuckooFilter{buckets: 512, fingerprints: 2}
}

func ExampleCuckooFilter_TryAdd() {
	f := NewCuckooFilter[int](1) // a single bucket of 4 slots
	var fit []bool
	for v := range 5 {
		fit = append(fit, f.TryAdd(v))
	}
	fmt.Println(fit)
	fmt.Println(f.Len())
	// Output:
	// [true true true true false]
	// 4
}

func ExampleCuckooFilter_Remove() {
	f := NewCuckooFilter[string](1000)
	f.Add("apple")
	fmt.Println(f.Remove("apple"), f.Remove("apple"))
	fmt.Println(f.MayContain("apple"), f.Len())
	// Output:
	// true false
	// false 0
}
