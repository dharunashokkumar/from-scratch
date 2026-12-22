package notify

import "fmt"

// Order is a shop order. Total is in paise.
type Order struct {
	ID       int
	Customer string
	Total    int
}

// String makes Order a fmt.Stringer.
func (o Order) String() string {
	return fmt.Sprintf("Order #%d for %s: Rs %d.%02d", o.ID, o.Customer, o.Total/100, o.Total%100)
}

// Describe says what is inside v.
func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case error:
		return "error: " + x.Error()
	case fmt.Stringer:
		return "stringer: " + x.String()
	default:
		return fmt.Sprintf("other %T", x)
	}
}
