package functions

import "fmt"

// multipleReturns demonstrates a function that returns multiple values.
func multipleReturns() (int, string) {
    return 42, "Hello, Go!"
}

func main() {
    // Call the function and capture the returned values
    number, message := multipleReturns()
    
    // Print the returned values
    fmt.Println("Number:", number)
    fmt.Println("Message:", message)
}