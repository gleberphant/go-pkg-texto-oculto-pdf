/*
Pacote: go-pkg-texto-oculto-pdf (internal/estado_grafico)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Modela a máquina de estados gráficos do PDF, cores, fontes, transparência e cálculos de posição/escala.
*/

// Package estadografico modela a máquina de estados gráficos de uma página PDF.
// Em um PDF, operadores de cor, fonte, opacidade e matrizes de transformação alteram
// o estado atual, que passa a valer para todos os desenhos subsequentes até ser alterado ou restaurado.
package estadografico

import (
	"math"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/geometria"
)

// RGB representa uma cor normalizada com canais Vermelho (R), Verde (G) e Azul (B) entre 0.0 e 1.0.
type RGB struct {
	R float64
	G float64
	B float64
}

// TF armazena o nome do recurso de fonte (ex.: "/F1") e o tamanho nominal em pontos (operador Tf).
type TF struct {
	Fonte   string
	Tamanho float64
}

// ExtGState guarda os fatores de opacidade (alpha) extraídos do dicionário /ExtGState:
// CaLinha (/CA) para contornos e CaPreenchimento (/ca) para preenchimentos e textos.
type ExtGState struct {
	CaLinha         float64
	CaPreenchimento float64
}

// EstadoGrafico reúne todos os parâmetros visuais e geométricos ativos em um ponto
// do content stream de uma página PDF.
type EstadoGrafico struct {
	CorPreenchimento  RGB
	CorLinha          RGB
	Fonte             TF
	RenderMode        int     // Modo de renderização de texto (Tr): 0 = preenchido, 3 ou 7 = invisível.
	TamanhoFonte      float64
	Luminancia        float64 // Luminância calculada a partir da cor de preenchimento (RGB, CMYK ou Cinza).
	CaPreenchimento   float64 // Opacidade de preenchimento (0.0 = transparente, 1.0 = opaco).
	CaLinha           float64 // Opacidade de contorno (0.0 = transparente, 1.0 = opaco).
	EscalaHorinzontal float64 // Escala horizontal do texto em porcentagem (Tz), padrão 100%.
	CharSpacing       float64 // Espaçamento extra entre caracteres (Tc).
	ClipInvisivel     bool    // Indica se um clipping path de área zero tornou o desenho invisível.
	CTM               [6]float64 // Current Transformation Matrix (operador cm).
	TextMatrix        [6]float64 // Matriz de posição/escala do texto atual (Tm / Td / T*).
	TextLineMatrix    [6]float64 // Matriz de início da linha de texto atual.
	TextLeading       float64    // Entrelinha usada por TD e T* (operador TL).
}

// EstadoPadrao retorna o estado gráfico inicial de toda página PDF, conforme a especificação:
// cor padrão preta (0, 0, 0), opacidade 1.0, escala horizontal 100% e matrizes identidade.
func EstadoPadrao() EstadoGrafico {
	return EstadoGrafico{
		CorPreenchimento:  RGB{0, 0, 0},
		CorLinha:          RGB{0, 0, 0},
		Fonte:             TF{"F1", 10},
		EscalaHorinzontal: 100,
		CharSpacing:       0,
		ClipInvisivel:     false,
		RenderMode:        0,
		TamanhoFonte:      10,
		Luminancia:        0,
		CaPreenchimento:   1,
		CaLinha:           1,
		CTM:               geometria.MatrizIdentidade(),
		TextMatrix:        geometria.MatrizIdentidade(),
		TextLineMatrix:    geometria.MatrizIdentidade(),
		TextLeading:       0,
	}
}

// PosicaoTextoPagina converte a origem do texto atual para coordenadas absolutas da página.
// Multiplica TextMatrix pela CTM e retorna a translação resultante (m[4], m[5]), que é o ponto (x, y).
func PosicaoTextoPagina(eg EstadoGrafico) (float64, float64) {
	m := geometria.MultiplicarMatrizes(eg.TextMatrix, eg.CTM)
	return m[4], m[5]
}

// TamanhoFonteEfetivo calcula a largura e altura reais da fonte na página em pontos.
// Combina TextMatrix e CTM para obter os fatores de escala nos eixos X e Y (via norma dos vetores base),
// aplicando também a escala horizontal (Tz/100) sobre o tamanho nominal da fonte.
func TamanhoFonteEfetivo(eg EstadoGrafico) (float64, float64) {
	m := geometria.MultiplicarMatrizes(eg.TextMatrix, eg.CTM)
	escalaX := math.Hypot(m[0], m[1]) * (eg.EscalaHorinzontal / 100.0)
	escalaY := math.Hypot(m[2], m[3])
	return eg.Fonte.Tamanho * escalaX, eg.Fonte.Tamanho * escalaY
}
