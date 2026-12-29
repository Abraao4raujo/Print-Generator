package main

import (
	"bytes"
	"embed"
	"fmt"
	"image/color"
	"image/jpeg"
	"slices"
	"strconv"
)

// As imagens vão dentro do executável. Para trocar um animal, troque o .jpg
// (quadrado) na pasta animais e compile de novo.
//
//go:embed animais/*.jpg
var fotos embed.FS

type animal struct{ nome, arquivo string }

var animais = []animal{
	{"Leão", "leao"},
	{"Elefante", "elefante"},
	{"Girafa", "girafa"},
	{"Macaco", "macaco"},
	{"Tigre", "tigre"},
	{"Urso", "urso"},
	{"Zebra", "zebra"},
	{"Raposa", "raposa"},
	{"Panda", "panda"},
	{"Pinguim", "pinguim"},
	{"Coala", "coala"},
	{"Jacaré", "jacare"},
	{"Canguru", "canguru"},
	{"Hipopótamo", "hipopotamo"},
	{"Tartaruga", "tartaruga"},
	{"Coelho", "coelho"},
	{"Esquilo", "esquilo"},
	{"Cervo", "cervo"},
	{"Gato", "gato"},
	{"Cachorro", "cachorro"},
	{"Coruja", "coruja"},
	{"Porco", "porco"},
	{"Ovelha", "ovelha"},
	{"Baleia", "baleia"},
}

func idAnimal(i int) string { return fmt.Sprintf("A%d", i) }

func idPorNome(nome string) string {
	return idAnimal(slices.IndexFunc(animais, func(a animal) bool { return a.nome == nome }))
}

// fotoPDF embrulha um JPEG como imagem do PDF, sem recomprimir.
func fotoPDF(dados []byte) []byte {
	c, err := jpeg.DecodeConfig(bytes.NewReader(dados))
	if err != nil {
		panic(err)
	}
	espaco := "/DeviceRGB"
	if c.ColorModel == color.GrayModel {
		espaco = "/DeviceGray"
	}
	return fmt.Appendf(nil, "<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace %s "+
		"/BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n%s\nendstream", c.Width, c.Height, espaco, len(dados), dados)
}

// objetosAnimal devolve a foto e a moldura de cantos redondos que a usa;
// n é o número que a foto terá no PDF.
func objetosAnimal(id string, n int) (foto, moldura []byte) {
	i, err := strconv.Atoi(id[1:])
	if err != nil {
		panic("animal não existe: " + id)
	}
	dados, err := fotos.ReadFile("animais/" + animais[i].arquivo + ".jpg")
	if err != nil {
		panic(err)
	}
	foto = fotoPDF(dados)
	const recorte = "11 0 m 89 0 l 95 0 100 5 100 11 c 100 89 l 100 95 95 100 89 100 c 11 100 l 5 100 0 95 0 89 c 0 11 l 0 5 5 0 11 0 c h " +
		"W n 100 0 0 100 0 0 cm /Foto Do"
	moldura = fmt.Appendf(nil, "<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] "+
		"/Resources << /XObject << /Foto %d 0 R >> >> /Length %d >>\nstream\n%s\nendstream", n, len(recorte), recorte)
	return foto, moldura
}
