package textooculto

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
)

// ImprimirAlertasTerminal exibe os alertas identificados no terminal.
// Quando debug é true, filtra apenas alertas cuja descrição contenha o marcador [PI-XX].
func GerarRelatorioAlertas(alertas []AlertaFormatacao, arquivo string) error {

	// se gerar log habilitado entao ele gera um log do resultado

	logRelatorioAlertas, err := CriarArquivoLog(
		"logs",
		"RelatorioAlertas-"+filepath.Base(arquivo),
	)

	if err != nil || logRelatorioAlertas == nil {
		return fmt.Errorf("Não foi possivel criar logRelatorioAlertas: %v", err)

	}
	defer logRelatorioAlertas.Close()

	bytes, err := json.MarshalIndent(alertas, "", "\t")

	if err != nil {
		return fmt.Errorf("Não foi possivel criar logRelatorioAlertas: %v", err)

	}

	fmt.Fprintf(logRelatorioAlertas, string(bytes))
	return nil
}

// ImprimirAlertasTerminal exibe os alertas identificados no terminal.
// Quando debug é true, filtra apenas alertas cuja descrição contenha o marcador [PI-XX].
func ImprimirAlertasTerminal(alertas []AlertaFormatacao, testeArg ...bool) {

	var regexDebug = regexp.MustCompile(`\[PI-[0-9][0-9]\]`)
	var teste bool

	if len(testeArg) > 0 {
		teste = testeArg[0]
	}

	fmt.Println("\n ===================================================== ")
	fmt.Printf("| ALERTAS IDENTIFICADOS [%d]", len(alertas))
	for _, alerta := range alertas {

		if teste && !regexDebug.Match([]byte(alerta.Descricao)) {
			continue
		}

		fmt.Printf("\n| [Pagina:%-3d][Linha:%-3d][Tecnica:%s][Trecho:%s] |",
			alerta.Pagina,
			alerta.Linha,
			alerta.Descricao,
			alerta.TrechoLinha,
		)

	}

	fmt.Println("\n ========================================================")
}
