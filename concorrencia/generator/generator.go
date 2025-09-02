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

func main() {
	t1 := titulo("https://www.cod3r.com.br", "https://www.google.com")
	t2 := titulo("https://www.amazon.com", "https://www.youtube.com")
	fmt.Println("Primeiros:", <-t1, "|", <-t2)
	fmt.Println("Segundos:", <-t1, "|", <-t2)
}
