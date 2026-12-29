// imprime - gera folhas prontas para imprimir direto do terminal.
//
//	print a4 0-100
//	print a3 names 40
//	print a4 1-100 shuffle -y
//
// Só biblioteca padrão do Go: sem internet, sem dependências.
package main

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const ajuda = `uso: print <papel> <o que imprimir> [opções]

  print a4 1-100              números de 1 a 100
  print a4 1-100 shuffle      em ordem aleatória
  print a3 names 40           40 nomes aleatórios
  print a4 letters            A a Z
  print a4 list Ana, Bia, Caio
  print a4 animals            24 animais ilustrados
  print a4 bingo              75 números, 20 cartelas + números para sortear
  print a4 bingo animals      bingo com animais

papel:   a3  a4  a5  letter  legal  oficio     (padrão: a4)

opções:
  shuffle       embaralha
  zeros         01, 02, 03...
  landscape     folha deitada
  nolines       sem o pontilhado de recorte
  perpage 50    quantos por folha
  -theme natal    folha com estampa de Natal (ou christmas)
  -theme anonovo  estampa de Ano Novo (ou newyear, reveillon)
  -theme ARQ.jpg  estampa própria a partir de uma imagem JPG ou PNG
  -title "Texto"  título no topo da folha (ou das cartelas de bingo)

bingo:
  print a4 bingo 90 cards 40    números de 1 a 90, 40 cartelas
  square / horizontal / vertical / 4x6     modelo da cartela (padrão: square)
  nofree        sem a casa LIVRE no meio
  nonumbers     só as cartelas, sem os números para sortear
  perpage 2     cartelas por folha

  -y            imprime direto, sem mostrar o PDF nem perguntar
  -v            só mostra o PDF, não imprime
  -o ARQ.pdf    só salva o PDF nesse arquivo

Se "print" abrir outro programa neste terminal, use "imprime": é o mesmo comando.
`

const (
	margemMM    = 8.0
	maiorNumero = 999_999_999
	maxPorFolha = 1000
	mm          = 72 / 25.4 // pontos por milímetro
)

var papeis = map[string][2]float64{
	"a3": {297, 420}, "a4": {210, 297}, "a5": {148, 210}, "carta": {216, 279},
	"letter": {216, 279}, "oficio": {216, 330}, "legal": {216, 356},
}

var midiaLP = map[string]string{
	"a3": "A3", "a4": "A4", "a5": "A5", "carta": "Letter", "letter": "Letter",
	"legal": "Legal", "oficio": "Custom.216x330mm",
}

var prenomes = strings.Fields(`Ana Bruno Carla Daniel Eduarda Felipe Gabriela Henrique Isabela João Larissa Lucas
Mariana Matheus Natália Otávio Paula Rafael Sofia Thiago Vitória Arthur Beatriz Caio
Débora Enzo Fernanda Gustavo Helena Igor Júlia Kauã Letícia Miguel Nicole Pedro Rebeca
Samuel Tatiane Vinícius Yasmin Alice Bernardo Camila Davi Elisa Fábio Giovana Heitor
Íris Juliano Laura Marcos Nina Olívia Patrícia Renato Sara Tomás Valentina Wagner Lívia
Diego Bianca André Cecília Rodrigo Manuela Leonardo Clara`)

var sobrenomes = strings.Fields(`Silva Santos Oliveira Souza Lima Pereira Costa Rodrigues Almeida Nascimento Carvalho
Araújo Ribeiro Martins Rocha Gomes Barbosa Moreira Freitas Teixeira Mendes Cardoso
Ramos Dias Castro Moura Pinto Campos Vieira Monteiro Lopes Farias Batista Correia
Nunes Melo`)

// Largura de cada caractere da Helvetica-Bold (ASCII 32..126), em milésimos do tamanho da fonte.
var larguras = []int{
	278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556,
	333, 333, 584, 584, 584, 611, 975,
	722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611, 833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611,
	333, 278, 333, 584, 556, 333,
	556, 611, 556, 611, 556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611, 611, 611, 389, 556, 333, 611, 556, 778, 556, 556, 500,
	389, 280, 389, 584,
}

// Letras acentuadas -> letra sem acento (para entender comandos e medir texto).
var tiraAcento = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c", "ñ", "n",
	"Á", "A", "À", "A", "Â", "A", "Ã", "A", "Ä", "A", "É", "E", "È", "E", "Ê", "E", "Ë", "E",
	"Í", "I", "Ì", "I", "Î", "I", "Ï", "I", "Ó", "O", "Ò", "O", "Ô", "O", "Õ", "O", "Ö", "O",
	"Ú", "U", "Ù", "U", "Û", "U", "Ü", "U", "Ç", "C", "Ñ", "N",
)

func semAcento(s string) string { return strings.ToLower(tiraAcento.Replace(s)) }

// winAnsi traz os sinais comuns em texto colado do Word ou WhatsApp que ficam
// fora do Latin-1: código no PDF e largura na Helvetica-Bold.
var winAnsi = map[rune]struct {
	codigo  byte
	largura int
}{
	'€': {0x80, 556}, '‚': {0x82, 278}, 'ƒ': {0x83, 556}, '„': {0x84, 500}, '…': {0x85, 1000},
	'†': {0x86, 556}, '‡': {0x87, 556}, 'ˆ': {0x88, 333}, '‰': {0x89, 1000}, 'Š': {0x8A, 667},
	'‹': {0x8B, 333}, 'Œ': {0x8C, 1000}, 'Ž': {0x8E, 611}, '‘': {0x91, 278}, '’': {0x92, 278},
	'“': {0x93, 500}, '”': {0x94, 500}, '•': {0x95, 350}, '–': {0x96, 556}, '—': {0x97, 1000},
	'˜': {0x98, 333}, '™': {0x99, 1000}, 'š': {0x9A, 556}, '›': {0x9B, 333}, 'œ': {0x9C, 944},
	'ž': {0x9E, 500}, 'Ÿ': {0x9F, 667},
}

func largura(s string) int {
	total := 0
	for _, r := range tiraAcento.Replace(s) {
		if r >= 32 && r <= 126 {
			total += larguras[r-32]
		} else if w, ok := winAnsi[r]; ok {
			total += w.largura
		} else {
			total += 611
		}
	}
	return total
}

func sorteio(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err)
	}
	return int(v.Int64())
}

func embaralhar(a []string) {
	for i := len(a) - 1; i > 0; i-- {
		j := sorteio(i + 1)
		a[i], a[j] = a[j], a[i]
	}
}

// ---------- interpretar o comando ----------

type opcoes struct {
	papel                            string
	deitado, linhas, misturar, zeros bool
	pp                               int
	bingo                            *bingo
	animais                          bool
	tema                             *tema
	titulo                           string
}

var (
	reLista     = regexp.MustCompile(`(?i)(^|\s)-*(lista|list)\b:?`)
	reIntervalo = regexp.MustCompile(`(^|[^\w-])(-?\d+)(?:\s*(?:-|\.\.)\s*|\s+(?:a|ate|to)\s+)(-?\d+)\b`)
	reSemLinhas = regexp.MustCompile(`sem[\s-]*linhas?`)
	rePP        = regexp.MustCompile(`\b(?:pp|perpage)\s*(\d+)`)
	reNegativo  = regexp.MustCompile(`^-\d`)
	reIntTok    = regexp.MustCompile(`^(-?\d+)~(-?\d+)$`)
	reSemOpcao  = regexp.MustCompile(`\bsem[\s-]+(livre|numeros?)\b`)
	reCartelas  = regexp.MustCompile(`\b(?:cartela|card)s?\s*(\d+)(\s|$)`)
	reCartelas2 = regexp.MustCompile(`(^|\s)(\d+)\s+(?:cartela|card)s?\b`)
	reCartTok   = regexp.MustCompile(`^cartelas(\d+)$`)
	reTema      = regexp.MustCompile(`\b(?:theme|tema)[\s:=]+(ano\s+novo|new\s+year|\w+)`)
	reTemaTok   = regexp.MustCompile(`^theme:(\w+)$`)
	reTamanho   = regexp.MustCompile(`^(\d+)x(\d+)$`)
	rePPTok     = regexp.MustCompile(`^pp(\d+)$`)
	reSeparador = regexp.MustCompile(`[,;\n]`)
)

func em(t string, lista ...string) bool {
	for _, x := range lista {
		if t == x {
			return true
		}
	}
	return false
}

func interpretar(texto string) (opcoes, []string, error) {
	o := opcoes{papel: "a4", linhas: true}
	modo := ""
	n, de, ate := -1, 0, 0
	temIntervalo := false
	var lista []string

	if m := reLista.FindStringIndex(texto); m != nil {
		for _, s := range reSeparador.Split(texto[m[1]:], -1) {
			if s = strings.TrimSpace(s); s != "" {
				lista = append(lista, s)
			}
		}
		if len(lista) == 0 {
			return o, nil, errors.New("escreva os itens depois de list, separados por vírgula")
		}
		texto = texto[:m[0]]
		modo = "lista"
	}

	t := strings.NewReplacer("–", "-", "—", "-").Replace(semAcento(texto)) // traço colado do Word
	t = reTema.ReplaceAllStringFunc(t, func(s string) string {
		return " theme:" + strings.Join(strings.Fields(reTema.FindStringSubmatch(s)[1]), "") + " "
	})
	t = reIntervalo.ReplaceAllString(t, "$1$2~$3")
	t = reSemLinhas.ReplaceAllString(t, "semlinhas")
	t = rePP.ReplaceAllString(t, "pp$1")
	t = reSemOpcao.ReplaceAllString(t, "sem$1")
	if reCartelas.MatchString(t) {
		t = reCartelas.ReplaceAllString(t, "cartelas$1 ")
	} else {
		t = reCartelas2.ReplaceAllString(t, "$1 cartelas$2")
	}
	b := bingo{cartelas: 20}
	soBingo := "" // primeira opção usada que só existe no bingo
	horizontal := false

	for _, tok := range strings.Fields(t) {
		if !reNegativo.MatchString(tok) { // "-names" vale "names", mas -10 é menos dez
			tok = strings.TrimLeft(tok, "-")
		}
		tok = strings.TrimSuffix(tok, ":")
		var r []string
		switch {
		case em(tok, "print", "imprime", "imprimir", ""):
		case papeis[tok] != [2]float64{}:
			o.papel = tok
		case func() bool { r = reIntTok.FindStringSubmatch(tok); return r != nil }():
			var err1, err2 error
			de, err1 = strconv.Atoi(r[1])
			ate, err2 = strconv.Atoi(r[2])
			if err1 != nil || err2 != nil || max(abs(de), abs(ate)) > maiorNumero {
				return o, nil, fmt.Errorf("use números de até %d", maiorNumero)
			}
			temIntervalo = true
		case func() bool { _, err := strconv.Atoi(tok); return err == nil }():
			if n, _ = strconv.Atoi(tok); n < 1 {
				return o, nil, fmt.Errorf("a quantidade precisa ser pelo menos 1 (você pediu %d)", n)
			}
		case func() bool { r = rePPTok.FindStringSubmatch(tok); return r != nil }():
			if o.pp, _ = strconv.Atoi(r[1]); o.pp < 1 || o.pp > maxPorFolha {
				return o, nil, fmt.Errorf("perpage vai de 1 a %d", maxPorFolha)
			}
		case tok == "bingo":
			modo = "bingo"
		case em(tok, "animals", "animal", "animais", "bichos"):
			o.animais = true
		case func() bool { r = reTemaTok.FindStringSubmatch(tok); return r != nil }():
			if o.tema = acharTema(r[1]); o.tema == nil {
				return o, nil, fmt.Errorf("não conheço o tema %q; os temas são: %s", r[1], listaTemas())
			}
		case em(tok, "theme", "tema"):
			return o, nil, errors.New("diga o tema, ex.: -theme christmas; os temas são: " + listaTemas())
		case func() bool { r = reCartTok.FindStringSubmatch(tok); return r != nil }():
			b.cartelas, _ = strconv.Atoi(r[1])
			soBingo = tok
		case func() bool { r = reTamanho.FindStringSubmatch(tok); return r != nil }():
			b.cols, _ = strconv.Atoi(r[1])
			b.rows, _ = strconv.Atoi(r[2])
			if b.cols == 0 {
				return o, nil, errors.New("o tamanho da cartela vai de 2x2 a 15x15")
			}
			soBingo = tok
		case em(tok, "square", "quadrado", "quadrada", "vertical"):
			b.modelo = tok // tudo que não é horizontal ou vertical vira quadrado
			soBingo = tok
		case em(tok, "rectangle", "retangulo", "retangular"):
			if b.modelo == "" {
				b.modelo = "horizontal"
			}
			soBingo = tok
		case tok == "horizontal": // no bingo é o modelo da cartela; fora dele, a folha deitada
			horizontal = true
		case em(tok, "nofree", "semlivre"):
			b.semLivre = true
			soBingo = tok
		case em(tok, "nonumbers", "semnumero", "semnumeros"):
			b.semNumeros = true
			soBingo = tok
		case em(tok, "nomes", "nome", "names", "name"):
			modo = "nomes"
		case em(tok, "letras", "letra", "letters", "abc"):
			modo = "letras"
		case em(tok, "misturar", "misturado", "embaralhar", "aleatorio", "aleatorios", "aleatory", "random", "shuffle"):
			o.misturar = true
		case em(tok, "deitado", "paisagem", "landscape"):
			o.deitado = true
		case em(tok, "semlinhas", "nolines"):
			o.linhas = false
		case em(tok, "zeros", "zero"):
			o.zeros = true
		default:
			return o, nil, fmt.Errorf("não entendi %q (veja as opções com: print -h)", tok)
		}
	}

	if modo != "bingo" {
		if soBingo != "" {
			return o, nil, fmt.Errorf("%q só funciona no bingo, ex.: print a4 bingo 75 cards 30", soBingo)
		}
		o.deitado = o.deitado || horizontal
	}

	if o.animais {
		if modo != "" && modo != "bingo" || temIntervalo {
			return o, nil, errors.New("animals funciona sozinho ou com o bingo, ex.: print a4 bingo animals")
		}
		if n > len(animais) {
			return o, nil, fmt.Errorf("dá para usar de 1 a %d animais", len(animais))
		}
		if n < 0 {
			n = len(animais)
		}
		if modo == "" {
			modo = "animals"
		}
		b.animais = true
	}

	var itens []string
	switch modo {
	case "animals":
		for _, a := range animais[:n] {
			itens = append(itens, a.nome)
		}
	case "bingo":
		if horizontal {
			b.modelo = "horizontal"
		}
		b.de, b.ate = 1, 75
		if temIntervalo {
			b.de, b.ate = de, ate
		} else if n >= 0 {
			b.ate = n
		}
		if abs(b.ate-b.de) >= 5000 {
			return o, nil, errors.New("máximo de 5000 números")
		}
		if err := b.preparar(); err != nil {
			return o, nil, err
		}
		b.zeros = o.zeros
		o.bingo = &b
		for v := b.de; v <= b.ate; v++ {
			if o.animais {
				itens = append(itens, animais[v-1].nome)
			} else {
				itens = append(itens, b.numero(v))
			}
		}
	case "lista":
		itens = lista
	case "nomes":
		if n < 0 {
			n = 50
		}
		var err error
		if itens, err = nomesAleatorios(n); err != nil {
			return o, nil, err
		}
	case "letras":
		if n < 0 || n > 26 {
			n = 26
		}
		for i := 0; i < n; i++ {
			itens = append(itens, string(rune('A'+i)))
		}
	default:
		if !temIntervalo {
			if n < 0 {
				return o, nil, errors.New("diga o que imprimir, ex.: print a4 1-100")
			}
			de, ate = 1, n
		}
		if abs(ate-de) >= 5000 {
			return o, nil, errors.New("máximo de 5000 números")
		}
		passo := 1
		if de > ate {
			passo = -1
		}
		larg := max(len(strconv.Itoa(abs(de))), len(strconv.Itoa(abs(ate))))
		for v := de; ; v += passo {
			s := strconv.Itoa(v)
			if o.zeros {
				s = fmt.Sprintf("%0*d", larg, abs(v))
				if v < 0 {
					s = "-" + s
				}
			}
			itens = append(itens, s)
			if v == ate {
				break
			}
		}
	}
	if o.misturar {
		embaralhar(itens)
	}
	return o, itens, nil
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func nomesAleatorios(n int) ([]string, error) {
	maximo := len(prenomes) * len(sobrenomes)
	if n > maximo {
		return nil, fmt.Errorf("no máximo %d nomes diferentes", maximo)
	}
	vistos := map[string]bool{}
	var nomes []string
	for len(nomes) < n {
		s := prenomes[sorteio(len(prenomes))] + " " + sobrenomes[sorteio(len(sobrenomes))]
		if !vistos[s] {
			vistos[s] = true
			nomes = append(nomes, s)
		}
	}
	return nomes, nil
}

// ---------- montar o PDF ----------

// melhorGrade escolhe quantas colunas deixam a letra maior possível.
func melhorGrade(qtd, largMax int, W, H float64) (cols, rows int, fonte float64) {
	for c := 1; c <= qtd; c++ {
		r := (qtd + c - 1) / c
		cw, ch := W/float64(c), H/float64(r)
		f := math.Min(ch*0.6, cw*0.75*1000/float64(largMax))
		if f > fonte {
			cols, rows, fonte = c, r, f
		}
	}
	return
}

// textoPDF converte para WinAnsi e escapa os caracteres especiais do PDF.
func textoPDF(s string) []byte {
	var b []byte
	for _, r := range s {
		switch {
		case r == '\\' || r == '(' || r == ')':
			b = append(b, '\\', byte(r))
		case r >= 32 && r <= 126, r >= 0xA0 && r <= 0xFF:
			b = append(b, byte(r))
		case winAnsi[r].codigo != 0:
			b = append(b, winAnsi[r].codigo)
		default:
			b = append(b, '?')
		}
	}
	return b
}

// folha guarda as medidas comuns a todas as páginas de itens.
type folha struct {
	cols, rows    int
	fonte         float64
	pw, ph, topo  float64 // topo é o espaço do título
	linhas, bingo bool
	animais       bool
	tema          *tema
	titulo        string
}

func conteudoPagina(itens []string, f folha) *pagina {
	m := margemMM * mm
	cw, ch := (f.pw-2*m)/float64(f.cols), (f.ph-2*m-f.topo)/float64(f.rows)
	out := &pagina{}
	celula := func(i int) (float64, float64, int, int) {
		r, c := i/f.cols, i%f.cols
		return m + float64(c)*cw, f.ph - m - f.topo - float64(r+1)*ch, r, c // canto inferior esquerdo
	}
	if f.tema != nil {
		f.tema.forrar(out, f.pw, f.ph)
	}
	if f.titulo != "" {
		cy := f.ph - m - f.topo/2
		largDisp := f.pw - 2*m
		cor := "000000"
		if f.tema != nil {
			largDisp -= f.topo
			cor = f.tema.cores[0]
		}
		fonte := math.Min(f.topo*0.5, largDisp*1000/float64(max(largura(f.titulo), 1)))
		if f.tema != nil {
			larg := float64(largura(f.titulo))*fonte/1000 + f.topo
			placa(out, (f.pw-larg)/2, cy-f.topo*0.42, larg, f.topo*0.84)
		}
		escrever(out, f.titulo, fonte, f.pw/2, cy, cor)
	}
	borda := 0.0 // quanto da estampa aparece em volta de cada papelzinho
	if f.tema != nil {
		borda = math.Min(cw, ch) * 0.07
		for i := range itens {
			x, y, _, _ := celula(i)
			placa(out, x+borda, y+borda, cw-2*borda, ch-2*borda)
		}
	}
	if f.linhas {
		out.WriteString(f.tema.pontilhado())
		for i := range itens {
			x, y, r, c := celula(i)
			seg := [][4]float64{{x + cw, y, x + cw, y + ch}, {x, y, x + cw, y}}
			if r == 0 {
				seg = append(seg, [4]float64{x, y + ch, x + cw, y + ch})
			}
			if c == 0 {
				seg = append(seg, [4]float64{x, y, x, y + ch})
			}
			for _, s := range seg {
				fmt.Fprintf(out, "%.2f %.2f m %.2f %.2f l\n", s[0], s[1], s[2], s[3])
			}
		}
		out.WriteString("S [] 0 d\n")
	}
	for i, item := range itens {
		x, y, r, c := celula(i)
		cor := "000000"
		if f.tema != nil {
			cor = f.tema.cores[(r+c)%len(f.tema.cores)]
		}
		if f.animais { // desenho com o nome embaixo, para quem sorteia poder falar
			tam := ladoAnimal(cw-2*borda, ch-2*borda)
			out.colocar(idPorNome(item), x+cw/2, y+ch*0.58, tam)
			fonte := math.Min(tam*0.16, (cw-2*borda)*0.9*1000/float64(largura(item)))
			escrever(out, item, fonte, x+cw/2, y+ch*0.58-tam*0.5-fonte*0.75, cor)
			continue
		}
		larg := escrever(out, item, f.fonte, x+cw/2, y+ch/2, cor)
		if f.bingo && confunde(item) {
			fmt.Fprintf(out, "%.2f %.2f %.2f %.2f re f\n", x+(cw-larg)/2, y+ch/2-0.52*f.fonte, larg, 0.07*f.fonte)
		}
	}
	return out
}

func ladoAnimal(cw, ch float64) float64 { return math.Min(cw*0.86, ch*0.74) }

// escrever centraliza o texto em (cx, cy) e devolve a largura dele.
func escrever(out *pagina, s string, fonte, cx, cy float64, cor string) float64 {
	larg := float64(largura(s)) * fonte / 1000
	fmt.Fprintf(out, "%s rg BT /F1 %.2f Tf %.2f %.2f Td (%s) Tj ET\n", corPDF(cor), fonte, cx-larg/2, cy-0.36*fonte, textoPDF(s))
	return larg
}

func gerarPDF(o opcoes, itens []string) ([]byte, int, error) {
	p := papeis[o.papel]
	pw, ph := p[0]*mm, p[1]*mm
	if o.deitado {
		pw, ph = ph, pw
	}
	titulo := o.titulo
	if titulo == "" && o.tema != nil {
		titulo = o.tema.titulo
	}
	f := folha{pw: pw, ph: ph, linhas: o.linhas, bingo: o.bingo != nil, animais: o.animais, tema: o.tema, titulo: titulo}
	porFolha := o.pp
	var paginas []*pagina
	if o.bingo != nil {
		if porFolha <= 0 {
			porFolha = map[string]int{"a3": 8, "a5": 2}[o.papel]
			if porFolha == 0 {
				porFolha = 4
			}
		}
		if porFolha > 100 {
			return nil, 0, errors.New("máximo de 100 cartelas por folha")
		}
		if paginas = o.bingo.paginas(porFolha, pw, ph, o.linhas, o.tema, titulo); paginas == nil {
			return nil, 0, errors.New("as cartelas ficariam pequenas demais; diminua o perpage ou use um papel maior")
		}
		if o.bingo.semNumeros {
			itens = nil
		}
		porFolha = min(max(len(itens), 1), 100) // papeizinhos grandes o bastante para dobrar
	} else if porFolha <= 0 {
		porFolha = min(len(itens), 400)
	}
	if f.titulo != "" {
		f.topo = math.Min(pw, ph) * 0.1
	}
	largMax := 1
	for _, s := range itens {
		largMax = max(largMax, largura(s))
	}
	W, H := pw-2*margemMM*mm, ph-2*margemMM*mm-f.topo
	f.cols, f.rows, f.fonte = melhorGrade(porFolha, largMax, W, H)
	if o.animais {
		melhor := 0.0
		for c := 1; c <= porFolha; c++ {
			r := (porFolha + c - 1) / c
			if l := ladoAnimal(W/float64(c), H/float64(r)); l > melhor {
				f.cols, f.rows, melhor = c, r, l
			}
		}
	}
	for i := 0; i < len(itens); i += porFolha {
		paginas = append(paginas, conteudoPagina(itens[i:min(i+porFolha, len(itens))], f))
	}
	return montarPDF(paginas, pw, ph, o.tema), len(paginas), nil
}

// comprimir encolhe o conteúdo da folha, que é só texto.
func comprimir(dados []byte) []byte {
	var b bytes.Buffer
	z := zlib.NewWriter(&b)
	z.Write(dados) // escrever num bytes.Buffer nunca falha
	z.Close()
	return b.Bytes()
}

// montarPDF junta as páginas; cada desenho usado entra uma vez só no arquivo.
func montarPDF(paginas []*pagina, pw, ph float64, t *tema) []byte {
	objs := [][]byte{nil, // o objeto 0 não existe
		[]byte("<< /Type /Catalog /Pages 2 0 R >>"),
		nil, // 2: lista de páginas, preenchida no fim
		[]byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>"),
		nil, // 4: recursos
	}
	usados := map[string]bool{}
	refs := ""
	for _, c := range paginas {
		for _, id := range c.desenhos {
			if !usados[id] {
				usados[id] = true
				if id[0] == 'A' { // animal; senão, estampa do tema
					foto, moldura := objetosAnimal(id, len(objs))
					objs = append(objs, foto, moldura)
				} else {
					objs = append(objs, fotoPDF(t.estampa()))
				}
				refs += fmt.Sprintf("/%s %d 0 R ", id, len(objs)-1)
			}
		}
	}
	objs[4] = fmt.Appendf(nil, "<< /Font << /F1 3 0 R >> /XObject << %s>> >>", refs)
	kids := ""
	for _, p := range paginas {
		id := len(objs)
		c := comprimir(p.Bytes())
		kids += fmt.Sprintf("%d 0 R ", id+1)
		objs = append(objs,
			fmt.Appendf(nil, "<< /Length %d /Filter /FlateDecode >>\nstream\n%s\nendstream", len(c), c),
			fmt.Appendf(nil, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources 4 0 R /Contents %d 0 R >>", pw, ph, id))
	}
	objs[2] = fmt.Appendf(nil, "<< /Type /Pages /Kids [%s] /Count %d >>", kids, len(paginas))

	var pdf, tabela bytes.Buffer
	pdf.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	for k := 1; k < len(objs); k++ {
		fmt.Fprintf(&tabela, "%010d 00000 n \n", pdf.Len())
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", k, objs[k])
	}
	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n%strailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		len(objs), tabela.Bytes(), len(objs), xref)
	return pdf.Bytes()
}

// ---------- principal ----------

func main() {
	os.Exit(rodar(os.Args[1:]))
}

// juntar monta o comando em um texto so. O PowerShell troca "Ana, Bia" por dois
// argumentos sem virgula; nesse caso, cada argumento depois de "lista" vira um item.
func juntar(args []string) string {
	for i, a := range args {
		if em(semAcento(strings.Trim(a, "-:")), "lista", "list") {
			itens := strings.Join(args[i+1:], " ")
			if !reSeparador.MatchString(itens) {
				itens = strings.Join(args[i+1:], ",")
			}
			return strings.Join(args[:i+1], " ") + " " + itens
		}
	}
	return strings.Join(args, " ")
}

// pedido é a linha de comando já separada: opções com traço e o resto do texto.
type pedido struct {
	ajuda, direto, soVer bool
	saida, texto         string
	titulo, temaArquivo  string
}

var (
	reFlagTema   = regexp.MustCompile(`(?i)^--?(?:theme|tema)(?:[=:](.*))?$`)
	reFlagTitulo = regexp.MustCompile(`(?i)^--?(?:title|t[ií]tulo)(?:[=:](.*))?$`)
)

func lerArgs(args []string) (pedido, error) {
	var p pedido
	var resto []string
	temaPedido := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		if m := reFlagTema.FindStringSubmatch(a); m != nil { // vale até depois de uma lista
			nome := m[1]
			if nome == "" && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				nome = args[i]
			}
			if nome == "" {
				return p, errors.New("diga o tema, ex.: -theme natal ou -theme estampa.jpg; os temas prontos são: " + listaTemas())
			}
			if i+1 < len(args) && em(strings.ToLower(nome+args[i+1]), "anonovo", "newyear") {
				i++ // "ano novo" escrito separado
				nome += args[i]
			}
			if acharTema(strings.Join(strings.Fields(semAcento(nome)), "")) == nil && pareceArquivoImagem(nome) {
				p.temaArquivo = nome
				temaPedido = ""
			} else {
				temaPedido = "theme:" + nome
				p.temaArquivo = ""
			}
			continue
		}
		if m := reFlagTitulo.FindStringSubmatch(a); m != nil {
			valor := strings.TrimSpace(m[1])
			if valor == "" && m[1] == "" && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				valor = strings.TrimSpace(args[i])
			}
			if valor == "" {
				return p, errors.New(`diga o título depois de -title, ex.: -title "Bingo da Escola"`)
			}
			p.titulo = valor
			continue
		}
		switch {
		case em(a, "-h", "--help", "ajuda"):
			return pedido{ajuda: true}, nil
		case em(a, "-y", "--direto"):
			p.direto = true
		case em(a, "-v", "--ver"):
			p.soVer = true
		case a == "-o":
			if i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") {
				return p, errors.New("diga o nome do arquivo depois de -o, ex.: -o bingo.pdf")
			}
			i++
			p.saida = args[i]
		default:
			resto = append(resto, a)
		}
	}
	if len(resto) > 0 && temaPedido != "" {
		resto = append([]string{temaPedido}, resto...)
	}
	p.texto = juntar(resto)
	return p, nil
}

func rodar(args []string) int {
	falha := func(err error) int {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 1
	}
	p, err := lerArgs(args)
	if err != nil {
		return falha(err)
	}
	if p.ajuda {
		fmt.Print(ajuda)
		return 0
	}
	if p.texto == "" {
		fmt.Print(ajuda)
		return 1
	}
	o, itens, err := interpretar(p.texto)
	if err != nil {
		return falha(err)
	}
	if p.temaArquivo != "" {
		if o.tema, err = carregarTemaArquivo(p.temaArquivo); err != nil {
			return falha(err)
		}
	}
	if p.titulo != "" {
		o.titulo = p.titulo
	}
	pdf, folhas, err := gerarPDF(o, itens)
	if err != nil {
		return falha(err)
	}
	caminho := p.saida
	if caminho != "" {
		err = os.WriteFile(caminho, pdf, 0o644)
	} else {
		limparTemporarios(os.TempDir(), time.Now().Add(-24*time.Hour))
		caminho, err = salvarTemporario(pdf)
	}
	if err != nil {
		return falha(err)
	}
	resumo := fmt.Sprintf("%d itens", len(itens))
	if b := o.bingo; b != nil {
		resumo = fmt.Sprintf("bingo de %d a %d | %d cartelas %dx%d", b.de, b.ate, b.cartelas, b.cols, b.rows)
		if o.animais {
			resumo = fmt.Sprintf("bingo de %d animais | %d cartelas %dx%d", b.ate, b.cartelas, b.cols, b.rows)
		}
	}
	if o.tema != nil {
		if p.temaArquivo != "" {
			resumo += " | tema " + filepath.Base(p.temaArquivo)
		} else if o.tema.titulo != "" {
			resumo += " | tema " + o.tema.titulo
		}
	}
	if o.titulo != "" {
		resumo += " | " + o.titulo
	}
	fmt.Printf("%s | %s | %d folha(s) | %s\n", strings.ToUpper(o.papel), resumo, folhas, caminho)

	if p.saida != "" {
		return 0
	}
	if p.soVer {
		if err := abrir(caminho); err != nil {
			return falha(err)
		}
		return 0
	}
	if !p.direto {
		if err := abrir(caminho); err != nil {
			return falha(err)
		}
		fmt.Print("Enter imprime / n cancela: ")
		resp, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && resp == "" || strings.HasPrefix(strings.ToLower(strings.TrimSpace(resp)), "n") {
			fmt.Println("\ncancelado")
			return 0
		}
	}
	if err := imprimir(caminho, o.papel); err != nil {
		return falha(err)
	}
	fmt.Println("enviado para a impressora")
	return 0
}

func salvarTemporario(pdf []byte) (string, error) {
	f, err := os.CreateTemp("", "imprime-*.pdf") // nome único, mesmo com dois comandos juntos
	if err != nil {
		return "", err
	}
	_, err = f.Write(pdf)
	return f.Name(), errors.Join(err, f.Close())
}

// Só os nomes que o próprio imprime cria: imprime-123.pdf e o formato antigo com data.
var reTemporario = regexp.MustCompile(`^imprime-(\d+|\d{8}-\d{6})\.pdf$`)

// limparTemporarios apaga PDFs temporários antigos do imprime. Falhar aqui não atrapalha ninguém.
func limparTemporarios(pasta string, limite time.Time) {
	arquivos, _ := filepath.Glob(filepath.Join(pasta, "imprime-*.pdf"))
	for _, a := range arquivos {
		if info, err := os.Lstat(a); err == nil && info.Mode().IsRegular() &&
			info.ModTime().Before(limite) && reTemporario.MatchString(info.Name()) {
			os.Remove(a)
		}
	}
}

// rodarImpressao executa o comando e, se falhar, devolve o motivo que ele mostrou.
func rodarImpressao(nome string, args ...string) error {
	saida, err := exec.Command(nome, args...).CombinedOutput()
	if err == nil {
		return nil
	}
	if motivo := strings.TrimSpace(string(saida)); motivo != "" {
		return fmt.Errorf("a impressão falhou: %s", motivo)
	}
	return fmt.Errorf("a impressão falhou: %w", err)
}
