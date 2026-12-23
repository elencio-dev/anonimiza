# Installation

```sh
go get github.com/elencio-dev/anonimiza
go install github.com/elencio-dev/anonimiza/cmd/anonimiza@latest # command line tool
```

Without Go, download the command line tool and the [proxy](proxy.md) from the [releases page](https://github.com/elencio-dev/anonimiza/releases), for Linux, macOS and Windows. From v0.8.0 on, a version is only published after its programs open on Linux (amd64), macOS (arm64) and Windows (amd64). The other packages have not been started.

You can also check that a file was built by this repository, with the [GitHub command line](https://cli.github.com/):

```sh
gh attestation verify anonimiza_0.8.0_linux_amd64.tar.gz -R elencio-dev/anonimiza
```

To build it yourself, use the latest correction of your Go version: its standard library becomes part of the program.

## Check that it works

```sh
echo "Cliente Zuleica Prado, CPF 529.982.247-25" | anonimiza -context
# Cliente [NOME_1], CPF [CPF_1]
# found: map[CPF:1 NOME:1]
```

In Go, save this as `main.go` in an empty directory:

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

Then run:

```sh
go mod init example
go get github.com/elencio-dev/anonimiza
go run .
# Cliente [NOME_1], CPF [CPF_1]
# Falei com Zuleica Prado.
```

Next: [protect calls to an AI](ai-layer.md), [use another language](proxy.md) or [measure it on your texts](accuracy.md#measure-it-on-your-texts).
