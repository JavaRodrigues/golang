package main

import (
	"fmt"
	"math/rand"
)

func numeroAleatorio() int {
	// A partir do Go 1.20, não é mais necessário fazer o "seed" manualmente.
	return rand.Intn(10)
}

func main() {
	if i := numeroAleatorio(); i > 5 { // tb suportado no switch
		fmt.Println("Ganhou!!!")
	} else {
		fmt.Println("Perdeu!")
	}
}
