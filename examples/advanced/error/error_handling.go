package main

import (
	"errors"
	"fmt"
)

// ErrOperationFailed é um erro sentinela que pode ser reutilizado.
var ErrOperationFailed = errors.New("operation failed")

// Function that simulates an operation that can fail
func riskyOperation() (string, error) {
	// Simulating an error condition
	// Usamos fmt.Errorf com o verbo %w para encapsular o erro original,
	// adicionando mais contexto.
	return "", fmt.Errorf("risky operation failed: %w", ErrOperationFailed)
}

func main() {
	result, err := riskyOperation()
	if err != nil {
		// Handle the error
		fmt.Println("An error occurred:", err)

		// Com errors.Is, podemos verificar se a cadeia de erros contém o nosso erro sentinela.
		if errors.Is(err, ErrOperationFailed) {
			fmt.Println("This was a known operation failure. We can take specific action.")
		}
		return
	}
	fmt.Println("Result:", result)
}
