/*
Pacote: go-pkg-texto-oculto-pdf (internal/estado_grafico)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Implementa a pilha LIFO de estados gráficos para os operadores q (salvar) e Q (restaurar) do PDF.
*/

package estadografico

// pilhaEstado implementa a pilha LIFO (Last-In, First-Out) usada pelos operadores
// q (salvar estado) e Q (restaurar estado) no content stream do PDF.
type pilhaEstado []EstadoGrafico

// novaPilhaEstado cria uma pilha já inicializada com o EstadoPadrao no topo.
func novaPilhaEstado() *pilhaEstado {
	return &pilhaEstado{EstadoPadrao()}
}

// Atual retorna um ponteiro para o estado gráfico no topo da pilha (o estado em uso).
func (p *pilhaEstado) Atual() *EstadoGrafico {
	return &(*p)[len(*p)-1]
}

// SalvarEstado empilha uma cópia do estado gráfico atual (equivalente ao operador q do PDF).
func (p *pilhaEstado) SalvarEstado(eg EstadoGrafico) {
	*p = append((*p), eg)
}

// CarregarEstado desempilha e retorna o último estado salvo (equivalente ao operador Q do PDF).
// Caso a pilha esteja vazia, retorna EstadoPadrao para evitar falhas de índice.
func (p *pilhaEstado) CarregarEstado() EstadoGrafico {
	if len(*p) > 0 {
		ultimo := (*p)[len(*p)-1]
		*p = (*p)[:len(*p)-1]
		return ultimo
	}
	return EstadoPadrao()
}
