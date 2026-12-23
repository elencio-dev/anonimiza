# anonimiza

**English** · [Português](README.pt-BR.md) · [Try it in the browser](https://elencio-dev.github.io/anonimiza/)

Replaces Brazilian personal data with markers before text goes to an AI, a log or another system. Works offline, has no dependencies, and can be reversed.

```go
safe, session := anonimiza.Anonymize("Ana, CPF 529.982.247-25, ana@x.com.br")
// Ana, CPF [CPF_1], [EMAIL_1]

response := callAI(safe)
fmt.Println(session.Restore(response))
```

"Ana" was not replaced: names, addresses and other kinds are only looked for with `WithContextDetection()` or, on the command line, `-context`.

## Installation

```sh
go get github.com/elencio-dev/anonimiza
go install github.com/elencio-dev/anonimiza/cmd/anonimiza@latest # command line tool
```

Without Go, download the command line tool and the [proxy](https://elencio-dev.github.io/anonimiza/proxy/) from the [releases page](https://github.com/elencio-dev/anonimiza/releases), for Linux, macOS and Windows.

## What it does

- **Detects** CPF, CNPJ, e-mail, phone and random Pix keys. [Optionally](https://elencio-dev.github.io/anonimiza/detection/), also names, cities, addresses, CEP, RG, birth dates, cards and other documents, or your own patterns.
- **Restores** the original values, which a [session](https://elencio-dev.github.io/anonimiza/conversations/) keeps only in memory.
- **Creates pseudonyms** that are the same across sessions, computed with a key. [Useful for logs](https://elencio-dev.github.io/anonimiza/pseudonyms/).
- **Protects calls to AI APIs** made with any Go HTTP client, using [package `protect`](https://elencio-dev.github.io/anonimiza/ai-layer/):

```go
client := &http.Client{Transport: &protect.Transport{Adapters: providers.All()}}
```

- **Restores streaming answers** from OpenAI, Anthropic, Gemini, Ollama and compatible servers, as they arrive.
- **Serves other languages and agents** through a [local proxy](https://elencio-dev.github.io/anonimiza/proxy/): only the base URL changes.
- **Cleans logs** written with `log/slog`, using [package `logs`](https://elencio-dev.github.io/anonimiza/logs/).

- **Works on the [command line](https://elencio-dev.github.io/anonimiza/cli/)**: `anonimiza -context < input.txt > output.txt`

## Before using it with real data

- Detection does not find everything. By default, it does not look for names or addresses. See the [accuracy](https://elencio-dev.github.io/anonimiza/accuracy/) and the [limitations](https://elencio-dev.github.io/anonimiza/limitations/), and evaluate it with your own texts.
- The AI layer and the proxy were tested against a local model. The commercial services themselves have not been tested yet.
- The result is pseudonymization, not anonymization: it can be reversed. Using the library does not, by itself, ensure compliance with the LGPD, the Brazilian data protection law.
- Until v1.0.0, the API may change, but only in a new minor version and with notice. See [what is stable](docs/adr/0004-markers-and-pseudonyms-are-part-of-the-contract.md).

## Documentation

- [Website](https://elencio-dev.github.io/anonimiza/), with a demo that runs in the browser
- [API reference](https://pkg.go.dev/github.com/elencio-dev/anonimiza)
- [Glossary](GLOSSARY.md) and [design decisions](docs/adr/)

## Contributing

You can help without writing code: tell us about [data that was missed or replaced by mistake](https://github.com/elencio-dev/anonimiza/issues/new/choose), always with made-up data. See the [contribution guide](CONTRIBUTING.md), and report vulnerabilities [in private](SECURITY.md).

## License

[MIT](LICENSE)
