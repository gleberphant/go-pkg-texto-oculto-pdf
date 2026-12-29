package regex

import "regexp"

var (

	// Operadores que efetivamente desenham texto
	//RegexDesenhaTexto = regexp.MustCompile(`.+Tj`)
	RegexDesenhaTexto = regexp.MustCompile(`(?:\((?:\\.|[^\\)])*\)|<[0-9A-Fa-f\s]+>|\[.*?\])\s*(?:Tj|TJ|'|")`)

	// Blocos e pilha de estado gráfico
	RegexBeginText = regexp.MustCompile(`\bBT\b`)
	RegexSaveState = regexp.MustCompile(`\bq\b`)
	RegexLoadState = regexp.MustCompile(`\bQ\b`)

	// 1. Modo de renderização (3 = invisível)
	RegexTextRenderMode = regexp.MustCompile(`(\d+)\s+(Tr\b)`)
	//regexRenderModeInvisivel = regexp.MustCompile(`(\b[37])\s+(Tr\b)`) // Captura exatamente 3 Tr ou 7 Tr (ambos os modos invisíveis do PDF)

	// 2. Cores de preenchimento (minúsculas) e contorno (maiúsculas)
	// RGB: 0.0 0.0 0.0 rg
	//RegexCorRGB = regexp.MustCompile(`(?:^|\s)([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)\s+(rg)(?:\s|$)`)
	RegexCorRGB = regexp.MustCompile(`([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+(?:rg|RG\b)`)

	// CMYK: 0.0 0.0 0.0 0.0 K

	//RegexCorCMYK = regexp.MustCompile(`(?:^|\s)([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)\s+(k)(?:\s|$)`)
	RegexCorCMYK = regexp.MustCompile(`([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+[kK]\b`)

	// GrayScale: 0.0 g
	//regexCorGray = regexp.MustCompile(`(?:^|\s)([0-9.]+)\s+g(?:\s|$)`)
	RegexCorCinza = regexp.MustCompile(`([0-9]*\.?[0-9]+)\s+([gG]\b)`)

	//  cor no padrão N
	//reColorN = regexp.MustCompile(`((?:[0-9]*\.?[0-9]+\s+){1,4})(?:sc|SC|scn|SCN)\b`)

	// 3. Fonte e Matrizes (tamanho efetivo e posição fora da página)

	// encontra o comando que define a FONTE(Tf): /fonte tamanho Tf
	//RegexTextFont = regexp.MustCompile(`(/\S+)\s+([0-9.]+)\s+(Tf)`)
	RegexTextFont = regexp.MustCompile(`(/[^\s/<>\[\]()#]+)\s+([0-9]*\.?[0-9]+)\s+(Tf\b)`)

	// encontra o comando que muda a escala/posição do TEXTO e da página
	RegexTextMatrix  = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+Tm\b`)
	RegexTextMove    = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(T[dD])\b`)
	RegexTextLeading = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+TL\b`)
	RegexNextLine    = regexp.MustCompile(`\bT\*`)
	RegexCTM         = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+cm\b`)

	RegexEscalaHorizontal = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(\bTz\b)`)
	RegexCharSpacing      = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+Tc\b`)
	// 4. Transparência (ExtGState) e Recorte (Clipping)
	RegexExtGState = regexp.MustCompile(`/([^\s/<>\[\]()#]+)\s+gs\b`)
	//reAlphaFill = regexp.MustCompile(`/ca\s+([0-9]*\.?[0-9]+)`) // No dicionário /ExtGState
	//reAlphaStrk = regexp.MustCompile(`/CA\s+([0-9]*\.?[0-9]+)`) // No dicionário /ExtGState

	RegexClipPath = regexp.MustCompile(`\bW\*?\b`)
	RegexRect     = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+re\b`)
	RegexFillPath = regexp.MustCompile(`(?:^|\s)(?:f\*?|F|[bB]\*?)(?:$|\s)`)
)
