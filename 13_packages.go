//go:build ignore

// Packages and modules. Capitalized names are exported.
package main

import (
	"fmt"
	"go_tutorial/shop"
)

func main() {
	var cart shop.Cart
	cart.Add(100)
	cart.Add(250)
	fmt.Println(cart.Total())
}
