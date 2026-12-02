package main

import "fmt"

// Countdown loops: a Go `for i := len(x) - 1; i >= 0; i--` must emit an
// i64 counter (UZC, Muse 28493). SLA infers len() as usize, so an
// unannotated counter trips UnsignedZeroComparison; the emitter annotates
// the counter `: i64` (DM 26701).
func main() {
	s := make([]int, 3)
	s[0] = 30
	s[1] = 20
	s[2] = 10
	// len-direct countdown: reverse-print.
	for i := len(s) - 1; i >= 0; i-- {
		fmt.Println(s[i])
	}
	// len-mediated countdown through a local.
	n := len(s)
	m := 0
	for i := n - 1; i >= 0; i-- {
		m = m + 1
	}
	fmt.Println(m)
	// len-len countdown.
	t := make([]int, 1)
	t[0] = 99
	c := 0
	for i := len(s) - len(t); i >= 0; i-- {
		c = c + 1
	}
	fmt.Println(c)
	// literal countdown.
	k := 0
	for j := 2; j >= 0; j-- {
		k = k + 1
	}
	fmt.Println(k)
}
