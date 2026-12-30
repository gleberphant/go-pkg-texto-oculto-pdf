/*
Pacote: go-pkg-texto-oculto-pdf (internal/regex)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Testes unitários para as expressões regulares de operadores do content stream do PDF.
*/

package regex

import (
	"testing"
)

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
			if !RegexDesenhaTexto.MatchString(s) {
				t.Errorf("regexDesenhaTexto nao casou com %q", s)
			}
		}
	})

	t.Run("fonte Tf", func(t *testing.T) {
		m := RegexTextFont.FindStringSubmatch("/F1 12.5 Tf")
		if len(m) < 4 || m[1] != "/F1" || m[2] != "12.5" {
			t.Errorf("regexTextFont('/F1 12.5 Tf') = %#v", m)
		}
	})

	t.Run("cores", func(t *testing.T) {
		if m := RegexCorRGB.FindStringSubmatch("0.9 0.9 0.9 rg"); len(m) < 4 {
			t.Errorf("regexCorRGB falhou: %#v", m)
		}
		if m := RegexCorCMYK.FindStringSubmatch("0 0 0 0.1 k"); len(m) < 5 {
			t.Errorf("regexCorCMYK falhou: %#v", m)
		}
		if m := RegexCorCinza.FindStringSubmatch("0.95 g"); len(m) < 3 {
			t.Errorf("regexCorCinza falhou: %#v", m)
		}
	})

	t.Run("matrizes e estado", func(t *testing.T) {
		if m := RegexCTM.FindStringSubmatch("1 0 0 1 10 20 cm"); len(m) < 7 {
			t.Errorf("regexCTM falhou: %#v", m)
		}
		if m := RegexTextMatrix.FindStringSubmatch("0.5 0 0 0.5 100 200 Tm"); len(m) < 7 {
			t.Errorf("regexTextMatrix falhou: %#v", m)
		}
		if m := RegexTextMove.FindStringSubmatch("10 -15 TD"); len(m) < 4 {
			t.Errorf("regexTextMove falhou: %#v", m)
		}
		if m := RegexExtGState.FindStringSubmatch("/GS1 gs"); len(m) < 2 || m[1] != "GS1" {
			t.Errorf("regexExtGState falhou: %#v", m)
		}
		if m := RegexRect.FindStringSubmatch("10 20 100 50 re"); len(m) < 5 {
			t.Errorf("regexRect falhou: %#v", m)
		}
		if !RegexClipPath.MatchString("W*") {
			t.Errorf("regexClipPath nao casou com 'W*'")
		}
		if !RegexFillPath.MatchString("f") {
			t.Errorf("regexFillPath nao casou com 'f'")
		}
	})
}
