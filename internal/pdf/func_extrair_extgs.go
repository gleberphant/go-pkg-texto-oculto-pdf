/*
Pacote: go-pkg-texto-oculto-pdf (internal/pdf)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Extrai parâmetros de opacidade (/ca e /CA) do dicionário /ExtGState dos recursos da página PDF.
*/

// Package pdf encapsula a leitura do arquivo PDF via pdfcpu e a extração
// do content stream, caixas visíveis e recursos gráficos de cada página.
package pdf

import (
	eg "github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/estado_grafico"
	estadografico "github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/estado_grafico"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// extrairExtGState lê o dicionário /ExtGState dos recursos da página e extrai
// os fatores de opacidade (/ca para preenchimento e /CA para contorno) de cada entrada.
// O mapa retornado associa o nome do recurso (ex.: "GS1") ao seu ExtGState correspondente,
// permitindo que o operador "gs" no content stream aplique transparências corretamente.
func extrairExtGState(arquivoPdf *model.Context, attrs *model.InheritedPageAttrs) map[string]eg.ExtGState {
	resultado := make(map[string]eg.ExtGState)

	if attrs == nil || attrs.Resources == nil {
		return resultado
	}

	obj, ok := attrs.Resources.Find("ExtGState")
	if !ok {
		return resultado
	}

	// Resolve referências indiretas do PDF até obter o dicionário /ExtGState.
	extGStateDict, err := arquivoPdf.DereferenceDict(obj)
	if err != nil || extGStateDict == nil {
		return resultado
	}

	for k, v := range extGStateDict {
		gsDict, err := arquivoPdf.DereferenceDict(v)
		if err != nil || gsDict == nil {
			continue
		}

		// Por padrão, um ExtGState sem /ca ou /CA explícito mantém opacidade total (1.0).
		gs := estadografico.ExtGState{
			CaLinha:         1.0,
			CaPreenchimento: 1.0,
		}

		// /ca define a opacidade de preenchimento (non-stroking alpha), usada em textos e retângulos.
		if caObj, ok := gsDict.Find("ca"); ok {
			if v, ok := lerNumeroPDF(caObj); ok == nil {
				gs.CaPreenchimento = float64(v)
			}
		}

		// /CA define a opacidade de traço/contorno (stroking alpha).
		if CAObj, ok := gsDict.Find("CA"); ok {
			if v, ok := lerNumeroPDF(CAObj); ok == nil {
				gs.CaLinha = float64(v)
			}
		}

		resultado[k] = gs
	}

	return resultado
}

// lerNumeroPDF converte um objeto numérico do pdfcpu (types.Float ou types.Integer)
// para float64, facilitando a leitura de valores de dicionários PDF.
func lerNumeroPDF(obj types.Object) (float64, error) {
	switch v := obj.(type) {
	case types.Float:
		return float64(v), nil
	case types.Integer:
		return float64(v), nil
	}

	return 0, nil
}
