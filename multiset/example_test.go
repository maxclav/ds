package multiset

import (
	"fmt"
	"hash/maphash"
	"slices"
	"strings"
)

func ExampleNewHashMultiset() {
	words := NewHashMultiset(strings.Fields("the cat and the dog and the bird")...)
	fmt.Println(words.Len(), words.Count("the"), words.Count("and"), words.Count("fish"))
	fmt.Println(words.Remove("the"), words.Count("the"), words.Len())
	fmt.Println(words.Remove("fish"))
	// Output:
	// 8 3 2 0
	// true 2 7
	// false
}

// caseInsensitive is a maphash.Hasher for strings that ignores letter case.
type caseInsensitive struct{}

func (caseInsensitive) Hash(h *maphash.Hash, s string) { h.WriteString(strings.ToLower(s)) }
func (caseInsensitive) Equal(x, y string) bool         { return strings.ToLower(x) == strings.ToLower(y) } //nolint:staticcheck // EqualFold would match "ſ" and "S", which Hash keeps apart

func ExampleNewHashMultisetFunc() {
	tags := NewHashMultisetFunc[string](caseInsensitive{}, "Go", "go", "GO")
	fmt.Println(tags.Count("gO"), tags) // stored as the first copy
	// Output:
	// 3 [Go Go Go]
}

func ExampleHashMultiset_Distinct() {
	letters := NewHashMultiset([]rune("mississippi")...)
	var counts []string
	for r, c := range letters.Distinct() {
		counts = append(counts, fmt.Sprintf("%c=%d", r, c))
	}
	slices.Sort(counts) // Distinct has no fixed order
	fmt.Println(counts)
	// Output:
	// [i=4 m=1 p=2 s=4]
}

func ExampleNewTreeMultiset() {
	m := NewTreeMultiset(5, 1, 3, 1, 5, 5)
	fmt.Println(m)
	m.Remove(5)
	fmt.Println(m, m.Len())
	// Output:
	// [1 1 3 5 5 5]
	// [1 1 3 5 5] 5
}

func ExampleNewTreeMultisetFunc() {
	// Longest words first; words of equal length are copies of one value.
	byLength := func(a, b string) int { return len(b) - len(a) }
	m := NewTreeMultisetFunc(byLength, "go", "rust", "c", "zig")
	fmt.Println(m, m.Count("is"))
	// Output:
	// [rust zig go c] 1
}

func ExampleTreeMultiset_Backward() {
	m := NewTreeMultiset(2, 3, 1, 3)
	fmt.Println(slices.Collect(m.Backward()))
	// Output:
	// [3 3 2 1]
}

func ExampleTreeMultiset_Distinct() {
	m := NewTreeMultiset("b", "a", "b", "c", "b")
	for v, c := range m.Distinct() {
		fmt.Println(v, c)
	}
	// Output:
	// a 1
	// b 3
	// c 1
}

func ExampleTreeMultiset_Floor() {
	prices := NewTreeMultiset(10, 25, 25, 40)
	fmt.Println(prices.Floor(30))
	fmt.Println(prices.Ceiling(30))
	fmt.Println(prices.Floor(5))
	fmt.Println(prices.Min())
	fmt.Println(prices.Max())
	// Output:
	// 25 true
	// 40 true
	// 0 false
	// 10 true
	// 40 true
}

// medianSlidingWindow solves LeetCode 480, Sliding Window Median: the
// median of each window of k consecutive numbers. Two TreeMultisets hold
// the window: lo has the smaller half (one more than hi when k is odd) and
// hi the larger, so the median is lo's maximum, or its mean with hi's
// minimum. Each step adds one number, removes one and moves at most one
// between the halves, all in O(log k).
func medianSlidingWindow(nums []int, k int) []float64 {
	lo, hi := NewTreeMultiset[int](), NewTreeMultiset[int]()
	balance := func() {
		if lo.Len() > hi.Len()+1 {
			v, _ := lo.Max()
			lo.Remove(v)
			hi.Add(v)
		} else if lo.Len() < hi.Len() {
			v, _ := hi.Min()
			hi.Remove(v)
			lo.Add(v)
		}
	}
	var medians []float64
	for i, x := range nums {
		if top, ok := lo.Max(); !ok || x <= top {
			lo.Add(x)
		} else {
			hi.Add(x)
		}
		balance()
		if i >= k {
			// Every value in lo is <= every value in hi, so the number
			// leaving the window is in lo when it is <= lo's maximum.
			out := nums[i-k]
			if top, _ := lo.Max(); out <= top {
				lo.Remove(out)
			} else {
				hi.Remove(out)
			}
			balance()
		}
		if i >= k-1 {
			mid, _ := lo.Max()
			if k%2 == 1 {
				medians = append(medians, float64(mid))
			} else {
				upper, _ := hi.Min()
				medians = append(medians, (float64(mid)+float64(upper))/2)
			}
		}
	}
	return medians
}

func Example_slidingWindowMedian() {
	fmt.Println(medianSlidingWindow([]int{1, 3, -1, -3, 5, 3, 6, 7}, 3))
	fmt.Println(medianSlidingWindow([]int{1, 2, 3, 4, 2, 3, 1, 4, 2}, 3))
	fmt.Println(medianSlidingWindow([]int{1, 4, 2, 3}, 4))
	// Output:
	// [1 -1 -1 3 5 6]
	// [2 3 3 3 2 3 2]
	// [2.5]
}
