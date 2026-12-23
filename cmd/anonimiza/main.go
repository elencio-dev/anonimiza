// O comando anonimiza lê a entrada padrão e escreve o texto anonimizado na
// saída padrão. As quantidades encontradas vão para a saída de erros.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/seu-usuario/anonimiza"
)

func main() {
	entrada, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "anonimiza:", err)
		os.Exit(1)
	}
	seguro, sessao := anonimiza.Anonimizar(string(entrada))
	if _, err := io.WriteString(os.Stdout, seguro); err != nil {
		fmt.Fprintln(os.Stderr, "anonimiza:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "encontrados:", sessao.Contagem())
}
