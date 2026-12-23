# anonimiza

**English** · [Português](README.pt-BR.md) · [Try it in the browser](https://elencio-dev.github.io/anonimiza/)

Replaces Brazilian personal data with markers before text goes to an AI, a log or another system. Works offline, has no dependencies, and can be reversed.

```go
safe, session := anonimiza.Anonymize("Ana, CPF 529.982.247-25, ana@x.com.br")
// Ana, CPF [CPF_1], [EMAIL_1]

response := callAI(safe)
fmt.Println(session.Restore(response))
```

## Installation

```sh
go get github.com/elencio-dev/anonimiza
go install github.com/elencio-dev/anonimiza/cmd/anonimiza@latest # command line tool
```

Without Go, download the command line tool from the [releases page](https://github.com/elencio-dev/anonimiza/releases): versions after v0.5.2 include it for Linux, macOS and Windows.

## What it detects

It is made for texts in Portuguese, and markers use Portuguese names.

| Kind | Marker | Rule |
|---|---|---|
| `CPF` | `CPF` | Fully masked, or 11 digits with valid check digits |
| `CNPJ` | `CNPJ` | Numeric and alphanumeric, with the same rule |
| `Email` | `EMAIL` | Usual format |
| `Phone` | `TELEFONE` | Landline and mobile with a valid area code; mobile without area code only with a hyphen |
| `Pix` | `PIX` | Random key (UUID v4). Other Pix keys fall into the kinds above |

With `anonimiza.WithContextDetection()`, it also looks for:

| Kind | Marker | Rule |
|---|---|---|
| `Name` | `NOME` | After words such as "cliente", "Sr." or "nome:", or a common first name followed by a surname |
| `City` | `CIDADE` | After "mora em", "natural de", "cidade:" and similar |
| `Address` | `ENDERECO` | Street, avenue, square etc., with number and unit |
| `CEP` | `CEP` | With a hyphen, or eight digits after "CEP" |
| `RG` | `RG` | After "RG", "identidade" or "registro geral" |
| `BirthDate` | `NASCIMENTO` | Date after "nascimento", "nascido em" or "DN" |
| `Card` | `CARTAO` | 15 or 16 digits with a valid check digit, even without a word announcing it |

This detection is optional because it is wrong more often. Turn off specific kinds with `Ignore`, in any order:

```go
s := anonimiza.NewSession(anonimiza.WithContextDetection(), anonimiza.Ignore(anonimiza.City))
```

## Conversations

Use a session to keep the same markers across messages:

```go
s := anonimiza.NewSession()
defer s.Discard()
s.Anonymize("a@b.com")           // [EMAIL_1]
s.Anonymize("c@d.com e a@b.com") // [EMAIL_2] e [EMAIL_1]
```

Create one session per conversation or user. Sharing it between users would allow restoring someone else's data. `Discard` makes the session forget the original values.

If your logs use UUID v4 as identifiers, turn Pix off: `anonimiza.NewSession(anonimiza.Ignore(anonimiza.Pix))`.

## Pseudonyms that are the same across sessions

With a key, markers are computed with HMAC-SHA256. The same data always gets the same pseudonym, even if punctuation, case or accents differ (`529.982.247-25` and `52998224725`):

```go
key, err := anonimiza.NewKey(secret) // 32 bytes or more
s := anonimiza.NewSession(anonimiza.WithKey(key), anonimiza.Irreversible())
s.Anonymize("CPF 529.982.247-25") // CPF [CPF_365A5FA9B655A3E9], depending on the key
```

- `Irreversible` does not store the original values. It is the recommended option for logs.
- Without it, `Restore` returns the first spelling seen in the session.
- Keep the key out of the code. Whoever has it can find CPFs and phones by trying every combination.
- Abbreviations count as different data: `Rua Augusta` and `R. Augusta` get different pseudonyms.
- Changing the key changes every pseudonym.

## Layer for AI APIs

Package `protect` anonymizes requests and restores responses for any HTTP client, including those of SDKs that accept an `*http.Client`:

```go
client := &http.Client{Transport: &protect.Transport{
	NewSession: func() *anonimiza.Session {
		return anonimiza.NewSession(anonimiza.WithContextDetection())
	},
}}
```

- **Isolation:** each request uses its own session. To keep markers throughout a conversation, use `protect.WithSession(ctx, session)`.
- **Authorization:** the `Authorize` field decides which responses may be restored.
- **Requests that cannot be examined are not sent:** uploads, compressed bodies, invalid JSON and text not in UTF-8 return `ErrNotInspectable`.
- **Context in JSON:** field names help detection, as in `"nome": "Zuleica"`, and JSON inside strings is examined too.
- **Altered markers:** variations such as `[cpf 1]`, `[CPF\_1]` and `CPF_1`, without brackets, are also restored. Outside the layer, use `RestoreResponse`.
- **Tools:** asking the AI to copy markers exactly, with brackets, helps. Before running a tool, check that its arguments are valid: the AI may still alter a marker beyond recognition.

What the layer does **not** do:

- It does not examine the request URL or headers.
- It does not examine images, files and signatures embedded in the JSON as Base64: they are sent unchanged.
- It does not restore streaming responses: they arrive with the markers. Join the text and call `RestoreResponse`.
- It does not work if the body is signed before it, as on AWS. Sign in `Transport.Base`.
- It does not keep the type of a JSON number that looks like personal data: it becomes a string. Keys are replaced too.

An AI response is not trustworthy. If it puts a marker inside a link or image, restoring will put the data in that address. Do not load links and images from restored responses without checking where they go.

## Command line

```sh
anonimiza file.txt
anonimiza -context < input.txt > output.txt
ANONIMIZA_KEY="$(cat key.txt)" anonimiza -pseudonyms app.log
```

Text goes to standard output and the counts to standard error. The exit code is 0 on success, 1 on failure and 2 on incorrect usage. The command does not restore: the session ends with it.

## Accuracy

| Measure | Default | With context |
|---|---|---|
| Precision: findings that were correct | 95.5% (21 of 22) | 95.8% (46 of 48) |
| Recall: data that was found | 77.8% (21 of 27) | 80.7% (46 of 57) |
| F1: balance between the two | 85.7% | 87.6% |

The second column uses more texts, so the two are not comparable. The corpus is small, synthetic, written by the author of the detection, and purposely includes cases the library does not recognize. The numbers are meant to track progress, not to predict accuracy on your texts. Reproduce them with `go test -run Evaluation -v .`

## Limitations

- **By default, it does not detect names, addresses, RG, birth dates or cards.** With `WithContextDetection`, it detects some of them.
- Even with context, it does not detect names in lower case, first names alone, uncommon names without a word announcing them, or cities on their own.
- It does not detect names with escaped accents (`Jo\u00e3o`) in plain text. In JSON, the layer decodes them.
- It does not detect bank, health or other sensitive data.
- It does not detect spelled out data ("arroba", "cinco dois nove") or digits separated one by one.
- It does not detect landlines without area code, unformatted ten-digit landlines, or mobiles without area code and hyphen.
- Without a key, the same CPF with and without a mask gets different markers, so that restoring returns the exact text.
- The session keeps the original values in memory. Whoever has the session can restore the data. `Discard` frees that memory, but does not overwrite it.

## Responsibilities and LGPD

The result is pseudonymization, not anonymization: it can be reversed, and the rest of the text may still identify someone. Using the library does not, by itself, ensure compliance with the LGPD, the Brazilian data protection law. Whoever integrates it must:

- evaluate detection with real texts from their own case;
- isolate sessions, protect the key and define who may restore;
- decide whether what is not detected can be sent to the external service.

## Alternatives

Checked in December 2026, from the documentation and, for the two in Go, by reading part of the code:

- [alcatraz](https://github.com/hoophq/alcatraz) (Go): covers more Brazilian documents. The CNPJ recognizer only accepts digits.
- [wuming](https://github.com/taoq-ai/wuming) (Go): covers several countries and already numbers markers. The CNPJ detector only accepts digits.
- [tarja](https://pypi.org/project/tarja/) (Python): covers alphanumeric CNPJ and has reversal. Does not detect e-mail.

## License

[MIT](LICENSE)
