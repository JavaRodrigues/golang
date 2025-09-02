package main

import "fmt"

func main() {
    // Declaration and initialization of an array
    var numbers [5]int = [5]int{1, 2, 3, 4, 5}
    
    // Accessing array elements
    fmt.Println("Array elements:")
    for i := 0; i < len(numbers); i++ {
        fmt.Printf("Element at index %d: %d\n", i, numbers[i])
    }

    // Modifying an array element
    numbers[2] = 10
    fmt.Println("Modified array:")
    fmt.Println(numbers)

    // Length of the array
    fmt.Printf("Length of the array: %d\n", len(numbers))
}