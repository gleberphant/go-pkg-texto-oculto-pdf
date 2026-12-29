package estadografico

type pilhaEstado []EstadoGrafico

func novaPilhaEstado() *pilhaEstado {
	return &pilhaEstado{EstadoPadrao()}
}

func (p *pilhaEstado) Atual() *EstadoGrafico {
	return &(*p)[len(*p)-1]
}

// operador q: salva um estado
func (p *pilhaEstado) SalvarEstado(eg EstadoGrafico) {

	*p = append((*p), eg)
}

// operador Q: restaura estado anterior
func (p *pilhaEstado) CarregarEstado() EstadoGrafico {

	if len(*p) > 0 {
		ultimo := (*p)[len(*p)-1]
		*p = (*p)[:len(*p)-1]
		return ultimo
	}
	return EstadoPadrao()
}
