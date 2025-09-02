package main

import "fmt"

func main() {
    number := 10

    if number > 0 {
        fmt.Println("The number is positive.")
    } else if number < 0 {
        fmt.Println("The number is negative.")
    } else {
        fmt.Println("The number is zero.")
    }

    // Example of a short statement in an if condition
    if msg := "Hello, World!"; number > 0 {
        fmt.Println(msg)
    }
}