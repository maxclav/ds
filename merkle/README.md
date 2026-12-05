# Merkle (Merkle Trees)

Commit to an ordered list of leaves with one 32-byte SHA-256 root, then prove
with O(log n) hashes that a leaf is in the list or that a newer list extends an
older one. Hashing and shape follow RFC 9162 (Certificate Transparency),
section 2.1, so odd leaf counts never duplicate a node.

- `Tree`: stores every node; `Append` keeps the root current as leaves stream in.
- `InclusionProof` and `VerifyInclusion`: prove and check that a leaf sits at an index.
- `ConsistencyProof` and `VerifyConsistency`: prove and check that a log only appended.
- `Diff`: the leaves where two trees of the same size differ, in O(d log n) comparisons.

```go
import (
	"fmt"

	"github.com/maxclav/ds/merkle"
)

log := merkle.NewTree([]byte("a"), []byte("b"), []byte("c"))
proof := log.InclusionProof(1)
fmt.Println(merkle.VerifyInclusion([]byte("b"), 1, log.Len(), proof, log.Root())) // true
```

A proof is only as good as the root and size it is checked against: take both
from a trusted source, such as a signed tree head.
[More examples](example_test.go). The standard library has no Merkle tree;
[golang.org/x/mod/sumdb/tlog](https://pkg.go.dev/golang.org/x/mod/sumdb/tlog),
which runs the Go checksum database, implements the same RFC 6962 tree.
