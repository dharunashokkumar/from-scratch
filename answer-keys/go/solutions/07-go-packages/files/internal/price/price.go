// Package price turns amounts in paise into prices people can read
// and applies discounts. 100 paise = 1 rupee.
package price

import "fmt"

// Discount returns paise with percent taken off, rounded down to whole paise.
func Discount(paise, percent int) int {
	return paise - paise*percent/100
}

// Format shows paise as rupees: 1250 -> "Rs 12.50", 5 -> "Rs 0.05".
func Format(paise int) string {
	return fmt.Sprintf("Rs %d.%02d", paise/100, paise%100)
}
