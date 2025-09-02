package main

import "fmt"

func main() {
    // Simple assignment
    var a int = 10
    fmt.Println("Simple Assignment: a =", a)

    // Compound assignment
    a += 5 // equivalent to a = a + 5
    fmt.Println("Compound Assignment: a after += 5 =", a)

    // Multiple variable assignment
    var b, c int = 20, 30
    fmt.Println("Multiple Assignment: b =", b, ", c =", c)

    // Using short variable declaration
    d := 40
    fmt.Println("Short Variable Declaration: d =", d)

    // Assigning the result of an operation
    e := a + b
    fmt.Println("Assignment from Operation: e =", e)
}