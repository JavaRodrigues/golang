package main

import "fmt"

// Basic function that takes no parameters and returns no values
func sayHello() {
    fmt.Println("Hello, World!")
}

// Function that takes parameters and returns a value
func add(a int, b int) int {
    return a + b
}

// Function with named return values
func multiply(a, b int) (result int) {
    result = a * b
    return
}

// Function that demonstrates variadic parameters
func sum(numbers ...int) int {
    total := 0
    for _, number := range numbers {
        total += number
    }
    return total
}

func main() {
    // Calling the basic function
    sayHello()

    // Calling the add function
    sum := add(5, 3)
    fmt.Println("Sum:", sum)

    // Calling the multiply function
    product := multiply(4, 2)
    fmt.Println("Product:", product)

    // Calling the sum function with variadic parameters
    total := sum(1, 2, 3, 4, 5)
    fmt.Println("Total:", total)
}