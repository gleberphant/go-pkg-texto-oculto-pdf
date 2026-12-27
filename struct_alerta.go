package gotextoocultopdf

// AlertaFormatacao representa um indício de texto oculto ou suspeito encontrado em uma página do PDF.
type AlertaFormatacao struct {
	// Pagina é o índice (base 0) da página onde o alerta foi identificado.
	Pagina int
	// Linha é o número da linha (base 0) no content stream extraído da página.
	Linha int
	// Descricao detalha o motivo do alerta e o trecho correspondente.
	Descricao string
	// TamanhoPt armazena o tamanho efetivo da fonte em pontos, quando aplicável.
	TamanhoPt float64
	// Luminancia armazena a luminância calculada da cor ativa (0.0 a 1.0).
	Luminancia float64
	// TrechoLinha guarda o trecho original da linha analisada, quando preenchido.
	TrechoLinha string
}
