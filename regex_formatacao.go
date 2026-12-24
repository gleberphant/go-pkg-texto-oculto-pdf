package gotextoocultopdf

import "regexp"

var (

	// Operadores que efetivamente desenham texto
	//regexDesenhaTexto = regexp.MustCompile(`.+Tj`)
	regexDesenhaTexto = regexp.MustCompile(`(?:\((?:\\.|[^\\)])*\)|<[0-9A-Fa-f\s]+>|\[.*?\])\s*(?:Tj|TJ|'|")`)

	// Blocos e pilha de estado gráfico
	reTextBlock    = regexp.MustCompile(`(?s)BT\b(.*?)\bET`)
	regexSaveState = regexp.MustCompile(`\bq\b`)
	regexLoadState = regexp.MustCompile(`\bQ\b`)

	// 1. Modo de renderização (3 = invisível)
	//regexTextRenderMode = regexp.MustCompile(`(\d+)\s+Tr\b`)
	regexRenderModeInvisivel = regexp.MustCompile(`(\b[37])\s+(Tr\b)`) // Captura exatamente 3 Tr ou 7 Tr (ambos os modos invisíveis do PDF)

	// 2. Cores de preenchimento (minúsculas) e contorno (maiúsculas)
	//  cor no padrão RGB: 0.0 0.0 0.0 rg
	//regexCorRGB = regexp.MustCompile(`(?:^|\s)([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)\s+(rg)(?:\s|$)`)
	regexCorRGB = regexp.MustCompile(`([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+(?:rg|RG)\b`)

	//  cor no padrão CMYK
	//regexCorCMYK = regexp.MustCompile(`(?:^|\s)([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)\s+(k)(?:\s|$)`)
	regexCorCMYK = regexp.MustCompile(`([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+([0-9]*\.?[0-9]+)\s+[kK]\b`)

	//  cor no padrão ESCALA DE CINZA
	//regexCorGray = regexp.MustCompile(`(?:^|\s)([0-9.]+)\s+g(?:\s|$)`)
	regexCorCinza = regexp.MustCompile(`([0-9]*\.?[0-9]+)\s+[gG]\b`)

	//  cor no padrão N
	//reColorN = regexp.MustCompile(`((?:[0-9]*\.?[0-9]+\s+){1,4})(?:sc|SC|scn|SCN)\b`)

	// 3. Fonte e Matrizes (tamanho efetivo e posição fora da página)

	// encontra o comando que define a FONTE(Tf): /fonte tamanho Tf
	//regexTextFont = regexp.MustCompile(`(/\S+)\s+([0-9.]+)\s+(Tf)`)
	regexTextFont = regexp.MustCompile(`(/[^\s/<>\[\]()#]+)\s+([0-9]*\.?[0-9]+)\s+(Tf\b)`)

	// encontra o comando que muda a escala do TEXTO
	//regexESCALA = regexp.MustCompile(`([0-9.-]+)\s+[0-9.-]+\s+[0-9.-]+\s+([0-9.-]+)\s+[0-9.-]+\s+[0-9.-]+\s+Tm`)
	reTextMatrix = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+Tm\b`)
	reTextMove   = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+T[dD]\b`)
	reCTM        = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+cm\b`)

	// 4. Transparência (ExtGState) e Recorte (Clipping)
	reExtGState = regexp.MustCompile(`/([^\s/<>\[\]()#]+)\s+gs\b`)
	reAlphaFill = regexp.MustCompile(`/ca\s+([0-9]*\.?[0-9]+)`) // No dicionário /ExtGState
	reAlphaStrk = regexp.MustCompile(`/CA\s+([0-9]*\.?[0-9]+)`) // No dicionário /ExtGState
	reClipPath  = regexp.MustCompile(`\bW\*?\b`)
	reRect      = regexp.MustCompile(`(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+(-?[0-9]*\.?[0-9]+)\s+re\b`)
)
