package main

import (
	"fmt"
	"strconv"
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
	// strconv.Atoi é a forma idiomática de converter uma string para um int.
	// É crucial tratar o erro que pode ocorrer.
	strToInt, err := strconv.Atoi(strVal)
	if err != nil {
		fmt.Println("Erro ao converter string para int:", err)
	} else {
		fmt.Printf("String: %s, Integer: %d\n", strVal, strToInt)
	}

	// Converting int to string
	var num int = 456
	// strconv.Itoa é a forma idiomática para converter um inteiro para string.
	var numToStr string = strconv.Itoa(num)
	fmt.Printf("Integer: %d, String: %s\n", num, numToStr)

	// Converting boolean to string
	var boolVal bool = true
	// strconv.FormatBool é a forma idiomática para converter um booleano para string.
	var boolToStr string = strconv.FormatBool(boolVal)
	fmt.Printf("Boolean: %t, String: %s\n", boolVal, boolToStr)
}
