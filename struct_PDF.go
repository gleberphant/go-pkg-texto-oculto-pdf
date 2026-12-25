package gotextoocultopdf

import (
	"context"
	"fmt"
	"io"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type PDF struct {
	ArquivoModel *model.Context
	Paginas      []Pagina
}

func (p *PDF) CarregarPaginas(ctx context.Context) {

	pageCount := p.ArquivoModel.PageCount
	fmt.Printf("\nCarregando paginas de  %s com %d paginas", p.ArquivoModel.StatsFileName, pageCount)
	var paginas []Pagina
	//carregar  cada pagina do pdf

	for np := 1; np <= pageCount; np++ {

		fmt.Printf("\n ->>>Pagina  %d ", np)

		// extrair conteudo da pagina
		paginaReader, err := pdfcpu.ExtractPageContent(ctx, p.ArquivoModel, np)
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

	}
	p.Paginas = paginas
}
