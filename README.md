# go-pkg-texto-oculto-pdf

Pacote Go para detecção de texto oculto, disfarçado ou potencialmente usado para *prompt injection* em documentos PDF.

A biblioteca analisa o *content stream* de cada página acompanhando a máquina de estados gráficos do PDF (matrizes de transformação, fonte, cores, transparência, *clipping path* e ordem de desenho) e retorna uma lista de alertas com página, linha e descrição.

## Técnicas detectadas

Os limiares abaixo correspondem aos valores padrão de `ParametrosPadrao()` e podem ser customizados via `ParametrosAnalise`:

- **Fonte muito pequena:** tamanho nominal ou efetivo (após `cm` / `Tm`) menor que `3.0pt` (`TamanhoMinimoFonte`).
- **Cor clara / baixo contraste:** luminância acima de `0.8` (`LuminanciaMaxima`) em espaços de cor RGB (`rg`/`RG`), CMYK (`k`/`K`) ou escala de cinza (`g`/`G`).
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
	"log"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/textooculto"
)

func main() {
	// caminho absoluto para o arquivo;
	// no exemplo considera que document.pdf está na mesma pasta do programa
	alertas, err := textooculto.BuscarTextoOcultoPDF("documento.pdf")
	if err != nil {
		log.Fatalf("erro ao analisar PDF: %v", err)
	}

	// debug=false exibe todos os alertas; debug=true filtra apenas tags [PI-XX]
	textooculto.ImprimirAlertasTerminal(alertas, false)
}
```

### Análise com parâmetros customizados

```go
params := textooculto.ParametrosPadrao()
params.TamanhoMinimoFonte = 6.0
params.LuminanciaMaxima = 0.7
params.GerarLog = false // evita gravar arquivos .log em disco
params.Debug = true     // imprime alertas filtrados ([PI-XX]) no terminal

alertas, err := textooculto.BuscarTextoOcultoPDF("documento.pdf", params)
```

### Parâmetros de análise (`ParametrosAnalise`)

| Campo | Tipo | Padrão (`ParametrosPadrao()`) | Descrição |
| :--- | :--- | :--- | :--- |
| `TamanhoMinimoFonte` | `float64` | `3.0` | Tamanho mínimo da fonte (em pontos) antes de gerar alerta. |
| `LuminanciaMaxima` | `float64` | `0.8` | Luminância máxima (`0.0` a `1.0`) antes de alertar cor clara demais. |
| `OpacidadeMinima` | `float64` | `0.5` | Alpha mínimo (`ca`/`CA`) antes de alertar transparência (e limiar de opacidade para oclusão Z-Order). |
| `EscalaHorizontalMinima` | `float64` | `20.0` | Escala horizontal mínima (`Tz`, em %) antes de alertar texto colapsado. |
| `EspacamentoCaracteresMinimo` | `float64` | `-2.0` | Menor valor aceito de `Tc` antes de alertar espaçamento negativo extremo. |
| `Debug` | `bool` | `false` | Quando `true`, imprime os alertas no terminal ao final da análise. |
| `GerarLog` | `bool` | `true` | Quando `true`, grava arquivos de log do *content stream* e da análise no disco. |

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
