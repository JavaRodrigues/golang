package main

import (
	"fmt"
)

// variadicFunction takes a variable number of integers and returns their sum.
func variadicFunction(numbers ...int) int {
	sum := 0
	for _, number := range numbers {
		sum += number
	}
	return sum
}

func main() {
	// Example usage of the variadic function
	result := variadicFunction(1, 2, 3, 4, 5)
	fmt.Println("The sum is:", result) // Output: The sum is: 15
}