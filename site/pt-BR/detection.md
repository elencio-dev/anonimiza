# O que detecta

| Tipo | Marcador | Regra |
|---|---|---|
| `CPF` | `CPF` | Máscara completa, 11 dígitos com verificador válido, ou 11 dígitos quaisquer depois de "CPF" |
| `CNPJ` | `CNPJ` | Numérico e alfanumérico, com máscara completa ou verificador válido |
| `Email` | `EMAIL` | Formato usual |
| `Phone` | `TELEFONE` | Fixo e celular com DDD válido. Sem DDD, celular com hífen, ou qualquer número depois de palavras como "tel" e "celular" |
| `Pix` | `PIX` | Chave aleatória (UUID v4). As outras chaves entram nos tipos acima |

Um telefone sem formatação fica como está depois de palavras como "pedido", "protocolo" e "nota fiscal", que anunciam outros números.

Com `anonimiza.WithContextDetection()`, também procura:

| Tipo | Marcador | Regra |
|---|---|---|
| `Name` | `NOME` | Depois de palavras como "cliente", "Sr." ou "nome:", um prenome comum, sozinho ou com outros, um sobrenome comum depois de outro nome, ou a pessoa de uma saudação ou apresentação, como em "Oi, Kiyomi!" e "aqui é a Kiyomi". As outras menções no mesmo texto também são achadas |
| `City` | `CIDADE` | Depois de "mora em", "natural de", "cidade:" e parecidos, antes de um estado, como em "Campinas/SP", ou depois de um endereço |
| `Address` | `ENDERECO` | Rua, avenida, praça etc., com número e complemento |
| `CEP` | `CEP` | Com hífen, ou oito dígitos depois de "CEP" |
| `RG` | `RG` | Depois de "RG", "identidade" ou "registro geral" |
| `BirthDate` | `NASCIMENTO` | Data depois de "nascimento", "nascido em" ou "DN" |
| `Card` | `CARTAO` | 15 ou 16 dígitos com verificador válido, mesmo sem palavra que o anuncie |
| `PIS` | `PIS` | 11 dígitos depois de "PIS", "PASEP", "NIS" ou "NIT" |
| `CNH` | `CNH` | 11 dígitos depois de "CNH", "habilitação" ou "carteira de motorista" |
| `VoterID` | `TITULO` | 12 dígitos depois de "título de eleitor" |
| `Plate` | `PLACA` | Formatos antigo e Mercosul, depois de "placa", "placa do carro" e parecidos |
| `Account` | `CONTA` | Agência ou conta bancária, depois de "agência", "conta" e parecidos |
| `Passport` | `PASSAPORTE` | Duas letras e seis dígitos, depois de "passaporte" |

Essa detecção é opcional porque erra mais. Desligue tipos específicos com `Ignore`, em qualquer ordem:

```go
s := anonimiza.NewSession(anonimiza.WithContextDetection(), anonimiza.Ignore(anonimiza.City))
```

## Dados que só você tem

`WithPattern` troca o que uma expressão regular encontrar, antes da detecção da própria biblioteca. Se a expressão tiver um grupo, só o primeiro é trocado:

```go
s := anonimiza.NewSession(
	anonimiza.WithPattern("MATRICULA", regexp.MustCompile(`\bM-([0-9]{6})\b`)))
s.Anonymize("Matrícula M-123456") // Matrícula M-[MATRICULA_1]
```

O tipo precisa ter de 2 a 12 letras de A a Z.

## Dados que não devem voltar

`Redact` troca os tipos que você escolher por um marcador sem número e não guarda os valores:

```go
s := anonimiza.NewSession(anonimiza.WithContextDetection(), anonimiza.Redact(anonimiza.Card))
s.Anonymize("Cartão 4111 1111 1111 1111") // Cartão [CARTAO]
```

## Ver sem trocar

`Detect` devolve o tipo e a posição de cada achado, sem guardar nada. Use para revisar textos ou avisar quem está digitando.
