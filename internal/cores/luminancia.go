package cores

func LuminanciaCMYK(c, m, y, k float64) float64 {
	return LuminanciaRGB(ConverteCMYK2RGB(c, m, y, k))

}

func ConverteCMYK2RGB(c, m, y, k float64) (float64, float64, float64) {
	// converte c, m, y, k para RGB
	r := (1.0 - c) * (1.0 - k)
	g := (1.0 - m) * (1.0 - k)
	b := (1.0 - y) * (1.0 - k)
	return r, g, b
}

// LuminanciaRGB recebe cores RGB e converte para escala de cinza/luminância.
func LuminanciaRGB(r, g, b float64) float64 {
	return 0.2126*r + 0.7152*g + 0.0722*b

}
