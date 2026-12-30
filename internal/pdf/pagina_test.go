/*
Pacote: go-pkg-texto-oculto-pdf (internal/pdf)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Testes unitários para área visível da página (CropBox/MediaBox) e leitura de números do PDF.
*/

package pdf

import (
	"testing"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/geometria"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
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
			if got := geometria.DentroAreaDeImpressao(tc.x, tc.y, area); got != tc.want {
				t.Errorf("dentroAreaDeImpressao(%v, %v) = %v, want %v", tc.x, tc.y, got, tc.want)
			}
		})
	}
}

func TestLerNumeroPDF(t *testing.T) {
	if v, err := lerNumeroPDF(types.Float(0.25)); err != nil || v != 0.25 {
		t.Errorf("lerNumeroPDF(Float) = (%v, %v), want (0.25, nil)", v, err)
	}
	if v, err := lerNumeroPDF(types.Integer(2)); err != nil || v != 2.0 {
		t.Errorf("lerNumeroPDF(Integer) = (%v, %v), want (2.0, nil)", v, err)
	}
	if v, err := lerNumeroPDF(types.StringLiteral("abc")); err != nil || v != 0 {
		t.Errorf("lerNumeroPDF(StringLiteral) = (%v, %v), want (0, nil)", v, err)
	}
}

func TestExtrairExtGState(t *testing.T) {
	if got := extrairExtGState(nil, nil); len(got) != 0 {
		t.Errorf("extrairExtGState(nil, nil) = %v, want vazio", got)
	}

	ctx := &model.Context{XRefTable: &model.XRefTable{}}
	attrsSemRes := &model.InheritedPageAttrs{}
	if got := extrairExtGState(ctx, attrsSemRes); len(got) != 0 {
		t.Errorf("extrairExtGState(sem resources) = %v, want vazio", got)
	}

	gsDict := types.Dict{
		"GS1": types.Dict{
			"ca": types.Float(0.15),
			"CA": types.Float(0.8),
		},
	}
	attrsComGS := &model.InheritedPageAttrs{
		Resources: types.Dict{
			"ExtGState": gsDict,
		},
	}

	got := extrairExtGState(ctx, attrsComGS)
	gs, ok := got["GS1"]
	if !ok {
		t.Fatalf("esperava chave GS1 em %v", got)
	}
	if !geometria.QuaseIgual(gs.CaPreenchimento, 0.15, 1e-9) || !geometria.QuaseIgual(gs.CaLinha, 0.8, 1e-9) {
		t.Errorf("GS1 = %+v, want CaPreenchimento=0.15, CaLinha=0.8", gs)
	}
}
