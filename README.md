# go-texto-oculto-pdf

Pacote Go para detecção de texto oculto, disfarçado ou potencialmente usado para *prompt injection* em documentos PDF.

A biblioteca analisa o *content stream* de cada página acompanhando a máquina de estados gráficos do PDF (matrizes de transformação, fonte, cores, transparência, *clipping path* e ordem de desenho) e retorna uma lista de alertas com página, linha e descrição.

## Técnicas detectadas

- **Fonte muito pequena:** tamanho nominal ou efetivo (após `cm` / `Tm`) menor que `4pt`.
- **Cor clara / baixo contraste:** luminância acima de `0.8` em espaços de cor RGB (`rg`/`RG`), CMYK (`k`/`K`) ou escala de cinza (`g`/`G`).
- **Modo de renderização invisível:** operadores `3 Tr` (invisível) e `7 Tr` (recorte sem preenchimento/contorno).
- **Transparência excessiva:** opacidade de preenchimento (`ca`) ou contorno (`CA`) inferior a `0.5` via `ExtGState` (`gs`).
- **Texto fora da área visível:** coordenadas finais fora do `CropBox` (ou `MediaBox`).
- **Escala horizontal colapsada:** operador `Tz` menor que `20%`.
- ***Clipping path* de área zero:** retângulo de largura ou altura `<= 0` aplicado com `W` / `W*`.
- **Espaçamento negativo extremo:** operador `Tc` menor que `-2.0`.
- **Oclusão Z-Order:** texto desenhado antes de um retângulo preenchido opaco (`re` + `f`/`F`/`b`/`B`) que o cobre.

## Instalação

```bash
go get github.com/gleberphant/go-texto-oculto-pdf
```

## Uso

```go
package main

import (
	"log"

	gotextoocultopdf "github.com/gleberphant/go-texto-oculto-pdf"
)

func main() {
	alertas, err := gotextoocultopdf.BuscarTextoOcultoPDF("documento.pdf")
	if err != nil {
		log.Fatalf("erro ao analisar PDF: %v", err)
	}

	// debug=false exibe todos os alertas; debug=true filtra apenas tags [PI-XX]
	gotextoocultopdf.ImprimirAlertasTerminal(alertas, false)
}
```

### Estrutura de retorno

Cada ocorrência encontrada é retornada como um `AlertaFormatacao`:

```go
type AlertaFormatacao struct {
	Pagina      int
	Linha       int
	Descricao   string
	TamanhoPt   float64
	Luminancia  float64
	TrechoLinha string
}
```

## Testes

Execute a suíte de testes com:

```bash
go test -v -cover ./...
```

## Licença

Distribuído sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.
