package main

import "fmt"

type esportivo interface {
	ligarTurbo()
}

type luxuoso interface {
	fazerBaliza()
}

type esportivoLuxuoso interface {
	esportivo
	luxuoso
	// pode adicionar mais métodos
}

type BMW7 struct{}

func (b BMW7) ligarTurbo() {
	fmt.Println("Turbo...")
}

func (b BMW7) fazerBaliza() {
	fmt.Println("Baliza...")
}

func main() {
	var b esportivoLuxuoso = BMW7{}
	b.ligarTurbo()
	b.fazerBaliza()
}
