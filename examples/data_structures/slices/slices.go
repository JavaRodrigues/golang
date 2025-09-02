package main

import (
	"fmt"
)

func main() {
	// Creating a slice
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Println("Original slice:", numbers)

	// Appending to a slice
	numbers = append(numbers, 6)
	fmt.Println("After appending 6:", numbers)

	// Slicing a slice
	subSlice := numbers[1:4]
	fmt.Println("Sub-slice (index 1 to 4):", subSlice)

	// Iterating over a slice
	fmt.Println("Iterating over slice:")
	for index, value := range numbers {
		fmt.Printf("Index %d: Value %d\n", index, value)
	}

	// Modifying a slice
	numbers[0] = 10
	fmt.Println("After modifying index 0:", numbers)

	// Length and capacity of a slice
	fmt.Println("Length of slice:", len(numbers))
	fmt.Println("Capacity of slice:", cap(numbers))
}