package gotextoocultopdf

import (
	"fmt"
	"regexp"
)

// ImprimirAlertasTerminal exibe os alertas identificados no terminal.
// Quando debug é true, filtra apenas alertas cuja descrição contenha o marcador [PI-XX].
func ImprimirAlertasTerminal(alertas []AlertaFormatacao, debug bool) {

	var regexDebug = regexp.MustCompile(`\[PI-[0-9][0-9]\]`)

	fmt.Println("\n===================================================== ")
	fmt.Printf("ALERTAS IDENTIFICADOS [%d]", len(alertas))
	for _, alerta := range alertas {

		if debug && !regexDebug.Match([]byte(alerta.Descricao)) {
			continue
		}

		fmt.Printf("\n [Pagina: %d, Linha: %d ] %s",
			alerta.Pagina,
			alerta.Linha,
			alerta.Descricao,
		)

	}

	fmt.Println("\n========================================================")
}
