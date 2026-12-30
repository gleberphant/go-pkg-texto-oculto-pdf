# go-pkg-texto-oculto-pdf

Pacote Go para detecção de texto oculto, disfarçado ou potencialmente usado para *prompt injection* em documentos PDF.

A biblioteca analisa o *content stream* de cada página acompanhando a máquina de estados gráficos do PDF (pilha `q`/`Q`, matrizes de transformação `cm`/`Tm`, fonte, cores, transparência, *clipping path*, retângulos de fundo e ordem de desenho) e retorna uma lista de alertas com página, linha, descrição e trecho correspondente.

## Técnicas detectadas

Os limiares abaixo correspondem aos valores padrão de `ParametrosPadrao()` e podem ser customizados via `ParametrosAnalise`:

- **Fonte muito pequena:** tamanho nominal ou efetivo (após `cm` / `Tm`) menor que `3.0pt` (`TamanhoMinimoFonte`).
- **Baixo contraste (WCAG 2.1):** razão de contraste inferior a `1.5:1` (`ContrasteMinimo`) entre a cor do texto (RGB `rg`/`RG`, CMYK `k`/`K` ou escala de cinza `g`/`G`) e a cor de fundo na posição `(x, y)` (papel branco por padrão ou retângulos preenchidos desenhados anteriormente, com suporte a *alpha blending*).
- **Modo de renderização invisível:** operadores `3 Tr` (invisível) e `7 Tr` (recorte sem preenchimento/contorno).
- **Transparência excessiva:** opacidade de preenchimento (`ca`) ou contorno (`CA`) inferior a `0.5` (`OpacidadeMinima`) via `ExtGState` (`gs`).
- **Texto fora da área visível:** coordenadas finais fora do `CropBox` (ou `MediaBox`).
- **Escala horizontal colapsada:** operador `Tz` menor que `20%` (`EscalaHorizontalMinima`).
- ***Clipping path* de área zero:** retângulo de largura ou altura `<= 0` aplicado com `W` / `W*`.
- **Espaçamento negativo extremo:** operador `Tc` menor que `-2.0` (`EspacamentoCaracteresMinimo`).
- **Oclusão Z-Order:** texto desenhado antes de um retângulo preenchido opaco (`re` + `f`/`F`/`b`/`B` com opacidade acima de `OpacidadeMinima`) que o cobre.

## Instalação

```bash
go get github.com/gleberphant/go-pkg-texto-oculto-pdf
```

## Uso

### Análise com parâmetros padrão

```go
package main

import (
	"fmt"
	"log"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/textooculto"
)

func main() {
	alertas, err := textooculto.BuscarTextoOcultoPDF("documento.pdf")
	if err != nil {
		log.Fatalf("erro ao analisar PDF: %v", err)
	}

	for _, a := range alertas {
		fmt.Printf("[Página %d | Linha %d] %s (%s)\n", a.Pagina, a.Linha, a.Descricao, a.TrechoLinha)
	}
}
```

### Análise com parâmetros customizados

```go
params := textooculto.ParametrosPadrao()
params.TamanhoMinimoFonte = 6.0
params.ContrasteMinimo = 3.0
params.Debug = true // gera arquivos .debug no diretório debug/

alertas, err := textooculto.BuscarTextoOcultoPDF("documento.pdf", params)
```

### Parâmetros de análise (`ParametrosAnalise`)

| Campo | Tipo | Padrão (`ParametrosPadrao()`) | Descrição |
| :--- | :--- | :--- | :--- |
| `TamanhoMinimoFonte` | `float64` | `3.0` | Tamanho mínimo da fonte (em pontos) antes de gerar alerta. |
| `LuminanciaMaxima` | `float64` | `0.8` | Limiar de luminância mantido para compatibilidade de configuração. |
| `ContrasteMinimo` | `float64` | `1.5` | Razão de contraste mínima WCAG 2.1 (`1.0` a `21.0`) entre texto e fundo. |
| `OpacidadeMinima` | `float64` | `0.5` | Alpha mínimo (`ca`/`CA`) antes de alertar transparência (e limiar de opacidade para oclusão Z-Order). |
| `EscalaHorizontalMinima` | `float64` | `20.0` | Escala horizontal mínima (`Tz`, em %) antes de alertar texto colapsado. |
| `EspacamentoCaracteresMinimo` | `float64` | `-2.0` | Menor valor aceito de `Tc` antes de alertar espaçamento negativo extremo. |
| `Debug` | `bool` | `false` | Quando `true`, grava arquivos `.debug` em `debug/` (`ComandosEncontrados-*.debug` e `Prova-*.debug`). |
| `LogComandosEncontrados` | `*os.File` | `nil` | Arquivo opcional para registrar comandos gráficos encontrados. |
| `LogVersaoPdfEmTxt` | `*os.File` | `nil` | Arquivo opcional para registrar o *content stream* extraído linha a linha. |

### Estrutura de retorno

Cada ocorrência encontrada é retornada como um `AlertaFormatacao`:

```go
type AlertaFormatacao struct {
	Pagina      int
	Linha       int
	Descricao   string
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
