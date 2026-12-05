package concurrent

import (
	"fmt"
	"strings"
	"sync"

	"github.com/maxclav/ds/cache"
)

func ExampleNewShardedMap() {
	m := NewShardedMap[string, int](16)
	m.Put("apple", 3)
	m.Put("banana", 5)
	m.Remove("banana")
	fmt.Println(m.Get("apple"))
	fmt.Println(m.Len(), m)
	// Output:
	// 3 true
	// 1 map[apple:3]
}

func ExampleShardedMap_Update() {
	counts := NewShardedMap[string, int](16)
	var wg sync.WaitGroup
	for _, line := range []string{"a b a", "b a", "c a"} {
		wg.Go(func() {
			for _, word := range strings.Fields(line) {
				// Get then Put could lose a count to another goroutine.
				counts.Update(word, func(old int, _ bool) (int, bool) { return old + 1, true })
			}
		})
	}
	wg.Wait()
	fmt.Println(counts.Get("a"))
	fmt.Println(counts.Get("b"))
	fmt.Println(counts.Get("c"))
	// Output:
	// 4 true
	// 2 true
	// 1 true
}

func ExampleNewBlockingQueue() {
	q := NewBlockingQueue[int](2)
	go func() {
		for i := range 5 {
			q.Put(i) // waits while the consumer is two values behind
		}
		q.Close() // no more values
	}()
	for {
		v, ok := q.Take() // waits while the queue is empty
		if !ok {
			break // closed and drained
		}
		fmt.Print(v, " ")
	}
	fmt.Println()
	// Output: 0 1 2 3 4
}

func ExampleBlockingQueue_TryPut() {
	q := NewBlockingQueue[int](1)
	fmt.Println(q.TryPut(1), q.TryPut(2)) // 2 does not fit
	q.Close()
	fmt.Println(q.Put(3)) // closed
	fmt.Println(q.Take()) // what was put before Close
	fmt.Println(q.Take()) // closed and drained
	// Output:
	// true false
	// false
	// 1 true
	// 0 false
}

func ExampleNewCache() {
	c := NewCache(cache.NewLRU[string, int](2))
	var wg sync.WaitGroup
	for i, key := range []string{"a", "b", "c"} {
		wg.Go(func() { c.Put(key, i) })
	}
	wg.Wait()
	fmt.Println(c.Len()) // one of the three was evicted
	// Output: 2
}
