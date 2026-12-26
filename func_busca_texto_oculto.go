package gotextoocultopdf

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var logFile *os.File

var alertas []AlertaFormatacao

func BuscarTextoOcultoPDF(caminho string) {
	ctx := context.Background()

	logFile = CriarLogPDF(caminho)
	defer logFile.Close()

	var pdf = NovoPDF(caminho, ctx)

	for np, pagina := range pdf.Paginas {

		fmt.Printf("\nAnalisando página %d", np)
		// Ler linha por linha da pagina
		linhas := strings.Split(string(pagina.ConteudoBytes), "\n")

		// cada página zera a maquina de estado grafico do PDF e a pilha de estados
		var pilhaEG []EstadoGrafico
		var egAtivo = EstadoPadrao()

		for nl, l := range linhas {
			linha := strings.TrimSpace(l)
			fmt.Fprintf(logFile, "\n%s", linha)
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

			// identificou aplicação de transparencia
			if achou := reExtGState.FindStringSubmatch(linha); len(achou) > 1 {
				chaveEGS := achou[1]
				egs, ok := pagina.EGS[chaveEGS]

				if ok {
					egAtivo.CaPreenchimento = egs.CaPreenchimento
					egAtivo.CaLinha = egs.CaLinha
				}

				fmt.Printf("\n Page:[%d] Line[%3d] ExtGState: %#v e %#v", np, nl, achou, egs)
			}

			// Modo de Renderização - [0]/[1]0 [2]Tr
			// precisa conferir se encontrou todos valores
			if achou := regexTextRenderMode.FindStringSubmatch(linha); len(achou) > 2 {
				egAtivo.RenderMode, _ = strconv.Atoi(achou[1])
				fmt.Printf("\n Page:[%d] Line[%3d] Render Mode: %#v ", np, nl, achou)
			}

			// comando de FONTE: [0]/[1]fonte [2]tamanho [3]Tf
			// precisa conferir se encontrou os o dois valores valores rgb por isso o len>2
			if achou := regexTextFont.FindStringSubmatch(linha); len(achou) > 3 {

				tamanho, _ := strconv.ParseFloat(achou[2], 64)
				egAtivo.Fonte = Tf{Fonte: achou[1], Tamanho: tamanho}
				//fmt.Printf("\n Page:[%d] Line[%3d] TextFont: %#v ", np, nl, achou)

			}

			// comando  cor Escala de Cinza: [0][1]0.0 [2]g
			// precisa conferir se encontrou todos os valores
			if achou := regexCorCinza.FindStringSubmatch(linha); len(achou) > 2 {
				// extrai os canais CMYK
				cinza, _ := strconv.ParseFloat(achou[1], 64)
				egAtivo.CorPreenchimento = Rgb{cinza, cinza, cinza}

				// calcula valor de luminancia/tom de cinza
				egAtivo.Luminancia = cinza

				//fmt.Printf("\n Page:[%d] Line[%3d] RG: %#v EG: %#v", np, nl, achou, egAtivo)

			}

			// comando  cor RGB: [0][1]0.0 [2]0.0 [3]0.0 [4]rg
			// precisa conferir se encontrou o match completo achou[0] e os três valores RGB achou[1] achou[2] achou[3] ; por isso precisa len>3
			if achou := regexCorRGB.FindStringSubmatch(linha); len(achou) > 3 {

				// extrai canais de cores
				r, _ := strconv.ParseFloat(achou[1], 64)
				g, _ := strconv.ParseFloat(achou[2], 64)
				b, _ := strconv.ParseFloat(achou[3], 64)

				//salva a cor
				egAtivo.CorPreenchimento = Rgb{r, g, b}

				// calcula valor de luminancia/tom de cinza
				egAtivo.Luminancia = LuminanciaRGB(r, g, b)

				//fmt.Printf("\n Page:[%d] Line[%3d] RG: %#v ", np, nl, achou)

			}
			// comando  cor CMYK: [0][1]0.0 [2]0.0 [3]0.0 [4]0.0 [5]rg
			// precisa conferir se encontrou todos os valores
			if achou := regexCorCMYK.FindStringSubmatch(linha); len(achou) > 5 {
				// extrai os canais CMYK
				c, _ := strconv.ParseFloat(achou[1], 64)
				m, _ := strconv.ParseFloat(achou[2], 64)
				y, _ := strconv.ParseFloat(achou[3], 64)
				k, _ := strconv.ParseFloat(achou[4], 64)

				//converte para RGB
				r, g, b := ConverteCMYK2RGB(c, m, y, k)
				egAtivo.CorPreenchimento = Rgb{r, g, b}

				// calcula valor de luminancia/tom de cinza
				egAtivo.Luminancia = LuminanciaCMYK(c, m, y, k)

				fmt.Printf("\n Page:[%d] Line[%3d] CMYK: %#v ", np, nl, achou)

			}

			// QUANDO IDENTIFICAR COMANDO PARA DESENHAR TEXTO
			// ANALISAR O ESTADO GRAFICO E EMITIR ALERTAS QUANDO HOUVER SUSPEITA DE TEXTO OCULTO
			if achou := regexDesenhaTexto.FindString(linha); achou != "" {
				// quando for desenhar identifica o estado grafico
				// se o estado grafico tiver configurações suspeitas, insere uma laerta

				// 1 alerta: fonte muito pequena
				if egAtivo.Fonte.Tamanho < 4 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("Fonte Pequena [%f]: texto %s", egAtivo.Fonte.Tamanho, achou),
					})
				}
				// 2 alerta: luminancia muito alta / cor clara
				if egAtivo.Luminancia > 0.8 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("Clarididade alta [%f] : texto %s ", egAtivo.Luminancia, achou),
					})
				}

				//3 alerta : modo renderização invisivel
				if egAtivo.RenderMode == 3 || egAtivo.RenderMode == 7 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("Modo Renderização Invisivel [%d]: texto %s ", egAtivo.RenderMode, achou),
					})
				}

				//4 alerta : transparencia
				if egAtivo.CaPreenchimento < 0.5 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("Texto Transparente [%f]: texto %s ", egAtivo.CaPreenchimento, achou),
					})
				}
			}
		}
	}

	// final todas paginas
	fmt.Println("\n===================================================== ")
	fmt.Println("ALERTAS IDENTIFICADOS ")
	for _, alerta := range alertas {

		fmt.Printf("\n [Pagina: %d, Linha: %d ] %s", alerta.Pagina, alerta.Linha, alerta.Descricao)
	}

	fmt.Println("\n========================================================")

}

func LuminanciaCMYK(c, m, y, k float64) float64 {
	return LuminanciaRGB(ConverteCMYK2RGB(c, m, y, k))

}

func ConverteCMYK2RGB(c, m, y, k float64) (float64, float64, float64) {
	// converte c, m, y, k para RGB
	r := (1.0 - c) * (1.0 - k)
	g := (1.0 - m) * (1.0 - k)
	b := (1.0 - y) * (1.0 - k)
	return r, g, b
}

// recebe cores RGB e converte para escala de cinza/ luminancia
func LuminanciaRGB(r, g, b float64) float64 {
	return 0.2126*r + 0.7152*g + 0.0722*b

}
