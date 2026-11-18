package sketch

import (
	"fmt"
	"hash/fnv"
	"strings"
)

// fnv1a is a deterministic hash, so sketches built with it give the same
// estimates in every process and can be merged across processes.
func fnv1a(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s)) // a hash.Hash never returns an error
	return h.Sum64()
}

func ExampleNewHyperLogLog() {
	// Sketches from NewHyperLogLog share a seed, so they merge.
	monday := NewHyperLogLog[string](14)
	tuesday := NewHyperLogLog[string](14)
	monday.Add("alice")
	tuesday.Add("bob")
	fmt.Println(monday.Merge(tuesday))
	fmt.Println(monday)
	// Output:
	// <nil>
	// HyperLogLog{precision: 14, registers: 16384}
}

func ExampleNewHyperLogLogFunc() {
	visitors := NewHyperLogLogFunc(14, fnv1a)
	for i := range 100_000 {
		visitors.Add(fmt.Sprintf("user-%d", i%20_000)) // each user 5 times
	}
	fmt.Println(visitors.Count()) // 20000 distinct, with a standard error of 0.81%
	// Output: 20314
}

func ExampleNewCountMinSketch() {
	views := NewCountMinSketch[string](0.001, 0.01) // within 0.1% of the total, 99% of the time
	views.Add("/home", 3)
	views.Add("/about", 1)
	fmt.Println(views.Total())
	fmt.Println(views)
	// Output:
	// 4
	// CountMinSketch{width: 2719, depth: 5}
}

func ExampleNewCountMinSketchFunc() {
	views := NewCountMinSketchFunc(0.001, 0.01, fnv1a)
	views.Add("/home", 3)
	views.Add("/about", 1)
	views.Add("/home", 2)
	fmt.Println(views.Estimate("/home"), views.Estimate("/about"), views.Estimate("/blog"))
	// Output: 5 1 0
}

func ExampleNewSpaceSaving() {
	words := NewSpaceSaving[string](3)
	for _, w := range strings.Fields("a a b a c b a d a b e") {
		words.Add(w, 1)
	}
	for w := range words.Top() {
		count, maxErr := words.Estimate(w)
		fmt.Printf("%s: %d to %d\n", w, count-maxErr, count)
	}
	// Output:
	// a: 5 to 5
	// b: 3 to 3
	// e: 1 to 3
}

func ExampleNewDDSketch() {
	latencies := NewDDSketch(0.01) // within 1%
	for ms := 1; ms <= 1000; ms++ {
		latencies.Add(float64(ms))
	}
	for _, q := range []float64{0.5, 0.99} {
		v, _ := latencies.Quantile(q)
		fmt.Printf("p%v: %.1f ms\n", 100*q, v) // within 1% of the exact 500 and 990
	}
	// Output:
	// p50: 497.8 ms
	// p99: 982.6 ms
}
