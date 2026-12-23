package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func rodar(entrada io.Reader, args ...string) (codigo int, saida, erros string) {
	var out, err bytes.Buffer
	codigo = executar(args, entrada, &out, &err)
	return codigo, out.String(), err.String()
}

func arquivo(t *testing.T, conteudo string) string {
	t.Helper()
	nome := filepath.Join(t.TempDir(), "entrada.txt")
	if err := os.WriteFile(nome, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	return nome
}

func TestEntradaPadrao(t *testing.T) {
	codigo, saida, erros := rodar(strings.NewReader("CPF 529.982.247-25\n"))
	if codigo != 0 || saida != "CPF [CPF_1]\n" {
		t.Errorf("código %d, saída %q", codigo, saida)
	}
	if erros != "encontrados: map[CPF:1]\n" {
		t.Errorf("saída de erros %q", erros)
	}
}

func TestArquivo(t *testing.T) {
	codigo, saida, _ := rodar(strings.NewReader("não deve ser lida"), arquivo(t, "ação: ana@x.com 日本 🙂"))
	if codigo != 0 || saida != "ação: [EMAIL_1] 日本 🙂" {
		t.Errorf("código %d, saída %q", codigo, saida)
	}
}

func TestTextoVazio(t *testing.T) {
	if codigo, saida, _ := rodar(strings.NewReader("")); codigo != 0 || saida != "" {
		t.Errorf("código %d, saída %q", codigo, saida)
	}
}

func TestArquivoInexistenteNaoExpoeDados(t *testing.T) {
	codigo, saida, erros := rodar(strings.NewReader(""), filepath.Join(t.TempDir(), "529.982.247-25.txt"))
	if codigo != 1 || saida != "" || erros == "" {
		t.Errorf("código %d, saída %q, erros %q", codigo, saida, erros)
	}
	if strings.Contains(erros, "529.982.247-25") {
		t.Errorf("mensagem expõe o dado: %q", erros)
	}
}

func TestErroDeLeitura(t *testing.T) {
	falha := io.MultiReader(strings.NewReader("CPF 529.982.247-25"), iotest.ErrReader(errors.New("disco falhou")))
	codigo, saida, erros := rodar(falha)
	if codigo != 1 || saida != "" || !strings.Contains(erros, "disco falhou") {
		t.Errorf("código %d, saída %q, erros %q", codigo, saida, erros)
	}
	if strings.Contains(erros, "529") {
		t.Errorf("mensagem expõe o dado: %q", erros)
	}
}

type escritaQuebrada struct{}

func (escritaQuebrada) Write([]byte) (int, error) { return 0, errors.New("canal fechado") }

func TestErroDeEscrita(t *testing.T) {
	var erros bytes.Buffer
	codigo := executar(nil, strings.NewReader("x"), escritaQuebrada{}, &erros)
	if codigo != 1 || !strings.Contains(erros.String(), "canal fechado") {
		t.Errorf("código %d, erros %q", codigo, erros.String())
	}
}

func TestUsoIncorreto(t *testing.T) {
	for _, args := range [][]string{{"a.txt", "b.txt"}, {"-529.982.247-25"}} {
		codigo, saida, erros := rodar(strings.NewReader(""), args...)
		if codigo != 2 || saida != "" || !strings.Contains(erros, "uso:") {
			t.Errorf("%q: código %d, saída %q, erros %q", args, codigo, saida, erros)
		}
		if strings.Contains(erros, "529.982") {
			t.Errorf("mensagem expõe o dado: %q", erros)
		}
	}
}

func TestAjuda(t *testing.T) {
	codigo, saida, _ := rodar(strings.NewReader(""), "-h")
	if codigo != 0 || !strings.Contains(saida, "uso:") {
		t.Errorf("código %d, saída %q", codigo, saida)
	}
}

func TestPseudonimosSaoIguaisEntreExecucoes(t *testing.T) {
	t.Setenv("ANONIMIZA_CHAVE", strings.Repeat("k", 32))
	codigo, a, _ := rodar(strings.NewReader("529.982.247-25"), "-pseudonimos")
	_, b, _ := rodar(strings.NewReader("ana@x.com 52998224725"), "-pseudonimos")
	if codigo != 0 || !strings.HasPrefix(a, "[CPF_") || !strings.HasSuffix(b, " "+a) {
		t.Errorf("código %d, saídas %q e %q", codigo, a, b)
	}
}

func TestPseudonimosSemChaveValida(t *testing.T) {
	for _, chave := range []string{"", "curta-demais"} {
		t.Setenv("ANONIMIZA_CHAVE", chave)
		codigo, saida, erros := rodar(strings.NewReader("x"), "-pseudonimos")
		if codigo != 1 || saida != "" || !strings.Contains(erros, "ANONIMIZA_CHAVE") {
			t.Errorf("código %d, saída %q, erros %q", codigo, saida, erros)
		}
		if chave != "" && strings.Contains(erros, chave) {
			t.Errorf("mensagem expõe a chave: %q", erros)
		}
	}
}

func TestContexto(t *testing.T) {
	codigo, saida, _ := rodar(strings.NewReader("cliente João"), "-contexto")
	if codigo != 0 || saida != "cliente [NOME_1]" {
		t.Errorf("código %d, saída %q", codigo, saida)
	}
}
