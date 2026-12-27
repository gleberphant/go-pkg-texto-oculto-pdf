package gotextoocultopdf

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CriarArquivoLog cria um arquivo .log no diretório ./logs com base no nome do arquivo informado.
// Retorna nil caso não seja possível criar o arquivo.
func CriarArquivoLog(caminho string) *os.File {

	nomeArquivo := strings.TrimSuffix(filepath.Base(caminho), filepath.Ext(filepath.Base(caminho))) + ".log"

	fmt.Printf("\n Criando LOG: %s \n", nomeArquivo)

	os.MkdirAll("./logs", 0o755)

	arquivo, err := os.Create(filepath.Join("./logs", nomeArquivo))
	if err != nil {
		return nil
	}
	return arquivo

}
