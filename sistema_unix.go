//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"runtime"
)

func abrir(caminho string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", caminho).Run()
	}
	return exec.Command("xdg-open", caminho).Start()
}

func imprimir(caminho, papel string) error {
	lp, err := exec.LookPath("lp")
	if err != nil {
		return errors.New("comando 'lp' não encontrado (CUPS)")
	}
	return rodarImpressao(lp, "-o", "media="+midiaLP[papel], caminho)
}
