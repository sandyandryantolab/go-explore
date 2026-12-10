//go:build ignore

// Constants and operators. iota numbers related constants.
package main

import (
	"fmt"
)

const taxPercent = 11

const (
	Read = 1 << iota
	Write
	Delete
)

func main() {
	subtotal := 250_000
	fmt.Println("total", subtotal+subtotal*taxPercent/100)
	fmt.Println(7/2, 7%2, 7.0/2)
	perms := Read | Write
	fmt.Println(perms&Write != 0, perms&Delete != 0)
}
