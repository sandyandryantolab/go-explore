//go:build ignore

// Variables and data types. Unset variables get a zero value.
package main

import (
	"fmt"
	"math"
)

func main() {
	var count int    // 0
	var label string // ""
	price := 19.5
	count++
	fmt.Printf("%d %q %.1f %T\n", count, label, price, price)
	fmt.Println(float64(count)+price, math.MaxInt32)
	var small uint8 = 250
	small += 10 // wraps around
	fmt.Println(small)
}
