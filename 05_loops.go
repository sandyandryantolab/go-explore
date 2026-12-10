//go:build ignore

// Loops. for is the only loop keyword.
package main

import (
	"fmt"
)

func main() {
	for i := 5; i >= 1; i-- {
		fmt.Print(i, " ")
	}
	fmt.Println()

	n, steps := 27, 0
	for n != 1 { // while style
		if n%2 == 0 {
			n /= 2
		} else {
			n = 3*n + 1
		}
		steps++
	}
	fmt.Println("Collatz steps:", steps)

	for i, name := range []string{"pen", "book"} {
		fmt.Println(i, name)
	}

outer:
	for a := 1; a < 10; a++ {
		for b := 1; b < 10; b++ {
			if a*b == 42 {
				fmt.Println(a, "x", b)
				break outer
			}
		}
	}
}
