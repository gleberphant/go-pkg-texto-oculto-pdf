package textooculto

// ParametrosAnalise define os limiares e opções de comportamento usados por BuscarTextoOcultoPDF.
type ParametrosAnalise struct {
	// TamanhoMinimoFonte define o tamanho mínimo (em pontos) abaixo do qual a fonte gera alerta. Padrão: 4.0.
	TamanhoMinimoFonte float64
	// LuminanciaMaxima define a luminância (0.0 a 1.0) acima da qual a cor do texto é considerada clara demais. Padrão: 0.8.
	LuminanciaMaxima float64
	// OpacidadeMinima define o valor mínimo de alpha (ca/CA) antes de alertar texto transparente. Padrão: 0.5.
	OpacidadeMinima float64
	// EscalaHorizontalMinima define a escala horizontal mínima (Tz, em %) antes de alertar texto colapsado. Padrão: 20.0.
	EscalaHorizontalMinima float64
	// EspacamentoCaracteresMinimo define o menor valor aceito de Tc antes de alertar espaçamento negativo extremo. Padrão: -2.0.
	EspacamentoCaracteresMinimo float64
	// Debug, quando verdadeiro, imprime os alertas encontrados no terminal ao final da análise.
	Debug bool
	// GerarLog, quando verdadeiro, grava os arquivos de log do content stream e da análise no disco.
	GerarLog bool
}

// ParametrosPadrao retorna a configuração padrão de análise para BuscarTextoOcultoPDF.
func ParametrosPadrao() ParametrosAnalise {
	return ParametrosAnalise{
		TamanhoMinimoFonte:          3.0,
		LuminanciaMaxima:            0.8,
		OpacidadeMinima:             0.5,
		EscalaHorizontalMinima:      20.0,
		EspacamentoCaracteresMinimo: -2.0,
		Debug:                       false,
		GerarLog:                    true,
	}
}
