# Suffix Array

Find every occurrence of a pattern in a fixed text, and answer questions about
its repeated substrings.

- `SuffixArray`: the suffix array of a string (prefix doubling, O(n log n)) and
  its LCP array (Kasai, O(n)), with sorted `Lookup`, `Count`,
  `LongestRepeatedSubstring` and `DistinctSubstrings`.
- [`index/suffixarray`](https://pkg.go.dev/index/suffixarray): the standard
  library's index of a `[]byte`, built in O(n) with SA-IS.

```go
import (
	"fmt"

	"github.com/maxclav/ds/suffixarray"
)

index := suffixarray.NewSuffixArray("banana")
fmt.Println(index.Lookup("ana"))              // [1 3]
fmt.Println(index.LongestRepeatedSubstring()) // ana
fmt.Println(index.DistinctSubstrings())       // 15
```

Offsets count bytes. `Suffixes` and `LCP` return copies of the two arrays for
your own algorithms, such as the longest common substring of two strings.
[More examples](example_test.go).

## Which one to use

Use the standard library when you only search: it indexes a `[]byte`, builds
faster, matches regular expressions with `FindAllIndex`, limits the number of
results, and saves and loads the index with `Write` and `Read`. Use
`SuffixArray` when you need the LCP array or the problems built on it
(LeetCode 1044, 1698 and longest common substring), or offsets in text order.

## Standard library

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
