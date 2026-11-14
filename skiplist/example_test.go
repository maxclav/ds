package skiplist

import (
	"cmp"
	"fmt"
)

func ExampleNewSkipList() {
	l := NewSkipList[string, int]()
	l.Put("carol", 3)
	l.Put("alice", 1)
	l.Put("bob", 2)
	l.Put("alice", 10) // replaces the value
	fmt.Println(l)
	fmt.Println(l.Get("bob"))
	fmt.Println(l.Get("dave"))
	fmt.Println(l.Remove("carol"), l.Len())
	// Output:
	// map[alice:10 bob:2 carol:3]
	// 2 true
	// 0 false
	// true 2
}

func ExampleNewSkipListFunc() {
	// Keys from the largest to the smallest.
	l := NewSkipListFunc[int, string](func(a, b int) int { return cmp.Compare(b, a) })
	for _, k := range []int{2, 9, 4} {
		l.Put(k, fmt.Sprint("v", k))
	}
	fmt.Println(l)
	fmt.Println(l.Min())
	// Output:
	// map[9:v9 4:v4 2:v2]
	// 9 v9 true
}

func ExampleSkipList_Rank() {
	// A leaderboard, like a Redis sorted set: Rank gives the position of a
	// score, Select the score at a position.
	scores := NewSkipList[int, string]()
	scores.Put(1200, "ann")
	scores.Put(950, "bo")
	scores.Put(1710, "cy")
	scores.Put(1305, "di")
	fmt.Println(scores.Rank(1305))
	fmt.Println(scores.Rank(1000)) // scores below 1000
	fmt.Println(scores.Select(0))
	fmt.Println(scores.Select(scores.Len() - 1))
	// Output:
	// 2
	// 1
	// 950 bo true
	// 1710 cy true
}

func ExampleSkipList_Floor() {
	// Shipping rates by minimum weight in grams.
	rates := NewSkipList[int, string]()
	rates.Put(0, "letter")
	rates.Put(500, "small parcel")
	rates.Put(2000, "parcel")
	_, rate, _ := rates.Floor(1200)
	fmt.Println(rate)
	next, _, _ := rates.Ceiling(1200)
	fmt.Println(next)
	_, _, ok := rates.Floor(-1)
	fmt.Println(ok)
	// Output:
	// small parcel
	// 2000
	// false
}

func ExampleSkipList_Backward() {
	l := NewSkipList[int, string]()
	for i, s := range []string{"a", "b", "c", "d"} {
		l.Put(i, s)
	}
	for k, v := range l.Backward() {
		if k < 1 {
			break
		}
		fmt.Print(k, v, " ")
	}
	fmt.Println()
	// Output:
	// 3d 2c 1b
}
