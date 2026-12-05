package dstest

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// Stack is the method set TestStack needs: a last in, first out stack of
// ints. Every stack in github.com/maxclav/ds/stack has it, and so can a stack
// written from memory for practice.
type Stack interface {
	Push(v int)
	Pop() (int, bool)
	Peek() (int, bool)
	Len() int
}

// randomSteps is the number of random operations TestStack runs after the
// scripted cases.
const randomSteps = 2000

// TestStack checks that the stacks newStack returns behave as a last in,
// first out stack. It returns nil, or an error that names the first mismatch:
// the case, the step, the call, what it returned, what it should have
// returned and the latest operations. newStack must return a new, empty stack
// on every call.
//
// TestStack runs a few scripted cases, each on a new stack (an empty stack,
// LIFO order, Peek does not remove, a hundred values, Clear), then 2,000
// random operations from a fixed seed, so a failure repeats on every run. It
// compares every result with a slice model. Pop and Peek on an empty stack
// must return (0, false). After every operation it checks Len and, when the
// stack has them, these optional methods:
//
//   - Clear(): empties the stack. Without it, Clear operations are skipped.
//   - All() iter.Seq[int]: yields the values from the top down, and stops
//     when the loop breaks.
//   - String() string: formats the values from the top down like a slice:
//     [3 2 1].
//
// A panic in the stack is not recovered: go test prints it with the line
// that panicked. Each check of All and String runs in O(n) for a stack of n
// values.
func TestStack(newStack func() Stack) error {
	for _, c := range stackCases() {
		r := &stackRun{checker: checker{name: c.name}, s: newStack()}
		for i := 0; i < len(c.ops) && r.err == nil; i++ {
			r.do(c.ops[i])
		}
		if r.err != nil {
			return r.err
		}
	}
	r := &stackRun{checker: checker{name: "random operations"}, s: newStack()}
	rng := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < randomSteps && r.err == nil; i++ {
		r.do(randomStackOp(rng))
	}
	return r.err
}

// stackOp is one call on the stack under test.
type stackOp struct {
	method string // "Push", "Pop", "Peek" or "Clear"
	value  int    // the value to push
}

// String formats o as a call: Push(3) or Pop().
func (o stackOp) String() string {
	if o.method == "Push" {
		return fmt.Sprintf("Push(%d)", o.value)
	}
	return o.method + "()"
}

// stackCase is a scripted case: operations run in order on a new stack.
type stackCase struct {
	name string
	ops  []stackOp
}

// stackCases returns the scripted cases. Each one targets a mistake that is
// easy to make when writing a stack from memory.
func stackCases() []stackCase {
	push := func(v int) stackOp { return stackOp{"Push", v} }
	pop := stackOp{method: "Pop"}
	peek := stackOp{method: "Peek"}
	clearAll := stackOp{method: "Clear"}

	// A hundred values outgrow any small starting capacity, then the stack
	// drains past empty.
	var many []stackOp
	for i := range 100 {
		many = append(many, push(i))
	}
	for range 101 {
		many = append(many, pop)
	}

	return []stackCase{
		{"empty stack", []stackOp{pop, peek}},
		{"push then pop", []stackOp{push(7), peek, pop, pop, peek}},
		{"LIFO order", []stackOp{push(1), push(2), push(3), pop, pop, pop, pop}},
		{"peek does not remove", []stackOp{push(1), push(2), peek, peek, pop, peek}},
		{"push after emptying", []stackOp{push(1), pop, pop, push(2), push(3), peek}},
		{"duplicates", []stackOp{push(5), push(5), push(5), pop, pop, peek}},
		{"zero and negative values", []stackOp{push(0), push(-1), push(-2), pop, pop, pop}},
		{"clear", []stackOp{push(1), push(2), clearAll, pop, clearAll, push(3), peek}},
		{"a hundred values", many},
	}
}

// randomStackOp returns a random operation: Push of a value in -20 to 20
// half of the time, then mostly Pop and Peek, and now and then Clear.
func randomStackOp(rng *rand.Rand) stackOp {
	switch n := rng.IntN(100); {
	case n < 50:
		return stackOp{"Push", rng.IntN(41) - 20}
	case n < 85:
		return stackOp{method: "Pop"}
	case n < 98:
		return stackOp{method: "Peek"}
	default:
		return stackOp{method: "Clear"}
	}
}

// stackRun runs operations on a stack and on a slice model side by side.
type stackRun struct {
	checker
	s     Stack
	model []int // the values from the bottom to the top
}

// do runs o on the stack and on the model, then checks that they agree.
func (r *stackRun) do(o stackOp) {
	if _, ok := r.s.(clearer); !ok && o.method == "Clear" {
		return // the stack has no Clear method: skip the operation
	}
	r.did(o.String())
	top, ok := 0, len(r.model) > 0
	if ok {
		top = r.model[len(r.model)-1]
	}
	switch o.method {
	case "Push":
		r.s.Push(o.value)
		r.model = append(r.model, o.value)
	case "Pop":
		v, gotOK := r.s.Pop()
		r.expect("Pop()", pair(v, gotOK), pair(top, ok))
		if ok {
			r.model = r.model[:len(r.model)-1]
		}
	case "Peek":
		v, gotOK := r.s.Peek()
		r.expect("Peek()", pair(v, gotOK), pair(top, ok))
	case "Clear":
		r.s.(clearer).Clear()
		r.model = nil
	}
	r.checkState()
}

// checkState compares Len, and All and String when the stack has them, with
// the model.
func (r *stackRun) checkState() {
	r.expect("Len()", fmt.Sprint(r.s.Len()), fmt.Sprint(len(r.model)))
	topDown := slices.Clone(r.model)
	slices.Reverse(topDown)
	if s, ok := r.s.(iterable); ok {
		r.expect("All()", fmt.Sprint(slices.Collect(s.All())), fmt.Sprint(topDown))
		// Calling the iterator directly, rather than with range, turns one
		// that keeps yielding after a break into an error, not a panic.
		yields := 0
		s.All()(func(int) bool {
			yields++
			return false // break at the first value
		})
		r.expect("All() with a break at the first value: yield calls",
			fmt.Sprint(yields), fmt.Sprint(min(len(topDown), 1)))
	}
	if s, ok := r.s.(fmt.Stringer); ok {
		r.expect("String()", s.String(), fmt.Sprint(topDown))
	}
}
