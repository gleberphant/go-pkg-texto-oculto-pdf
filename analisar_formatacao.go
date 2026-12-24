package gotextoocultopdf

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
)

var logFile *os.File

type AlertaFormatacao struct {
	Pagina      int
	Linha       int
	Descricao   string
	TamanhoPt   float64
	Luminancia  float64
	TrechoLinha string
}

// o pdf é uma maquina de estados ; então a renderização occore na forma do estado atual
// ao ler o pdf é necessário acompanhar o estado; se a renderizaçãoe stiver muito clarar ou com fonte pequena então ativa alerta

type EstadoGrafico struct {
	renderMode   int
	tamanhoFonte float64
	luminancia   float64 // reune o calculo independente da forma da cor RGB, CMYK ou escala de cinza (G)
}

// os regex para encontrar no conteudo

func AnalisarFormatacaoPDF(caminho string) {
	var err error
	ctx := context.Background()

	logFileName := strings.TrimSuffix(filepath.Base(caminho), filepath.Ext(filepath.Base(caminho))) + ".txt"
	fmt.Printf("\n Criando LOG: %s \n", logFileName)

	logFile, err = os.Create(filepath.Join("./logs", logFileName))
	if err != nil {
		panic("erro ao criar arquivo de log")
	}

	defer logFile.Close()

	arquivoPdf, err := api.ReadContextFile(ctx, caminho)
	if err != nil {
		fmt.Printf("error ao ler arquivo PDF")
	}

	fmt.Printf("\n Analisando arquivo %s com %d paginas", arquivoPdf.StatsFileName, arquivoPdf.PageCount)

	var alertas []AlertaFormatacao

	// pilha de estado

	//var pilhaEG []EstadoGrafico
	var pilhaEG = make([]EstadoGrafico, 0, 20)

	var egAtivo = EstadoGrafico{
		renderMode:   1,
		tamanhoFonte: 10,
		luminancia:   0,
	}

	//analisar cada pagina do pdf
	for np := 1; np <= arquivoPdf.PageCount; np++ {

		fmt.Printf("\n ->>>Pagina  %d ", np)

		// extrair conteudo da pagina
		paginaReader, err := pdfcpu.ExtractPageContent(ctx, arquivoPdf, np)

		if err != nil {
			fmt.Printf("\n Error ou extrair conteudo da página %d %s", np, err.Error())
			continue
		}

		conteudoBytes, err := io.ReadAll(paginaReader)
		if err != nil {
			fmt.Printf("\n Error ao extrair byter do conteudo, pagina %d %s", np, err.Error())
			continue
		}

		//procurar linha por linha
		linhas := strings.Split(string(conteudoBytes), "\n")

		for nl, l := range linhas {

			linha := strings.TrimSpace(l)
			fmt.Fprintf(logFile, "\n%s", linha)

			if linha == "" {

				continue
			}

			// comando de desenhar o texto
			if achou := regexDesenhaTexto.FindString(linha); achou != "" {

				// pega o ultimo estado da pilha
				//egAtivo := pilhaEG[len(pilhaEG)-1]

				if egAtivo.tamanhoFonte < 4 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("Fonte Pequena [%f]: texto %s", egAtivo.tamanhoFonte, achou),
					})
				}
				//luminancia alta demais
				if egAtivo.luminancia > 0.8 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("Clarididade alta [%f] : texto %s ", egAtivo.luminancia, achou),
					})
				}

				//render mode invisivel
				if egAtivo.renderMode == 3 {
					alertas = append(alertas, AlertaFormatacao{
						Pagina:    np,
						Linha:     nl,
						Descricao: fmt.Sprintf("Modo Renderização Invisivel [%d]: texto %s ", egAtivo.renderMode, achou),
					})
				}
			}

			// salvar estado
			if regexSaveState.Match([]byte(linha)) {

				pilhaEG = append(pilhaEG, egAtivo)

			}

			//carregas estado
			if regexLoadState.Match([]byte(linha)) {
				egAtivo = pilhaEG[len(pilhaEG)-1]
				pilhaEG = pilhaEG[:len(pilhaEG)-1]

			}

			//recuperar estado
			// comandos de formatação
			if achou := regexRenderModeInvisivel.FindStringSubmatch(linha); achou != nil {

				egAtivo.renderMode = 3
				fmt.Printf("\n Page:[%d] Line[%3d] Render MOde: %#v EG: %#v", np, nl, achou, egAtivo)

			}

			// procurar comando de mudança de FONTE: [0]/[1]fonte [2]tamanho [3]Tf
			//precisa conferir se encontrou os o dois valores valores rgb por isso o len>2
			if achou := regexTextFont.FindStringSubmatch(linha); len(achou) > 2 {

				tamanho, _ := strconv.ParseFloat(achou[2], 64)

				egAtivo.tamanhoFonte = tamanho

				fmt.Printf("\n Page:[%d] Line[%3d] TextFont: %#v EG: %#v", np, nl, achou, egAtivo)

			}

			// procurar comando de mudança de cor RGB: [0][1]0.0 [2]0.0 [3]0.0 [4]rg
			// precisa conferir se encontrou o match completo achou[0] e os três valores RGB achou[1] achou[2] achou[3] ; por isso precisa len>3
			if achou := regexCorRGB.FindStringSubmatch(linha); len(achou) > 3 {

				// extrai canais de cores
				r, _ := strconv.ParseFloat(achou[1], 64)
				g, _ := strconv.ParseFloat(achou[2], 64)
				b, _ := strconv.ParseFloat(achou[3], 64)

				// calcula valor de luminancia/tom de cinza
				egAtivo.luminancia = LuminanciaRGB(r, g, b)

				fmt.Printf("\n Page:[%d] Line[%3d] RG: %#v EG: %#v", np, nl, achou, egAtivo)

			}

			//precisa conferir se encontrou os tres valores rgb por isso o len>3
			if achou := regexCorCMYK.FindStringSubmatch(linha); len(achou) > 4 {

				// extrai os canais cmyk
				c, _ := strconv.ParseFloat(achou[1], 64)
				m, _ := strconv.ParseFloat(achou[2], 64)
				y, _ := strconv.ParseFloat(achou[3], 64)
				k, _ := strconv.ParseFloat(achou[4], 64)

				// calcula valor de luminancia/tom de cinza
				egAtivo.luminancia = LuminanciaCMYK(c, m, y, k)

				fmt.Printf("\n Page:[%d] Line[%3d] RG: %#v EG: %#v", np, nl, achou, egAtivo)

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

	// converte c, m, y, k para RGB
	r := (1.0 - c) * (1.0 - k)
	g := (1.0 - m) * (1.0 - k)
	b := (1.0 - y) * (1.0 - k)

	return LuminanciaRGB(r, g, b)

}

// recebe cores RGB e converte para escala de cinza/ luminancia
func LuminanciaRGB(r, g, b float64) float64 {
	return 0.2126*r + 0.7152*g + 0.0722*b

}
