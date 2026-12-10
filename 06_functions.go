//go:build ignore

// Functions: multiple returns, variadic arguments, closures, and defer.
package main

import (
	"fmt"
)

func minMax(values ...int) (lo, hi int, ok bool) {
	if len(values) == 0 {
		return
	}
	lo, hi = values[0], values[0]
	for _, v := range values[1:] {
		lo, hi = min(lo, v), max(hi, v)
	}
	return lo, hi, true
}

func counter() func() int {
	n := 0
	return func() int { n++; return n }
}

func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

func main() {
	defer fmt.Println("runs last")
	fmt.Println(minMax(4, 9, 1))
	next := counter()
	fmt.Println(next(), next(), factorial(10))
}
