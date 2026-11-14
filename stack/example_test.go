package stack

import (
	"cmp"
	"fmt"
)

func ExampleNewArrayStack() {
	s := NewArrayStack[int]()
	s.Push(1)
	s.Push(2)
	s.Push(3)
	fmt.Println(s, s.Len())
	// Output: [3 2 1] 3
}

func ExampleArrayStack_Pop() {
	var s ArrayStack[string] // the zero value is ready to use
	s.Push("a")
	s.Push("b")
	for s.Len() > 0 {
		v, _ := s.Pop()
		fmt.Println(v)
	}
	_, ok := s.Pop()
	fmt.Println(ok)
	// Output:
	// b
	// a
	// false
}

func ExampleArrayStack_All() {
	var s ArrayStack[int]
	for i := range 5 {
		s.Push(i)
	}
	for v := range s.All() {
		if v < 2 {
			break
		}
		fmt.Println(v)
	}
	// Output:
	// 4
	// 3
	// 2
}

func ExampleNewLinkedListStack() {
	s := NewLinkedListStack[string]()
	s.Push("x")
	s.Push("y")
	top, _ := s.Peek()
	fmt.Println(top, s)
	// Output: y [y x]
}

// The LeetCode 155 walkthrough: Min follows the pushes and the pops.
func ExampleNewMinStack() {
	s := NewMinStack[int]()
	s.Push(-2)
	s.Push(0)
	s.Push(-3)
	fmt.Println(s.Min())
	s.Pop()
	fmt.Println(s.Peek())
	fmt.Println(s.Min())
	// Output:
	// -3 true
	// 0 true
	// -2 true
}

func ExampleNewMinStackFunc() {
	// Order words by length: the shortest word is the minimum.
	s := NewMinStackFunc(func(a, b string) int { return cmp.Compare(len(a), len(b)) })
	s.Push("stack")
	s.Push("of")
	s.Push("words")
	fmt.Println(s.Min())
	// Output: of true
}

func ExampleMinStack_Min() {
	s := NewMinStack[int]()
	fmt.Println(s.Min())
	s.Push(5)
	s.Push(2)
	fmt.Println(s.Min())
	// Output:
	// 0 false
	// 2 true
}

func ExampleNewMaxStack() {
	s := NewMaxStack[int]()
	s.Push(5)
	s.Push(1)
	s.Push(7)
	fmt.Println(s.Max())
	s.Pop()
	fmt.Println(s.Max())
	// Output:
	// 7 true
	// 5 true
}

func ExampleNewMaxStackFunc() {
	// Order words by length: the longest word is the maximum.
	s := NewMaxStackFunc(func(a, b string) int { return cmp.Compare(len(a), len(b)) })
	s.Push("go")
	s.Push("generics")
	s.Push("iter")
	fmt.Println(s.Max())
	// Output: generics true
}

func ExampleMaxStack_Max() {
	s := NewMaxStack[float64]()
	fmt.Println(s.Max())
	s.Push(1.5)
	s.Push(-3)
	fmt.Println(s.Max())
	// Output:
	// 0 false
	// 1.5 true
}

// Next greater element (LeetCode 496) with a monotonic stack. Walking nums2
// from left to right, the stack holds the values still waiting for a greater
// one, in decreasing order from the bottom up. A new value pops every smaller
// value: it is their next greater element. Each value is pushed and popped at
// most once, so the walk runs in O(n).
func ExampleArrayStack_nextGreaterElement() {
	nums1 := []int{4, 1, 2}
	nums2 := []int{1, 3, 4, 2}

	next := make(map[int]int, len(nums2))
	var waiting ArrayStack[int]
	for _, v := range nums2 {
		for top, ok := waiting.Peek(); ok && top < v; top, ok = waiting.Peek() {
			waiting.Pop()
			next[top] = v
		}
		waiting.Push(v)
	}

	ans := make([]int, len(nums1))
	for i, v := range nums1 {
		if g, ok := next[v]; ok {
			ans[i] = g
		} else {
			ans[i] = -1 // still waiting at the end: no greater value
		}
	}
	fmt.Println(ans)
	// Output: [-1 3 -1]
}

// Next greater element in a circular array (LeetCode 503). The stack holds
// indexes rather than values, and the walk goes around the array twice so
// the values near the end can find a greater one near the start. Pushing
// only on the first pass keeps it O(n).
func ExampleArrayStack_nextGreaterElementCircular() {
	nums := []int{1, 2, 3, 4, 3}
	n := len(nums)

	ans := make([]int, n)
	for i := range ans {
		ans[i] = -1
	}
	var waiting ArrayStack[int] // indexes whose values decrease from the bottom up
	for i := range 2 * n {
		v := nums[i%n]
		for top, ok := waiting.Peek(); ok && nums[top] < v; top, ok = waiting.Peek() {
			waiting.Pop()
			ans[top] = v
		}
		if i < n {
			waiting.Push(i)
		}
	}
	fmt.Println(ans)
	// Output: [2 3 4 -1 4]
}

// Daily temperatures (LeetCode 739): for each day, how many days until a
// warmer one (0 if none). The stack holds the indexes of the days still
// waiting for a warmer one; a warmer day pops them and records the distance.
func ExampleArrayStack_dailyTemperatures() {
	temps := []int{73, 74, 75, 71, 69, 72, 76, 73}

	wait := make([]int, len(temps))
	var days ArrayStack[int]
	for i, t := range temps {
		for top, ok := days.Peek(); ok && temps[top] < t; top, ok = days.Peek() {
			days.Pop()
			wait[top] = i - top
		}
		days.Push(i)
	}
	fmt.Println(wait)
	// Output: [1 1 4 2 1 1 0 0]
}
