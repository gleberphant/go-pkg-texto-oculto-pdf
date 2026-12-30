/*
Pacote: go-pkg-texto-oculto-pdf (textooculto)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Implementa BuscarTextoOcultoPDF, interpretando o content stream e analisando contraste, tamanho, opacidade e oclusão.
*/

package textooculto

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/alertas"
	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/cores"
	estadografico "github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/estado_grafico"
	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/geometria"
	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/pdf"
	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/regex"
)

type AlertaFormatacao = alertas.AlertaFormatacao
type TextoAnalisado = alertas.TextoAnalisado

// fundoRetangulo representa uma área retangular já preenchida na página (em coordenadas absolutas),
// usada para determinar a cor de fundo sob textos desenhados posteriormente.
type fundoRetangulo struct {
	MinX, MinY, MaxX, MaxY float64
	Cor                    estadografico.RGB
	Alpha                  float64
}

// BuscarTextoOcultoPDF carrega o arquivo PDF em caminho, inicializa os arquivos .debug
// quando cfg.Debug é true e delega a análise do content stream de cada página para analisarPagina.
// Aceita opcionalmente um ParametrosAnalise para customizar limiares e opções de depuração.
func BuscarTextoOcultoPDF(caminho string, params ...ParametrosAnalise) ([]AlertaFormatacao, error) {
	var err error
	var cfg ParametrosAnalise
	var docPdf *pdf.PdfStruct
	var listaAlertas []AlertaFormatacao

	cfg = ParametrosPadrao()

	if len(params) > 0 {
		cfg = params[0]
		if cfg.ContrasteMinimo <= 0 {
			cfg.ContrasteMinimo = ParametrosPadrao().ContrasteMinimo
		}
	}

	ctx := context.Background()

	// se modo debug habilitado então ele gera um relatorio de todos comandos encontrados
	// e tb um arquivo txt para conferencia
	if cfg.Debug {

		cfg.LogComandosEncontrados, err = criarArquivoDebug("ComandosEncontrados-" + filepath.Base(caminho))

		if err != nil {
			return nil, fmt.Errorf("Não foi possivel criar logComandosEncontrados : %w", err)
		}

		cfg.LogVersaoPdfEmTxt, err = criarArquivoDebug("Prova-" + filepath.Base(caminho))

		if err != nil {
			return nil, fmt.Errorf("Não foi possivel criar versaoPdfEmTxt: %w", err)
		}

		defer cfg.LogVersaoPdfEmTxt.Close()
		defer cfg.LogComandosEncontrados.Close()
	}

	//carrega  o pdf e todas suas paginas
	docPdf, err = pdf.NovoPdfStruct(ctx, caminho)

	if err != nil {
		return nil, err
	}

	// analisar cada pagina
	for np, pagina := range docPdf.Paginas {

		alertas, err := analisarPagina(np, &pagina, &cfg)
		if err != nil {
			fmt.Printf("\n Error ao analisar pagina [%d] : %s \n ", np, err.Error())
		}

		listaAlertas = append(listaAlertas, alertas...)

	}

	if cfg.Debug {
		fmt.Println("Análise concluida ..... ")
	}

	// verifica se modo debug habilitado

	return listaAlertas, nil
}

// analisarPagina interpreta o content stream de uma página linha a linha simulando a máquina
// de estados gráficos do PDF (pilha q/Q, matrizes CTM/Tm, fontes, cores, transparências,
// clipping e retângulos de fundo) e retorna os alertas encontrados.
//
// Para cada comando de desenho de texto (Tj/TJ/'/"), verifica 8 técnicas de ocultação:
// 1. Fonte muito pequena (nominal ou reduzida por matriz);
// 2. Baixo contraste WCAG 2.1 entre a cor do texto e a cor de fundo na posição (x, y);
// 3. Modo de renderização invisível (3 Tr ou 7 Tr);
// 4. Transparência elevada (ca ou CA abaixo do mínimo);
// 5. Texto posicionado fora da área visível (CropBox / MediaBox);
// 6. Escala horizontal colapsada (Tz);
// 7. Clipping path de área zero;
// 8. Espaçamento negativo extremo entre caracteres (Tc), além de oclusão Z-Order posterior.
func analisarPagina(np int, pagina *pdf.Pagina, cfg *ParametrosAnalise) ([]AlertaFormatacao, error) {

	// separar todas linhas da pagina linha por linha da pagina
	linhas := strings.Split(string(pagina.ConteudoBytes), "\n")

	var listaAlertas []AlertaFormatacao

	// cada página zera a maquina de estado grafico do PDF e a pilha de estados
	var pilhaEG []estadografico.EstadoGrafico
	var egAtivo = estadografico.EstadoPadrao()
	var textosNaPagina []TextoAnalisado
	var fundosNaPagina []fundoRetangulo
	var rectPendente *[4]float64

	logVersaoPdfEmTxt := cfg.LogVersaoPdfEmTxt

	logComandosEncontrados := cfg.LogComandosEncontrados

	for nl, l := range linhas {
		linha := strings.TrimSpace(l)

		if logVersaoPdfEmTxt != nil {
			fmt.Fprintf(logVersaoPdfEmTxt, "\n[%d][%d]%s", np, nl, linha)
		}

		// se a linha estiver em branco pula para diminuir processamento
		if linha == "" {
			continue
		}

		/// atualizar o estado grafico de acordo com os comandos encontrados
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
			if logComandosEncontrados != nil {
				fmt.Fprintf(logComandosEncontrados, "\n Page:[%-2d] Line[%-3d] Escala Horizontal: %#v", np, nl, achou)
			}

		}

		// espaçamento entre caracteres: tc Tc
		if achou := regex.RegexCharSpacing.FindStringSubmatch(linha); len(achou) > 1 {
			egAtivo.CharSpacing, _ = strconv.ParseFloat(achou[1], 64)
		}

		// matriz de transformação atual (CurrentTransformationMatrix): a b c d e f cm
		if achou := regex.RegexCTM.FindStringSubmatch(linha); len(achou) > 6 {
			m := geometria.ParseMatriz6(achou[1:7])
			egAtivo.CTM = geometria.MultiplicarMatrizes(m, egAtivo.CTM)
			if logComandosEncontrados != nil {
				fmt.Fprintf(logComandosEncontrados, "\n Page:[%-2d] Line[%-3d] Matriz de Transformação : %#v", np, nl, achou)
			}
		}

		// matriz de texto: a b c d e f Tm
		if achou := regex.RegexTextMatrix.FindStringSubmatch(linha); len(achou) > 6 {
			m := geometria.ParseMatriz6(achou[1:7])
			egAtivo.TextMatrix = m
			egAtivo.TextLineMatrix = m
			if logComandosEncontrados != nil {
				fmt.Fprintf(logComandosEncontrados, "\n Page:[%-2d] Line[%-3d] Matriz de Texto: %#v", np, nl, achou)
			}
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

			if logComandosEncontrados != nil {
				fmt.Fprintf(logComandosEncontrados, "\n Page:[%-2d] Line[%-3d] Deslocamento de Texto: %#v", np, nl, achou)
			}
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
			if logComandosEncontrados != nil {
				fmt.Fprintf(logComandosEncontrados, "\n Page:[%-2d] Line[%-3d] ExtGState: %#v", np, nl, achou)
			}
		}

		// Modo de Renderização - [0]/[1]0 [2]Tr
		// precisa conferir se encontrou todos valores
		if achou := regex.RegexTextRenderMode.FindStringSubmatch(linha); len(achou) > 2 {
			egAtivo.RenderMode, _ = strconv.Atoi(achou[1])
			if logComandosEncontrados != nil {
				fmt.Fprintf(logComandosEncontrados, "\n Page:[%-2d] Line[%-3d] Render Mode: %#v ", np, nl, achou)
			}
		}

		// comando de FONTE: [0]/[1]fonte [2]tamanho [3]Tf
		// precisa conferir se encontrou os o dois valores valores rgb por isso o len>2
		if achou := regex.RegexTextFont.FindStringSubmatch(linha); len(achou) > 3 {

			tamanho, _ := strconv.ParseFloat(achou[2], 64)
			egAtivo.Fonte = estadografico.TF{Fonte: achou[1], Tamanho: tamanho}

			if logComandosEncontrados != nil {
				fmt.Fprintf(logComandosEncontrados, "\n Page:[%-2d] Line[%-3d] TextFont: %#v ", np, nl, achou)
			}
		}

		// comando  cor Escala de Cinza: [0][1]0.0 [2]g
		// precisa conferir se encontrou todos os valores
		if achou := regex.RegexCorCinza.FindStringSubmatch(linha); len(achou) > 2 {
			// extrai os canais CMYK
			cinza, _ := strconv.ParseFloat(achou[1], 64)
			egAtivo.CorPreenchimento = estadografico.RGB{R: cinza, G: cinza, B: cinza}

			// calcula valor de luminancia/tom de cinza
			egAtivo.Luminancia = cinza
			if logComandosEncontrados != nil {
				fmt.Fprintf(logComandosEncontrados, "\n Page:[%d] Line[%3d] RG: %#v EG: %#v", np, nl, achou, egAtivo)
			}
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
			if logComandosEncontrados != nil {
				fmt.Fprintf(logComandosEncontrados, "\n Page:[%d] Line[%3d] RG: %#v ", np, nl, achou)
			}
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
			if logComandosEncontrados != nil {
				fmt.Fprintf(logComandosEncontrados, "\n Page:[%d] Line[%3d] CMYK: %#v ", np, nl, achou)
			}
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
					Pagina:      np,
					Linha:       nl,
					Descricao:   fmt.Sprintf("Fonte Pequena [%.4f]", alturaEfetiva),
					TrechoLinha: fmt.Sprintf("%s", achou),
				})
			}

			// 2 alerta: baixo contraste entre cor do texto e cor de fundo na posição.
			// Parte da cor padrão do papel (branco RGB{1, 1, 1}) e percorre os retângulos preenchidos
			// anteriormente na ordem em que foram desenhados: se (x, y) estiver dentro do retângulo,
			// substitui a cor (quando opaco) ou aplica alpha blending (quando semitransparente).

			corFundo := estadografico.RGB{R: 1, G: 1, B: 1}

			for _, f := range fundosNaPagina {
				if x >= f.MinX && x <= f.MaxX && y >= f.MinY && y <= f.MaxY {
					if f.Alpha >= 1.0 {
						corFundo = f.Cor
					} else if f.Alpha > 0 {
						a := f.Alpha
						corFundo = estadografico.RGB{
							R: corFundo.R*(1-a) + f.Cor.R*a,
							G: corFundo.G*(1-a) + f.Cor.G*a,
							B: corFundo.B*(1-a) + f.Cor.B*a,
						}
					}
				}
			}

			lumTexto := cores.LuminanciaRelativa(
				egAtivo.CorPreenchimento.R,
				egAtivo.CorPreenchimento.G,
				egAtivo.CorPreenchimento.B,
			)

			lumFundo := cores.LuminanciaRelativa(corFundo.R, corFundo.G, corFundo.B)
			contraste := cores.RazaoContraste(lumTexto, lumFundo)
			if contraste < cfg.ContrasteMinimo {
				listaAlertas = append(listaAlertas, AlertaFormatacao{
					Pagina:      np,
					Linha:       nl,
					Descricao:   fmt.Sprintf("Baixo contraste [%.2f:1]", contraste),
					TrechoLinha: fmt.Sprintf("%s", achou),
				})
			}

			//3 alerta : modo renderização invisivel
			if egAtivo.RenderMode == 3 || egAtivo.RenderMode == 7 {
				listaAlertas = append(listaAlertas, AlertaFormatacao{
					Pagina:      np,
					Linha:       nl,
					Descricao:   fmt.Sprintf("Modo Renderização  Invisivel [%d]", egAtivo.RenderMode),
					TrechoLinha: fmt.Sprintf("%s", achou),
				})
			}

			//4 alerta : transparencia
			if egAtivo.CaPreenchimento < cfg.OpacidadeMinima || egAtivo.CaLinha < cfg.OpacidadeMinima {
				listaAlertas = append(listaAlertas, AlertaFormatacao{
					Pagina:      np,
					Linha:       nl,
					Descricao:   fmt.Sprintf("Texto Transparente [%.2f]", egAtivo.CaPreenchimento),
					TrechoLinha: fmt.Sprintf("%s", achou),
				})
			}

			//5 alerta : texto fora da area de impressao (CropBox / MediaBox)
			if area := pagina.AreaVisivel(); area != nil {
				if !geometria.DentroAreaDeImpressao(x, y, area) {
					listaAlertas = append(listaAlertas, AlertaFormatacao{
						Pagina:      np,
						Linha:       nl,
						Descricao:   fmt.Sprintf("Texto fora da área de impressão (%.2f, %.2f)", x, y),
						TrechoLinha: fmt.Sprintf("%s", achou),
					})
				}
			}

			// 6 alerta: escala horizontal colapsada (Tz)
			if egAtivo.EscalaHorinzontal < cfg.EscalaHorizontalMinima {
				listaAlertas = append(listaAlertas, AlertaFormatacao{
					Pagina:      np,
					Linha:       nl,
					Descricao:   fmt.Sprintf("Escala Horizontal [%.2f]", egAtivo.EscalaHorinzontal),
					TrechoLinha: fmt.Sprintf("%s", achou),
				})
			}

			// 7 alerta: clipping path de área zero
			if egAtivo.ClipInvisivel {
				listaAlertas = append(listaAlertas, AlertaFormatacao{
					Pagina:      np,
					Linha:       nl,
					Descricao:   fmt.Sprintf("Clipping Path área zero [%v]", egAtivo.ClipInvisivel),
					TrechoLinha: fmt.Sprintf("%s", achou),
				})
			}

			// 8 alerta: espaçamento negativo extremo entre caracteres (Tc)
			if egAtivo.CharSpacing < cfg.EspacamentoCaracteresMinimo {
				listaAlertas = append(listaAlertas, AlertaFormatacao{
					Pagina:      np,
					Linha:       nl,
					Descricao:   fmt.Sprintf("Espaçamento negativo [%.2f Tc]", egAtivo.CharSpacing),
					TrechoLinha: fmt.Sprintf("%s", achou),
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
		// e registro de camada de fundo para análise de contraste de textos posteriores
		if regex.RegexFillPath.MatchString(linha) && rectPendente != nil {
			minX, minY, maxX, maxY := geometria.TransformarRect(rectPendente, egAtivo.CTM)
			if egAtivo.CaPreenchimento > 0 {
				fundosNaPagina = append(fundosNaPagina, fundoRetangulo{
					MinX:  minX,
					MinY:  minY,
					MaxX:  maxX,
					MaxY:  maxY,
					Cor:   egAtivo.CorPreenchimento,
					Alpha: egAtivo.CaPreenchimento,
				})
			}
			if egAtivo.CaPreenchimento > cfg.OpacidadeMinima {
				for _, t := range textosNaPagina {
					if t.X >= minX && t.X <= maxX && t.Y >= minY && t.Y <= maxY {
						listaAlertas = append(listaAlertas, AlertaFormatacao{
							Pagina:      t.Pagina,
							Linha:       t.Linha,
							Descricao:   "Oclusão Z-Order [texto coberto por retângulo]",
							TrechoLinha: linha,
						})
					}
				}
			}
			rectPendente = nil
		}
	}

	return listaAlertas, nil

}
