// Package dstest checks a data structure against a shared contract, the way
// testing/fstest checks a file system. TestStack runs scripted cases and
// random operations on a stack and returns an error that says what broke.
// The stack package runs the same contract in its own tests.
//
// # Practice loop
//
// Write a structure from memory, then run its contract from a test:
//
//	func TestMyStack(t *testing.T) {
//		if err := dstest.TestStack(func() dstest.Stack { return NewMyStack() }); err != nil {
//			t.Fatal(err)
//		}
//	}
//
// A failure names the case, the step, the call, what it returned, what it
// should have returned and the latest operations, enough to replay it by
// hand:
//
//	LIFO order, step 4: Pop() = (1, true), want (3, true) (last operations: Push(1), Push(2), Push(3), Pop())
//
// # Writing a contract
//
// Every contract follows stack.go:
//
//   - An interface with only the methods the contract needs, its element type
//     fixed to int. dstest imports no other package of this module: their
//     tests import dstest, so the reverse would be an import cycle.
//   - Optional methods (Clear, All, String) are checked through type
//     assertions, only when the value has them.
//   - func TestX(newX func() X) error, where newX returns a new, empty value.
//   - Scripted cases first, each a short list of operations aimed at a
//     common mistake, then a few thousand random operations from a fixed
//     seed (math/rand/v2). Every operation runs on the value and on a simple
//     model (a slice, a map), and their results must agree after every
//     operation.
//   - Every check goes through checker.expect, which keeps the first mismatch
//     with the latest operations, and the loops stop at that mismatch. No
//     check has an error branch of its own, which keeps coverage high.
//   - The tests of the contract prove that it bites: each deliberately broken
//     implementation must fail it, and the module's real implementations
//     must pass it.
//   - Unexported names start with the contract's name (stackRun,
//     stackCases), since every contract shares this package.
package dstest
