package main

import "fmt"

func main() {
    a := true
    b := false

    // AND operator
    fmt.Println("a AND b:", a && b) // false

    // OR operator
    fmt.Println("a OR b:", a || b) // true

    // NOT operator
    fmt.Println("NOT a:", !a) // false
    fmt.Println("NOT b:", !b) // true
}