package gotextoocultopdf

import (
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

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
	if !quaseIgual(gs.CaPreenchimento, 0.15, 1e-9) || !quaseIgual(gs.CaLinha, 0.8, 1e-9) {
		t.Errorf("GS1 = %+v, want CaPreenchimento=0.15, CaLinha=0.8", gs)
	}
}

func TestRegexOperadoresPDF(t *testing.T) {
	t.Run("desenha texto", func(t *testing.T) {
		validos := []string{
			`(Ola mundo) Tj`,
			`(Texto \(com\) parenteses) Tj`,
			`<4F6C61> Tj`,
			`[(Ola) -20 (mundo)] TJ`,
			`(Proxima linha) '`,
			`0 0 (Com espacamento) "`,
		}
		for _, s := range validos {
			if !regexDesenhaTexto.MatchString(s) {
				t.Errorf("regexDesenhaTexto nao casou com %q", s)
			}
		}
	})

	t.Run("fonte Tf", func(t *testing.T) {
		m := regexTextFont.FindStringSubmatch("/F1 12.5 Tf")
		if len(m) < 4 || m[1] != "/F1" || m[2] != "12.5" {
			t.Errorf("regexTextFont('/F1 12.5 Tf') = %#v", m)
		}
	})

	t.Run("cores", func(t *testing.T) {
		if m := regexCorRGB.FindStringSubmatch("0.9 0.9 0.9 rg"); len(m) < 4 {
			t.Errorf("regexCorRGB falhou: %#v", m)
		}
		if m := regexCorCMYK.FindStringSubmatch("0 0 0 0.1 k"); len(m) < 5 {
			t.Errorf("regexCorCMYK falhou: %#v", m)
		}
		if m := regexCorCinza.FindStringSubmatch("0.95 g"); len(m) < 3 {
			t.Errorf("regexCorCinza falhou: %#v", m)
		}
	})

	t.Run("matrizes e estado", func(t *testing.T) {
		if m := reCTM.FindStringSubmatch("1 0 0 1 10 20 cm"); len(m) < 7 {
			t.Errorf("reCTM falhou: %#v", m)
		}
		if m := reTextMatrix.FindStringSubmatch("0.5 0 0 0.5 100 200 Tm"); len(m) < 7 {
			t.Errorf("reTextMatrix falhou: %#v", m)
		}
		if m := reTextMove.FindStringSubmatch("10 -15 TD"); len(m) < 4 {
			t.Errorf("reTextMove falhou: %#v", m)
		}
		if m := reExtGState.FindStringSubmatch("/GS1 gs"); len(m) < 2 || m[1] != "GS1" {
			t.Errorf("reExtGState falhou: %#v", m)
		}
		if m := reRect.FindStringSubmatch("10 20 100 50 re"); len(m) < 5 {
			t.Errorf("reRect falhou: %#v", m)
		}
		if !reClipPath.MatchString("W*") {
			t.Errorf("reClipPath nao casou com 'W*'")
		}
		if !reFillPath.MatchString("f") {
			t.Errorf("reFillPath nao casou com 'f'")
		}
	})
}
