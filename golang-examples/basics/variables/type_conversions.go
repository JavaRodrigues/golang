package main

import (
	"fmt"
)

func main() {
	// Example of type conversions in Go

	// Converting int to float64
	var intVal int = 42
	var floatVal float64 = float64(intVal)
	fmt.Printf("Integer: %d, Float: %f\n", intVal, floatVal)

	// Converting float64 to int
	var anotherFloat float64 = 3.14
	var anotherInt int = int(anotherFloat)
	fmt.Printf("Float: %f, Integer: %d\n", anotherFloat, anotherInt)

	// Converting string to int
	var strVal string = "123"
	var strToInt int
	fmt.Sscanf(strVal, "%d", &strToInt)
	fmt.Printf("String: %s, Integer: %d\n", strVal, strToInt)

	// Converting int to string
	var num int = 456
	var numToStr string = fmt.Sprintf("%d", num)
	fmt.Printf("Integer: %d, String: %s\n", num, numToStr)

	// Converting boolean to string
	var boolVal bool = true
	var boolToStr string = fmt.Sprintf("%t", boolVal)
	fmt.Printf("Boolean: %t, String: %s\n", boolVal, boolToStr)
}