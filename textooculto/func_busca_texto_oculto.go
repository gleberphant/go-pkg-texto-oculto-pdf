// Package textooculto analisa arquivos PDF em busca de texto oculto, disfarçado
// ou potencialmente utilizado para prompt injection.
package textooculto

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/alertas"
	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/cores"
	estadografico "github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/estado_grafico"
	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/geometria"
	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/pdf"
	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/regex"
)

type AlertaFormatacao = alertas.AlertaFormatacao
type TextoAnalisado = alertas.TextoAnalisado

// BuscarTextoOcultoPDF lê o PDF em caminho, interpreta o content stream de cada página
// acompanhando o estado gráfico e retorna os alertas de texto oculto encontrados.
// Aceita opcionalmente um ParametrosAnalise para customizar limiares, debug e geração de logs.
func BuscarTextoOcultoPDF(caminho string, params ...ParametrosAnalise) ([]AlertaFormatacao, error) {
	cfg := ParametrosPadrao()
	if len(params) > 0 {
		cfg = params[0]
	}

	var arquivoEmTexto *os.File
	var logResultado *os.File
	var listaAlertas []AlertaFormatacao
	var docPdf *pdf.PdfStruct
	var err error

	ctx := context.Background()

	if cfg.GerarLog {
		arquivoEmTexto = CriarArquivoLog(caminho)
		datahora := time.Now().Format("d02m01y06h15m04")
		logResultado = CriarArquivoLog("LOG-" + datahora + filepath.Base(caminho))

		if logResultado == nil {
			return nil, fmt.Errorf("não foi possivel criar arquivo log")
		}

		if arquivoEmTexto != nil {
			defer arquivoEmTexto.Close()
		}
		defer logResultado.Close()
	}

	//carrega  o pdf e todas suas paginas
	docPdf, err = pdf.NovoPdfStruct(ctx, caminho)

	if err != nil {
		return nil, err
	}

	//analisar cada pagina
	for np, pagina := range docPdf.Paginas {

		fmt.Printf("\nAnalisando página %d", np)
		// separar todas linhas da pagina linha por linha da pagina
		linhas := strings.Split(string(pagina.ConteudoBytes), "\n")

		// cada página zera a maquina de estado grafico do PDF e a pilha de estados
		var pilhaEG []estadografico.EstadoGrafico
		var egAtivo = estadografico.EstadoPadrao()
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
			if regex.RegexSaveState.Match([]byte(linha)) {
				pilhaEG = append(pilhaEG, egAtivo)
			}

			//identificou comando de carregar estado
			if regex.RegexLoadState.Match([]byte(linha)) {
				if len(pilhaEG) > 0 {
					egAtivo = pilhaEG[len(pilhaEG)-1]
					pilhaEG = pilhaEG[:len(pilhaEG)-1]
				}
			}

			// início de bloco de texto (BT) reseta TextMatrix e TextLineMatrix
			if regex.RegexBeginText.MatchString(linha) {
				egAtivo.TextMatrix = geometria.MatrizIdentidade()
				egAtivo.TextLineMatrix = geometria.MatrizIdentidade()
			}

			if achou := regex.RegexEscalaHorizontal.FindStringSubmatch(linha); len(achou) > 0 {
				egAtivo.EscalaHorinzontal, _ = strconv.ParseFloat(achou[1], 64)
				fmt.Fprintf(logResultado, "\n Page:[%-2d] Line[%-3d] Escala Horizontal: %#v", np, nl, achou)

			}

			// espaçamento entre caracteres: tc Tc
			if achou := regex.RegexCharSpacing.FindStringSubmatch(linha); len(achou) > 1 {
				egAtivo.CharSpacing, _ = strconv.ParseFloat(achou[1], 64)
			}

			// matriz de transformação atual (CurrentTransformationMatrix): a b c d e f cm
			if achou := regex.RegexCTM.FindStringSubmatch(linha); len(achou) > 6 {
				m := geometria.ParseMatriz6(achou[1:7])
				egAtivo.CTM = geometria.MultiplicarMatrizes(m, egAtivo.CTM)
				fmt.Fprintf(logResultado, "\n Page:[%-2d] Line[%-3d] Matriz de Transformação : %#v", np, nl, achou)

			}

			// matriz de texto: a b c d e f Tm
			if achou := regex.RegexTextMatrix.FindStringSubmatch(linha); len(achou) > 6 {
				m := geometria.ParseMatriz6(achou[1:7])
				egAtivo.TextMatrix = m
				egAtivo.TextLineMatrix = m
				fmt.Fprintf(logResultado, "\n Page:[%-2d] Line[%-3d] Matriz de Texto: %#v", np, nl, achou)

			}

			// deslocamento de texto: tx ty Td / TD
			if achou := regex.RegexTextMove.FindStringSubmatch(linha); len(achou) > 3 {
				tx, _ := strconv.ParseFloat(achou[1], 64)
				ty, _ := strconv.ParseFloat(achou[2], 64)
				translacao := [6]float64{1, 0, 0, 1, tx, ty}
				egAtivo.TextLineMatrix = geometria.MultiplicarMatrizes(translacao, egAtivo.TextLineMatrix)
				egAtivo.TextMatrix = egAtivo.TextLineMatrix
				if achou[3] == "TD" {
					egAtivo.TextLeading = -ty
				}

				fmt.Fprintf(logResultado, "\n Page:[%-2d] Line[%-3d] Deslocamento de Texto: %#v", np, nl, achou)

			}

			// espaçamento de linha: tl TL
			if achou := regex.RegexTextLeading.FindStringSubmatch(linha); len(achou) > 1 {
				egAtivo.TextLeading, _ = strconv.ParseFloat(achou[1], 64)
			}

			// identificou aplicação de transparencia
			if achou := regex.RegexExtGState.FindStringSubmatch(linha); len(achou) > 1 {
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
			if achou := regex.RegexTextRenderMode.FindStringSubmatch(linha); len(achou) > 2 {
				egAtivo.RenderMode, _ = strconv.Atoi(achou[1])
				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] Render Mode: %#v ", np, nl, achou)
			}

			// comando de FONTE: [0]/[1]fonte [2]tamanho [3]Tf
			// precisa conferir se encontrou os o dois valores valores rgb por isso o len>2
			if achou := regex.RegexTextFont.FindStringSubmatch(linha); len(achou) > 3 {

				tamanho, _ := strconv.ParseFloat(achou[2], 64)
				egAtivo.Fonte = estadografico.TF{Fonte: achou[1], Tamanho: tamanho}
				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] TextFont: %#v ", np, nl, achou)

			}

			// comando  cor Escala de Cinza: [0][1]0.0 [2]g
			// precisa conferir se encontrou todos os valores
			if achou := regex.RegexCorCinza.FindStringSubmatch(linha); len(achou) > 2 {
				// extrai os canais CMYK
				cinza, _ := strconv.ParseFloat(achou[1], 64)
				egAtivo.CorPreenchimento = estadografico.RGB{R: cinza, G: cinza, B: cinza}

				// calcula valor de luminancia/tom de cinza
				egAtivo.Luminancia = cinza

				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] RG: %#v EG: %#v", np, nl, achou, egAtivo)

			}

			// comando  cor RGB: [0][1]0.0 [2]0.0 [3]0.0 [4]rg
			// precisa conferir se encontrou o match completo achou[0] e os três valores RGB achou[1] achou[2] achou[3] ; por isso precisa len>3
			if achou := regex.RegexCorRGB.FindStringSubmatch(linha); len(achou) > 3 {

				// extrai canais de cores
				r, _ := strconv.ParseFloat(achou[1], 64)
				g, _ := strconv.ParseFloat(achou[2], 64)
				b, _ := strconv.ParseFloat(achou[3], 64)

				//salva a cor
				egAtivo.CorPreenchimento = estadografico.RGB{R: r, G: g, B: b}

				// calcula valor de luminancia/tom de cinza
				egAtivo.Luminancia = cores.LuminanciaRGB(r, g, b)

				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] RG: %#v ", np, nl, achou)

			}
			// comando  cor CMYK: [0][1]0.0 [2]0.0 [3]0.0 [4]0.0 [5]rg
			// precisa conferir se encontrou todos os valores
			if achou := regex.RegexCorCMYK.FindStringSubmatch(linha); len(achou) > 4 {
				// extrai os canais CMYK
				c, _ := strconv.ParseFloat(achou[1], 64)
				m, _ := strconv.ParseFloat(achou[2], 64)
				y, _ := strconv.ParseFloat(achou[3], 64)
				k, _ := strconv.ParseFloat(achou[4], 64)

				//converte para RGB
				r, g, b := cores.ConverteCMYK2RGB(c, m, y, k)
				egAtivo.CorPreenchimento = estadografico.RGB{R: r, G: g, B: b}

				// calcula valor de luminancia/tom de cinza
				egAtivo.Luminancia = cores.LuminanciaCMYK(c, m, y, k)

				fmt.Fprintf(logResultado, "\n Page:[%d] Line[%3d] CMYK: %#v ", np, nl, achou)
			}

			// QUANDO IDENTIFICAR COMANDO PARA DESENHAR TEXTO
			// ANALISAR O ESTADO GRAFICO E EMITIR ALERTAS QUANDO HOUVER SUSPEITA DE TEXTO OCULTO
			if achou := regex.RegexDesenhaTexto.FindStringSubmatch(linha); len(achou) > 0 {
				// quando for desenhar identifica o estado grafico
				// se o estado grafico tiver configurações suspeitas, insere uma laerta
				x, y := estadografico.PosicaoTextoPagina(egAtivo)
				_, alturaEfetiva := estadografico.TamanhoFonteEfetivo(egAtivo)

				// 1 alerta: fonte muito pequena (nominal ou após CTM/TextMatrix)
				if egAtivo.Fonte.Tamanho < cfg.TamanhoMinimoFonte || alturaEfetiva < cfg.TamanhoMinimoFonte {
					listaAlertas = append(listaAlertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Fonte Pequena [%.4f]", alturaEfetiva), achou),
					})
				}
				// 2 alerta: luminancia muito alta / cor clara
				if egAtivo.Luminancia > cfg.LuminanciaMaxima {
					listaAlertas = append(listaAlertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Clarididade alta [%.2f]", egAtivo.Luminancia), achou),
					})
				}

				//3 alerta : modo renderização invisivel
				if egAtivo.RenderMode == 3 || egAtivo.RenderMode == 7 {
					listaAlertas = append(listaAlertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Modo Renderização  Invisivel [%d]", egAtivo.RenderMode), achou),
					})
				}

				//4 alerta : transparencia
				if egAtivo.CaPreenchimento < cfg.OpacidadeMinima || egAtivo.CaLinha < cfg.OpacidadeMinima {
					listaAlertas = append(listaAlertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s ", fmt.Sprintf("Texto Transparente [%.2f]", egAtivo.CaPreenchimento), achou),
					})
				}

				//5 alerta : texto fora da area de impressao (CropBox / MediaBox)
				if area := pagina.AreaVisivel(); area != nil {
					if !geometria.DentroAreaDeImpressao(x, y, area) {
						listaAlertas = append(listaAlertas, AlertaFormatacao{
							Pagina:    np,
							Linha:     nl,
							Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Texto fora da área de impressão (%.2f, %.2f)", x, y), achou),
						})
					}
				}

				// 6 alerta: escala horizontal colapsada (Tz)
				if egAtivo.EscalaHorinzontal < cfg.EscalaHorizontalMinima {
					listaAlertas = append(listaAlertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", fmt.Sprintf("Escala Horizontal [%.2f]", egAtivo.EscalaHorinzontal), achou),
					})
				}

				// 7 alerta: clipping path de área zero
				if egAtivo.ClipInvisivel {
					listaAlertas = append(listaAlertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("[%-40.40s]: texto %s", "Clipping Path área zero", achou),
					})
				}

				// 8 alerta: espaçamento negativo extremo entre caracteres (Tc)
				if egAtivo.CharSpacing < cfg.EspacamentoCaracteresMinimo {
					listaAlertas = append(listaAlertas, AlertaFormatacao{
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
			if regex.RegexNextLine.MatchString(linha) {
				translacao := [6]float64{1, 0, 0, 1, 0, -egAtivo.TextLeading}
				egAtivo.TextLineMatrix = geometria.MultiplicarMatrizes(translacao, egAtivo.TextLineMatrix)
				egAtivo.TextMatrix = egAtivo.TextLineMatrix
			}

			// captura retângulo definido por x y w h re
			if achou := regex.RegexRect.FindStringSubmatch(linha); len(achou) > 4 {
				rx, _ := strconv.ParseFloat(achou[1], 64)
				ry, _ := strconv.ParseFloat(achou[2], 64)
				rw, _ := strconv.ParseFloat(achou[3], 64)
				rh, _ := strconv.ParseFloat(achou[4], 64)
				rectPendente = &[4]float64{rx, ry, rw, rh}
			}

			// clipping path (W / W*): se o retângulo tiver área zero, marca estado como invisível
			if regex.RegexClipPath.MatchString(linha) && rectPendente != nil {
				if rectPendente[2] <= 0 || rectPendente[3] <= 0 {
					egAtivo.ClipInvisivel = true
				}
				rectPendente = nil
			}

			// oclusão Z-Order: retângulo preenchido desenhado após textos anteriores na mesma área
			if regex.RegexFillPath.MatchString(linha) && rectPendente != nil {
				if egAtivo.CaPreenchimento > cfg.OpacidadeMinima {
					minX, minY, maxX, maxY := geometria.TransformarRect(rectPendente, egAtivo.CTM)
					for _, t := range textosNaPagina {
						if t.X >= minX && t.X <= maxX && t.Y >= minY && t.Y <= maxY {
							listaAlertas = append(listaAlertas, AlertaFormatacao{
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

	if cfg.Debug {
		ImprimirAlertasTerminal(listaAlertas, true)
	}

	return listaAlertas, nil
}
