/*
Pacote: go-pkg-texto-oculto-pdf (internal/geometria)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Operações com matrizes afins 2D, transformação de retângulos e verificação da área visível da página.
*/

// Package geometria fornece operações com matrizes afins 2D no padrão PDF,
// transformação de retângulos e verificação de limites da área visível da página.
package geometria

import (
	"math"
	"strconv"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// QuaseIgual compara dois números de ponto flutuante considerando uma tolerância máxima (tol),
// evitando falhas causadas por imprecisão numérica em testes e cálculos matriciais.
func QuaseIgual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

// DentroAreaDeImpressao verifica se o ponto (x, y) está contido dentro dos limites
// do retângulo visível (LL = canto inferior esquerdo, UR = canto superior direito).
func DentroAreaDeImpressao(x, y float64, area *types.Rectangle) bool {
	if x < area.LL.X || x > area.UR.X || y < area.LL.Y || y > area.UR.Y {
		return false
	}
	return true
}

// ParseMatriz6 converte um slice de 6 strings numéricas (como os operandos de cm ou Tm)
// em um array [6]float64 representando uma matriz afim 2D [a b c d e f].
func ParseMatriz6(valores []string) [6]float64 {
	var m [6]float64
	for i := 0; i < 6 && i < len(valores); i++ {
		m[i], _ = strconv.ParseFloat(valores[i], 64)
	}
	return m
}

// TransformarRect converte um retângulo definido por [x, y, largura, altura] (operador re)
// para coordenadas absolutas da página aplicando a matriz ctm aos dois cantos opostos.
// Garante que minX <= maxX e minY <= maxY mesmo quando há escalas negativas ou largura/altura invertidas.
func TransformarRect(r *[4]float64, ctm [6]float64) (minX, minY, maxX, maxY float64) {
	x1 := ctm[0]*r[0] + ctm[2]*r[1] + ctm[4]
	y1 := ctm[1]*r[0] + ctm[3]*r[1] + ctm[5]
	x2 := ctm[0]*(r[0]+r[2]) + ctm[2]*(r[1]+r[3]) + ctm[4]
	y2 := ctm[1]*(r[0]+r[2]) + ctm[3]*(r[1]+r[3]) + ctm[5]
	minX, maxX = x1, x2
	if minX > maxX {
		minX, maxX = maxX, minX
	}
	minY, maxY = y1, y2
	if minY > maxY {
		minY, maxY = maxY, minY
	}
	return minX, minY, maxX, maxY
}

// MultiplicarMatrizes multiplica duas matrizes afins 2D no padrão PDF (m1 * m2).
// Cada matriz [a b c d e f] representa a matriz 3x3 com última coluna [0 0 1]^T,
// combinando rotação, escala e translação em uma única matriz resultante.
func MultiplicarMatrizes(m1, m2 [6]float64) [6]float64 {
	return [6]float64{
		m1[0]*m2[0] + m1[1]*m2[2],
		m1[0]*m2[1] + m1[1]*m2[3],
		m1[2]*m2[0] + m1[3]*m2[2],
		m1[2]*m2[1] + m1[3]*m2[3],
		m1[4]*m2[0] + m1[5]*m2[2] + m2[4],
		m1[4]*m2[1] + m1[5]*m2[3] + m2[5],
	}
}

// MatrizIdentidade retorna a matriz afim 2D identidade [1 0 0 1 0 0],
// que não aplica nenhuma escala, rotação ou translação.
func MatrizIdentidade() [6]float64 {
	return [6]float64{1, 0, 0, 1, 0, 0}
}
