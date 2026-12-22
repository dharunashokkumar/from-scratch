package shop

// Address is where a customer lives.
type Address struct {
	City string
	Pin  string
}

// Label returns "City - Pin".
func (a Address) Label() string {
	return a.City + " - " + a.Pin
}

// Customer has a name and an embedded address.
type Customer struct {
	Name string
	Address
}

// NewCustomer builds a Customer.
func NewCustomer(name, city, pin string) Customer {
	return Customer{Name: name, Address: Address{City: city, Pin: pin}}
}
