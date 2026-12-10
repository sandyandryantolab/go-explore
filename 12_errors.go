//go:build ignore

// Error handling. Errors are values; wrap them with %w.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrNotPositive = errors.New("must be above zero")

func parseQty(text string) (int, error) {
	n, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("parse %q: %w", text, err)
	}
	if n <= 0 {
		return 0, fmt.Errorf("parse %q: %w", text, ErrNotPositive)
	}
	return n, nil
}

func main() {
	for _, text := range []string{"3", "0", "abc"} {
		n, err := parseQty(text)
		switch {
		case errors.Is(err, ErrNotPositive):
			fmt.Println("range error:", err)
		case err != nil:
			fmt.Println(err)
		default:
			fmt.Println("qty", n)
		}
	}
}
