package gotextoocultopdf

type pilhaEstado []estadoGrafico

func novaPilhaEstado() *pilhaEstado {
	return &pilhaEstado{estadoPadrao()}
}

func (p *pilhaEstado) Atual() *estadoGrafico {
	return &(*p)[len(*p)-1]
}

// operador q: salva um estado
func (p *pilhaEstado) SalvarEstado(eg estadoGrafico) {

	*p = append((*p), eg)
}

// operador Q: restaura estado anterior
func (p *pilhaEstado) CarregarEstado() estadoGrafico {

	if len(*p) > 0 {
		ultimo := (*p)[len(*p)-1]
		*p = (*p)[:len(*p)-1]
		return ultimo
	}
	return estadoPadrao()
}
