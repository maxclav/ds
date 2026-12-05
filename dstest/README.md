# dstest (Contract Tests)

Check a data structure against the same contract the library's own tests run.
Write a structure from memory, run its contract, and read what broke.

- `TestStack`: a last in, first out stack of ints. Scripted cases, then 2,000
  seeded random operations compared with a slice model. `Clear`, `All` and
  `String` are checked when present.

```go
import (
	"testing"

	"github.com/maxclav/ds/dstest"
)

func TestMyStack(t *testing.T) {
	if err := dstest.TestStack(func() dstest.Stack { return NewMyStack() }); err != nil {
		t.Fatal(err)
	}
}
```

A failure names the case, the step, the call, the result, the expected result
and the latest operations:

```text
LIFO order, step 4: Pop() = (1, true), want (3, true) (last operations: Push(1), Push(2), Push(3), Pop())
```

[More examples](example_test.go). The standard library does the same for file
systems with [`testing/fstest`](https://pkg.go.dev/testing/fstest).
