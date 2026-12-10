//go:build ignore

// Structs and methods. Use a pointer receiver to change the value.
package main

import (
	"fmt"
)

type Account struct {
	Owner   string
	balance int
}

func (a *Account) Withdraw(v int) bool {
	if v <= 0 || v > a.balance {
		return false
	}
	a.balance -= v
	return true
}

func (a Account) Balance() int { return a.balance }

func main() {
	a := &Account{Owner: "Sari", balance: 500}
	fmt.Println(a.Withdraw(200), a.Withdraw(900))
	fmt.Println(a.Owner, a.Balance())
}
