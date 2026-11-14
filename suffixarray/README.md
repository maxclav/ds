# Suffix Array

Search repeatedly for substrings in the same text using Go's
[`index/suffixarray`](https://pkg.go.dev/index/suffixarray). This directory is a
reference only; it contains no Go implementation.

```go
import (
	"fmt"
	"index/suffixarray"
	"slices"
)

index := suffixarray.New([]byte("banana"))
offsets := index.Lookup([]byte("ana"), -1)
slices.Sort(offsets)
fmt.Println(offsets) // [1 3]
```

`Lookup` returns byte offsets. Pass `-1` for every match or a positive number to
limit the results. Sort the offsets if you need text order.
