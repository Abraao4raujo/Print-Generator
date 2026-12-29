package main

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
)

// pagina é o conteúdo de uma folha e os desenhos que ela usa. Os desenhos são
// anotados ao colocar: procurar no texto pronto confundiria com o que o usuário digitou.
type pagina struct {
	bytes.Buffer
	desenhos []string
}

func (p *pagina) usar(id string) {
	if !slices.Contains(p.desenhos, id) {
		p.desenhos = append(p.desenhos, id)
	}
}

// colocar desenha a figura id com o centro em (cx, cy).
func (p *pagina) colocar(id string, cx, cy, tam float64) {
	p.usar(id)
	fmt.Fprintf(p, "q %.4f 0 0 %.4f %.2f %.2f cm /%s Do Q\n", tam/100, tam/100, cx-tam/2, cy-tam/2, id)
}

// corPDF transforma "RRGGBB" nos três números que o PDF usa.
func corPDF(hex string) string {
	v, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		panic("cor inválida: " + hex)
	}
	return fmt.Sprintf("%.3f %.3f %.3f", float64(v>>16)/255, float64(v>>8&255)/255, float64(v&255)/255)
}
