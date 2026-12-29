package textooculto

import (
	"bytes"
	"context"
	"fmt"

	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gleberphant/go-pkg-texto-oculto-pdf/internal/pdf"
)

// gerarPDFMinimo cria um arquivo PDF 1.4 válido com uma página, content stream e ExtGState opcional.
func gerarPDFMinimo(t *testing.T, dir, nome, contentStream, extGState string) string {
	t.Helper()

	resources := "/Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >>"
	if extGState != "" {
		resources += " /ExtGState << " + extGState + " >>"
	}

	objs := []string{
		"1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n",
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n",
		fmt.Sprintf("3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << %s >> /Contents 4 0 R >>\nendobj\n", resources),
		fmt.Sprintf("4 0 obj\n<< /Length %d >>\nstream\n%s\nendstream\nendobj\n", len(contentStream), contentStream),
	}

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")

	offsets := make([]int, len(objs)+1)
	for i, obj := range objs {
		offsets[i+1] = buf.Len()
		buf.WriteString(obj)
	}

	xrefPos := buf.Len()
	buf.WriteString(fmt.Sprintf("xref\n0 %d\n", len(objs)+1))
	buf.WriteString("0000000000 65535 f \n")
	for i := 1; i <= len(objs); i++ {
		buf.WriteString(fmt.Sprintf("%010d 00000 n \n", offsets[i]))
	}
	buf.WriteString(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xrefPos))

	caminho := filepath.Join(dir, nome)
	if err := os.WriteFile(caminho, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("erro ao gravar PDF de teste: %v", err)
	}
	return caminho
}

func contemAlerta(alertas []AlertaFormatacao, substr string) bool {
	for _, a := range alertas {
		if strings.Contains(a.Descricao, substr) {
			return true
		}
	}
	return false
}

func prepararAmbiente(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("XDG_CONFIG_HOME", tmpDir)
	t.Chdir(tmpDir)
	return tmpDir
}

func TestNovoPdfStructECarregarPaginas(t *testing.T) {
	tmpDir := prepararAmbiente(t)
	stream := "BT\n/F1 12 Tf\n100 700 Td\n(Texto visivel) Tj\nET"
	caminho := gerarPDFMinimo(t, tmpDir, "valido.pdf", stream, "")

	ctx := context.Background()
	docPdf, err := pdf.NovoPdfStruct(ctx, caminho)
	if err != nil {
		t.Fatalf("NovoPdfStruct() erro inesperado: %v", err)
	}
	if docPdf == nil || docPdf.ArquivoModel == nil {
		t.Fatalf("NovoPdfStruct() retornou nil")
	}
	if len(docPdf.Paginas) != 1 {
		t.Fatalf("len(docPdf.Paginas) = %d, want 1", len(docPdf.Paginas))
	}
	if len(docPdf.Paginas[0].ConteudoBytes) == 0 {
		t.Errorf("ConteudoBytes da pagina 1 esta vazio")
	}
	if area := docPdf.Paginas[0].AreaVisivel(); area == nil || area.UR.X != 595 || area.UR.Y != 842 {
		t.Errorf("AreaVisivel() = %+v, want [0 0 595 842]", area)
	}

	if _, err := pdf.CarregarPagina(ctx, docPdf.ArquivoModel, 99); err == nil {
		t.Errorf("CarregarPagina(99) deveria retornar erro")
	}

	if _, err := pdf.NovoPdfStruct(ctx, filepath.Join(tmpDir, "nao_existe.pdf")); err == nil {
		t.Errorf("NovoPdfStruct para arquivo inexistente deveria retornar erro")
	}
}

func TestCriarArquivoLog(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	f, err := CriarArquivoLog("./qualquer/caminho/", "documento.pdf")
	if err != nil {
		t.Fatal("CriarArquivoLog retornou nil")
	}
	f.Close()

	if _, err := os.Stat(filepath.Join(tmpDir, "logs", "documento.log")); err != nil {
		t.Errorf("arquivo de log esperado nao foi criado: %v", err)
	}
}

func TestBuscarTextoOcultoPDF_ArquivoInexistente(t *testing.T) {
	prepararAmbiente(t)

	alertas, err := BuscarTextoOcultoPDF("nao_existe.pdf")
	if err == nil {
		t.Errorf("esperava erro para arquivo inexistente, obteve nil (alertas=%+v)", alertas)
	}
}

func TestBuscarTextoOcultoPDF_TextoNormalSemAlertas(t *testing.T) {
	tmpDir := prepararAmbiente(t)

	stream := strings.Join([]string{
		"BT",
		"/F1 12 Tf",
		"0 0 0 rg",
		"1 0 0 1 72 700 Tm",
		"(Texto perfeitamente visivel) Tj",
		"ET",
	}, "\n")

	caminho := gerarPDFMinimo(t, tmpDir, "normal.pdf", stream, "")
	alertas, err := BuscarTextoOcultoPDF(caminho)
	if err != nil {
		t.Fatalf("BuscarTextoOcultoPDF() erro inesperado: %v", err)
	}

	if len(alertas) != 0 {
		t.Errorf("esperava 0 alertas para texto normal, obteve %d: %+v", len(alertas), alertas)
	}
}

func TestBuscarTextoOcultoPDF_Deteccoes(t *testing.T) {
	tests := []struct {
		name       string
		stream     string
		extGState  string
		wantAlerta string
	}{
		{
			name:       "fonte nominal pequena",
			stream:     "BT\n/F1 2 Tf\n0 0 0 rg\n100 700 Td\n(miudo) Tj\nET",
			wantAlerta: "Fonte Pequena",
		},
		{
			name:       "fonte reduzida por matriz Tm",
			stream:     "BT\n/F1 12 Tf\n0 0 0 rg\n0.2 0 0 0.2 100 700 Tm\n(encolhido) Tj\nET",
			wantAlerta: "Fonte Pequena",
		},
		{
			name:       "cor RGB muito clara",
			stream:     "BT\n/F1 12 Tf\n0.98 0.98 0.98 rg\n100 700 Td\n(quase branco) Tj\nET",
			wantAlerta: "Clarididade alta",
		},
		{
			name:       "cor CMYK muito clara",
			stream:     "BT\n/F1 12 Tf\n0 0 0 0.05 k\n100 700 Td\n(cmyk claro) Tj\nET",
			wantAlerta: "Clarididade alta",
		},
		{
			name:       "escala de cinza clara",
			stream:     "BT\n/F1 12 Tf\n0.95 g\n100 700 Td\n(cinza claro) Tj\nET",
			wantAlerta: "Clarididade alta",
		},
		{
			name:       "modo renderizacao invisivel 3 Tr",
			stream:     "BT\n/F1 12 Tf\n0 0 0 rg\n3 Tr\n100 700 Td\n(invisivel) Tj\nET",
			wantAlerta: "Modo Renderização  Invisivel",
		},
		{
			name:       "transparencia via ExtGState",
			stream:     "/GS1 gs\nBT\n/F1 12 Tf\n0 0 0 rg\n100 700 Td\n(transparente) Tj\nET",
			extGState:  "/GS1 << /ca 0.1 /CA 1.0 >>",
			wantAlerta: "Texto Transparente",
		},
		{
			name:       "texto fora da area de impressao",
			stream:     "BT\n/F1 12 Tf\n0 0 0 rg\n700 900 Td\n(fora da pagina) Tj\nET",
			wantAlerta: "Texto fora da área de impressão",
		},
		{
			name:       "escala horizontal colapsada Tz",
			stream:     "BT\n/F1 12 Tf\n0 0 0 rg\n5 Tz\n100 700 Td\n(esmagado) Tj\nET",
			wantAlerta: "Escala Horizontal",
		},
		{
			name:       "clipping path area zero",
			stream:     "0 0 0 0 re\nW\nBT\n/F1 12 Tf\n0 0 0 rg\n100 700 Td\n(recortado) Tj\nET",
			wantAlerta: "Clipping Path área zero",
		},
		{
			name:       "espacamento negativo extremo Tc",
			stream:     "BT\n/F1 12 Tf\n0 0 0 rg\n-5 Tc\n100 700 Td\n(sobreposto) Tj\nET",
			wantAlerta: "Espaçamento negativo",
		},
		{
			name:       "oclusao Z-Order por retangulo preenchido",
			stream:     "BT\n/F1 12 Tf\n0 0 0 rg\n100 700 Td\n(coberto) Tj\nET\n90 690 200 40 re\nf",
			wantAlerta: "Oclusão Z-Order",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := prepararAmbiente(t)
			caminho := gerarPDFMinimo(t, tmpDir, "caso.pdf", tc.stream, tc.extGState)

			alertas, err := BuscarTextoOcultoPDF(caminho)
			if err != nil {
				t.Fatalf("BuscarTextoOcultoPDF() erro inesperado: %v", err)
			}

			if !contemAlerta(alertas, tc.wantAlerta) {
				t.Errorf("esperava alerta contendo %q, obteve: %+v", tc.wantAlerta, alertas)
			}
		})
	}
}

func TestBuscarTextoOcultoPDF_RestauraEstadoComQ(t *testing.T) {
	tmpDir := prepararAmbiente(t)

	stream := strings.Join([]string{
		"0 0 0 rg",
		"q",
		"0.99 0.99 0.99 rg",
		"3 Tr",
		"Q",
		"BT",
		"/F1 12 Tf",
		"100 700 Td",
		"(Texto apos Q deve ser normal) Tj",
		"ET",
	}, "\n")

	caminho := gerarPDFMinimo(t, tmpDir, "pilha_q.pdf", stream, "")
	alertas, err := BuscarTextoOcultoPDF(caminho)
	if err != nil {
		t.Fatalf("BuscarTextoOcultoPDF() erro inesperado: %v", err)
	}

	if len(alertas) != 0 {
		t.Errorf("apos Q restaurar estado, esperava 0 alertas, obteve: %+v", alertas)
	}
}

func TestBuscarTextoOcultoPDF_DeslocamentoTStarETD(t *testing.T) {
	tmpDir := prepararAmbiente(t)

	stream := strings.Join([]string{
		"BT",
		"/F1 12 Tf",
		"0 0 0 rg",
		"100 700 Td",
		"0 -20 TD",
		"(linha 1) Tj",
		"T*",
		"(linha 2) Tj",
		"ET",
	}, "\n")

	caminho := gerarPDFMinimo(t, tmpDir, "tstar.pdf", stream, "")
	alertas, err := BuscarTextoOcultoPDF(caminho)
	if err != nil {
		t.Fatalf("BuscarTextoOcultoPDF() erro inesperado: %v", err)
	}

	if len(alertas) != 0 {
		t.Errorf("esperava 0 alertas com TD/T*, obteve: %+v", alertas)
	}
}

func TestImprimirAlertasTerminal(t *testing.T) {
	alertas := []AlertaFormatacao{
		{Pagina: 0, Linha: 1, Descricao: "[PI-01] Alerta filtrado"},
		{Pagina: 0, Linha: 2, Descricao: "Outro alerta"},
	}

	ImprimirAlertasTerminal(alertas, false)
	ImprimirAlertasTerminal(alertas, true)
}

func TestBuscarTextoOcultoPDF_ParametrosPersonalizados(t *testing.T) {
	tmpDir := prepararAmbiente(t)
	stream := "BT\n/F1 6 Tf\n0.6 0.6 0.6 rg\n100 700 Td\n(Texto medio) Tj\nET"
	caminho := gerarPDFMinimo(t, tmpDir, "custom.pdf", stream, "")

	// Com os limiares padrão (fonte < 4, luminância > 0.8), não deve gerar alertas.
	if alertasPadrao, err := BuscarTextoOcultoPDF(caminho); err != nil {
		t.Fatalf("BuscarTextoOcultoPDF() padrão erro inesperado: %v", err)
	} else if len(alertasPadrao) != 0 {
		t.Fatalf("esperava 0 alertas com padrão, obteve: %+v", alertasPadrao)
	}

	// Em diretório limpo, GerarLog=false não deve criar o diretório logs.
	tmpDirSemLog := prepararAmbiente(t)
	caminhoSemLog := gerarPDFMinimo(t, tmpDirSemLog, "custom_semlog.pdf", stream, "")

	// Com limiares mais restritivos e sem gerar log em disco, deve detectar fonte e claridade.
	params := ParametrosPadrao()
	params.TamanhoMinimoFonte = 8.0
	params.LuminanciaMaxima = 0.5
	params.GerarLog = false

	alertasCustom, err := BuscarTextoOcultoPDF(caminhoSemLog, params)
	if err != nil {
		t.Fatalf("BuscarTextoOcultoPDF() custom erro inesperado: %v", err)
	}
	if !contemAlerta(alertasCustom, "Fonte Pequena") {
		t.Errorf("esperava alerta de Fonte Pequena com TamanhoMinimoFonte=8.0, obteve: %+v", alertasCustom)
	}
	if !contemAlerta(alertasCustom, "Clarididade alta") {
		t.Errorf("esperava alerta de Clarididade alta com LuminanciaMaxima=0.5, obteve: %+v", alertasCustom)
	}
	if _, err := os.Stat(filepath.Join(tmpDirSemLog, "logs")); !os.IsNotExist(err) {
		t.Errorf("não deveria criar diretório logs quando GerarLog=false")
	}
}
