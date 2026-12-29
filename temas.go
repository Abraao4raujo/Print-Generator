package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Cada tema tem uma estampa temas/<nome>.jpg, que se repete até cobrir a folha.
//
//go:embed temas/*.jpg
var estampas embed.FS

type tema struct {
	nomes  []string // o primeiro é o nome oficial e o nome do arquivo da estampa
	titulo string
	cores  []string // cores fortes, para textos e faixas
	fundo  string   // cor clara das casas alternadas
	prop   float64  // altura/largura da estampa, lida uma vez só
	dados  []byte   // JPEG de arquivo externo (vazio para temas embutidos)
}

var temas = []tema{
	{nomes: []string{"christmas", "natal", "xmas"}, titulo: "Feliz Natal", cores: []string{"B3202A", "1E7A3C"}, fundo: "FDECEC"},
	{nomes: []string{"newyear", "anonovo", "reveillon"}, titulo: "Feliz Ano Novo", cores: []string{"1F2A44", "94651A"}, fundo: "FBF3DF"},
}

func acharTema(nome string) *tema {
	for i := range temas {
		if slices.Contains(temas[i].nomes, nome) {
			return &temas[i]
		}
	}
	return nil
}

func listaTemas() string {
	var n []string
	for _, t := range temas {
		n = append(n, t.nomes[0])
	}
	return strings.Join(n, ", ")
}

func lerEstampa(nome string) []byte {
	dados, err := estampas.ReadFile("temas/" + nome + ".jpg")
	if err != nil {
		panic(err)
	}
	return dados
}

func (t *tema) estampa() []byte {
	if len(t.dados) > 0 {
		return t.dados
	}
	return lerEstampa(t.nomes[0])
}

func pareceArquivoImagem(s string) bool {
	if strings.ContainsAny(s, `/\`) {
		return true
	}
	switch strings.ToLower(filepath.Ext(s)) {
	case ".jpg", ".jpeg", ".png":
		return true
	}
	info, err := os.Stat(s)
	return err == nil && !info.IsDir()
}

// carregarTemaArquivo carrega uma estampa JPG ou PNG do disco como tema personalizado.
func carregarTemaArquivo(caminho string) (*tema, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return nil, fmt.Errorf("não consegui abrir a imagem do tema %q: %w", caminho, err)
	}
	var prop float64
	if c, err := jpeg.DecodeConfig(bytes.NewReader(dados)); err == nil && c.Width > 0 && c.Height > 0 &&
		(c.ColorModel == color.YCbCrModel || c.ColorModel == color.GrayModel || c.ColorModel == color.RGBAModel || c.ColorModel == color.NRGBAModel) {
		prop = float64(c.Height) / float64(c.Width)
	} else {
		img, _, err := image.Decode(bytes.NewReader(dados))
		if err != nil {
			return nil, fmt.Errorf("o arquivo %q não é uma imagem JPG ou PNG válida", caminho)
		}
		b := img.Bounds()
		if b.Dx() <= 0 || b.Dy() <= 0 {
			return nil, fmt.Errorf("a imagem %q está vazia", caminho)
		}
		rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(rgba, rgba.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)
		draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Over)
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, rgba, &jpeg.Options{Quality: 90}); err != nil {
			return nil, fmt.Errorf("não consegui preparar a imagem %q: %w", caminho, err)
		}
		dados = buf.Bytes()
		prop = float64(b.Dy()) / float64(b.Dx())
	}
	return &tema{
		nomes: []string{"custom"},
		cores: []string{"1F2937", "374151"},
		fundo: "F3F4F6",
		prop:  prop,
		dados: dados,
	}, nil
}

// forrar cobre a folha com a estampa, sempre com 210 mm de largura (um A4).
func (t *tema) forrar(out *pagina, pw, ph float64) {
	if t.prop == 0 {
		c, err := jpeg.DecodeConfig(bytes.NewReader(t.estampa()))
		if err != nil {
			panic(err)
		}
		t.prop = float64(c.Height) / float64(c.Width)
	}
	id := "F" + t.nomes[0]
	out.usar(id)
	larg := 210 * mm
	alt := larg * t.prop
	for y := ph; y > 0; y -= alt {
		for x := 0.0; x < pw-1; x += larg {
			fmt.Fprintf(out, "q %.2f 0 0 %.2f %.2f %.2f cm /%s Do Q\n", larg, alt, x, y-alt, id)
		}
	}
}

// pontilhado fica mais forte sobre a estampa, para dar para ver onde cortar.
func (t *tema) pontilhado() string {
	if t == nil {
		return "0.45 G 0.6 w [3 3] 0 d\n"
	}
	return "0.25 G 0.9 w [4 3] 0 d\n"
}

// placa é o retângulo branco de cantos redondos que deixa o texto legível sobre a estampa.
func placa(out *pagina, x, y, larg, alt float64) {
	r := min(3*mm, larg/6, alt/6)
	k := r * 0.45
	fmt.Fprintf(out, "1 g %.2f %.2f m %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c "+
		"%.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c f\n",
		x+r, y, x+larg-r, y, x+larg-k, y, x+larg, y+k, x+larg, y+r,
		x+larg, y+alt-r, x+larg, y+alt-k, x+larg-k, y+alt, x+larg-r, y+alt,
		x+r, y+alt, x+k, y+alt, x, y+alt-k, x, y+alt-r,
		x, y+r, x, y+k, x+k, y, x+r, y)
}
