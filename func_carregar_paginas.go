package gotextoocultopdf

import (
	"context"
	"fmt"
	"io"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type Pagina struct {
	ConteudoBytes []byte
}

func CarregarPaginas(ctx context.Context, arquivoPdf *model.Context) []Pagina {
	fmt.Printf("\n Analisando arquivo %s com %d paginas", arquivoPdf.StatsFileName, arquivoPdf.PageCount)
	var paginas []Pagina
	//carregar  cada pagina do pdf
	for np := 1; np <= arquivoPdf.PageCount; np++ {

		fmt.Printf("\n ->>>Pagina  %d ", np)

		// extrair conteudo da pagina
		paginaReader, err := pdfcpu.ExtractPageContent(ctx, arquivoPdf, np)
		if err != nil {
			fmt.Printf("\n Error ou extrair conteudo da página %d %s", np, err.Error())
			continue
		}

		conteudoBytes, err := io.ReadAll(paginaReader)
		if err != nil {
			fmt.Printf("\n Error ao extrair byter do conteudo, pagina %d %s", np, err.Error())
			continue
		}

		paginas = append(paginas, Pagina{ConteudoBytes: conteudoBytes})

		// Ler linha por linha da pagina

	}
	return paginas
}
