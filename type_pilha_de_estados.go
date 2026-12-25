package gotextoocultopdf

type PilhaEstado []EstadoGrafico

func NovaPilhaEstado() PilhaEstado {
	return PilhaEstado{EstadoPadrao()}
}

func (p *PilhaEstado) Atual() *EstadoGrafico {
	return &(*p)[len(*p)-1]
}

// operador q: salva um estado
func (p PilhaEstado) SalvarEstado(eg EstadoGrafico) {

	p = append(p, eg)
}

// operador Q: restaura estado anterior
func (p PilhaEstado) CarregarEstado() EstadoGrafico {

	if len(p) > 0 {
		ultimo := p[len(p)-1]
		p = p[:len(p)-1]
		return ultimo
	}
	return EstadoPadrao()
}
