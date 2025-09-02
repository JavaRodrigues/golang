package main

import "fmt"

// Person struct to represent an individual
type Person struct {
    Name    string
    Age     int
    Address string
}

// NewPerson is a constructor function for creating a new Person
func NewPerson(name string, age int, address string) Person {
    return Person{Name: name, Age: age, Address: address}
}

// DisplayInfo method to display person's information
func (p Person) DisplayInfo() {
    fmt.Printf("Name: %s, Age: %d, Address: %s\n", p.Name, p.Age, p.Address)
}

func main() {
    // Creating a new Person instance
    person1 := NewPerson("Alice", 30, "123 Main St")
    
    // Displaying the person's information
    person1.DisplayInfo()
}