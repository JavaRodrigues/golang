package main

import "fmt"

// closure function that returns another function
func makeIncrementer(increment int) func() int {
    count := 0
    return func() int {
        count += increment
        return count
    }
}

func main() {
    incrementBy1 := makeIncrementer(1)
    incrementBy2 := makeIncrementer(2)

    fmt.Println(incrementBy1()) // Output: 1
    fmt.Println(incrementBy1()) // Output: 2
    fmt.Println(incrementBy2()) // Output: 2
    fmt.Println(incrementBy2()) // Output: 4
}