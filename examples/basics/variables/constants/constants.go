package variables

import "fmt"

// Typed constants
const Pi float64 = 3.14
const Greeting string = "Hello, World!"

// Untyped constants
const (
	Age = 30
	Year = 2023
)

func main() {
	// Using constants
	fmt.Println("Value of Pi:", Pi)
	fmt.Println("Greeting:", Greeting)
	fmt.Println("Age:", Age)
	fmt.Println("Year:", Year)
}