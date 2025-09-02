package main

import "fmt"

func main() {
    // Traditional for loop
    fmt.Println("Traditional for loop:")
    for i := 0; i < 5; i++ {
        fmt.Println(i)
    }

    // For loop with a condition
    fmt.Println("\nFor loop with a condition:")
    j := 0
    for j < 5 {
        fmt.Println(j)
        j++
    }

    // Range-based for loop
    fmt.Println("\nRange-based for loop:")
    numbers := []int{1, 2, 3, 4, 5}
    for index, value := range numbers {
        fmt.Printf("Index: %d, Value: %d\n", index, value)
    }
}