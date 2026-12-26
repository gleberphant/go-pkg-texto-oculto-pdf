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

func CarregarTodasPaginas(ctx context.Context, arquivoPdf *model.Context) ([]Pagina, error) {

	fmt.Printf("\nCarregando %d paginas", arquivoPdf.PageCount)

	var paginas []Pagina
	//carregar  cada pagina do pdf

	for np := 1; np <= arquivoPdf.PageCount; np++ {

		p, err := CarregarPagina(ctx, arquivoPdf, np)
		if err != nil {
			return nil, fmt.Errorf("\n Error ao carrregar página %d %s", np, err.Error())

		}

		paginas = append(paginas, *p)
	}

	return paginas, nil
}
