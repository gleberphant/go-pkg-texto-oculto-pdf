package main

import (
	"fmt"

	golistararquivos "github.com/gleberphant/go-listar-arquivos"
)

// interface cli para analisar um pdf
func main() {

	fmt.Printf("\n Analisador cli")

	arquivo := golistararquivos.ListFilesInDir("./uploads/", ".pdf")[0]
	fmt.Printf("\n Lendo arquivo Arquivo %s", arquivo)

	gotextoocultopdf.AnalisarFormatacaoPDF(arquivo)

}
