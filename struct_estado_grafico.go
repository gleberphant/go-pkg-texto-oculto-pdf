package gotextoocultopdf

// o pdf é uma maquina de estados ; então a renderização occore na forma do estado atual
// ao ler o pdf é necessário acompanhar o estado; se a renderizaçãoe stiver muito clarar ou com fonte pequena então ativa alerta

type Rgb struct {
	R float64
	G float64
	B float64
}

type Tf struct {
	Fonte   string
	Tamanho float64
}

type ExtGState struct {
	CaLinha         float64
	CaPreenchimento float64
}

type EstadoGrafico struct {
	CorPreenchimento          Rgb
	CorLinha                  Rgb
	Fonte                     Tf
	RenderMode                int
	TamanhoFonte              float64
	Luminancia                float64 // reune o calculo independente da forma da cor RGB, CMYK ou escala de cinza (G)
	TranspareciaPreenchimento float64
	TranspareciaLinha         float64
	CTM                       [6]float64
}

func EstadoPadrao() EstadoGrafico {

	return EstadoGrafico{
		CorPreenchimento:          Rgb{1, 1, 1},
		CorLinha:                  Rgb{1, 1, 1},
		Fonte:                     Tf{"F1", 10},
		RenderMode:                0,
		TamanhoFonte:              10,
		Luminancia:                0,
		TranspareciaPreenchimento: 1,
		TranspareciaLinha:         1,
	}
}
