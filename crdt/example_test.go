package crdt

import (
	"fmt"
	"slices"
)

func ExampleNewGCounter() {
	// Likes counted in two regions, synced by exchanging states.
	eu, us := NewGCounter("eu"), NewGCounter("us")
	eu.Inc(3)
	us.Inc(5)
	eu.Merge(us)
	eu.Merge(us) // a redelivered state changes nothing
	us.Merge(eu)
	fmt.Println(eu.Value(), us.Value())
	fmt.Println(eu)
	// Output:
	// 8 8
	// GCounter{id: eu, counts: map[eu:3 us:5]}
}

func ExampleNewPNCounter() {
	a, b := NewPNCounter("A"), NewPNCounter("B")
	a.Inc(2)
	b.Dec(3)
	a.Merge(b)
	fmt.Println(a.Value())
	// Output: -1
}

func ExampleNewLWWRegister() {
	a, b := NewLWWRegister[string]("A"), NewLWWRegister[string]("B")
	a.Set("Ada", 10)
	b.Set("Grace", 10) // the same timestamp: the larger replica id wins
	a.Merge(b)
	b.Merge(a)
	va, _ := a.Get()
	vb, _ := b.Get()
	fmt.Println(va, vb)
	fmt.Println(a.Set("Alan", 9)) // older than the current write: dropped
	fmt.Println(a)
	// Output:
	// Grace Grace
	// false
	// LWWRegister{id: A, value: Grace, timestamp: 10, writer: B}
}

func ExampleLWWRegister_Timestamp() {
	a, b := NewLWWRegister[string]("A"), NewLWWRegister[string]("B")
	b.Set("draft", 41)
	a.Merge(b)
	a.Set("final", a.Timestamp()+1) // a Lamport clock: beats all A has seen
	b.Merge(a)
	v, _ := b.Get()
	fmt.Println(v)
	// Output: final
}

func ExampleNewORSet() {
	// A shopping cart on two devices.
	phone, laptop := NewORSet[string]("phone"), NewORSet[string]("laptop")
	phone.Add("milk")
	laptop.Merge(phone)

	// Offline: the phone removes milk while the laptop adds it again and
	// adds eggs.
	phone.Remove("milk")
	laptop.Add("milk")
	laptop.Add("eggs")

	phone.Merge(laptop)
	laptop.Merge(phone)
	fmt.Println(slices.Sorted(phone.All()), slices.Sorted(laptop.All()))
	// Output: [eggs milk] [eggs milk]
}
