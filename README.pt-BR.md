# anonimiza

[English](README.md) · **Português** · [Teste no navegador](https://elencio-dev.github.io/anonimiza/pt-BR/)

Troca dados pessoais brasileiros por marcadores antes que o texto vá para uma IA, um log ou outro sistema. Funciona offline, sem dependências, e permite reverter.

```go
safe, session := anonimiza.Anonymize("Ana, CPF 529.982.247-25, ana@x.com.br")
// Ana, CPF [CPF_1], [EMAIL_1]

response := callAI(safe)
fmt.Println(session.Restore(response))
```

"Ana" não foi trocada: nomes, endereços e outros tipos só são procurados com `WithContextDetection()` ou, no terminal, `-context`.

## Instalação

```sh
go get github.com/elencio-dev/anonimiza
go install github.com/elencio-dev/anonimiza/cmd/anonimiza@latest # comando de terminal
```

Sem o Go, baixe o comando de terminal e o [proxy](https://elencio-dev.github.io/anonimiza/pt-BR/proxy/) na [página de releases](https://github.com/elencio-dev/anonimiza/releases), para Linux, macOS e Windows.

## O que ela faz

- **Detecta** CPF, CNPJ, e-mail, telefone e chave Pix aleatória. [Opcionalmente](https://elencio-dev.github.io/anonimiza/pt-BR/detection/), também nome, cidade, endereço, CEP, RG, data de nascimento, cartão e outros documentos, ou os seus próprios padrões.
- **Reverte** para os valores originais, que uma [sessão](https://elencio-dev.github.io/anonimiza/pt-BR/conversations/) guarda somente em memória.
- **Cria pseudônimos** iguais entre sessões, calculados com uma chave. [Útil para logs](https://elencio-dev.github.io/anonimiza/pt-BR/pseudonyms/).
- **Protege chamadas a APIs de IA** feitas com qualquer cliente HTTP em Go, com o [pacote `protect`](https://elencio-dev.github.io/anonimiza/pt-BR/ai-layer/):

```go
client := &http.Client{Transport: &protect.Transport{Adapters: providers.All()}}
```

- **Reverte respostas em streaming** de OpenAI, Anthropic, Gemini, Ollama e servidores compatíveis, enquanto chegam.
- **Atende outras linguagens e agentes** com um [proxy local](https://elencio-dev.github.io/anonimiza/pt-BR/proxy/): só o endereço base muda.
- **Limpa logs** escritos com `log/slog`, com o [pacote `logs`](https://elencio-dev.github.io/anonimiza/pt-BR/logs/).

- **Funciona no [terminal](https://elencio-dev.github.io/anonimiza/pt-BR/cli/)**: `anonimiza -context < entrada.txt > saida.txt`

## Antes de usar com dados reais

- A detecção não encontra tudo. Por padrão, ela não procura nomes nem endereços. Veja a [taxa de acerto](https://elencio-dev.github.io/anonimiza/pt-BR/accuracy/) e as [limitações](https://elencio-dev.github.io/anonimiza/pt-BR/limitations/), e avalie com textos seus.
- A camada para IA e o proxy foram testados com um modelo local. Os serviços comerciais em si ainda não foram testados.
- O resultado é uma pseudonimização, não uma anonimização: há reversão. Usar a biblioteca não garante, sozinha, conformidade com a LGPD.
- Até a v1.0.0, a API pode mudar, mas só em uma nova versão secundária e com aviso. Veja [o que é estável](docs/pt-BR/adr/0004-marcadores-e-pseudonimos-fazem-parte-do-contrato.md).

## Documentação

- [Site](https://elencio-dev.github.io/anonimiza/pt-BR/), com uma demonstração que roda no navegador
- [Referência da API](https://pkg.go.dev/github.com/elencio-dev/anonimiza)
- [Glossário](docs/pt-BR/GLOSSARIO.md) e [decisões de projeto](docs/pt-BR/adr/)

## Como contribuir

Dá para ajudar sem escrever código: conte sobre [dados que passaram ou foram trocados por engano](https://github.com/elencio-dev/anonimiza/issues/new/choose), sempre com dados inventados. Veja o [guia de contribuição](docs/pt-BR/CONTRIBUINDO.md) e relate vulnerabilidades [em particular](docs/pt-BR/SEGURANCA.md).

## Licença

[MIT](LICENSE)
