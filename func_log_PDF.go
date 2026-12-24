package gotextoocultopdf

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func CriarLogPDF(caminho string) *os.File {
	nomeArquivo := strings.TrimSuffix(filepath.Base(caminho), filepath.Ext(filepath.Base(caminho))) + ".txt"
	fmt.Printf("\n Criando LOG: %s \n", nomeArquivo)

	arquivo, err := os.Create(filepath.Join("./logs", nomeArquivo))
	if err != nil {
		panic("erro ao criar arquivo de log")
	}
	return arquivo

}
