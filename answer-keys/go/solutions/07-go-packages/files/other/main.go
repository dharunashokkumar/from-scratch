// Another team's program. It is not allowed to use shop's internal packages.
package main

import (
	"fmt"

	"example.com/shop/internal/price"
)

func main() {
	fmt.Println(price.Format(100))
}
