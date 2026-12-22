// Command shop prints Ravi's sample bill.
package main

import (
	"fmt"

	"example.com/shop/internal/cart"
	"example.com/shop/internal/price"
)

func main() {
	var c cart.Cart
	c.Add("Rice 1kg", 6500, 2)
	c.Add("Dal 500g", 7250, 1)
	c.Add("Soap", 3999, 3)
	if err := c.Add("Ghost item", 100, 0); err != nil {
		fmt.Println("skipped:", err)
	}
	for _, l := range c.Lines() {
		fmt.Println(l)
	}
	fmt.Println("total:", price.Format(c.Total()))
	fmt.Println("with 10% off:", price.Format(price.Discount(c.Total(), 10)))
}
