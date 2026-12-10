// Package shop holds a simple cart.
package shop

// Cart keeps prices private.
type Cart struct{ prices []int }

// Add stores a price.
func (c *Cart) Add(price int) { c.prices = append(c.prices, price) }

// Total returns the sum of all prices.
func (c *Cart) Total() (sum int) {
	for _, p := range c.prices {
		sum += p
	}
	return
}
