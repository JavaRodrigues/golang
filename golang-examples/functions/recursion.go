package main

import "fmt"

// Factorial function using recursion
func factorial(n int) int {
    if n == 0 {
        return 1
    }
    return n * factorial(n-1)
}

// Fibonacci function using recursion
func fibonacci(n int) int {
    if n <= 0 {
        return 0
    } else if n == 1 {
        return 1
    }
    return fibonacci(n-1) + fibonacci(n-2)
}

func main() {
    // Example usage of factorial
    fmt.Println("Factorial of 5:", factorial(5))

    // Example usage of Fibonacci
    fmt.Println("Fibonacci of 6:", fibonacci(6))
}