package main

import (
	"fmt"
	"time"
)

func main() {
	// Cria um canal com buffer para até 2 mensagens.
	messages := make(chan string, 2)

	// Inicia uma goroutine para o remetente.
	go sender(messages)

	// Loop para receber mensagens do canal.
	for {
		select {
		case msg, ok := <-messages:
			if !ok {
				// O canal foi fechado e não há mais mensagens.
				fmt.Println("Channel closed. Exiting.")
				return
			}
			fmt.Println("Received:", msg)
		case <-time.After(3 * time.Second):
			// Se nenhuma mensagem for recebida por 3 segundos, este caso é selecionado.
			fmt.Println("Timeout: No message received")
			return
		}
	}
}

func sender(messages chan string) {
	// Garante que o canal seja fechado quando o remetente terminar.
	defer close(messages)

	// Envia a primeira mensagem.
	messages <- "First message"
	fmt.Println("Sent: First message")

	// Espera por 4 segundos, que é mais longo que o timeout do receptor.
	time.Sleep(4 * time.Second)

	// Esta mensagem provavelmente não será recebida porque a função main atingirá o timeout.
	messages <- "Second message"
	fmt.Println("Sent: Second message")
}


