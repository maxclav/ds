# Text Buffer

Editable text with `Insert`, `Delete`, and `Slice`. Positions and lengths count
bytes, including when the text is UTF-8.

- `GapBuffer`: keeps a movable gap, useful for edits near a cursor.
- `PieceTable`: tracks pieces of the original text and appended text.
- `Rope`: stores text in a balanced tree of short strings.

```go
import (
	"fmt"

	"github.com/maxclav/ds/textbuffer"
)

text := textbuffer.NewGapBuffer("hello world")
text.Insert(5, ",")
fmt.Println(text.String()) // hello, world
text.Delete(5, 7)
fmt.Println(text.String()) // hello
```

`Delete(i, n)` removes `n` bytes starting at `i`; `Slice(i, j)` returns `[i, j)`.
[More examples](example_test.go).
