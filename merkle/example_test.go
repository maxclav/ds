package merkle

import "fmt"

func ExampleNewTree() {
	tree := NewTree([]byte("a"), []byte("b"), []byte("c"))
	fmt.Println(tree.Len())
	fmt.Printf("%x\n", tree.Root())
	fmt.Println(NewTree())
	// Output:
	// 3
	// 36642e73c2540ab121e3a6bf9545b0a24982cd830eb13d3cd19de3ce6c021ec1
	// Tree{len: 0, root: e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855}
}

func ExampleTree_Append() {
	// A log receives entries one at a time; its root is always current.
	var log Tree
	for _, entry := range []string{"a", "b", "c"} {
		log.Append([]byte(entry))
	}
	fmt.Println(log.Root() == NewTree([]byte("a"), []byte("b"), []byte("c")).Root())
	// Output: true
}

func ExampleTree_InclusionProof() {
	tree := NewTree([]byte("a"), []byte("b"), []byte("c"), []byte("d"), []byte("e"))
	// The verifier trusts the root and the size, from a signed tree head for
	// example, and receives the leaf, its index and the proof.
	root, size := tree.Root(), tree.Len()
	proof := tree.InclusionProof(2)
	fmt.Println(len(proof))
	fmt.Println(VerifyInclusion([]byte("c"), 2, size, proof, root))
	fmt.Println(VerifyInclusion([]byte("x"), 2, size, proof, root))
	fmt.Println(VerifyInclusion([]byte("c"), 3, size, proof, root))
	// Output:
	// 3
	// true
	// false
	// false
}

func ExampleTree_ConsistencyProof() {
	var log Tree
	for _, entry := range []string{"a", "b", "c"} {
		log.Append([]byte(entry))
	}
	oldSize, oldRoot := log.Len(), log.Root() // a tree head a client saw
	log.Append([]byte("d"))
	log.Append([]byte("e"))
	proof := log.ConsistencyProof(oldSize)
	fmt.Println(VerifyConsistency(oldSize, log.Len(), proof, oldRoot, log.Root()))

	// A log that rewrote "b" cannot prove that it extends the old tree.
	forked := NewTree([]byte("a"), []byte("B"), []byte("c"), []byte("d"), []byte("e"))
	proof = forked.ConsistencyProof(oldSize)
	fmt.Println(VerifyConsistency(oldSize, forked.Len(), proof, oldRoot, forked.Root()))
	// Output:
	// true
	// false
}

func ExampleDiff() {
	// Two replicas hold the same eight keys; two values drifted apart.
	var a, b [][]byte
	for i := range 8 {
		a = append(a, fmt.Appendf(nil, "key%d=v1", i))
		b = append(b, fmt.Appendf(nil, "key%d=v1", i))
	}
	b[2] = []byte("key2=v2")
	b[5] = []byte("key5=v2")
	fmt.Println(Diff(NewTree(a...), NewTree(b...)))
	// Output: [2 5]
}
