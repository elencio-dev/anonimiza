# What it detects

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
