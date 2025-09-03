package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

// titulo busca o título de uma URL e o envia para um canal.
func titulo(url string) <-chan string {
	c := make(chan string)
	go func() {
		resp, err := http.Get(url)
		if err != nil {
			// Em caso de erro, a goroutine termina e nada é enviado ao canal.
			// O select principal irá eventualmente sofrer um timeout.
			return
		}
		defer resp.Body.Close()

		html, _ := io.ReadAll(resp.Body)
		r, _ := regexp.Compile("<title>(.*?)<\\/title>")
		submatch := r.FindStringSubmatch(string(html))
		if len(submatch) > 1 {
			c <- submatch[1]
		}
	}()
	return c
}

func oMaisRapido(url1, url2, url3 string) string {
	c1 := titulo(url1)
	c2 := titulo(url2)
	c3 := titulo(url3)

	// estrutura de controle específica para concorrência
	select {
	case t1 := <-c1:
		return t1
	case t2 := <-c2:
		return t2
	case t3 := <-c3:
		return t3
	case <-time.After(1000 * time.Millisecond):
		return "Todos perderam!"
		// default:
		// 	return "Sem resposta ainda!"
	}
}

func main() {
	campeao := oMaisRapido(
		"https://www.youtube.com",
		"https://www.amazon.com",
		"https://www.google.com",
	)
	fmt.Println(campeao)
}
