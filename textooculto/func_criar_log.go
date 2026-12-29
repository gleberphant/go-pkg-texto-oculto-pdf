package textooculto

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CriarArquivoLog cria um arquivo .log no diretório informado com base no nome do arquivo informado.
// Retorna nil caso não seja possível criar o arquivo.
func CriarArquivoLog(diretorio string, nome string) (*os.File, error) {

	err := os.MkdirAll(diretorio, 0o755)

	if err != nil {
		return nil, err
	}

	caminho := filepath.Join(
		diretorio,
		strings.TrimSuffix(nome, filepath.Ext(nome))+".log",
	)

	fmt.Printf("\n Criando Arquivo: %s \n", caminho)

	arquivo, err := os.Create(caminho)

	if err != nil {
		return nil, err
	}

	return arquivo, nil

}
