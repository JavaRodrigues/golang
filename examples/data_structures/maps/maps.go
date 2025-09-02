package main

import (
	"fmt"
)

func main() {
	// Creating a map
	studentGrades := make(map[string]int)

	// Adding key-value pairs to the map
	studentGrades["Alice"] = 90
	studentGrades["Bob"] = 85
	studentGrades["Charlie"] = 92

	// Accessing a value from the map
	fmt.Println("Alice's grade:", studentGrades["Alice"])

	// Checking if a key exists
	if grade, exists := studentGrades["Bob"]; exists {
		fmt.Println("Bob's grade:", grade)
	} else {
		fmt.Println("Bob's grade not found")
	}

	// Modifying a value in the map
	studentGrades["Alice"] = 95
	fmt.Println("Alice's updated grade:", studentGrades["Alice"])

	// Deleting a key-value pair from the map
	delete(studentGrades, "Charlie")
	fmt.Println("Student grades after deleting Charlie:", studentGrades)

	// Iterating over the map
	fmt.Println("All student grades:")
	for student, grade := range studentGrades {
		fmt.Printf("%s: %d\n", student, grade)
	}
}