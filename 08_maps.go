//go:build ignore

// Maps. Iteration order is random, so sort keys when order matters.
package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	freq := map[string]int{}
	for _, w := range strings.Fields("a b c a b a") {
		freq[w]++
	}
	keys := []string{}
	for k := range freq {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		fmt.Print(k, "=", freq[k], " ")
	}
	fmt.Println()

	if _, ok := freq["z"]; !ok {
		fmt.Println("z not found")
	}
	delete(freq, "a")
	fmt.Println(len(freq))
}
