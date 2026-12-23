// O comando anonimiza lê a entrada padrão, ou o arquivo indicado, e escreve o
// texto anonimizado na saída padrão. As quantidades encontradas vão para a
// saída de erros.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/seu-usuario/anonimiza"
)

const uso = `uso: anonimiza [opções] [arquivo]

Sem arquivo, lê a entrada padrão.

  -contexto     detecta também nomes, cidades, endereços, CEP, RG, nascimento
                e cartões, com mais chance de erro
  -pseudonimos  usa marcadores iguais entre execuções, calculados com a chave
                da variável de ambiente ANONIMIZA_CHAVE (32 bytes ou mais)
`

func main() {
	os.Exit(executar(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// executar devolve o código de saída: 0 em caso de sucesso, 1 em caso de falha
// e 2 em caso de uso incorreto.
func executar(args []string, entrada io.Reader, saida, erros io.Writer) int {
	// Um erro pode citar o nome de um arquivo ou um argumento com dados pessoais.
	falhar := func(codigo int, err error) int {
		msg, _ := anonimiza.Anonimizar(err.Error())
		fmt.Fprintln(erros, "anonimiza:", msg)
		if codigo == 2 {
			fmt.Fprint(erros, uso)
		}
		return codigo
	}

	opcoes := flag.NewFlagSet("anonimiza", flag.ContinueOnError)
	opcoes.SetOutput(io.Discard)
	contexto := opcoes.Bool("contexto", false, "")
	pseudonimos := opcoes.Bool("pseudonimos", false, "")
	if err := opcoes.Parse(args); errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(saida, uso)
		return 0
	} else if err != nil {
		return falhar(2, err)
	}
	if opcoes.NArg() > 1 {
		return falhar(2, errors.New("indique no máximo um arquivo"))
	}

	var config []anonimiza.Opcao
	if *contexto {
		config = append(config, anonimiza.ComContexto())
	}
	if *pseudonimos {
		chave, err := anonimiza.NovaChave([]byte(os.Getenv("ANONIMIZA_CHAVE")))
		if err != nil {
			return falhar(1, fmt.Errorf("ANONIMIZA_CHAVE: %w", err))
		}
		config = append(config, anonimiza.ComChave(chave), anonimiza.SemReversao())
	}

	if opcoes.NArg() == 1 {
		f, err := os.Open(opcoes.Arg(0))
		if err != nil {
			return falhar(1, err)
		}
		defer f.Close()
		entrada = f
	}
	texto, err := io.ReadAll(entrada)
	if err != nil {
		return falhar(1, err)
	}
	seguro, sessao := anonimiza.Anonimizar(string(texto), config...)
	if _, err := io.WriteString(saida, seguro); err != nil {
		return falhar(1, err)
	}
	fmt.Fprintln(erros, "encontrados:", sessao.Contagem())
	return 0
}
