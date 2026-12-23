# What it detects

It is made for texts in Portuguese, and markers use Portuguese names.

| Kind | Marker | Rule |
|---|---|---|
| `CPF` | `CPF` | Fully masked, 11 digits with valid check digits, or any 11 digits after "CPF" |
| `CNPJ` | `CNPJ` | Numeric and alphanumeric, fully masked or with valid check digits |
| `Email` | `EMAIL` | Usual format |
| `Phone` | `TELEFONE` | Landline and mobile with a valid area code. Without it, a mobile with a hyphen, or any number after words such as "tel" and "celular" |
| `Pix` | `PIX` | Random key (UUID v4). Other Pix keys fall into the kinds above |

An unformatted phone is left as it is after words such as "pedido", "protocolo" and "nota fiscal", which announce other numbers.

With `anonimiza.WithContextDetection()`, it also looks for:

| Kind | Marker | Rule |
|---|---|---|
| `Name` | `NOME` | After words such as "cliente", "Sr." or "nome:", a common first name, alone or with others, a common surname after another name, or the person of a greeting or introduction, as in "Oi, Kiyomi!" and "aqui é a Kiyomi". Its other mentions in the same text are found too |
| `City` | `CIDADE` | After "mora em", "natural de", "cidade:" and similar, before a state, as in "Campinas/SP", or after an address |
| `Address` | `ENDERECO` | Street, avenue, square etc., with number and unit |
| `CEP` | `CEP` | With a hyphen, or eight digits after "CEP" |
| `RG` | `RG` | After "RG", "identidade" or "registro geral" |
| `BirthDate` | `NASCIMENTO` | Date after "nascimento", "nascido em" or "DN" |
| `Card` | `CARTAO` | 15 or 16 digits with a valid check digit, even without a word announcing it |
| `PIS` | `PIS` | 11 digits after "PIS", "PASEP", "NIS" or "NIT" |
| `CNH` | `CNH` | 11 digits after "CNH", "habilitação" or "carteira de motorista" |
| `VoterID` | `TITULO` | 12 digits after "título de eleitor" |
| `Plate` | `PLACA` | Old and Mercosul formats, after "placa", "placa do carro" and similar |
| `Account` | `CONTA` | Bank branch or account, after "agência", "conta" and similar |
| `Passport` | `PASSAPORTE` | Two letters and six digits, after "passaporte" |

This detection is optional because it is wrong more often. Turn off specific kinds with `Ignore`, in any order:

```go
s := anonimiza.NewSession(anonimiza.WithContextDetection(), anonimiza.Ignore(anonimiza.City))
```

## Data that only you have

`WithPattern` replaces what a regular expression matches, before the library's own detection. If the expression has a group, only the first one is replaced:

```go
s := anonimiza.NewSession(
	anonimiza.WithPattern("MATRICULA", regexp.MustCompile(`\bM-([0-9]{6})\b`)))
s.Anonymize("Matrícula M-123456") // Matrícula M-[MATRICULA_1]
```

The kind must have from 2 to 12 letters from A to Z.

## Data that must not come back

`Redact` replaces the kinds you choose with a marker without a number and does not keep their values:

```go
s := anonimiza.NewSession(anonimiza.WithContextDetection(), anonimiza.Redact(anonimiza.Card))
s.Anonymize("Cartão 4111 1111 1111 1111") // Cartão [CARTAO]
```

## See without replacing

`Detect` returns the kind and position of each finding, without storing anything. Use it to review texts or to warn whoever is typing.
