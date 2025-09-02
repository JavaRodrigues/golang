package main

import (
	"fmt"
)

func main() {
	a := 5  // 0101 in binary
	b := 3  // 0011 in binary

	// Bitwise AND
	fmt.Printf("Bitwise AND: %d & %d = %d\n", a, b, a&b) // 1 (0001)

	// Bitwise OR
	fmt.Printf("Bitwise OR: %d | %d = %d\n", a, b, a|b) // 7 (0111)

	// Bitwise XOR
	fmt.Printf("Bitwise XOR: %d ^ %d = %d\n", a, b, a^b) // 6 (0110)

	// Bitwise NOT
	fmt.Printf("Bitwise NOT: ^%d = %d\n", a, ^a) // -6 (inverts all bits)
}