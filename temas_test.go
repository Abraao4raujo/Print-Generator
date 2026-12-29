package main

import (
	"bytes"
	"testing"
)

func TestTemasEAnimais(t *testing.T) {
	for _, tm := range temas {
		for _, nome := range tm.nomes {
			for _, cmd := range []string{"a4 1-100", "a3 names 40", "a4 bingo", "a5 bingo vertical", "a4 bingo animals", "a4 animals", "a3 landscape 1-50 nolines"} {
				o, itens, err := interpretar(cmd + " -theme " + nome)
				if err != nil || o.tema == nil {
					t.Fatalf("%s %s: %v", cmd, nome, err)
				}
				pdf, _, err := gerarPDF(o, itens)
				if err != nil || !bytes.Contains(pdf, []byte("/F"+tm.nomes[0]+" ")) {
					t.Errorf("%s %s: sem estampa, err %v", cmd, nome, err)
				}
			}
		}
	}
	for i := range animais { // toda imagem precisa existir e ser válida
		objetosAnimal(idAnimal(i), 1)
	}
	o, itens, err := interpretar("a4 bingo 20 animals cards 30")
	if err != nil || len(itens) != 20 || o.bingo.cartelas != 30 || o.bingo.cols != 3 {
		t.Errorf("bingo de animais errado: %v", err)
	}
	for _, c := range o.bingo.prontas {
		vistos := map[int]bool{}
		for _, v := range c {
			if vistos[v] || v != casaLivre && (v < 1 || v > 20) {
				t.Errorf("animal repetido ou inválido: %v", c)
			}
			vistos[v] = true
		}
	}
	for _, cmd := range []string{"a4 bingo -theme ano novo", "a4 1-10 theme new year shuffle", "a4 1-10 -theme Réveillon"} {
		if o, _, err := interpretar(cmd); err != nil || o.tema.nomes[0] != "newyear" {
			t.Errorf("%s: %v", cmd, err)
		}
	}
	if o, _, _ := interpretar("a4 1-10"); o.tema != nil || o.animais {
		t.Error("sem pedir, não pode ter tema nem animais")
	}
	for _, cmd := range []string{"a4 1-10 theme banana", "a4 bingo -theme easter", "a4 1-9 -theme halloween", "a4 1-9 -theme junina", "a4 1-10 -theme", "a4 animals 25", "a4 names animals", "a4 bingo animals 6x6"} {
		if _, _, err := interpretar(cmd); err == nil {
			t.Errorf("%s: devia dar erro", cmd)
		} else {
			t.Log(cmd, "=>", err)
		}
	}
}
