package main

import (
	"fmt"
	"testing"
)

func TestBingo(t *testing.T) {
	casos := []struct {
		cmd                               string
		cartelas, cols, rows, ate, folhas int
	}{
		{"a4 bingo", 20, 5, 5, 75, 6},
		{"a4 bingo 90 cartelas 40", 40, 5, 5, 90, 11},
		{"a4 bingo 75 30 cartelas pp 2", 30, 5, 5, 75, 16},
		{"a4 30 cartelas bingo 1-90", 30, 5, 5, 90, 9},
		{"a4 bingo 75 horizontal", 20, 9, 3, 75, 6},
		{"a4 bingo retângulo vertical", 20, 3, 9, 75, 6},
		{"a4 bingo 60 4x6 cartelas 1", 1, 4, 6, 60, 2},
		{"a4 bingo 40", 20, 4, 4, 40, 6},
		{"a4 bingo 20 sem livre", 20, 3, 3, 20, 6},
		{"a4 bingo sem números", 20, 5, 5, 75, 5},
		{"a4 bingo 90 cards 40 perpage 2", 40, 5, 5, 90, 21},
		{"a4 bingo 75 30 cards square", 30, 5, 5, 75, 9},
		{"a4 bingo 1-90 cards40 perpage2 nonumbers", 40, 5, 5, 90, 20},
		{"a4 bingo 20 nofree nolines", 20, 3, 3, 20, 6},
		{"a4 bingo vertical", 20, 3, 9, 75, 6},
		{"a4 bingo rectangle", 20, 9, 3, 75, 6},
		{"a3 bingo 200 cartelas 500", 500, 5, 5, 200, 65},
	}
	for _, c := range casos {
		o, itens, err := interpretar(c.cmd)
		if err != nil {
			t.Errorf("%s: %v", c.cmd, err)
			continue
		}
		b := o.bingo
		_, folhas, err := gerarPDF(o, itens)
		if err != nil || b.cartelas != c.cartelas || b.cols != c.cols || b.rows != c.rows || b.ate != c.ate || folhas != c.folhas {
			t.Errorf("%s: %d cartelas %dx%d ate %d, %d folhas, err %v", c.cmd, b.cartelas, b.cols, b.rows, b.ate, folhas, err)
		}
		vistas := map[string]bool{}
		for _, cart := range b.prontas {
			if k := fmt.Sprint(cart); vistas[k] {
				t.Errorf("%s: cartela repetida", c.cmd)
			} else {
				vistas[k] = true
			}
			nums := map[int]bool{}
			for _, v := range cart {
				if nums[v] || v != casaLivre && (v < b.de || v > b.ate) {
					t.Errorf("%s: numero invalido ou repetido %d", c.cmd, v)
				}
				nums[v] = true
			}
		}
	}
	for _, cmd := range []string{"a4 bingo 5", "a4 bingo 9 sem livre", "a4 bingo 20 5x5", "a4 bingo 0x3", "a4 1-10 vertical", "a4 bingo cartelas 0"} {
		if _, _, err := interpretar(cmd); err == nil {
			t.Errorf("%s: devia dar erro", cmd)
		} else {
			t.Log(cmd, "=>", err)
		}
	}
	if o, itens, err := interpretar("a4 horizontal 1-20"); err != nil || !o.deitado || len(itens) != 20 {
		t.Error("horizontal fora do bingo devia deitar a folha")
	}
}

func TestComandos(t *testing.T) {
	for cmd, n := range map[string]int{
		"a4 1-100": 100, "a4 1 to 100 shuffle": 100, "a3 names 40": 40, "a4 letters": 26,
		"a4 list Ana, Bia, Caio": 3, "a5 landscape 1-20 zeros nolines": 20, "print a3 -name -aleatory": 50,
		"a4 0 a 100 misturar": 101, "a3 nomes 40": 40, "a5 deitado 1-20 zeros sem linhas": 20,
	} {
		if _, itens, err := interpretar(cmd); err != nil || len(itens) != n {
			t.Errorf("%s: %d itens, err %v", cmd, len(itens), err)
		}
	}
	o, itens, _ := interpretar("a5 landscape 1-20 zeros nolines perpage 5")
	if !o.deitado || o.linhas || !o.zeros || o.pp != 5 || itens[0] != "01" {
		t.Errorf("opcoes erradas: %+v", o)
	}
	if o, _, _ := interpretar("a4 bingo nofree"); !o.bingo.semLivre {
		t.Error("nofree ignorado")
	}
}
