package main

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestNumerosNegativos(t *testing.T) {
	for cmd, quer := range map[string][2]string{
		"a4 -10 a 10": {"-10", "10"}, "a4 -10-10": {"-10", "10"}, "a4 -3..-1": {"-3", "-1"},
		"a4 5 a -5": {"5", "-5"}, "a4 1–100": {"1", "100"}, "a4 0-100": {"0", "100"},
	} {
		_, itens, err := interpretar(cmd)
		if err != nil || itens[0] != quer[0] || itens[len(itens)-1] != quer[1] {
			t.Errorf("%s: %v, err %v", cmd, itens, err)
		}
	}
	if _, itens, _ := interpretar("a4 -10 a 10"); len(itens) != 21 {
		t.Errorf("-10 a 10 deu %d itens", len(itens))
	}
}

func TestPedidosInvalidos(t *testing.T) {
	for cmd, trecho := range map[string]string{
		"a4 bingo -5 a 20":           "negativos",
		"a4 -10":                     "pelo menos 1",
		"a4 0":                       "pelo menos 1",
		"a4 nomes 0":                 "pelo menos 1",
		"a4 letras 0":                "pelo menos 1",
		"a4 animals 0":               "pelo menos 1",
		"a4 bingo 0":                 "pelo menos 1",
		"a4 1-10 perpage 0":          "perpage vai",
		"a4 1-10 perpage 99999999":   "perpage vai",
		"a4 0-9223372036854775807":   "números de até",
		"a4 1-99999999999999999999":  "números de até",
		"a4 bingo 0-999999999":       "5000",
		"a4 bingo cards 99999999999": "2000",
	} {
		if _, _, err := interpretar(cmd); err == nil || !strings.Contains(err.Error(), trecho) {
			t.Errorf("%s: err = %v, queria %q", cmd, err, trecho)
		}
	}
}

func TestZerosNoBingo(t *testing.T) {
	o, itens, err := interpretar("a4 bingo zeros")
	if err != nil || itens[0] != "01" || itens[74] != "75" || o.bingo.numero(7) != "07" {
		t.Errorf("zeros ignorado: %v %v", itens[:1], err)
	}
}

func TestSinaisDoWord(t *testing.T) {
	if s := textoPDF("“Olá” – é ’ • € … ™ (x)"); string(s) != "\x93Ol\xe1\x94 \x96 \xe9 \x92 \x95 \x80 \x85 \x99 \\(x\\)" {
		t.Errorf("%q", s)
	}
}

func TestArgumentos(t *testing.T) {
	// o PowerShell entrega "list Ana, Bia" como dois argumentos sem vírgula
	for _, c := range []struct {
		args  []string
		itens []string
		tema  string
	}{
		{[]string{"a4", "list", "Ana", "Bia"}, []string{"Ana", "Bia"}, ""},
		{[]string{"a4", "list", "Ana,", "Bia"}, []string{"Ana", "Bia"}, ""},
		{[]string{"a4", "list", "Ana Silva, Bia Souza"}, []string{"Ana Silva", "Bia Souza"}, ""},
		{[]string{"a4", "list", "Ana Silva", "Bia Souza"}, []string{"Ana Silva", "Bia Souza"}, ""},
		{[]string{"a4", "list", "Ana", "Bia", "-theme", "natal"}, []string{"Ana", "Bia"}, "christmas"},
		{[]string{"a4", "list", "Ana", "Bia", "-theme=natal"}, []string{"Ana", "Bia"}, "christmas"},
		{[]string{"a4", "list", "Ana,", "Bia", "--theme:Natal"}, []string{"Ana", "Bia"}, "christmas"},
		{[]string{"a4", "list", "Ana", "-theme", "ano", "novo", "-v"}, []string{"Ana"}, "newyear"},
		{[]string{"a4", "list", "Ana", "-theme", "ano novo"}, []string{"Ana"}, "newyear"},
	} {
		p, err := lerArgs(c.args)
		if err != nil {
			t.Errorf("%q: %v", c.args, err)
			continue
		}
		o, itens, err := interpretar(p.texto)
		tema := ""
		if o.tema != nil {
			tema = o.tema.nomes[0]
		}
		if err != nil || !slices.Equal(itens, c.itens) || tema != c.tema {
			t.Errorf("%q: itens %q, tema %q, err %v", c.args, itens, tema, err)
		}
	}
	for _, args := range [][]string{{"a4", "1-10", "-o"}, {"a4", "1-10", "-o", "-v"}, {"a4", "list", "Ana", "-theme"}} {
		if _, err := lerArgs(args); err == nil {
			t.Errorf("%q: devia dar erro", args)
		} else {
			t.Log(args, "=>", err)
		}
	}
}

// Só com -o: assim o teste nunca abre nem imprime nada.
func TestRodarSalvaPDF(t *testing.T) {
	pasta := t.TempDir()
	for i, args := range [][]string{
		{"a4", "list", "/A99 Do", "/Ffoo Do", "/A0 Do"}, // parecem comandos do PDF
		{"a4", "bingo", "-theme=natal"},
		{"a4", "bingo", "animals", "-theme", "anonovo"},
		{"a4", "1-500", "perpage", "100"},
	} {
		arq := filepath.Join(pasta, fmt.Sprintf("t%d.pdf", i))
		if cod := rodar(append(args, "-o", arq)); cod != 0 {
			t.Fatalf("%q: código %d", args, cod)
		}
		pdf, err := os.ReadFile(arq)
		if err != nil {
			t.Fatal(err)
		}
		conferirPDF(t, args, pdf)
	}
	if cod := rodar([]string{"a4", "nomes", "0", "-o", filepath.Join(pasta, "x.pdf")}); cod != 1 {
		t.Error("nomes 0 devia falhar")
	}
}

// conferirPDF valida os endereços da tabela, as folhas e os desenhos usados.
func conferirPDF(t *testing.T, args []string, pdf []byte) {
	t.Helper()
	ini, _ := strconv.Atoi(string(regexp.MustCompile(`startxref\n(\d+)`).FindSubmatch(pdf)[1]))
	linhas := strings.Split(string(pdf[ini:]), "\n")
	total, _ := strconv.Atoi(strings.Fields(linhas[1])[1])
	folhas := 0
	for k := 1; k < total; k++ {
		pos, _ := strconv.Atoi(linhas[2+k][:10])
		obj := pdf[pos:]
		if !bytes.HasPrefix(obj, fmt.Appendf(nil, "%d 0 obj\n", k)) {
			t.Fatalf("%q: endereço errado do objeto %d", args, k)
		}
		cab, resto, ok := bytes.Cut(obj, []byte("stream\n"))
		if !ok || !bytes.Contains(cab[:min(len(cab), 80)], []byte("/FlateDecode")) || bytes.Contains(cab, []byte("endobj")) {
			continue
		}
		z, err := zlib.NewReader(bytes.NewReader(resto))
		if err != nil {
			t.Fatalf("%q: folha ilegível: %v", args, err)
		}
		if _, err := io.ReadAll(z); err != nil {
			t.Fatalf("%q: folha ilegível: %v", args, err)
		}
		folhas++
	}
	if quer := fmt.Sprintf("/Count %d ", folhas); folhas == 0 || !bytes.Contains(pdf, []byte(quer)) {
		t.Errorf("%q: %d folhas lidas não batem com o PDF", args, folhas)
	}
	if args[1] == "list" && bytes.Contains(pdf, []byte("/Subtype /Image")) {
		t.Errorf("%q: texto do usuário virou desenho", args)
	}
}

func TestLimparTemporarios(t *testing.T) {
	pasta := t.TempDir()
	velho := time.Now().Add(-48 * time.Hour)
	for nome, data := range map[string]time.Time{
		"imprime-123456.pdf": velho, "imprime-20261212-105740.pdf": velho,
		"imprime-789.pdf": time.Now(), "imprime-festa.pdf": velho, "contrato.pdf": velho,
	} {
		arq := filepath.Join(pasta, nome)
		if err := os.WriteFile(arq, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		os.Chtimes(arq, data, data)
	}
	limparTemporarios(pasta, time.Now().Add(-24*time.Hour))
	var sobrou []string
	arqs, _ := os.ReadDir(pasta)
	for _, a := range arqs {
		sobrou = append(sobrou, a.Name())
	}
	if !slices.Equal(sobrou, []string{"contrato.pdf", "imprime-789.pdf", "imprime-festa.pdf"}) {
		t.Errorf("sobrou %q", sobrou)
	}
}

// textoDasFolhas descompacta todas as páginas de um PDF para conferir o texto desenhado.
func textoDasFolhas(t *testing.T, pdf []byte) string {
	t.Helper()
	var tudo bytes.Buffer
	rest := pdf
	for {
		i := bytes.Index(rest, []byte("/FlateDecode"))
		if i < 0 {
			break
		}
		_, after, ok := bytes.Cut(rest[i:], []byte("stream\n"))
		if !ok {
			break
		}
		z, err := zlib.NewReader(bytes.NewReader(after))
		if err != nil {
			t.Fatalf("stream inválido: %v", err)
		}
		b, err := io.ReadAll(z)
		z.Close()
		if err != nil {
			t.Fatalf("leitura do stream: %v", err)
		}
		tudo.Write(b)
		rest = after
	}
	return tudo.String()
}

func criarImagemTeste(t *testing.T, caminho string, formato string) {
	t.Helper()
	f, err := os.Create(caminho)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	switch formato {
	case "jpg":
		img := image.NewRGBA(image.Rect(0, 0, 24, 16))
		for y := 0; y < 16; y++ {
			for x := 0; x < 24; x++ {
				img.Set(x, y, color.RGBA{220, 180, 120, 255})
			}
		}
		if err := jpeg.Encode(f, img, nil); err != nil {
			t.Fatal(err)
		}
	case "gray":
		img := image.NewGray(image.Rect(0, 0, 16, 16))
		img.SetGray(0, 0, color.Gray{200})
		if err := jpeg.Encode(f, img, nil); err != nil {
			t.Fatal(err)
		}
	case "png":
		img := image.NewNRGBA(image.Rect(0, 0, 20, 20))
		img.SetNRGBA(5, 5, color.NRGBA{30, 120, 200, 128}) // semitransparente
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTituloETemaArquivo(t *testing.T) {
	pasta := t.TempDir()
	arqJPG := filepath.Join(pasta, "minha estampa.jpg")
	arqGray := filepath.Join(pasta, "cinza.jpg")
	arqPNG := filepath.Join(pasta, "fundo.png")
	arqTexto := filepath.Join(pasta, "invalido.jpg")
	criarImagemTeste(t, arqJPG, "jpg")
	criarImagemTeste(t, arqGray, "gray")
	criarImagemTeste(t, arqPNG, "png")
	os.WriteFile(arqTexto, []byte("não é uma imagem"), 0o600)

	// 1. -title sozinho em lista e em bingo (também depois de list)
	for i, c := range []struct {
		args    []string
		contem  string
		naoTem  string
		estampa bool
	}{
		{[]string{"a4", "1-20", "-title", "Rifa da Escola"}, "(Rifa da Escola) Tj", "", false},
		{[]string{"a4", "list", "Ana", "Bia", "-titulo=Sorteio Geral"}, "(Sorteio Geral) Tj", "(-titulo", false},
		{[]string{"a4", "bingo", "-title", "Bingo da Escola"}, "(Bingo da Escola) Tj", "", false},
		{[]string{"a4", "bingo", "-theme", "natal", "-title", "Bingo de Fim de Ano"}, "(Bingo de Fim de Ano) Tj", "(Feliz Natal) Tj", true},
		{[]string{"a4", "1-30", "-theme", arqJPG}, "/Fcustom Do", "(Feliz Natal) Tj", true},
		{[]string{"a4", "bingo", "-theme", arqPNG, "-title", "Festa Junina"}, "(Festa Junina) Tj", "", true},
		{[]string{"a4", "1-12", "-theme=" + arqGray, "-title", "Título Bem Comprido Para Conferir Que A Fonte Reduz Sem Sair Da Folha"}, "/Fcustom Do", "", true},
	} {
		out := filepath.Join(pasta, fmt.Sprintf("novo%d.pdf", i))
		if cod := rodar(append(c.args, "-o", out)); cod != 0 {
			t.Fatalf("%q: falhou com código %d", c.args, cod)
		}
		pdf, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		conferirPDF(t, c.args, pdf)
		if c.estampa && !bytes.Contains(pdf, []byte("/Subtype /Image")) {
			t.Errorf("%q: faltou a imagem do tema no PDF", c.args)
		}
		txt := textoDasFolhas(t, pdf)
		if !strings.Contains(txt, string(textoPDF(c.contem[1:len(c.contem)-4]))) && !strings.Contains(txt, c.contem) {
			t.Errorf("%q: não achou %q no conteúdo da folha", c.args, c.contem)
		}
		if c.naoTem != "" && strings.Contains(txt, c.naoTem) {
			t.Errorf("%q: não devia conter %q", c.args, c.naoTem)
		}
	}

	// 2. Erros esperados para -title e -theme com arquivo inválido/inexistente
	for _, args := range [][]string{
		{"a4", "1-10", "-title"},
		{"a4", "1-10", "-title", "-v"},
		{"a4", "1-10", "-title="},
		{"a4", "1-10", "-theme", "-v"},
		{"a4", "1-10", "-theme", filepath.Join(pasta, "nao-existe.jpg")},
		{"a4", "1-10", "-theme", arqTexto},
	} {
		out := filepath.Join(pasta, "erro.pdf")
		if cod := rodar(append(args, "-o", out)); cod == 0 {
			t.Errorf("%q: devia falhar", args)
		}
	}
}
