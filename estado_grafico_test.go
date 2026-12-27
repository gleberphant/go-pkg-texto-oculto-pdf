package gotextoocultopdf

import (
	"math"
	"testing"
)

func quaseIgual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestMatrizIdentidade(t *testing.T) {
	got := matrizIdentidade()
	want := [6]float64{1, 0, 0, 1, 0, 0}
	if got != want {
		t.Fatalf("matrizIdentidade() = %v, want %v", got, want)
	}
}

func TestMultiplicarMatrizes(t *testing.T) {
	id := matrizIdentidade()
	m := [6]float64{2, 0, 0, 3, 10, 20}

	if got := multiplicarMatrizes(id, m); got != m {
		t.Errorf("id * m = %v, want %v", got, m)
	}
	if got := multiplicarMatrizes(m, id); got != m {
		t.Errorf("m * id = %v, want %v", got, m)
	}

	translacao := [6]float64{1, 0, 0, 1, 5, 10}
	escala := [6]float64{2, 0, 0, 3, 0, 0}
	got := multiplicarMatrizes(translacao, escala)
	want := [6]float64{2, 0, 0, 3, 10, 30}
	if got != want {
		t.Errorf("multiplicarMatrizes(translacao, escala) = %v, want %v", got, want)
	}
}

func TestPosicaoTextoPagina(t *testing.T) {
	tests := []struct {
		name  string
		eg    estadoGrafico
		wantX float64
		wantY float64
	}{
		{
			name:  "identidade",
			eg:    estadoPadrao(),
			wantX: 0,
			wantY: 0,
		},
		{
			name: "apenas TextMatrix transladada",
			eg: estadoGrafico{
				CTM:        matrizIdentidade(),
				TextMatrix: [6]float64{1, 0, 0, 1, 72, 700},
			},
			wantX: 72,
			wantY: 700,
		},
		{
			name: "TextMatrix e CTM com escala e translacao",
			eg: estadoGrafico{
				CTM:        [6]float64{2, 0, 0, 2, 10, 20},
				TextMatrix: [6]float64{1, 0, 0, 1, 50, 100},
			},
			wantX: 110,
			wantY: 220,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x, y := posicaoTextoPagina(tc.eg)
			if !quaseIgual(x, tc.wantX, 1e-9) || !quaseIgual(y, tc.wantY, 1e-9) {
				t.Errorf("posicaoTextoPagina() = (%v, %v), want (%v, %v)", x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestTamanhoFonteEfetivo(t *testing.T) {
	tests := []struct {
		name  string
		eg    estadoGrafico
		wantW float64
		wantH float64
	}{
		{
			name: "padrao 10pt sem escala",
			eg: estadoGrafico{
				Fonte:             tf{Fonte: "/F1", Tamanho: 10},
				EscalaHorinzontal: 100,
				CTM:               matrizIdentidade(),
				TextMatrix:        matrizIdentidade(),
			},
			wantW: 10,
			wantH: 10,
		},
		{
			name: "escala horizontal 50 porcento",
			eg: estadoGrafico{
				Fonte:             tf{Fonte: "/F1", Tamanho: 12},
				EscalaHorinzontal: 50,
				CTM:               matrizIdentidade(),
				TextMatrix:        matrizIdentidade(),
			},
			wantW: 6,
			wantH: 12,
		},
		{
			name: "CTM reduzindo pela metade",
			eg: estadoGrafico{
				Fonte:             tf{Fonte: "/F1", Tamanho: 10},
				EscalaHorinzontal: 100,
				CTM:               [6]float64{0.5, 0, 0, 0.5, 0, 0},
				TextMatrix:        matrizIdentidade(),
			},
			wantW: 5,
			wantH: 5,
		},
		{
			name: "escala zero",
			eg: estadoGrafico{
				Fonte:             tf{Fonte: "/F1", Tamanho: 10},
				EscalaHorinzontal: 0,
				CTM:               matrizIdentidade(),
				TextMatrix:        matrizIdentidade(),
			},
			wantW: 0,
			wantH: 10,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, h := tamanhoFonteEfetivo(tc.eg)
			if !quaseIgual(w, tc.wantW, 1e-9) || !quaseIgual(h, tc.wantH, 1e-9) {
				t.Errorf("tamanhoFonteEfetivo() = (%v, %v), want (%v, %v)", w, h, tc.wantW, tc.wantH)
			}
		})
	}
}

func TestEstadoPadrao(t *testing.T) {
	eg := estadoPadrao()
	if eg.EscalaHorinzontal != 100 {
		t.Errorf("EscalaHorinzontal = %v, want 100", eg.EscalaHorinzontal)
	}
	if eg.CaPreenchimento != 1 || eg.CaLinha != 1 {
		t.Errorf("opacidade padrao = (%v, %v), want (1, 1)", eg.CaPreenchimento, eg.CaLinha)
	}
	if eg.CTM != matrizIdentidade() || eg.TextMatrix != matrizIdentidade() || eg.TextLineMatrix != matrizIdentidade() {
		t.Errorf("matrizes iniciais deveriam ser identidade")
	}
}
