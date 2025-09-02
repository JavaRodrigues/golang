package main

import (
    "errors"
    "fmt"
)

// Function that simulates an operation that can fail
func riskyOperation() (string, error) {
    // Simulating an error condition
    return "", errors.New("something went wrong")
}

func main() {
    result, err := riskyOperation()
    if err != nil {
        // Handle the error
        fmt.Println("Error:", err)
        return
    }
    fmt.Println("Result:", result)
}