package pdf

import (
	"context"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type PdfStruct struct {
	ArquivoModel *model.Context
	Paginas      []Pagina
}

func NovoPdfStruct(ctx context.Context, caminho string) (*PdfStruct, error) {

	arquivo, err := api.ReadContextFile(ctx, caminho)
	if err != nil {
		return nil, fmt.Errorf("error ao ler arquivo PDF : %w", err)
	}

	paginas, err := carregarTodasPaginas(ctx, arquivo)
	if err != nil {
		return nil, fmt.Errorf("error ao ler páginas do PDF : %w", err)
	}

	return &PdfStruct{
		ArquivoModel: arquivo,
		Paginas:      paginas,
	}, nil
}
