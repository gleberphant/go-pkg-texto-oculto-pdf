/*
Pacote: go-pkg-texto-oculto-pdf (internal/regex)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Centraliza as expressões regulares compiladas para reconhecer operadores de texto, cores, matrizes e caminhos.
*/

// Package regex centraliza as expressões regulares compiladas usadas para identificar
// operadores do content stream do PDF (texto, cores, matrizes, estado gráfico e caminhos).
package regex

import "regexp"

var (
	// RegexDesenhaTexto identifica comandos que efetivamente imprimem texto na página:
	// strings literais (...), strings hexadecimais <...> ou arrays [...] seguidos de Tj, TJ, ' ou ".
	RegexDesenhaTexto = regexp.MustCompile(`(?:\((?:\\.|[^\\)])*\)|<[0-9A-Fa-f\s]+>|\[.*?\])\s*(?:Tj|TJ|'|")`)

	// Operadores de bloco de texto e pilha de estado gráfico.
	RegexBeginText = regexp.MustCompile(`\bBT\b`) // Inicia um objeto de texto e reseta TextMatrix/TextLineMatrix.
	RegexSaveState = regexp.MustCompile(`\bq\b`)  // Salva o estado gráfico atual na pilha.
	RegexLoadState = regexp.MustCompile(`\bQ\b`)  // Restaura o estado gráfico anterior da pilha.

	// RegexTextRenderMode captura o modo de renderização de texto (ex.: "3 Tr" ou "7 Tr" = texto invisível).
	RegexTextRenderMode = regexp.MustCompile(`(\d+)\s+(Tr\b)`)

	// Operadores de cor para preenchimento (minúsculas) e contorno (maiúsculas).
	RegexCorRGB   = regexp.MustCompile(`([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+(?:rg|RG\b)`)
	RegexCorCMYK  = regexp.MustCompile(`([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+[kK]\b`)
	RegexCorCinza = regexp.MustCompile(`([0-9]*\.?[0-9]+)\s+([gG]\b)`)

	// RegexTextFont captura a seleção de fonte e tamanho nominal no formato "/NomeFonte tamanho Tf".
	RegexTextFont = regexp.MustCompile(`(/[^\s/<>\[\]()#]+)\s+([0-9]*\.?[0-9]+)\s+(Tf\b)`)

	// Operadores de posicionamento, escala e espaçamento de texto e página.
	RegexTextMatrix       = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+Tm\b`)
	RegexTextMove         = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(T[dD])\b`)
	RegexTextLeading      = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+TL\b`)
	RegexNextLine         = regexp.MustCompile(`\bT\*`)
	RegexCTM              = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+cm\b`)
	RegexEscalaHorizontal = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(\bTz\b)`)
	RegexCharSpacing      = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+Tc\b`)

	// RegexExtGState captura a aplicação de um dicionário de estado gráfico estendido ("/Nome gs"), usado para opacidade.
	RegexExtGState = regexp.MustCompile(`/([^\s/<>\[\]()#]+)\s+gs\b`)

	// Operadores de recorte (clipping) e construção/preenchimento de retângulos (usados para fundo e oclusão Z-Order).
	RegexClipPath = regexp.MustCompile(`\bW\*?\b`)
	RegexRect     = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+re\b`)
	RegexFillPath = regexp.MustCompile(`(?:^|\s)(?:f\*?|F|[bB]\*?)(?:$|\s)`)
)
