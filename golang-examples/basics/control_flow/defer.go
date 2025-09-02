package main

import "fmt"

func main() {
    defer fmt.Println("This will be printed last.")
    
    fmt.Println("This will be printed first.")
    
    // Example of a function that uses defer
    deferExample()
}

func deferExample() {
    defer fmt.Println("Deferred in deferExample.")
    fmt.Println("Executing deferExample function.")
}