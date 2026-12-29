package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type bingo struct {
	cartelas             int
	modelo               string // horizontal, vertical ou (qualquer outro) quadrado
	cols, rows           int    // 0 = escolher pelo modelo e pela quantidade de números
	semLivre, semNumeros bool
	de, ate              int
	zeros                bool    // 01, 02, 03...
	animais              bool    // desenhos no lugar dos números
	prontas              [][]int // números de cada cartela, linha por linha
}

const casaLivre = math.MinInt

// preparar escolhe o tamanho da cartela e sorteia cartelas todas diferentes.
func (b *bingo) preparar() error {
	if b.de > b.ate {
		b.de, b.ate = b.ate, b.de
	}
	if b.de < 0 {
		return errors.New("o bingo não aceita números negativos")
	}
	total := b.ate - b.de + 1
	if b.cartelas < 1 || b.cartelas > 2000 {
		return errors.New("a quantidade de cartelas deve ser de 1 a 2000")
	}
	if b.cols == 0 {
		// Com poucos números a cartela diminui, senão todo mundo ganharia junto.
		switch b.modelo {
		case "horizontal", "vertical":
			b.cols, b.rows = 5, 2
			if total >= 54 {
				b.cols, b.rows = 9, 3
			} else if total >= 36 {
				b.cols, b.rows = 6, 3
			}
			if b.modelo == "vertical" {
				b.cols, b.rows = b.rows, b.cols
			}
		default:
			b.cols = 3
			if total >= 50 {
				b.cols = 5
			} else if total >= 32 {
				b.cols = 4
			}
			b.rows = b.cols
		}
	}
	if b.cols < 2 || b.rows < 2 || b.cols > 15 || b.rows > 15 {
		return errors.New("o tamanho da cartela vai de 2x2 a 15x15")
	}
	if b.cols*b.rows > total {
		return fmt.Errorf("cartela %dx%d precisa de pelo menos %d %s no bingo", b.cols, b.rows, b.cols*b.rows, b.oQue())
	}

	livre := -1
	if b.cols == b.rows && b.cols%2 == 1 && !b.semLivre {
		livre = b.cols * b.rows / 2
	}
	vistas := map[string]bool{}
	for tentativas := 0; len(b.prontas) < b.cartelas; tentativas++ {
		if tentativas > 1000+b.cartelas*200 {
			return fmt.Errorf("não há combinações para %d cartelas diferentes; use mais %s ou uma cartela menor", b.cartelas, b.oQue())
		}
		c := b.sortearCartela(total, livre)
		if chave := fmt.Sprint(c); !vistas[chave] {
			vistas[chave] = true
			b.prontas = append(b.prontas, c)
		}
	}
	return nil
}

func (b *bingo) numero(v int) string {
	if b.zeros {
		return fmt.Sprintf("%0*d", len(strconv.Itoa(b.ate)), v)
	}
	return strconv.Itoa(v)
}

func (b *bingo) oQue() string {
	if b.animais {
		return "animais"
	}
	return "números"
}

// sortearCartela dá a cada coluna sua faixa (no 5x5 de 75: 1-15, 16-30...), em ordem crescente.
func (b *bingo) sortearCartela(total, livre int) []int {
	c := make([]int, b.cols*b.rows)
	if b.animais { // animal não tem ordem: sorteia entre todos
		todos := make([]int, total)
		for i := range todos {
			todos[i] = b.de + i
		}
		for i := range c {
			j := i + sorteio(total-i)
			todos[i], todos[j] = todos[j], todos[i]
			c[i] = todos[i]
		}
		if livre >= 0 {
			c[livre] = casaLivre
		}
		return c
	}
	for col := 0; col < b.cols; col++ {
		ini, fim := col*total/b.cols, (col+1)*total/b.cols
		faixa := make([]int, fim-ini)
		for i := range faixa {
			faixa[i] = b.de + ini + i
		}
		for i := 0; i < b.rows; i++ {
			j := i + sorteio(len(faixa)-i)
			faixa[i], faixa[j] = faixa[j], faixa[i]
		}
		nums := faixa[:b.rows]
		if livre >= 0 && livre%b.cols == col {
			nums = nums[:b.rows-1]
		}
		slices.Sort(nums)
		k := 0
		for r := 0; r < b.rows; r++ {
			if pos := r*b.cols + col; pos == livre {
				c[pos] = casaLivre
			} else {
				c[pos] = nums[k]
				k++
			}
		}
	}
	return c
}

// paginas desenha as folhas de cartelas, com pontilhado para recortar.
func (b *bingo) paginas(porFolha int, pw, ph float64, linhas bool, t *tema, cabecalho string) []*pagina {
	const titulo, rodape = 0.8, 0.4 // alturas em relação ao lado da casa
	faixa := 0.0                    // título do tema ou personalizado, acima do BINGO
	if cabecalho != "" {
		faixa = math.Min(0.9, float64(b.cols)*0.2)
	}
	topo := titulo + faixa
	m, folga := margemMM*mm, 6*mm
	const respiro = 2 * mm // branco em volta da cartela, sobre a estampa
	if t != nil {
		folga = 11 * mm
	}
	W, H := pw-2*m, ph-2*m
	var nc, nr int
	lado := 0.0
	for c := 1; c <= porFolha; c++ {
		r := (porFolha + c - 1) / c
		l := math.Min((W/float64(c)-folga)/float64(b.cols), (H/float64(r)-folga)/(float64(b.rows)+topo+rodape))
		if l > lado {
			nc, nr, lado = c, r, l
		}
	}
	menor := 5 * mm // casa menor que isso não dá para ler nem marcar
	if b.animais {
		menor = 9 * mm
	}
	if lado < menor {
		return nil
	}

	largNum := largura(b.numero(b.ate))
	fonte := math.Min(lado*0.55, lado*0.8*1000/float64(largNum))
	var pags []*pagina
	for ini := 0; ini < len(b.prontas); ini += porFolha {
		out := &pagina{}
		if t != nil {
			t.forrar(out, pw, ph)
		}
		if linhas {
			out.WriteString(t.pontilhado())
			for c := 0; c <= nc; c++ {
				x := m + float64(c)*W/float64(nc)
				fmt.Fprintf(out, "%.2f %.2f m %.2f %.2f l\n", x, m, x, ph-m)
			}
			for r := 0; r <= nr; r++ {
				y := m + float64(r)*H/float64(nr)
				fmt.Fprintf(out, "%.2f %.2f m %.2f %.2f l\n", m, y, pw-m, y)
			}
			out.WriteString("S [] 0 d\n")
		}
		for i := ini; i < min(ini+porFolha, len(b.prontas)); i++ {
			larg, alt := lado*float64(b.cols), lado*float64(b.rows)
			slot := i - ini
			x := m + (float64(slot%nc)+0.5)*W/float64(nc) - larg/2
			alto := ph - m - (float64(slot/nc)+0.5)*H/float64(nr) + (alt+lado*(topo+rodape))/2
			y := alto - lado*topo - alt // base da grade

			if t != nil {
				placa(out, x-respiro, y-lado*rodape-respiro, larg+2*respiro, alt+lado*(topo+rodape)+2*respiro)
			}
			corFaixa, corTitulo, corBorda, corCab := "D9D9D9", "000000", "000000", "000000"
			if t != nil {
				corFaixa, corTitulo, corBorda, corCab = t.cores[0], "FFFFFF", t.cores[0], t.cores[1]
			}
			if cabecalho != "" {
				cy := y + alt + lado*(titulo+faixa/2)
				fonteCab := math.Min(lado*faixa*0.75, larg*0.96*1000/float64(max(largura(cabecalho), 1)))
				escrever(out, cabecalho, fonteCab, x+larg/2, cy, corCab)
			}
			fmt.Fprintf(out, "%s rg %s RG 1.2 w %.2f %.2f %.2f %.2f re B\n", corPDF(corFaixa), corPDF(corBorda), x, y+alt, larg, lado*titulo)
			if b.cols == 5 {
				for c, l := range "BINGO" {
					escrever(out, string(l), lado*0.6, x+(float64(c)+0.5)*lado, y+alt+lado*titulo/2, corTitulo)
				}
			} else {
				escrever(out, "BINGO", lado*0.6, x+larg/2, y+alt+lado*titulo/2, corTitulo)
			}
			for pos, v := range b.prontas[i] {
				cx, cy := x+float64(pos%b.cols)*lado, y+alt-float64(pos/b.cols+1)*lado
				fundo := "FFFFFF"
				if t != nil && (pos%b.cols+pos/b.cols)%2 == 1 {
					fundo = t.fundo
				}
				fmt.Fprintf(out, "%s rg %.2f %.2f %.2f %.2f re B\n", corPDF(fundo), cx, cy, lado, lado)
				switch {
				case v == casaLivre:
					escrever(out, "LIVRE", lado*0.26, cx+lado/2, cy+lado/2, corBorda)
				case b.animais:
					out.colocar(idAnimal(v-1), cx+lado/2, cy+lado/2, lado*0.92)
				default:
					escrever(out, b.numero(v), fonte, cx+lado/2, cy+lado/2, "000000")
				}
			}
			escrever(out, fmt.Sprintf("Cartela %d", i+1), math.Min(lado*0.24, 4*mm), x+larg/2, y-lado*rodape*0.6, "000000")
		}
		pags = append(pags, out)
	}
	return pags
}

// confunde diz se o número pode ser lido de cabeça para baixo (6/9, 68/89...).
func confunde(s string) bool {
	return strings.Trim(s, "0689") == "" && strings.ContainsAny(s, "69")
}
