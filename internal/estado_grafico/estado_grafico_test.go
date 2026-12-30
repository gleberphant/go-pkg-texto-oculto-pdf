/*
Pacote: go-pkg-texto-oculto-pdf (internal/estado_grafico)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Testes unitários para o estado gráfico padrão, posicionamento de texto e tamanho efetivo de fonte.
*/

package estadografico

import (
	"testing"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/geometria"
)

func TestMatrizIdentidade(t *testing.T) {
	got := geometria.MatrizIdentidade()
	want := [6]float64{1, 0, 0, 1, 0, 0}
	if got != want {
		t.Fatalf("MatrizIdentidade() = %v, want %v", got, want)
	}
}

func TestMultiplicarMatrizes(t *testing.T) {
	id := geometria.MatrizIdentidade()
	m := [6]float64{2, 0, 0, 3, 10, 20}

	if got := geometria.MultiplicarMatrizes(id, m); got != m {
		t.Errorf("id * m = %v, want %v", got, m)
	}
	if got := geometria.MultiplicarMatrizes(m, id); got != m {
		t.Errorf("m * id = %v, want %v", got, m)
	}

	translacao := [6]float64{1, 0, 0, 1, 5, 10}
	escala := [6]float64{2, 0, 0, 3, 0, 0}
	got := geometria.MultiplicarMatrizes(translacao, escala)
	want := [6]float64{2, 0, 0, 3, 10, 30}
	if got != want {
		t.Errorf("MultiplicarMatrizes(translacao, escala) = %v, want %v", got, want)
	}
}

func TestPosicaoTextoPagina(t *testing.T) {
	tests := []struct {
		name  string
		eg    EstadoGrafico
		wantX float64
		wantY float64
	}{
		{
			name:  "identidade",
			eg:    EstadoPadrao(),
			wantX: 0,
			wantY: 0,
		},
		{
			name: "apenas TextMatrix transladada",
			eg: EstadoGrafico{
				CTM:        geometria.MatrizIdentidade(),
				TextMatrix: [6]float64{1, 0, 0, 1, 72, 700},
			},
			wantX: 72,
			wantY: 700,
		},
		{
			name: "TextMatrix e CTM com escala e translacao",
			eg: EstadoGrafico{
				CTM:        [6]float64{2, 0, 0, 2, 10, 20},
				TextMatrix: [6]float64{1, 0, 0, 1, 50, 100},
			},
			wantX: 110,
			wantY: 220,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x, y := PosicaoTextoPagina(tc.eg)
			if !geometria.QuaseIgual(x, tc.wantX, 1e-9) || !geometria.QuaseIgual(y, tc.wantY, 1e-9) {
				t.Errorf("PosicaoTextoPagina() = (%v, %v), want (%v, %v)", x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestTamanhoFonteEfetivo(t *testing.T) {
	tests := []struct {
		name  string
		eg    EstadoGrafico
		wantW float64
		wantH float64
	}{
		{
			name: "padrao 10pt sem escala",
			eg: EstadoGrafico{
				Fonte:             TF{Fonte: "/F1", Tamanho: 10},
				EscalaHorinzontal: 100,
				CTM:               geometria.MatrizIdentidade(),
				TextMatrix:        geometria.MatrizIdentidade(),
			},
			wantW: 10,
			wantH: 10,
		},
		{
			name: "escala horizontal 50 porcento",
			eg: EstadoGrafico{
				Fonte:             TF{Fonte: "/F1", Tamanho: 12},
				EscalaHorinzontal: 50,
				CTM:               geometria.MatrizIdentidade(),
				TextMatrix:        geometria.MatrizIdentidade(),
			},
			wantW: 6,
			wantH: 12,
		},
		{
			name: "CTM reduzindo pela metade",
			eg: EstadoGrafico{
				Fonte:             TF{Fonte: "/F1", Tamanho: 10},
				EscalaHorinzontal: 100,
				CTM:               [6]float64{0.5, 0, 0, 0.5, 0, 0},
				TextMatrix:        geometria.MatrizIdentidade(),
			},
			wantW: 5,
			wantH: 5,
		},
		{
			name: "escala zero",
			eg: EstadoGrafico{
				Fonte:             TF{Fonte: "/F1", Tamanho: 10},
				EscalaHorinzontal: 0,
				CTM:               geometria.MatrizIdentidade(),
				TextMatrix:        geometria.MatrizIdentidade(),
			},
			wantW: 0,
			wantH: 10,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, h := TamanhoFonteEfetivo(tc.eg)
			if !geometria.QuaseIgual(w, tc.wantW, 1e-9) || !geometria.QuaseIgual(h, tc.wantH, 1e-9) {
				t.Errorf("TamanhoFonteEfetivo() = (%v, %v), want (%v, %v)", w, h, tc.wantW, tc.wantH)
			}
		})
	}
}

func TestEstadoPadrao(t *testing.T) {
	eg := EstadoPadrao()
	if eg.EscalaHorinzontal != 100 {
		t.Errorf("EscalaHorinzontal = %v, want 100", eg.EscalaHorinzontal)
	}
	if eg.CaPreenchimento != 1 || eg.CaLinha != 1 {
		t.Errorf("opacidade padrao = (%v, %v), want (1, 1)", eg.CaPreenchimento, eg.CaLinha)
	}
	if eg.CTM != geometria.MatrizIdentidade() || eg.TextMatrix != geometria.MatrizIdentidade() || eg.TextLineMatrix != geometria.MatrizIdentidade() {
		t.Errorf("matrizes iniciais deveriam ser identidade")
	}
}
