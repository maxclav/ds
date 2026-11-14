package set

import (
	"cmp"
	"fmt"
	"hash/maphash"
	"slices"
	"strings"
)

func ExampleNewHashSet() {
	s := NewHashSet(3, 1, 2, 3)
	fmt.Println(s.Len(), s.Contains(2), s.Contains(5))
	fmt.Println(s.Add(5), s.Add(5))
	fmt.Println(s.Remove(1), s.Remove(1))
	fmt.Println(slices.Sorted(s.All())) // All has no order of its own
	// Output:
	// 3 true false
	// true false
	// true false
	// [2 3 5]
}

// caseInsensitive is a maphash.Hasher for strings that ignores letter case.
type caseInsensitive struct{}

func (caseInsensitive) Hash(h *maphash.Hash, s string) { h.WriteString(strings.ToLower(s)) }
func (caseInsensitive) Equal(x, y string) bool         { return strings.ToLower(x) == strings.ToLower(y) } //nolint:staticcheck // EqualFold would match "ſ" and "S", which Hash keeps apart

func ExampleNewHashSetFunc() {
	// Tags are case-insensitive: the first spelling is kept.
	tags := NewHashSetFunc[string](caseInsensitive{}, "Go", "go", "GO", "Go")
	fmt.Println(tags.Len(), tags.Contains("gO"), tags)
	// Output:
	// 1 true [Go]
}

func ExampleNewLinkedHashSet() {
	s := NewLinkedHashSet("c", "a", "b")
	s.Add("c") // already present: keeps its place
	fmt.Println(s)
	s.Remove("a")
	s.Add("a") // back in, at the end
	fmt.Println(s)
	// Output:
	// [c a b]
	// [c b a]
}

func ExampleLinkedHashSet_Backward() {
	s := NewLinkedHashSet(1, 2, 3)
	fmt.Println(slices.Collect(s.Backward()))
	// Output:
	// [3 2 1]
}

func ExampleNewTreeSet() {
	s := NewTreeSet(5, 1, 4, 1, 3)
	fmt.Println(s)
	fmt.Println(s.Min())
	fmt.Println(s.Max())
	// Output:
	// [1 3 4 5]
	// 1 true
	// 5 true
}

func ExampleNewTreeSetFunc() {
	// Order words by length, then alphabetically.
	byLength := func(a, b string) int {
		return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b))
	}
	s := NewTreeSetFunc(byLength, "banana", "fig", "apple", "kiwi", "date")
	fmt.Println(s)
	// Output:
	// [fig date kiwi apple banana]
}

func ExampleTreeSet_Floor() {
	s := NewTreeSet(10, 20, 30, 40)
	fmt.Println(s.Floor(25))
	fmt.Println(s.Ceiling(25))
	fmt.Println(s.Floor(5))
	fmt.Println(s.Rank(25), s.Rank(30))
	fmt.Println(s.Select(2))
	// Output:
	// 20 true
	// 30 true
	// 0 false
	// 2 2
	// 30 true
}

func ExampleBitset() {
	var b Bitset // the zero value is an empty set
	b.Add(7)
	b.Add(0)
	fmt.Println(b.String(), b.Len())
	// Output:
	// [0 7] 2
}

func ExampleNewBitset() {
	b := NewBitset(64, 3, 1, 3)
	fmt.Println(b, b.Len())
	fmt.Println(b.Contains(64), b.Contains(-1), b.Remove(-1))
	// Output:
	// [1 3 64] 3
	// true false false
}

func ExampleBitset_UnionWith() {
	a := NewBitset(1, 2, 3)
	a.UnionWith(NewBitset(3, 4, 100))
	fmt.Println(a)
	// Output:
	// [1 2 3 4 100]
}

func ExampleBitset_IntersectWith() {
	a := NewBitset(1, 2, 3, 100)
	a.IntersectWith(NewBitset(2, 3, 4))
	fmt.Println(a)
	// Output:
	// [2 3]
}

func ExampleBitset_DifferenceWith() {
	a := NewBitset(1, 2, 3, 100)
	a.DifferenceWith(NewBitset(2, 100))
	fmt.Println(a)
	// Output:
	// [1 3]
}

func ExampleUnion() {
	// The package functions combine sets of different kinds.
	a, b := NewTreeSet(1, 2, 3), NewBitset(2, 3, 4)
	fmt.Println(slices.Collect(Union[int](a, b)))
	fmt.Println(slices.Collect(Intersection[int](a, b)))
	fmt.Println(slices.Collect(Difference[int](a, b)))
	fmt.Println(slices.Collect(SymmetricDifference[int](a, b)))
	fmt.Println(IsSubset[int](NewBitset(2, 3), a), Equal[int](a, b))
	// Output:
	// [1 2 3 4]
	// [2 3]
	// [1]
	// [1 4]
	// true false
}
