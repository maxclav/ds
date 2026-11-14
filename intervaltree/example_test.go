package intervaltree

import (
	"fmt"
	"time"
)

// meetings returns a day's meetings, in hours.
func meetings() *IntervalTree[int, string] {
	tr := NewIntervalTree[int, string]()
	tr.Insert(9, 10, "standup")
	tr.Insert(14, 16, "review")
	tr.Insert(12, 13, "lunch")
	tr.Insert(15, 17, "1:1")
	return tr
}

func ExampleNewIntervalTree() {
	tr := NewIntervalTree[int, string]()
	tr.Insert(9, 10, "standup")
	tr.Insert(14, 16, "review")
	tr.Insert(12, 13, "lunch")
	fmt.Println(tr.Len())
	fmt.Println(tr)
	// Output:
	// 3
	// [{9 10 standup} {12 13 lunch} {14 16 review}]
}

func ExampleNewIntervalTreeFunc() {
	day := func(d int) time.Time { return time.Date(2026, time.November, d, 0, 0, 0, 0, time.UTC) }
	tr := NewIntervalTreeFunc[time.Time, string](time.Time.Compare)
	tr.Insert(day(2), day(6), "conference")
	tr.Insert(day(5), day(9), "vacation")
	tr.Insert(day(20), day(21), "release")
	for iv := range tr.Stab(day(5)) {
		fmt.Println(iv.Value)
	}
	// Output:
	// conference
	// vacation
}

func ExampleIntervalTree_Insert() {
	tr := meetings()
	tr.Insert(12, 13, "team lunch") // same interval: the value is replaced
	v, _ := tr.Get(12, 13)
	fmt.Println(tr.Len(), v)
	// Output: 4 team lunch
}

func ExampleIntervalTree_Get() {
	tr := meetings()
	v, ok := tr.Get(14, 16)
	fmt.Printf("%q %v\n", v, ok)
	v, ok = tr.Get(14, 15) // no meeting with exactly these hours
	fmt.Printf("%q %v\n", v, ok)
	// Output:
	// "review" true
	// "" false
}

func ExampleIntervalTree_Delete() {
	tr := meetings()
	fmt.Println(tr.Delete(9, 10))
	fmt.Println(tr.Delete(9, 10))
	fmt.Println(tr)
	// Output:
	// true
	// false
	// [{12 13 lunch} {14 16 review} {15 17 1:1}]
}

func ExampleIntervalTree_Overlapping() {
	tr := meetings()
	// [12, 13) ends where the query starts and [15, 17) starts where it
	// ends: half-open intervals that only touch do not overlap.
	for iv := range tr.Overlapping(13, 15) {
		fmt.Printf("[%d, %d) %s\n", iv.Start, iv.End, iv.Value)
	}
	// Output: [14, 16) review
}

func ExampleIntervalTree_Stab() {
	tr := meetings()
	for iv := range tr.Stab(15) {
		fmt.Println(iv.Value)
	}
	// Output:
	// review
	// 1:1
}

func ExampleIntervalTree_All() {
	tr := meetings()
	for iv := range tr.All() {
		fmt.Printf("%2d-%2d %s\n", iv.Start, iv.End, iv.Value)
	}
	// Output:
	//  9-10 standup
	// 12-13 lunch
	// 14-16 review
	// 15-17 1:1
}
