package pdf

import (
	eg "github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/estado_grafico"
	estadografico "github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/estado_grafico"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func extrairExtGState(arquivoPdf *model.Context, attrs *model.InheritedPageAttrs) map[string]eg.ExtGState {

	resultado := make(map[string]eg.ExtGState)

	if attrs == nil || attrs.Resources == nil {
		return resultado
	}

	obj, ok := attrs.Resources.Find("ExtGState")
	if !ok {
		return resultado
	}

	extGStateDict, err := arquivoPdf.DereferenceDict(obj)
	if err != nil || extGStateDict == nil {
		return resultado
	}

	for k, v := range extGStateDict {
		gsDict, err := arquivoPdf.DereferenceDict(v)
		if err != nil || gsDict == nil {
			continue
		}

		// gs padrão
		gs := estadografico.ExtGState{
			CaLinha:         1.0,
			CaPreenchimento: 1.0,
		}

		if caObj, ok := gsDict.Find("ca"); ok {
			if v, ok := lerNumeroPDF(caObj); ok == nil {
				gs.CaPreenchimento = float64(v)
			}
		}

		if CAObj, ok := gsDict.Find("CA"); ok {
			if v, ok := lerNumeroPDF(CAObj); ok == nil {
				gs.CaLinha = float64(v)
			}
		}

		resultado[k] = gs

	}

	return resultado

}

func lerNumeroPDF(obj types.Object) (float64, error) {

	switch v := obj.(type) {
	case types.Float:
		return float64(v), nil
	case types.Integer:
		return float64(v), nil
	}

	return 0, nil
}
