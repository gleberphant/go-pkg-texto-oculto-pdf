/*
Pacote: go-pkg-texto-oculto-pdf (internal/geometria)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Testes unitários para matrizes afins, transformação de retângulos e limites de impressão.
*/

package geometria

import (
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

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
			if got := DentroAreaDeImpressao(tc.x, tc.y, area); got != tc.want {
				t.Errorf("dentroAreaDeImpressao(%v, %v) = %v, want %v", tc.x, tc.y, got, tc.want)
			}
		})
	}
}

func TestParseMatriz6(t *testing.T) {
	got := ParseMatriz6([]string{"1", "0.5", "-0.5", "2", "100", "-20.5"})
	want := [6]float64{1, 0.5, -0.5, 2, 100, -20.5}
	if got != want {
		t.Errorf("parseMatriz6() = %v, want %v", got, want)
	}

	gotParcial := ParseMatriz6([]string{"3", "4"})
	wantParcial := [6]float64{3, 4, 0, 0, 0, 0}
	if gotParcial != wantParcial {
		t.Errorf("parseMatriz6(parcial) = %v, want %v", gotParcial, wantParcial)
	}
}

func TestTransformarRect(t *testing.T) {
	rect := [4]float64{10, 20, 100, 50}

	minX, minY, maxX, maxY := TransformarRect(&rect, MatrizIdentidade())
	if minX != 10 || minY != 20 || maxX != 110 || maxY != 70 {
		t.Errorf("transformarRect(identidade) = (%v,%v,%v,%v), want (10,20,110,70)", minX, minY, maxX, maxY)
	}

	ctmInvertida := [6]float64{1, 0, 0, -1, 0, 800}
	minX, minY, maxX, maxY = TransformarRect(&rect, ctmInvertida)
	if minX != 10 || maxX != 110 || minY != 730 || maxY != 780 {
		t.Errorf("transformarRect(invertida) = (%v,%v,%v,%v), want (10,730,110,780)", minX, minY, maxX, maxY)
	}
}
