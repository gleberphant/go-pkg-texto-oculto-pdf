package gotextoocultopdf

import (
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func TestLuminanciaRGB(t *testing.T) {
	tests := []struct {
		name    string
		r, g, b float64
		want    float64
	}{
		{"preto", 0, 0, 0, 0},
		{"branco", 1, 1, 1, 1},
		{"vermelho puro", 1, 0, 0, 0.2126},
		{"verde puro", 0, 1, 0, 0.7152},
		{"azul puro", 0, 0, 1, 0.0722},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := luminanciaRGB(tc.r, tc.g, tc.b)
			if !quaseIgual(got, tc.want, 1e-6) {
				t.Errorf("luminanciaRGB(%v, %v, %v) = %v, want %v", tc.r, tc.g, tc.b, got, tc.want)
			}
		})
	}
}

func TestConverteCMYK2RGB(t *testing.T) {
	tests := []struct {
		name                string
		c, m, y, k          float64
		wantR, wantG, wantB float64
	}{
		{"branco", 0, 0, 0, 0, 1, 1, 1},
		{"preto via K", 0, 0, 0, 1, 0, 0, 0},
		{"ciano", 1, 0, 0, 0, 0, 1, 1},
		{"magenta", 0, 1, 0, 0, 1, 0, 1},
		{"amarelo", 0, 0, 1, 0, 1, 1, 0},
		{"cinza 50%", 0, 0, 0, 0.5, 0.5, 0.5, 0.5},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, g, b := converteCMYK2RGB(tc.c, tc.m, tc.y, tc.k)
			if !quaseIgual(r, tc.wantR, 1e-9) || !quaseIgual(g, tc.wantG, 1e-9) || !quaseIgual(b, tc.wantB, 1e-9) {
				t.Errorf("converteCMYK2RGB() = (%v, %v, %v), want (%v, %v, %v)", r, g, b, tc.wantR, tc.wantG, tc.wantB)
			}
		})
	}
}

func TestLuminanciaCMYK(t *testing.T) {
	if got := luminanciaCMYK(0, 0, 0, 0); !quaseIgual(got, 1.0, 1e-6) {
		t.Errorf("luminanciaCMYK(branco) = %v, want 1.0", got)
	}
	if got := luminanciaCMYK(0, 0, 0, 1); !quaseIgual(got, 0.0, 1e-6) {
		t.Errorf("luminanciaCMYK(preto) = %v, want 0.0", got)
	}
}

func TestDentroAreaDeImpressao(t *testing.T) {
	area := types.RectForDim(595, 842)

	tests := []struct {
		name string
		x, y float64
		want bool
	}{
		{"centro", 300, 400, true},
		{"borda inferior esquerda", 0, 0, true},
		{"borda superior direita", 595, 842, true},
		{"fora esquerda", -1, 100, false},
		{"fora direita", 596, 100, false},
		{"fora baixo", 100, -0.1, false},
		{"fora cima", 100, 842.1, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := dentroAreaDeImpressao(tc.x, tc.y, area); got != tc.want {
				t.Errorf("dentroAreaDeImpressao(%v, %v) = %v, want %v", tc.x, tc.y, got, tc.want)
			}
		})
	}
}

func TestPaginaAreaVisivel(t *testing.T) {
	media := types.RectForDim(612, 792)
	crop := types.RectForDim(500, 700)

	pComCrop := Pagina{MediaBox: media, CropBox: crop}
	if got := pComCrop.AreaVisivel(); got != crop {
		t.Errorf("AreaVisivel() com CropBox retornou %v, want %v", got, crop)
	}

	pSemCrop := Pagina{MediaBox: media}
	if got := pSemCrop.AreaVisivel(); got != media {
		t.Errorf("AreaVisivel() sem CropBox retornou %v, want %v", got, media)
	}

	pVazia := Pagina{}
	if got := pVazia.AreaVisivel(); got != nil {
		t.Errorf("AreaVisivel() vazia retornou %v, want nil", got)
	}
}

func TestParseMatriz6(t *testing.T) {
	got := parseMatriz6([]string{"1", "0.5", "-0.5", "2", "100", "-20.5"})
	want := [6]float64{1, 0.5, -0.5, 2, 100, -20.5}
	if got != want {
		t.Errorf("parseMatriz6() = %v, want %v", got, want)
	}

	gotParcial := parseMatriz6([]string{"3", "4"})
	wantParcial := [6]float64{3, 4, 0, 0, 0, 0}
	if gotParcial != wantParcial {
		t.Errorf("parseMatriz6(parcial) = %v, want %v", gotParcial, wantParcial)
	}
}

func TestTransformarRect(t *testing.T) {
	rect := [4]float64{10, 20, 100, 50}

	minX, minY, maxX, maxY := transformarRect(&rect, matrizIdentidade())
	if minX != 10 || minY != 20 || maxX != 110 || maxY != 70 {
		t.Errorf("transformarRect(identidade) = (%v,%v,%v,%v), want (10,20,110,70)", minX, minY, maxX, maxY)
	}

	ctmInvertida := [6]float64{1, 0, 0, -1, 0, 800}
	minX, minY, maxX, maxY = transformarRect(&rect, ctmInvertida)
	if minX != 10 || maxX != 110 || minY != 730 || maxY != 780 {
		t.Errorf("transformarRect(invertida) = (%v,%v,%v,%v), want (10,730,110,780)", minX, minY, maxX, maxY)
	}
}
