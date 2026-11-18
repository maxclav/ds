# Stack

Last in, first out: the most recently pushed value is the first one popped.

- `ArrayStack`: a growing stack stored in a slice.
- `LinkedListStack`: a stack stored in linked nodes.
- `MinStack`: also reads the smallest value in constant time.
- `MaxStack`: also reads the largest value in constant time.

```go
import (
	"fmt"

	"github.com/maxclav/ds/stack"
)

s := stack.NewArrayStack[string]()
s.Push("first")
s.Push("second")
fmt.Println(s.Pop())  // second true
fmt.Println(s.Peek()) // first true
```

`Pop` and `Peek` return `ok == false` when empty. `All()` visits values from the
top down without removing them. [More examples](example_test.go).

## Compared with the standard library

`ArrayStack` and a plain slice (`append` to push, `s = s[:len(s)-1]` to pop)
run at the same speed within noise, with the same allocations, both for
pushing 1,024 values and for a push then pop on a stack of 1,024 values. The
slice is the idiomatic Go stack and `ArrayStack` wraps one: use it for the
`Stack` interface shared with `MinStack` and `MaxStack`, the `ok` result instead
of a panic on an empty `Pop`, or the `All` iterator.

Measured on an Apple M4 (darwin/arm64) with Go 1.27.3: medians of 10
interleaved runs. Reproduce with:

```sh
go test -run '^$' -bench VsStdlib -benchmem -count 6 ./stack > vs.txt
go run golang.org/x/perf/cmd/benchstat@latest -col /impl vs.txt
```
