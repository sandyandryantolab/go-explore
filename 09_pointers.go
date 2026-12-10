//go:build ignore

// Pointers. There is no pointer arithmetic; a nil pointer panics when used.
package main

import (
	"fmt"
)

func swap(a, b *int) { *a, *b = *b, *a }

func main() {
	x, y := 1, 2
	swap(&x, &y)
	var nothing *int
	p := &x
	*p += 10
	fmt.Println(x, y, nothing == nil)
}
