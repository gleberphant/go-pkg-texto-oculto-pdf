/*
Pacote: go-pkg-texto-oculto-pdf (internal/cores)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Funções de conversão CMYK para RGB, luminância relativa sRGB e razão de contraste WCAG 2.1.
*/

// Package cores reúne utilitários de conversão entre espaços de cor do PDF
// (RGB e CMYK) e cálculos de luminância e razão de contraste.
package cores

import "math"

// LuminanciaCMYK converte uma cor CMYK (canais entre 0.0 e 1.0) para RGB
// e retorna sua luminância perceptual utilizando LuminanciaRGB.
func LuminanciaCMYK(c, m, y, k float64) float64 {
	return LuminanciaRGB(ConverteCMYK2RGB(c, m, y, k))
}

// ConverteCMYK2RGB transforma uma cor subtrativa CMYK (Ciano, Magenta, Amarelo e Preto)
// no espaço aditivo RGB, assumindo componentes normalizados entre 0.0 e 1.0.
// Fórmula padrão: R = (1 - C) * (1 - K), G = (1 - M) * (1 - K), B = (1 - Y) * (1 - K).
func ConverteCMYK2RGB(c, m, y, k float64) (float64, float64, float64) {
	r := (1.0 - c) * (1.0 - k)
	g := (1.0 - m) * (1.0 - k)
	b := (1.0 - y) * (1.0 - k)
	return r, g, b
}

// LuminanciaRGB calcula a luminância linear ponderada pelos coeficientes ITU-R BT.709
// (0.2126*R + 0.7152*G + 0.0722*B), refletindo a maior sensibilidade do olho humano ao verde.
func LuminanciaRGB(r, g, b float64) float64 {
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// linearizarSRGB remove a curva de correção gama do espaço sRGB para um canal [0, 1].
// Primeiro limita o valor ao intervalo [0, 1] e aplica a função inversa sRGB definida pela WCAG 2.1.
func linearizarSRGB(c float64) float64 {
	if c < 0 {
		c = 0
	} else if c > 1 {
		c = 1
	}
	if c <= 0.03928 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// LuminanciaRelativa calcula a luminância relativa conforme a especificação WCAG 2.1.
// Cada canal RGB é linearizado antes da soma ponderada, retornando 0.0 (preto) até 1.0 (branco).
func LuminanciaRelativa(r, g, b float64) float64 {
	return 0.2126*linearizarSRGB(r) + 0.7152*linearizarSRGB(g) + 0.0722*linearizarSRGB(b)
}

// RazaoContraste calcula a razão de contraste WCAG 2.1 entre duas luminâncias relativas.
// O resultado varia de 1.0 (cores idênticas, sem contraste) até 21.0 (preto puro vs. branco puro).
// A soma de +0.05 representa a luz ambiente mínima considerada pela norma.
func RazaoContraste(l1, l2 float64) float64 {
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}
