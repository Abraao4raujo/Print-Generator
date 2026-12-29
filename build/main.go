// Gera os executáveis de todos os sistemas em dist/. Uso: go run ./build
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	erros := make(chan string, 6)
	vagas := make(chan struct{}, 3) // no máximo 3 ao mesmo tempo
	for _, alvo := range strings.Fields("windows/amd64 windows/arm64 darwin/amd64 darwin/arm64 linux/amd64 linux/arm64") {
		wg.Go(func() {
			vagas <- struct{}{}
			defer func() { <-vagas }()
			sistema, arq, _ := strings.Cut(alvo, "/")
			nome := "dist/imprime-" + sistema + "-" + arq
			if sistema == "windows" {
				nome += ".exe"
			}
			cmd := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-ldflags=-s -w", "-o", nome, ".")
			cmd.Env = append(os.Environ(), "GOOS="+sistema, "GOARCH="+arq, "CGO_ENABLED=0")
			if saida, err := cmd.CombinedOutput(); err != nil {
				erros <- fmt.Sprintf("%s: %v\n%s", alvo, err, saida)
				return
			}
			fmt.Println("ok", nome)
		})
	}
	wg.Wait()
	close(erros)
	falhou := false
	for e := range erros {
		falhou = true
		fmt.Fprintln(os.Stderr, "FALHOU", e)
	}
	if falhou {
		os.Exit(1)
	}
}
