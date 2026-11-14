package cache

import "fmt"

func ExampleNewFIFO() {
	c := NewFIFO[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")    // does not save a
	c.Put("c", 3) // evicts a, the oldest
	fmt.Println(c)
	// Output: map[c:3 b:2]
}

func ExampleNewLIFO() {
	c := NewLIFO[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3) // evicts b, the newest
	fmt.Println(c)
	// Output: map[c:3 a:1]
}

func ExampleNewLRU() {
	c := NewLRU[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")    // a is now the most recently used
	c.Put("c", 3) // evicts b
	_, ok := c.Get("b")
	fmt.Println(ok)
	fmt.Println(c)
	// Output:
	// false
	// map[c:3 a:1]
}

func ExampleLRU_Remove() {
	c := NewLRU[string, int](2)
	c.Put("a", 1)
	fmt.Println(c.Remove("a"), c.Remove("a"), c.Len())
	// Output: true false 0
}

func ExampleNewMRU() {
	c := NewMRU[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")    // a is now the most recently used
	c.Put("c", 3) // evicts a
	fmt.Println(c)
	// Output: map[c:3 b:2]
}

func ExampleNewLFU() {
	c := NewLFU[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")
	c.Get("a")
	c.Get("b")
	c.Put("c", 3) // evicts b, used twice where a was used three times
	fmt.Println(c)
	// Output: map[a:1 c:3]
}

func ExampleNewMFU() {
	c := NewMFU[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")
	c.Get("a")
	c.Get("b")
	c.Put("c", 3) // evicts a, used three times where b was used twice
	fmt.Println(c)
	// Output: map[b:2 c:3]
}

func ExampleNewSLRU() {
	c := NewSLRU[string, int](4) // 1 probationary slot, 3 protected
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a") // a hit: a is protected
	c.Put("c", 3)
	c.Put("d", 4)
	c.Put("e", 5) // evicts b, the oldest on probation
	fmt.Println(c)
	// Output: map[a:1 e:5 d:4 c:3]
}

func ExampleNewSLRUSize() {
	c := NewSLRUSize[string, int](1, 1)
	fmt.Println(c.Cap())
	c.Put("a", 1)
	c.Get("a") // a is protected
	c.Put("b", 2)
	c.Get("b") // b is protected, which demotes a to probation
	fmt.Println(c)
	// Output:
	// 2
	// map[b:2 a:1]
}

func ExampleNewTwoQueue() {
	c := NewTwoQueue[string, int](4)
	for i, k := range []string{"a", "b", "c", "d", "e"} {
		c.Put(k, i) // e pushes a out of A1in, its key goes to A1out
	}
	_, ok := c.Get("a")
	fmt.Println(ok)
	c.Put("a", 10) // a came back while remembered: it enters Am, the hot list
	fmt.Println(c)
	// Output:
	// false
	// map[a:10 e:4 d:3 c:2]
}

func ExampleNewARC() {
	c := NewARC[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")     // a was seen twice: it moves to T2
	c.Put("c", 3)  // evicts b, its key goes to the ghost list B1
	c.Put("b", 20) // a B1 hit: T1 was too small, so p grows and b enters T2
	fmt.Println(c)
	// Output: map[b:20 c:3]
}

func ExampleNewSieve() {
	c := NewSieve[string, int](3)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)
	c.Get("a")    // marks a visited
	c.Put("d", 4) // the hand spares a and evicts b
	fmt.Println(c)
	// Output: map[d:4 c:3 a:1]
}
