package hashring

import "fmt"

func ExampleRing() {
	r := NewRing(100, "cache-1", "cache-2", "cache-3")
	node, _ := r.Get("user:4")
	fmt.Println(node)
	fmt.Println(r.GetN("user:4", 2)) // the owner, then a replica
	fmt.Println(r)
	// Output:
	// cache-3
	// [cache-3 cache-2]
	// [cache-1 cache-2 cache-3]
}

func ExampleRing_Remove() {
	r := NewRing(100, "cache-1", "cache-2", "cache-3")
	keys := []string{"user:1", "user:2", "user:3", "user:4", "user:5", "user:6"}
	owners := func() []string {
		var nodes []string
		for _, key := range keys {
			node, _ := r.Get(key)
			nodes = append(nodes, node)
		}
		return nodes
	}
	fmt.Println(owners())
	r.Remove("cache-3") // only the keys of cache-3 move
	fmt.Println(owners())
	// Output:
	// [cache-1 cache-1 cache-1 cache-3 cache-3 cache-1]
	// [cache-1 cache-1 cache-1 cache-2 cache-1 cache-1]
}

func ExampleRendezvous() {
	r := NewRendezvous("cache-1", "cache-2", "cache-3")
	node, _ := r.Get("user:5")
	fmt.Println(node)
	fmt.Println(r.GetN("user:5", 2)) // the owner, then a replica
	// Output:
	// cache-1
	// [cache-1 cache-3]
}

func ExampleJump() {
	fmt.Println(Jump(42, 57))
	// Output: 43
}

func ExampleJumpString() {
	// A key stays in its bucket as buckets are added, until one takes it.
	fmt.Println(JumpString("user:42", 35), JumpString("user:42", 100), JumpString("user:42", 101))
	// Output: 34 34 34
}
