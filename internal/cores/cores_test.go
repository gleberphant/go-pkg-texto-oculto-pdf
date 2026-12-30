/*
Pacote: go-pkg-texto-oculto-pdf (internal/cores)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Testes unitários para conversão de cores CMYK/RGB, luminância e cálculo de razão de contraste.
*/

package cores

import (
	"testing"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/geometria"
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
			got := LuminanciaRGB(tc.r, tc.g, tc.b)
			if !geometria.QuaseIgual(got, tc.want, 1e-6) {
				t.Errorf("LuminanciaRGB(%v, %v, %v) = %v, want %v", tc.r, tc.g, tc.b, got, tc.want)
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
			r, g, b := ConverteCMYK2RGB(tc.c, tc.m, tc.y, tc.k)
			if !geometria.QuaseIgual(r, tc.wantR, 1e-9) || !geometria.QuaseIgual(g, tc.wantG, 1e-9) || !geometria.QuaseIgual(b, tc.wantB, 1e-9) {
				t.Errorf("ConverteCMYK2RGB() = (%v, %v, %v), want (%v, %v, %v)", r, g, b, tc.wantR, tc.wantG, tc.wantB)
			}
		})
	}
}

func TestLuminanciaCMYK(t *testing.T) {
	if got := LuminanciaCMYK(0, 0, 0, 0); !geometria.QuaseIgual(got, 1.0, 1e-6) {
		t.Errorf("LuminanciaCMYK(branco) = %v, want 1.0", got)
	}
	if got := LuminanciaCMYK(0, 0, 0, 1); !geometria.QuaseIgual(got, 0.0, 1e-6) {
		t.Errorf("LuminanciaCMYK(preto) = %v, want 0.0", got)
	}
}

func TestRazaoContraste(t *testing.T) {
	branco := LuminanciaRelativa(1, 1, 1)
	preto := LuminanciaRelativa(0, 0, 0)

	if got := RazaoContraste(branco, branco); !geometria.QuaseIgual(got, 1.0, 1e-6) {
		t.Errorf("RazaoContraste(branco, branco) = %v, want 1.0", got)
	}
	if got := RazaoContraste(branco, preto); !geometria.QuaseIgual(got, 21.0, 1e-6) {
		t.Errorf("RazaoContraste(branco, preto) = %v, want 21.0", got)
	}
	if got := RazaoContraste(preto, branco); !geometria.QuaseIgual(got, 21.0, 1e-6) {
		t.Errorf("RazaoContraste(preto, branco) = %v, want 21.0", got)
	}
}
