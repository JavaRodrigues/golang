package main

import (
	"fmt"
	"sync"
)

func sayHello(wg *sync.WaitGroup) {
	// Garante que 'Done' seja chamado quando a função terminar.
	defer wg.Done()
	fmt.Println("Hello from Goroutine!")
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1) // Informa ao WaitGroup que estamos esperando por uma goroutine.

	// Starting a goroutine
	go sayHello(&wg)

	// Espera até que a goroutine chame 'wg.Done()'.
	wg.Wait()
	fmt.Println("Main function finished.")
}
