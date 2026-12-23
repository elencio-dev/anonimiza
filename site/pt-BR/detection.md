# O que detecta

| Tipo | Regra |
|---|---|
| CPF | Máscara completa, ou 11 dígitos com verificador válido |
| CNPJ | Numérico e alfanumérico, com a mesma regra |
| E-mail | Formato usual |
| Telefone | Fixo e celular com DDD válido; celular sem DDD só com hífen |
| Pix | Chave aleatória (UUID v4). As outras chaves entram nos tipos acima |

Com `anonimiza.WithContextDetection()`, também procura:

| Tipo | Regra |
|---|---|
| Nome | Depois de palavras como "cliente", "Sr." ou "nome:", ou um prenome comum seguido de sobrenome |
| Cidade | Depois de "mora em", "natural de", "cidade:" e parecidos |
| Endereço | Rua, avenida, praça etc., com número e complemento |
| CEP | Com hífen, ou oito dígitos depois de "CEP" |
| RG | Depois de "RG", "identidade" ou "registro geral" |
| Nascimento | Data depois de "nascimento", "nascido em" ou "DN" |
| Cartão | 15 ou 16 dígitos com verificador válido, mesmo sem palavra que o anuncie |

Essa detecção é opcional porque erra mais. Desligue tipos específicos com `Ignore`, em qualquer ordem:

```go
s := anonimiza.NewSession(anonimiza.WithContextDetection(), anonimiza.Ignore(anonimiza.City))
```
