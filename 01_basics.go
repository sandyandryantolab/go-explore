//go:build ignore

// Basics and syntax. Execution starts at main.
package main

import (
	"fmt"
)

func main() {
	name := "Go"
	fmt.Printf("Hello, %s!\n", name)
	fmt.Println(2, "+", 3, "=", 2+3)
	fmt.Printf("[%6s] [%-6s] [%.2f]\n", "right", "left", 3.14159)
}
