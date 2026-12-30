/*
Pacote: go-pkg-texto-oculto-pdf (internal/alertas)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Define as estruturas de alertas emitidos e dos textos analisados para checagem de oclusão.
*/

// Package alertas define as estruturas de dados usadas para registrar
// indícios de texto oculto e metadados dos textos analisados em cada página.
package alertas

// AlertaFormatacao representa um indício de texto oculto ou suspeito encontrado em uma página do PDF.
type AlertaFormatacao struct {
	// Pagina é o índice (base 0) da página onde o alerta foi identificado.
	Pagina int
	// Linha é o número da linha (base 0) no content stream extraído da página.
	Linha int
	// Descricao detalha o motivo do alerta (ex.: "Baixo contraste", "Fonte Pequena").
	Descricao string
	// TrechoLinha guarda o comando ou trecho do content stream que originou o alerta.
	TrechoLinha string
}

// TextoAnalisado registra um bloco de texto já desenhado na página junto com sua posição
// efetiva em coordenadas da página. Ele é armazenado para permitir a verificação posterior
// de oclusão Z-Order (quando um retângulo preenchido é desenhado por cima do texto).
type TextoAnalisado struct {
	Texto      string
	Linha      int
	Pagina     int
	X          float64
	Y          float64
	Luminancia float64
}
