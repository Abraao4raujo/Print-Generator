//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

var shellExecute = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")

// executar pede ao Windows para abrir/imprimir o arquivo com o programa padrão.
func executar(verbo, caminho string) error {
	v, _ := syscall.UTF16PtrFromString(verbo)
	c, _ := syscall.UTF16PtrFromString(caminho)
	r, _, _ := shellExecute.Call(0, uintptr(unsafe.Pointer(v)), uintptr(unsafe.Pointer(c)), 0, 0, 1)
	if r <= 32 {
		return errors.New("nenhum programa do Windows aceitou " + verbo + " este PDF")
	}
	return nil
}

func abrir(caminho string) error { return executar("open", caminho) }

func acharSumatra() string {
	if p, err := exec.LookPath("SumatraPDF"); err == nil {
		return p
	}
	for _, p := range []string{
		filepath.Join(os.Getenv("LOCALAPPDATA"), `SumatraPDF\SumatraPDF.exe`),
		`C:\Program Files\SumatraPDF\SumatraPDF.exe`,
		`C:\Program Files (x86)\SumatraPDF\SumatraPDF.exe`,
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func imprimir(caminho, _ string) error {
	if s := acharSumatra(); s != "" { // imprime em silêncio, sem abrir janela
		return rodarImpressao(s, "-print-to-default", "-print-settings", "noscale", "-silent", caminho)
	}
	if err := executar("print", caminho); err != nil { // leitor de PDF padrão (Acrobat etc.)
		return errors.New("o leitor de PDF padrão não aceita imprimir direto; " +
			"instale o SumatraPDF (gratuito) ou imprima pelo PDF aberto")
	}
	return nil
}
