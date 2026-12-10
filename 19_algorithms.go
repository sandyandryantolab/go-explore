//go:build ignore

// Algorithms: binary search by hand, then the standard library.
package main

import (
	"fmt"
	"slices"
)

func search(v []int, target int) int { // v must be sorted
	lo, hi := 0, len(v)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case v[mid] == target:
			return mid
		case v[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}

func main() {
	v := []int{5, 2, 8, 1}
	slices.Sort(v)
	fmt.Println(search(v, 5), search(v, 9))
	fmt.Println(slices.BinarySearch(v, 5))
}
