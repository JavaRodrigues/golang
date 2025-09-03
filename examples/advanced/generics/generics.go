package main

import (
	"cmp"
	"fmt"
)

// Generic function to print elements of a slice
func PrintSlice[T any](s []T) {
	for _, v := range s {
		fmt.Println(v)
	}
}

// Generic function to find the maximum element in a slice
// Retornar (T, bool) é um padrão idiomático em Go para indicar sucesso.
func Max[T cmp.Ordered](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	max := s[0]
	for _, v := range s {
		if v > max {
			max = v
		}
	}
	return max, true
}

// Generic type for a Pair
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

// Function to create a new Pair
func NewPair[K comparable, V any](key K, value V) Pair[K, V] {
	return Pair[K, V]{Key: key, Value: value}
}

func main() {
	// Example usage of PrintSlice
	intSlice := []int{1, 2, 3, 4, 5}
	PrintSlice(intSlice)

	stringSlice := []string{"hello", "world"}
	PrintSlice(stringSlice)

	// Example usage of Max
	if maxInt, ok := Max(intSlice); ok {
		fmt.Println("Max int:", maxInt)
	}

	if maxString, ok := Max([]string{"apple", "banana", "cherry"}); ok {
		fmt.Println("Max string:", maxString)
	}

	// Example usage of Pair
	pair := NewPair("age", 30)
	fmt.Println("Key:", pair.Key, "Value:", pair.Value)
}
