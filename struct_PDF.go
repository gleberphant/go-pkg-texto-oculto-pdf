package gotextoocultopdf

import (
	"context"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type pdfStruct struct {
	ArquivoModel *model.Context
	Paginas      []Pagina
}

func novoPdfStruct(ctx context.Context, caminho string) (*pdfStruct, error) {

	arquivo, err := api.ReadContextFile(ctx, caminho)
	if err != nil {
		return nil, fmt.Errorf("error ao ler arquivo PDF : %w", err)
	}

	paginas, err := carregarTodasPaginas(ctx, arquivo)
	if err != nil {
		return nil, fmt.Errorf("error ao ler páginas do PDF : %w", err)
	}

	return &pdfStruct{
		ArquivoModel: arquivo,
		Paginas:      paginas,
	}, nil
}
