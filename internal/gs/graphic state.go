package gs

import "math"

// Matrix representa uma matriz de transformação afim 3x3 no formato PDF: [a b c d e f]
type Matrix [6]float64

// IdentityMatrix retorna a matriz identidade padrão [1 0 0 1 0 0].
func IdentityMatrix() Matrix {
	return Matrix{1, 0, 0, 1, 0, 0}
}

// Multiply multiplica a matriz atual m por outra matriz other (m * other).
func (m Matrix) Multiply(other Matrix) Matrix {
	return Matrix{
		m[0]*other[0] + m[1]*other[2],
		m[0]*other[1] + m[1]*other[3],
		m[2]*other[0] + m[3]*other[2],
		m[2]*other[1] + m[3]*other[3],
		m[4]*other[0] + m[5]*other[2] + other[4],
		m[4]*other[1] + m[5]*other[3] + other[5],
	}
}

// TransformPoint aplica a matriz a um ponto (x, y) e retorna as coordenadas na página.
func (m Matrix) TransformPoint(x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

// RGB armazena uma cor normalizada no intervalo [0.0, 1.0].
type RGB struct {
	R, G, B float64
}

// Rect representa um retângulo (usado para MediaBox, Clipping Path e fundos pintados).
type Rect struct {
	X, Y, W, H float64
}

// Contains verifica se o ponto (px, py) está dentro do retângulo (suporta largura/altura negativas).
func (r Rect) Contains(px, py float64) bool {
	minX, maxX := math.Min(r.X, r.X+r.W), math.Max(r.X, r.X+r.W)
	minY, maxY := math.Min(r.Y, r.Y+r.H), math.Max(r.Y, r.Y+r.H)
	return px >= minX && px <= maxX && py >= minY && py <= maxY
}

// GraphicsState armazena o estado gráfico ativo em um determinado ponto do stream PDF.
// Como usa apenas tipos de valor (sem ponteiros/slices mutáveis compartilhados),
// copiar esta struct na pilha q/Q faz um clone profundo automático e seguro.
type GraphicsState struct {
	// Cores (sempre convertidas para RGB [0..1] ao ler g/G, rg/RG ou k/K)
	FillColor   RGB
	StrokeColor RGB

	// Transparência (via /ExtGState + gs)
	AlphaFill   float64 // /ca (padrão 1.0)
	AlphaStroke float64 // /CA (padrão 1.0)

	// Estado de Texto (persiste entre blocos BT...ET, mas é salvo/restaurado por q/Q)
	FontName   string
	FontSize   float64 // definido por Tf
	RenderMode int     // definido por Tr (0..7; 3 e 7 são invisíveis)
	HorizScale float64 // Tz (padrão 100.0 %)

	// Transformação e Recorte
	CTM     Matrix // Current Transformation Matrix (cm)
	ClipBox Rect   // Área de recorte ativa (W / W*)
	HasClip bool   // Indica se há um recorte restritivo ativo além da página

	// Matrizes exclusivas do bloco BT...ET (zeradas a cada BT/ET)
	TextMatrix     Matrix // Tm
	TextLineMatrix Matrix // Tlm
}

// NewDefaultGraphicsState cria o estado inicial limpo no começo de cada página.
func NewDefaultGraphicsState(pageBox Rect) GraphicsState {
	return GraphicsState{
		FillColor:      RGB{0, 0, 0}, // Preto padrão do PDF
		StrokeColor:    RGB{0, 0, 0},
		AlphaFill:      1.0,
		AlphaStroke:    1.0,
		RenderMode:     0,
		HorizScale:     100.0,
		CTM:            IdentityMatrix(),
		ClipBox:        pageBox,
		HasClip:        false,
		TextMatrix:     IdentityMatrix(),
		TextLineMatrix: IdentityMatrix(),
	}
}

// ResetTextMatrices deve ser chamado ao encontrar BT ou ET.
func (gs *GraphicsState) ResetTextMatrices() {
	gs.TextMatrix = IdentityMatrix()
	gs.TextLineMatrix = IdentityMatrix()
}

// EffectiveFontSize calcula o tamanho visual real da fonte em pontos considerando Tf, Tm e CTM.
func (gs *GraphicsState) EffectiveFontSize() float64 {
	tmScaleY := math.Hypot(gs.TextMatrix[2], gs.TextMatrix[3])
	ctmScaleY := math.Hypot(gs.CTM[2], gs.CTM[3])
	return math.Abs(gs.FontSize * tmScaleY * ctmScaleY)
}

// CurrentTextPosition retorna as coordenadas absolutas (X, Y) atuais na página.
func (gs *GraphicsState) CurrentTextPosition() (float64, float64) {
	// A posição do texto é a translação (e, f) da TextMatrix transformada pela CTM
	return gs.CTM.TransformPoint(gs.TextMatrix[4], gs.TextMatrix[5])
}
