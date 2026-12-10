//go:build ignore

// Arrays and slices. A slice is a view; slices can share one array.
package main

import (
	"fmt"
	"slices"
)

func main() {
	array := [3]int{1, 2, 3}
	s := []int{5, 2, 8, 1}
	s = append(s, 3)
	slices.Sort(s)
	fmt.Println(array, s, len(s), cap(s))

	view := s[:2]
	view[0] = 99 // also changes s[0]
	clone := slices.Clone(s)
	clone[1] = -1
	fmt.Println(s, clone)
}
