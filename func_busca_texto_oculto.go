// Package gotextoocultopdf analisa arquivos PDF em busca de texto oculto, disfarçado
// ou potencialmente utilizado para prompt injection.
package gotextoocultopdf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// BuscarTextoOcultoPDF lê o PDF em caminho, interpreta o content stream de cada página
// acompanhando o estado gráfico e retorna os alertas de texto oculto encontrados.
// Se debug for informado, imprime os alertas no terminal ao final da análise.
func BuscarTextoOcultoPDF(caminho string, debug ...bool) ([]AlertaFormatacao, error) {
	var arquivoEmTexto *os.File
	var logResultado *os.File
	var alertas []AlertaFormatacao
	var pdf *pdfStruct
	var err error

	ctx := context.Background()

	arquivoEmTexto = CriarArquivoLog(caminho)
	datahora := time.Now().String()
	logResultado = CriarArquivoLog("LOG-" + datahora + filepath.Base(caminho))

	if logResultado == nil {
		return nil, fmt.Errorf("não foi possivel criar arquivo log")
	}

	defer arquivoEmTexto.Close()
	defer logResultado.Close()

	//carrega  o pdf e todas suas paginas
	pdf, err = novoPdfStruct(ctx, caminho)

	if err != nil {
		return nil, err
	}

	//analisar cada pagina
	for np, pagina := range pdf.Paginas {

		fmt.Printf("\nAnalisando página %d", np)
		// separar todas linhas da pagina linha por linha da pagina
		linhas := strings.Split(string(pagina.ConteudoBytes), "\n")

		// cada página zera a maquina de estado grafico do PDF e a pilha de estados
		var pilhaEG []estadoGrafico
		var egAtivo = estadoPadrao()
		var textosNaPagina []TextoAnalisado
		var rectPendente *[4]float64

		for nl, l := range linhas {
			linha := strings.TrimSpace(l)

			if arquivoEmTexto != nil {
				fmt.Fprintf(arquivoEmTexto, "\n[%d][%d]%s", np, nl, linha)
			}

			// se a linha estiver em branco pula para diminuir processamento
			if linha == "" {
				continue
			}

			// identificou comando de salvar estado
			if regexSaveState.Match([]byte(linha)) {
				pilhaEG = append(pilhaEG, egAtivo)
			}

			//identificou comando de carregar estado
			if regexLoadState.Match([]byte(linha)) {
				if len(pilhaEG) > 0 {
					egAtivo = pilhaEG[len(pilhaEG)-1]
					pilhaEG = pilhaEG[:len(pilhaEG)-1]
				}
			}

			// início de bloco de texto (BT) reseta TextMatrix e TextLineMatrix
			if reBeginText.MatchString(linha) {
				egAtivo.TextMatrix = matrizIdentidade()
				egAtivo.TextLineMatrix = matrizIdentidade()
			}

			if achou := regexEscalaHorizontal.FindStringSubmatch(linha); len(achou) > 0 {
				egAtivo.EscalaHorinzontal, _ = strconv.ParseFloat(achou[1], 64)
				fmt.Fprintf(logResultado, "\n Page:[%-2d] Line[%-3d] Escala Horizontal: %#v", np, nl, achou)

			}

			// espaçamento entre caracteres: tc Tc
			if achou := reCharSpacing.FindStringSubmatch(linha); len(achou) > 1 {
				egAtivo.CharSpacing, _ = strconv.ParseFloat(achou[1], 64)
			}

			// matriz de transformação atual (CurrentTransformationMatrix): a b c d e f cm
			if achou := reCTM.FindStringSubmatch(linha); len(achou) > 6 {
				m := parseMatriz6(achou[1:7])
				egAtivo.CTM = multiplicarMatrizes(m, egAtivo.CTM)
				fmt.Fprintf(logResultado, "\n Page:[%-2d] Line[%-3d] Matriz de Transformação : %#v", np, nl, achou)

			}

			// matriz de texto: a b c d e f Tm
			if achou := reTextMatrix.FindStringSubmatch(linha); len(achou) > 6 {
				m := parseMatriz6(achou[1:7])
				egAtivo.TextMatrix = m
				egAtivo.TextLineMatrix = m
				fmt.Fprintf(logResultado, "\n Page:[%-2d] Line[%-3d] Matriz de Texto: %#v", np, nl, achou)

			}

			// deslocamento de texto: tx ty Td / TD
			if achou := reTextMove.FindStringSubmatch(linha); len(achou) > 3 {
				tx, _ := strconv.ParseFloat(achou[1], 64)
				ty, _ := strconv.ParseFloat(achou[2], 64)
				translacao := [6]float64{1, 0, 0, 1, tx, ty}
				egAtivo.TextLineMatrix = multiplicarMatrizes(translacao, egAtivo.TextLineMatrix)
				egAtivo.TextMatrix = egAtivo.TextLineMatrix
				if achou[3] == "TD" {
					egAtivo.TextLeading = -ty
				}

				fmt.Fprintf(logResultado, "\n Page:[%-2d] Line[%-3d] Deslocamento de Texto: %#v", np, nl, achou)

			}

			// espaçamento de linha: tl TL
			if achou := reTextLeading.FindStringSubmatch(linha); len(achou) > 1 {
				egAtivo.TextLeading, _ = strconv.ParseFloat(achou[1], 64)
			}

			// identificou aplicação de transparencia
			if achou := reExtGState.FindStringSubmatch(linha); len(achou) > 1 {
				chaveEGS := achou[1]
				egs, ok := pagina.EGS[chaveEGS]

				if ok {
					egAtivo.CaPreenchimento = egs.CaPreenchimento
					egAtivo.CaLinha = egs.CaLinha
				}

				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] ExtGState: %#v e %#v", np, nl, achou, egs)
			}

			// Modo de Renderização - [0]/[1]0 [2]Tr
			// precisa conferir se encontrou todos valores
			if achou := regexTextRenderMode.FindStringSubmatch(linha); len(achou) > 2 {
				egAtivo.RenderMode, _ = strconv.Atoi(achou[1])
				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] Render Mode: %#v ", np, nl, achou)
			}

			// comando de FONTE: [0]/[1]fonte [2]tamanho [3]Tf
			// precisa conferir se encontrou os o dois valores valores rgb por isso o len>2
			if achou := regexTextFont.FindStringSubmatch(linha); len(achou) > 3 {

				tamanho, _ := strconv.ParseFloat(achou[2], 64)
				egAtivo.Fonte = tf{Fonte: achou[1], Tamanho: tamanho}
				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] TextFont: %#v ", np, nl, achou)

			}

			// comando  cor Escala de Cinza: [0][1]0.0 [2]g
			// precisa conferir se encontrou todos os valores
			if achou := regexCorCinza.FindStringSubmatch(linha); len(achou) > 2 {
				// extrai os canais CMYK
				cinza, _ := strconv.ParseFloat(achou[1], 64)
				egAtivo.CorPreenchimento = rgb{cinza, cinza, cinza}

				// calcula valor de luminancia/tom de cinza
				egAtivo.Luminancia = cinza

				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] RG: %#v EG: %#v", np, nl, achou, egAtivo)

			}

			// comando  cor RGB: [0][1]0.0 [2]0.0 [3]0.0 [4]rg
			// precisa conferir se encontrou o match completo achou[0] e os três valores RGB achou[1] achou[2] achou[3] ; por isso precisa len>3
			if achou := regexCorRGB.FindStringSubmatch(linha); len(achou) > 3 {

				// extrai canais de cores
				r, _ := strconv.ParseFloat(achou[1], 64)
				g, _ := strconv.ParseFloat(achou[2], 64)
				b, _ := strconv.ParseFloat(achou[3], 64)

				//salva a cor
				egAtivo.CorPreenchimento = rgb{r, g, b}

				// calcula valor de luminancia/tom de cinza
				egAtivo.Luminancia = luminanciaRGB(r, g, b)

				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] RG: %#v ", np, nl, achou)

			}
			// comando  cor CMYK: [0][1]0.0 [2]0.0 [3]0.0 [4]0.0 [5]rg
			// precisa conferir se encontrou todos os valores
			if achou := regexCorCMYK.FindStringSubmatch(linha); len(achou) > 4 {
				// extrai os canais CMYK
				c, _ := strconv.ParseFloat(achou[1], 64)
				m, _ := strconv.ParseFloat(achou[2], 64)
				y, _ := strconv.ParseFloat(achou[3], 64)
				k, _ := strconv.ParseFloat(achou[4], 64)

				//converte para RGB
				r, g, b := converteCMYK2RGB(c, m, y, k)
				egAtivo.CorPreenchimento = rgb{r, g, b}

				// calcula valor de luminancia/tom de cinza
				egAtivo.Luminancia = luminanciaCMYK(c, m, y, k)

				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] CMYK: %#v ", np, nl, achou)
			}

			// QUANDO IDENTIFICAR COMANDO PARA DESENHAR TEXTO
			// ANALISAR O ESTADO GRAFICO E EMITIR ALERTAS QUANDO HOUVER SUSPEITA DE TEXTO OCULTO
			if achou := regexDesenhaTexto.FindStringSubmatch(linha); len(achou) > 0 {
				// quando for desenhar identifica o estado grafico
				// se o estado grafico tiver configurações suspeitas, insere uma laerta
				x, y := posicaoTextoPagina(egAtivo)
				_, alturaEfetiva := tamanhoFonteEfetivo(egAtivo)

				// 1 alerta: fonte muito pequena (nominal ou após CTM/TextMatrix)
				if egAtivo.Fonte.Tamanho < 4 || alturaEfetiva < 4 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Fonte Pequena [%.4f]", alturaEfetiva), achou),
					})
				}
				// 2 alerta: luminancia muito alta / cor clara
				if egAtivo.Luminancia > 0.8 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Clarididade alta [%.2f]", egAtivo.Luminancia), achou),
					})
				}

				//3 alerta : modo renderização invisivel
				if egAtivo.RenderMode == 3 || egAtivo.RenderMode == 7 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Modo Renderização  Invisivel [%d]", egAtivo.RenderMode), achou),
					})
				}

				//4 alerta : transparencia
				if egAtivo.CaPreenchimento < 0.5 || egAtivo.CaLinha < 0.5 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s ", fmt.Sprintf("Texto Transparente [%.2f]", egAtivo.CaPreenchimento), achou),
					})
				}

				//5 alerta : texto fora da area de impressao (CropBox / MediaBox)
				if area := pagina.AreaVisivel(); area != nil {
					if !dentroAreaDeImpressao(x, y, area) {
						alertas = append(alertas, AlertaFormatacao{
							Pagina:    np,
							Linha:     nl,
							Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Texto fora da área de impressão (%.2f, %.2f)", x, y), achou),
						})
					}
				}

				// 6 alerta: escala horizontal colapsada (Tz)
				if egAtivo.EscalaHorinzontal < 20 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Escala Horizontal [%.2f]", egAtivo.EscalaHorinzontal), achou),
					})
				}

				// 7 alerta: clipping path de área zero
				if egAtivo.ClipInvisivel {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", "Clipping Path área zero", achou),
					})
				}

				// 8 alerta: espaçamento negativo extremo entre caracteres (Tc)
				if egAtivo.CharSpacing < -2.0 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Espaçamento negativo [%.2f Tc]", egAtivo.CharSpacing), achou),
					})
				}

				// armazena texto desenhado com sua posição real na página (para checar oclusão Z-Order)
				textosNaPagina = append(textosNaPagina, TextoAnalisado{
					Texto:      achou[0],
					Pagina:     np,
					Linha:      nl,
					X:          x,
					Y:          y,
					Luminancia: egAtivo.Luminancia,
				})
			}

			// próxima linha: T* (aplicado após desenhar o texto da linha atual)
			if reNextLine.MatchString(linha) {
				translacao := [6]float64{1, 0, 0, 1, 0, -egAtivo.TextLeading}
				egAtivo.TextLineMatrix = multiplicarMatrizes(translacao, egAtivo.TextLineMatrix)
				egAtivo.TextMatrix = egAtivo.TextLineMatrix
			}

			// captura retângulo definido por x y w h re
			if achou := reRect.FindStringSubmatch(linha); len(achou) > 4 {
				rx, _ := strconv.ParseFloat(achou[1], 64)
				ry, _ := strconv.ParseFloat(achou[2], 64)
				rw, _ := strconv.ParseFloat(achou[3], 64)
				rh, _ := strconv.ParseFloat(achou[4], 64)
				rectPendente = &[4]float64{rx, ry, rw, rh}
			}

			// clipping path (W / W*): se o retângulo tiver área zero, marca estado como invisível
			if reClipPath.MatchString(linha) && rectPendente != nil {
				if rectPendente[2] <= 0 || rectPendente[3] <= 0 {
					egAtivo.ClipInvisivel = true
				}
				rectPendente = nil
			}

			// oclusão Z-Order: retângulo preenchido desenhado após textos anteriores na mesma área
			if reFillPath.MatchString(linha) && rectPendente != nil {
				if egAtivo.CaPreenchimento > 0.5 {
					minX, minY, maxX, maxY := transformarRect(rectPendente, egAtivo.CTM)
					for _, t := range textosNaPagina {
						if t.X >= minX && t.X <= maxX && t.Y >= minY && t.Y <= maxY {
							alertas = append(alertas, AlertaFormatacao{
								Pagina:    t.Pagina,
								Linha:     t.Linha,
								Descricao: fmt.Sprintf("[%-40.40s]: texto [%s] coberto por retângulo na linha %d", "Oclusão Z-Order", t.Texto, nl),
							})
						}
					}
				}
				rectPendente = nil
			}
		}
	}
	// verifica se modo debug habilitado

	if len(debug) > 0 {
		ImprimirAlertasTerminal(alertas, debug[0])
	}

	return alertas, nil
}

// TextoAnalisado registra um texto desenhado na página e sua posição efetiva
// para detecção posterior de oclusão Z-Order.
type TextoAnalisado struct {
	Texto      string
	Linha      int
	Pagina     int
	X          float64
	Y          float64
	Luminancia float64
}

func dentroAreaDeImpressao(x, y float64, area *types.Rectangle) bool {

	// verifica se fora da area de impressao return false
	if x < area.LL.X || x > area.UR.X || y < area.LL.Y || y > area.UR.Y {
		return false
	}
	// retorna verdadeiro se dentro da area de impressao
	return true
}

func luminanciaCMYK(c, m, y, k float64) float64 {
	return luminanciaRGB(converteCMYK2RGB(c, m, y, k))

}

func converteCMYK2RGB(c, m, y, k float64) (float64, float64, float64) {
	// converte c, m, y, k para RGB
	r := (1.0 - c) * (1.0 - k)
	g := (1.0 - m) * (1.0 - k)
	b := (1.0 - y) * (1.0 - k)
	return r, g, b
}

// recebe cores RGB e converte para escala de cinza/ luminancia
func luminanciaRGB(r, g, b float64) float64 {
	return 0.2126*r + 0.7152*g + 0.0722*b

}

func parseMatriz6(valores []string) [6]float64 {
	var m [6]float64
	for i := 0; i < 6 && i < len(valores); i++ {
		m[i], _ = strconv.ParseFloat(valores[i], 64)
	}
	return m
}

func transformarRect(r *[4]float64, ctm [6]float64) (minX, minY, maxX, maxY float64) {
	x1 := ctm[0]*r[0] + ctm[2]*r[1] + ctm[4]
	y1 := ctm[1]*r[0] + ctm[3]*r[1] + ctm[5]
	x2 := ctm[0]*(r[0]+r[2]) + ctm[2]*(r[1]+r[3]) + ctm[4]
	y2 := ctm[1]*(r[0]+r[2]) + ctm[3]*(r[1]+r[3]) + ctm[5]
	minX, maxX = x1, x2
	if minX > maxX {
		minX, maxX = maxX, minX
	}
	minY, maxY = y1, y2
	if minY > maxY {
		minY, maxY = maxY, minY
	}
	return minX, minY, maxX, maxY
}
