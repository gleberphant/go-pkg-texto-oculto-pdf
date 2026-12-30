/*
Pacote: go-pkg-texto-oculto-pdf (internal/pdf)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Define a struct Pagina e funções para carregar o content stream e atributos de cada página do PDF.
*/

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
// Essa caixa delimita a região efetivamente exibida ao leitor do PDF.
func (p Pagina) AreaVisivel() *types.Rectangle {
	if p.CropBox != nil {
		return p.CropBox
	}
	return p.MediaBox
}

// CarregarPagina extrai e monta uma struct Pagina para a página de número np (base 1, padrão pdfcpu).
// O processo executa três etapas:
// 1. Extrai e lê todos os bytes do content stream (comandos de desenho da página);
// 2. Obtém o dicionário e os atributos herdados da página (MediaBox e CropBox);
// 3. Carrega o mapa de estados gráficos estendidos (ExtGState) para resolver transparências.
func CarregarPagina(ctx context.Context, arquivoPdf *model.Context, np int) (*Pagina, error) {
	var pagina Pagina

	ReaderPagina, err := pdfcpu.ExtractPageContent(ctx, arquivoPdf, np)
	if err != nil {
		return nil, fmt.Errorf("\n Error ou extrair conteudo da página %d %s", np, err.Error())
	}

	bytes, err := io.ReadAll(ReaderPagina)
	if err != nil {
		return nil, fmt.Errorf("\n Error ao extrair byter do conteudo, pagina %d %s", np, err.Error())
	}

	pagina.ConteudoBytes = bytes

	// Carregar atributos da página (com herança da árvore /Pages) e Extend Graphic State.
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

// carregarTodasPaginas percorre todas as páginas do documento (de 1 até PageCount)
// chamando CarregarPagina para cada uma e retornando o slice completo em ordem.
func carregarTodasPaginas(ctx context.Context, arquivoPdf *model.Context) ([]Pagina, error) {
	var paginas []Pagina

	for np := 0; np < arquivoPdf.PageCount; np++ {
		p, err := CarregarPagina(ctx, arquivoPdf, np+1)
		if err != nil {
			return nil, fmt.Errorf("\n Error ao carrregar página %d %s", np, err.Error())
		}

		paginas = append(paginas, *p)
	}

	return paginas, nil
}
