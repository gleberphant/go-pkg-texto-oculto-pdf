package pdf

import (
	"context"
	"fmt"
	"io"

	estadografico "github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/estado_grafico"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// Pagina representa uma página extraída do PDF com seu content stream, atributos e estados gráficos estendidos.
type Pagina struct {
	PageDict      types.Dict
	PageAttr      *model.InheritedPageAttrs
	ConteudoBytes []byte
	EGS           map[string]estadografico.ExtGState
	MediaBox      *types.Rectangle
	CropBox       *types.Rectangle
}

// AreaVisivel retorna o CropBox quando definido, ou o MediaBox como área de impressão padrão.
func (p Pagina) AreaVisivel() *types.Rectangle {
	if p.CropBox != nil {
		return p.CropBox
	}
	return p.MediaBox
}

func CarregarPagina(ctx context.Context, arquivoPdf *model.Context, np int) (*Pagina, error) {
	var pagina Pagina

	//	fmt.Printf("\n Carregando pagina %d do arquivo %s", np, arquivoPdf.StatsFileName)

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

	if attrs != nil {
		pagina.MediaBox = attrs.MediaBox
		pagina.CropBox = attrs.CropBox

	}

	pagina.EGS = extrairExtGState(arquivoPdf, attrs)

	return &pagina, nil

}

func carregarTodasPaginas(ctx context.Context, arquivoPdf *model.Context) ([]Pagina, error) {

	//	fmt.Printf("\nCarregando %d paginas", arquivoPdf.PageCount)

	var paginas []Pagina
	//carregar  cada pagina do pdf

	for np := 0; np < arquivoPdf.PageCount; np++ {

		p, err := CarregarPagina(ctx, arquivoPdf, np+1)
		if err != nil {
			return nil, fmt.Errorf("\n Error ao carrregar página %d %s", np, err.Error())

		}

		paginas = append(paginas, *p)
	}

	return paginas, nil
}
