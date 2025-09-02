package main

import (
	"fmt"
	"time"
)

func main() {
	messages := make(chan string, 2)

	// Inicia uma goroutine para o remetente
	go sender(messages)

	// Loop para receber mensagens do canal
	timeout := time.After(5 * time.Second) // Aumentado para 5 segundos
	for {
		select {
		case msg, ok := <-messages:
			if !ok {
				fmt.Println("Channel closed. Exiting.")
				return
			}
			fmt.Println("Received:", msg)
		case <-timeout:
			fmt.Println("Timeout: No more messages expected")
			return
		}
	}
}

func sender(messages chan string) {
	defer close(messages)

	// Envia a primeira mensagem
	messages <- "First message"
	fmt.Println("Sent: First message")

	// Reduz o tempo de espera para 2 segundos
	time.Sleep(2 * time.Second)

	// Envia a segunda mensagem
	messages <- "Second message"
	fmt.Println("Sent: Second message")
}
