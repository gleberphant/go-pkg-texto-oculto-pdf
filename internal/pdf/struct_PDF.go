/*
Pacote: go-pkg-texto-oculto-pdf (internal/pdf)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Define PdfStruct e o construtor NovoPdfStruct para abertura e carregamento completo de documentos PDF.
*/

package pdf

import (
	"context"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// PdfStruct agrupa o contexto interno do PDF carregado pelo pdfcpu e a lista
// de páginas já extraídas e prontas para análise do content stream.
type PdfStruct struct {
	ArquivoModel *model.Context
	Paginas      []Pagina
}

// NovoPdfStruct abre e valida o arquivo PDF no caminho informado via pdfcpu,
// carrega todas as suas páginas (conteúdo, caixas visíveis e ExtGState) e retorna
// a estrutura pronta para análise.
func NovoPdfStruct(ctx context.Context, caminho string) (*PdfStruct, error) {
	arquivo, err := api.ReadContextFile(ctx, caminho)
	if err != nil {
		return nil, fmt.Errorf("[ReadContextFile] error ao ler arquivo PDF : %w", err)
	}

	paginas, err := carregarTodasPaginas(ctx, arquivo)
	if err != nil {
		return nil, fmt.Errorf("[carregarTodasPaginas] error ao ler páginas do PDF : %w", err)
	}

	return &PdfStruct{
		ArquivoModel: arquivo,
		Paginas:      paginas,
	}, nil
}
