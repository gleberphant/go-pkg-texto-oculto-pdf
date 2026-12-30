/*
Pacote: go-pkg-texto-oculto-pdf (textooculto)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Define ParametrosAnalise e os valores padrão em ParametrosPadrao para configurar os limiares do detector.
*/

package textooculto

import "os"

// ParametrosAnalise define os limiares e opções de comportamento usados por BuscarTextoOcultoPDF.
type ParametrosAnalise struct {
	// TamanhoMinimoFonte define o tamanho mínimo (em pontos) abaixo do qual a fonte gera alerta. Padrão: 3.0.
	TamanhoMinimoFonte float64
	// LuminanciaMaxima define a luminância (0.0 a 1.0) mantida para compatibilidade de configuração. Padrão: 0.8.
	LuminanciaMaxima float64
	// ContrasteMinimo define a razão de contraste mínima WCAG (1.0 a 21.0) entre a cor do texto e a cor de fundo. Padrão: 1.5.
	ContrasteMinimo float64
	// OpacidadeMinima define o valor mínimo de alpha (ca/CA) antes de alertar texto transparente. Padrão: 0.5.
	OpacidadeMinima float64
	// EscalaHorizontalMinima define a escala horizontal mínima (Tz, em %) antes de alertar texto colapsado. Padrão: 20.0.
	EscalaHorizontalMinima float64
	// EspacamentoCaracteresMinimo define o menor valor aceito de Tc antes de alertar espaçamento negativo extremo. Padrão: -2.0.
	EspacamentoCaracteresMinimo float64
	// Debug, quando verdadeiro, grava arquivos .debug em debug/ (comandos encontrados e conteúdo linha a linha) e exibe mensagem de conclusão.
	Debug bool
	// LogComandosEncontrados recebe opcionalmente o arquivo de saída para registrar comandos gráficos encontrados.
	LogComandosEncontrados *os.File
	// LogVersaoPdfEmTxt recebe opcionalmente o arquivo de saída para registrar o content stream extraído linha a linha.
	LogVersaoPdfEmTxt *os.File
}

// ParametrosPadrao retorna a configuração padrão de análise para BuscarTextoOcultoPDF.
func ParametrosPadrao() ParametrosAnalise {
	return ParametrosAnalise{
		TamanhoMinimoFonte:          3.0,
		LuminanciaMaxima:            0.8,
		ContrasteMinimo:             1.5,
		OpacidadeMinima:             0.5,
		EscalaHorizontalMinima:      20.0,
		EspacamentoCaracteresMinimo: -2.0,
		Debug:                       false,
		LogComandosEncontrados:      nil,
		LogVersaoPdfEmTxt:           nil,
	}
}
