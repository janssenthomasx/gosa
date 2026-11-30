package main

import "fmt"

// Regression: two for statements in one function may reuse the same
// init variable name — each init is scoped to its own loop in Go.
// The emitter used to place both let's in the function scope, and the
// SLA checker rejected the second as a redeclaration.
func main() {
	s := 0
	for i := 0; i < 5; i++ {
		s += i
	}
	for i := 0; i < 3; i++ {
		s += 10
	}
	fmt.Printf("s=%d\n", s)
}
