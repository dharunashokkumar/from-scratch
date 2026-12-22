// Package cart holds the items a customer is buying in Ravi's shop.
package cart

import (
	"errors"
	"fmt"

	"example.com/shop/internal/price"
)

// Item is one line of a cart: a product, its unit price in paise, and how many.
type Item struct {
	Name  string
	Paise int
	Qty   int
}

// Cart is a shopping cart. The zero value is an empty cart, ready to use.
type Cart struct {
	items []Item
}

// Add puts qty units of a product into the cart. It rejects qty < 1 and
// negative prices.
func (c *Cart) Add(name string, paise, qty int) error {
	if qty < 1 {
		return fmt.Errorf("cart: qty must be at least 1, got %d", qty)
	}
	if paise < 0 {
		return errors.New("cart: price cannot be negative")
	}
	c.items = append(c.items, Item{Name: name, Paise: paise, Qty: qty})
	return nil
}

// Total returns the sum of every line, in paise.
func (c *Cart) Total() int {
	sum := 0
	for _, it := range c.items {
		sum += it.Paise * it.Qty
	}
	return sum
}

// Lines returns one printable line per item, like "2 x Rice 1kg = Rs 130.00".
func (c *Cart) Lines() []string {
	out := make([]string, 0, len(c.items))
	for _, it := range c.items {
		out = append(out, fmt.Sprintf("%d x %s = %s", it.Qty, it.Name, price.Format(it.Paise*it.Qty)))
	}
	return out
}
