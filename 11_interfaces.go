//go:build ignore

// Interfaces are satisfied implicitly. Generics add type constraints.
package main

import (
	"cmp"
	"fmt"
)

type Payable interface{ Amount() int }

type Salary int
type Hourly struct{ Rate, Hours int }

func (s Salary) Amount() int { return int(s) }
func (h Hourly) Amount() int { return h.Rate * h.Hours }

func largest[T cmp.Ordered](a, b T) T {
	if a < b {
		return b
	}
	return a
}

func main() {
	for _, p := range []Payable{Salary(5000), Hourly{50, 40}} {
		fmt.Printf("%T pays %d\n", p, p.Amount())
	}
	fmt.Println(largest(3, 9), largest("a", "z"))
}
