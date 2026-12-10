//go:build ignore

// Final project: inventory manager. Challenges: save to JSON, add a menu.
package main

import (
	"errors"
	"fmt"
)

var (
	errUnknown   = errors.New("unknown item")
	errNotEnough = errors.New("not enough stock")
)

type Inventory map[string]uint

func (inv Inventory) Sell(name string, qty uint) (uint, error) {
	have, ok := inv[name]
	if !ok {
		return 0, fmt.Errorf("%s: %w", name, errUnknown)
	}
	if qty > have {
		return have, fmt.Errorf("%s: %w", name, errNotEnough)
	}
	inv[name] = have - qty
	return inv[name], nil
}

func main() {
	inv := Inventory{"rice": 20, "oil": 3}
	for _, name := range []string{"rice", "oil", "salt"} {
		if left, err := inv.Sell(name, 5); err != nil {
			fmt.Println(err)
		} else {
			fmt.Println(name, "left", left)
		}
	}
}
