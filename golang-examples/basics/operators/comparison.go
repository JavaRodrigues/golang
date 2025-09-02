package main

import (
	"fmt"
)

func main() {
	// Example variables for comparison
	a := 10
	b := 20
	c := 10

	// Equal to
	fmt.Println("a == b:", a == b) // false
	fmt.Println("a == c:", a == c) // true

	// Not equal to
	fmt.Println("a != b:", a != b) // true
	fmt.Println("a != c:", a != c) // false

	// Greater than
	fmt.Println("a > b:", a > b)   // false
	fmt.Println("b > a:", b > a)   // true

	// Less than
	fmt.Println("a < b:", a < b)   // true
	fmt.Println("b < a:", b < a)   // false

	// Greater than or equal to
	fmt.Println("a >= c:", a >= c) // true
	fmt.Println("b >= a:", b >= a) // true

	// Less than or equal to
	fmt.Println("a <= c:", a <= c) // true
	fmt.Println("b <= a:", b <= a) // false
}