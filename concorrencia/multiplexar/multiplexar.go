package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sync"
)

// titleRegex é uma expressão regular compilada para extrair títulos de HTML.
var titleRegex = regexp.MustCompile("<title>(.*?)<\\/title>")

// titulo busca os títulos das URLs de forma concorrente.
func titulo(urls ...string) <-chan string {
	c := make(chan string)
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()

			resp, err := http.Get(url)
			if err != nil {
				// Em um programa real, seria melhor logar o erro.
				return
			}
			defer resp.Body.Close()

			html, err := io.ReadAll(resp.Body)
			if err != nil {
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

// fanIn (ou multiplexador) combina múltiplos canais em um só de forma robusta.
func fanIn(canais ...<-chan string) <-chan string {
	var wg sync.WaitGroup
	out := make(chan string)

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

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func main() {
	c := fanIn(titulo("https://www.cod3r.com.br", "https://www.google.com"), titulo("https://www.amazon.com", "https://www.youtube.com"))
	for t := range c {
		fmt.Println(t)
	}
}
