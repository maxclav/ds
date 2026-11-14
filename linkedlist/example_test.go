package linkedlist

import "fmt"

func ExampleNewSinglyLinkedList() {
	l := NewSinglyLinkedList[int]()
	l.PushBack(2)
	l.PushBack(3)
	l.PushFront(1)
	fmt.Println(l, l.Len())

	front, ok := l.PopFront()
	fmt.Println(front, ok, l)
	// Output:
	// [1 2 3] 3
	// 1 true [2 3]
}

func ExampleSinglyLinkedList_Reverse() {
	var l SinglyLinkedList[string] // the zero value is ready to use
	for _, s := range []string{"a", "b", "c", "d"} {
		l.PushBack(s)
	}
	l.Reverse()
	fmt.Println(l.String())
	// Output: [d c b a]
}

func ExampleNewDoublyLinkedList() {
	l := NewDoublyLinkedList[int]()
	for i := range 4 {
		l.PushBack(i)
	}
	front, _ := l.Front()
	back, _ := l.Back()
	fmt.Println(l, front, back)
	// Output: [0 1 2 3] 0 3
}

func ExampleDoublyLinkedList_PopBack() {
	var l DoublyLinkedList[string]
	l.PushBack("a")
	l.PushBack("b")
	for {
		v, ok := l.PopBack()
		if !ok {
			break
		}
		fmt.Println(v)
	}
	fmt.Println(l.Len())
	// Output:
	// b
	// a
	// 0
}

func ExampleDoublyLinkedList_Backward() {
	var l DoublyLinkedList[int]
	for i := range 5 {
		l.PushBack(i + 1)
	}
	for v := range l.Backward() {
		fmt.Print(v, " ")
	}
	fmt.Println()
	// Output: 5 4 3 2 1
}

func ExampleNewCircularLinkedList() {
	l := NewCircularLinkedList[int]()
	l.PushBack(2)
	l.PushFront(1)
	l.PushBack(3)
	fmt.Println(l)
	// Output: [1 2 3]
}

func ExampleCircularLinkedList_Rotate() {
	var l CircularLinkedList[int]
	for i := range 5 {
		l.PushBack(i + 1)
	}
	l.Rotate(2)
	fmt.Println(l.String())
	l.Rotate(7) // 7 steps on a ring of 5 is 2 steps
	fmt.Println(l.String())
	// Output:
	// [3 4 5 1 2]
	// [5 1 2 3 4]
}
