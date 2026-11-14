# Trie (Digital/Prefix Tree)

Store unique strings and look them up by word or prefix.

- `ArrayTrie`: one child slot per letter; accepts lowercase `a` to `z` only.
- `RadixTree`: compresses shared paths into string-labeled edges; accepts arbitrary bytes.
- `TernarySearchTree`: stores bytes in nodes with three links; accepts arbitrary bytes.

```go
import (
	"fmt"
	"slices"

	"github.com/maxclav/ds/trie"
)

words := trie.NewRadixTree("app", "apple", "banana")
fmt.Println(words.Search("ap"))                      // false
fmt.Println(words.StartsWith("ap"))                  // true
fmt.Println(slices.Collect(words.WithPrefix("app"))) // [app apple]
```

`All()` and `WithPrefix()` yield strings in sorted byte order. Inserting the same
word twice has no effect. [More examples](example_test.go).
