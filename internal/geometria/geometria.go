package geometria

import (
	"math"
	"strconv"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func QuaseIgual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func DentroAreaDeImpressao(x, y float64, area *types.Rectangle) bool {

	// verifica se fora da area de impressao return false
	if x < area.LL.X || x > area.UR.X || y < area.LL.Y || y > area.UR.Y {
		return false
	}
	// retorna verdadeiro se dentro da area de impressao
	return true
}

func ParseMatriz6(valores []string) [6]float64 {
	var m [6]float64
	for i := 0; i < 6 && i < len(valores); i++ {
		m[i], _ = strconv.ParseFloat(valores[i], 64)
	}
	return m
}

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

// MatrizIdentidade retorna a matriz afim 2D identidade [1 0 0 1 0 0].
func MatrizIdentidade() [6]float64 {
	return [6]float64{1, 0, 0, 1, 0, 0}
}
