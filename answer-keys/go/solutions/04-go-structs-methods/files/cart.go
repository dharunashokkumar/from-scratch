// Package shop models Ravi's shop cart.
package shop

// Item is one line in a cart. Price is in paise for ONE unit.
type Item struct {
	Name  string
	Price int
	Qty   int
}

// Cart belongs to one customer.
type Cart struct {
	Owner       string
	Items       []Item
	DiscountPct int
}

// NewCart returns a pointer to an empty cart for owner.
func NewCart(owner string) *Cart {
	return &Cart{Owner: owner, Items: []Item{}}
}

// AddItem puts qty units of name in the cart.
func (c *Cart) AddItem(name string, price, qty int) {
	if qty <= 0 {
		return
	}
	for i := range c.Items {
		if c.Items[i].Name == name {
			c.Items[i].Qty += qty
			return
		}
	}
	c.Items = append(c.Items, Item{Name: name, Price: price, Qty: qty})
}

// Total is the sum of Price*Qty minus DiscountPct percent.
func (c *Cart) Total() int {
	sum := 0
	for _, it := range c.Items {
		sum += it.Price * it.Qty
	}
	return sum * (100 - c.DiscountPct) / 100
}

// Remove deletes the item called name, keeping order.
func (c *Cart) Remove(name string) bool {
	for i, it := range c.Items {
		if it.Name == name {
			c.Items = append(c.Items[:i], c.Items[i+1:]...)
			return true
		}
	}
	return false
}

// SetDiscount sets DiscountPct. Values outside 0..100 are ignored.
func (c *Cart) SetDiscount(pct int) {
	if pct < 0 || pct > 100 {
		return
	}
	c.DiscountPct = pct
}
