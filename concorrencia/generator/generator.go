package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sync"
)

// titleRegex é uma expressão regular compilada para extrair títulos de HTML.
// Usar MustCompile é eficiente aqui, pois a compilação ocorre apenas uma vez.
var titleRegex = regexp.MustCompile("<title>(.*?)<\\/title>")

// Google I/O 2012 - Go Concurrency Patterns

// <-chan - canal somente-leitura
func titulo(urls ...string) <-chan string {
	c := make(chan string)
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()

			resp, err := http.Get(url)
			if err != nil {
				fmt.Printf("Erro ao acessar %s: %v\n", url, err)
				return
			}
			defer resp.Body.Close()

			html, err := io.ReadAll(resp.Body)
			if err != nil {
				fmt.Printf("Erro ao ler o corpo de %s: %v\n", url, err)
				return
			}

			submatch := titleRegex.FindStringSubmatch(string(html))
			if len(submatch) > 1 {
				c <- submatch[1]
			}
		}(url)
	}

	go func() {
		wg.Wait()
		close(c)
	}()

	return c
}

// fanIn (ou multiplexador) é um padrão de concorrência para combinar múltiplos
// canais em um só. Esta versão é robusta e evita deadlocks.
func fanIn(canais ...<-chan string) <-chan string {
	var wg sync.WaitGroup
	out := make(chan string)

	// A função 'output' lê de um canal de entrada e envia para o canal de saída.
	output := func(c <-chan string) {
		for n := range c {
			out <- n
		}
		wg.Done()
	}

	wg.Add(len(canais))
	for _, c := range canais {
		go output(c)
	}

	// Inicia uma goroutine para fechar o canal de saída 'out' depois que todas
	// as goroutines de 'output' terminarem.
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func main() {
	t1 := titulo("https://www.cod3r.com.br", "https://www.google.com")
	t2 := titulo("https://www.amazon.com", "https://www.youtube.com")

	// Unimos os canais para consumir os resultados à medida que chegam.
	c := fanIn(t1, t2)

	// Usar 'for range' em um canal é a forma segura de consumir todos os valores
	// até que ele seja fechado, evitando deadlocks.
	for titulo := range c {
		fmt.Println("Título recebido:", titulo)
	}
}
