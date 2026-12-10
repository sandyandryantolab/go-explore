//go:build ignore

// Testing with a table of cases. Run: go test -v src/21_discount_test.go
package main

import "testing"

func discount(price, percent int) (int, bool) {
	if percent < 0 || percent > 100 {
		return 0, false
	}
	return price - price*percent/100, true
}

func TestDiscount(t *testing.T) {
	cases := []struct {
		percent, want int
		ok            bool
	}{{25, 150, true}, {100, 0, true}, {101, 0, false}}
	for _, c := range cases {
		got, ok := discount(200, c.percent)
		if got != c.want || ok != c.ok {
			t.Errorf("percent %d: got %d %v", c.percent, got, ok)
		}
	}
}
