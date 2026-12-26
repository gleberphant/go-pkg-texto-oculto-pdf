package gotextoocultopdf

import (
	"context"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type PDF struct {
	ArquivoModel *model.Context
	Paginas      []Pagina
}

func NovoPDF(caminho string, ctx context.Context) *PDF {

	arquivo, err := api.ReadContextFile(ctx, caminho)
	if err != nil {
		fmt.Printf("error ao ler arquivo PDF")
	}

	paginas, err := CarregarTodasPaginas(ctx, arquivo)
	if err != nil {
		fmt.Printf("error ao ler paginas PDF")
	}

	return &PDF{
		ArquivoModel: arquivo,
		Paginas:      paginas,
	}
}
