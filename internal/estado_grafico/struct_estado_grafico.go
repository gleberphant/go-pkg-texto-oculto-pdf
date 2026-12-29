package estadografico

import (
	"math"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/geometria"
)

// o pdf é uma maquina de estados ; então a renderização occore na forma do estado atual
// ao ler o pdf é necessário acompanhar o estado; se a renderizaçãoe stiver muito clarar ou com fonte pequena então ativa alerta

type RGB struct {
	R float64
	G float64
	B float64
}

type TF struct {
	Fonte   string
	Tamanho float64
}

type ExtGState struct {
	CaLinha         float64
	CaPreenchimento float64
}

type EstadoGrafico struct {
	CorPreenchimento  RGB
	CorLinha          RGB
	Fonte             TF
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

func EstadoPadrao() EstadoGrafico {

	return EstadoGrafico{
		CorPreenchimento:  RGB{1, 1, 1},
		CorLinha:          RGB{1, 1, 1},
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

// PosicaoTextoPagina converte a origem atual do texto para coordenadas da página.
func PosicaoTextoPagina(eg EstadoGrafico) (float64, float64) {
	m := geometria.MultiplicarMatrizes(eg.TextMatrix, eg.CTM)
	return m[4], m[5]
}

// TamanhoFonteEfetivo retorna largura e altura efetivas da fonte considerando TextMatrix, CTM e Tz.
func TamanhoFonteEfetivo(eg EstadoGrafico) (float64, float64) {
	m := geometria.MultiplicarMatrizes(eg.TextMatrix, eg.CTM)
	escalaX := math.Hypot(m[0], m[1]) * (eg.EscalaHorinzontal / 100.0)
	escalaY := math.Hypot(m[2], m[3])
	return eg.Fonte.Tamanho * escalaX, eg.Fonte.Tamanho * escalaY
}
