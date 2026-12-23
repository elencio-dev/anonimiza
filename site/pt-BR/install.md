# Instalação

```sh
go get github.com/elencio-dev/anonimiza
go install github.com/elencio-dev/anonimiza/cmd/anonimiza@latest # comando de terminal
```

Sem o Go, baixe o comando de terminal e o [proxy](proxy.md) na [página de releases](https://github.com/elencio-dev/anonimiza/releases), para Linux, macOS e Windows. A partir da v0.8.0, uma versão só é publicada depois que os programas abrem em Linux (amd64), macOS (arm64) e Windows (amd64). Os outros pacotes não foram iniciados.

Você também pode conferir que um arquivo foi gerado por este repositório, com o [comando do GitHub](https://cli.github.com/):

```sh
gh attestation verify anonimiza_0.8.0_linux_amd64.tar.gz -R elencio-dev/anonimiza
```

Para compilar você mesmo, use a última correção da sua versão do Go: a biblioteca padrão dela passa a fazer parte do programa.

## Confira se funciona

```sh
echo "Cliente Zuleica Prado, CPF 529.982.247-25" | anonimiza -context
# Cliente [NOME_1], CPF [CPF_1]
# found: map[CPF:1 NOME:1]
```

Em Go, salve como `main.go` em uma pasta vazia:

```go
package main

import (
	"fmt"

	"github.com/elencio-dev/anonimiza"
)

func main() {
	safe, session := anonimiza.Anonymize("Cliente Zuleica Prado, CPF 529.982.247-25", anonimiza.WithContextDetection())
	defer session.Discard()
	fmt.Println(safe)
	fmt.Println(session.RestoreResponse("Falei com [NOME_1]."))
}
```

Depois, rode:

```sh
go mod init example
go get github.com/elencio-dev/anonimiza
go run .
# Cliente [NOME_1], CPF [CPF_1]
# Falei com Zuleica Prado.
```

A seguir: [proteja chamadas a uma IA](ai-layer.md), [use outra linguagem](proxy.md) ou [meça nos seus textos](accuracy.md#meca-nos-seus-textos).
