package gotextoocultopdf

import "math"

// o pdf é uma maquina de estados ; então a renderização occore na forma do estado atual
// ao ler o pdf é necessário acompanhar o estado; se a renderizaçãoe stiver muito clarar ou com fonte pequena então ativa alerta

type rgb struct {
	R float64
	G float64
	B float64
}

type tf struct {
	Fonte   string
	Tamanho float64
}

type extGState struct {
	CaLinha         float64
	CaPreenchimento float64
}

type estadoGrafico struct {
	CorPreenchimento  rgb
	CorLinha          rgb
	Fonte             tf
	RenderMode        int
	TamanhoFonte      float64
	Luminancia        float64 // reune o calculo independente da forma da cor RGB, CMYK ou escala de cinza (G)
	CaPreenchimento   float64
	CaLinha           float64
	EscalaHorinzontal float64
	CharSpacing       float64
	ClipInvisivel     bool
	CTM               [6]float64
	TextMatrix        [6]float64
	TextLineMatrix    [6]float64
	TextLeading       float64
}

// matrizIdentidade retorna a matriz afim 2D identidade [1 0 0 1 0 0].
func matrizIdentidade() [6]float64 {
	return [6]float64{1, 0, 0, 1, 0, 0}
}

// multiplicarMatrizes multiplica duas matrizes afins 2D no padrão PDF (m1 * m2).
func multiplicarMatrizes(m1, m2 [6]float64) [6]float64 {
	return [6]float64{
		m1[0]*m2[0] + m1[1]*m2[2],
		m1[0]*m2[1] + m1[1]*m2[3],
		m1[2]*m2[0] + m1[3]*m2[2],
		m1[2]*m2[1] + m1[3]*m2[3],
		m1[4]*m2[0] + m1[5]*m2[2] + m2[4],
		m1[4]*m2[1] + m1[5]*m2[3] + m2[5],
	}
}

// posicaoTextoPagina converte a origem atual do texto para coordenadas da página.
func posicaoTextoPagina(eg estadoGrafico) (float64, float64) {
	m := multiplicarMatrizes(eg.TextMatrix, eg.CTM)
	return m[4], m[5]
}

// tamanhoFonteEfetivo retorna largura e altura efetivas da fonte considerando TextMatrix, CTM e Tz.
func tamanhoFonteEfetivo(eg estadoGrafico) (float64, float64) {
	m := multiplicarMatrizes(eg.TextMatrix, eg.CTM)
	escalaX := math.Hypot(m[0], m[1]) * (eg.EscalaHorinzontal / 100.0)
	escalaY := math.Hypot(m[2], m[3])
	return eg.Fonte.Tamanho * escalaX, eg.Fonte.Tamanho * escalaY
}

func estadoPadrao() estadoGrafico {

	return estadoGrafico{
		CorPreenchimento:  rgb{1, 1, 1},
		CorLinha:          rgb{1, 1, 1},
		Fonte:             tf{"F1", 10},
		EscalaHorinzontal: 100,
		CharSpacing:       0,
		ClipInvisivel:     false,
		RenderMode:        0,
		TamanhoFonte:      10,
		Luminancia:        0,
		CaPreenchimento:   1,
		CaLinha:           1,
		CTM:               matrizIdentidade(),
		TextMatrix:        matrizIdentidade(),
		TextLineMatrix:    matrizIdentidade(),
		TextLeading:       0,
	}
}
