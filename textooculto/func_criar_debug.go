/*
Pacote: go-pkg-texto-oculto-pdf (textooculto)
Desenvolvedor: HANDERSON GLEBER DE LIMA CAVALCANTI
Descrição do pacote: Biblioteca para detecção de texto oculto, disfarçado ou suspeito de prompt injection em arquivos PDF.
Descrição do arquivo: Função auxiliar criarArquivoDebug para criação do diretório debug/ e arquivos .debug de depuração.
*/

package textooculto

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// criarArquivoDebug garante a criação do diretório "debug", substitui a extensão
// do nome informado por ".debug" e abre o arquivo pronto para escrita.
// Retorna o ponteiro *os.File aberto (que deve ser fechado pelo chamador) ou erro.
func criarArquivoDebug(nome string) (*os.File, error) {
	diretorio := "debug"

	err := os.MkdirAll(diretorio, 0o755)
	if err != nil {
		return nil, err
	}

	caminho := filepath.Join(
		diretorio,
		strings.TrimSuffix(nome, filepath.Ext(nome))+".debug",
	)

	fmt.Printf("\n Criando Arquivo Debug: %s \n", caminho)

	arquivo, err := os.Create(caminho)
	if err != nil {
		return nil, err
	}

	return arquivo, nil
}
