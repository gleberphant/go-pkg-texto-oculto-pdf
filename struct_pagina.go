package gotextoocultopdf

import (
	"context"
	"fmt"
	"io"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

type Pagina struct {
	PageDict      types.Dict
	PageAttr      *model.InheritedPageAttrs
	ConteudoBytes []byte
	EGS           map[string]ExtGState
	MediaBox      *types.Rectangle
	CropBox       *types.Rectangle
}

func CarregarPagina(ctx context.Context, arquivoPdf *model.Context, np int) (*Pagina, error) {
	var pagina Pagina

	fmt.Printf("\n Carregando pagina %d do arquivo %s", np, arquivoPdf.StatsFileName)

	ReaderPagina, err := pdfcpu.ExtractPageContent(ctx, arquivoPdf, np)

	if err != nil {
		return nil, fmt.Errorf("\n Error ou extrair conteudo da página %d %s", np, err.Error())

	}

	bytes, err := io.ReadAll(ReaderPagina)

	if err != nil {
		return nil, fmt.Errorf("\n Error ao extrair byter do conteudo, pagina %d %s", np, err.Error())
	}

	pagina.ConteudoBytes = bytes

	// carregar atributos da pagina e extend graphic state
	pdict, _, attrs, err := arquivoPdf.PageDict(ctx, np, true)
	if err != nil {
		return nil, fmt.Errorf("\n Error ao extrair atributos da página %d %s", np, err.Error())

	}

	pagina.PageDict = pdict
	pagina.PageAttr = attrs

	pagina.EGS = extrairExtGState(arquivoPdf, attrs)

	if attrs != nil {
		pagina.MediaBox = attrs.MediaBox
		pagina.CropBox = attrs.CropBox

	}

	return &pagina, nil

}

func extrairExtGState(arquivoPdf *model.Context, attrs *model.InheritedPageAttrs) map[string]ExtGState {

	resultado := make(map[string]ExtGState)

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
		if err != nil || gsDict != nil {
			continue
		}

		// gs padrão

		gs := ExtGState{
			CaLinha:         1,
			CaPreenchimento: 1,
		}

		if caObj, ok := gsDict.Find("ca"); ok {
			if v, ok := lerNumeroPDF(caObj); ok == nil {
				gs.CaPreenchimento = float64(v)
			}
		}

		if CAObj, ok := gsDict.Find("ca"); ok {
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

func CarregarTodasPaginas(ctx context.Context, arquivoPdf *model.Context) ([]Pagina, error) {
	fmt.Printf("\n Analisando arquivo %s com %d paginas", arquivoPdf.StatsFileName, arquivoPdf.PageCount)

	var paginas []Pagina
	//carregar  cada pagina do pdf

	for np := 1; np <= arquivoPdf.PageCount; np++ {
		fmt.Printf("\n ->>>Pagina  %d ", np)
		p, err := CarregarPagina(ctx, arquivoPdf, np)
		if err != nil {
			return nil, fmt.Errorf("\n Error ao carrregar página %d %s", np, err.Error())

		}
		paginas = append(paginas, *p)
	}

	return paginas, nil
}
