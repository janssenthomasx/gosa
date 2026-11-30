package main

import "fmt"

// Regression: make([]bool, n) must fill with false, not 0 — the emitted
// program mixed push(0) with bool index assign/read and the SLA type
// checker rejected it (binary_expr TypeMismatch). A tiny sieve over a
// make-filled bool slice exercises fill, index assign and index read.
func main() {
	n := 20
	comp := make([]bool, n+1)
	for i := 2; i*i <= n; i++ {
		if !comp[i] {
			for j := i * i; j <= n; j += i {
				comp[j] = true
			}
		}
	}
	cnt := 0
	sum := 0
	for v := 2; v <= n; v++ {
		if !comp[v] {
			cnt++
			sum += v
		}
	}
	fmt.Printf("primes=%d sum=%d\n", cnt, sum)
}
