# Pseudônimos

Com uma chave, os marcadores são calculados com HMAC-SHA256. O mesmo dado recebe sempre o mesmo pseudônimo, mesmo com outra pontuação, caixa ou acentuação (`529.982.247-25` e `52998224725`):

```go
key, err := anonimiza.NewKey(secret) // 32 bytes ou mais
s := anonimiza.NewSession(anonimiza.WithKey(key), anonimiza.Irreversible())
s.Anonymize("CPF 529.982.247-25") // CPF [CPF_365A5FA9B655A3E9], conforme a chave
```

- `Irreversible` não guarda os valores originais. É a opção indicada para logs.
- Sem ela, `Restore` devolve a primeira grafia vista na sessão.
- Guarde a chave fora do código. Quem a tem descobre CPFs e telefones testando todas as combinações.
- Abreviações contam como dados diferentes: `Rua Augusta` e `R. Augusta` recebem pseudônimos distintos.
- Trocar a chave muda todos os pseudônimos.
- Um texto que já tem pseudônimos pode ser anonimizado de novo: eles ficam iguais. As exceções são os raros códigos só com dígitos (cerca de 1 em 2.000), se parecerem um cartão ou outro número, e os seus próprios padrões que casem com parte de um marcador numerado.

## Uma chave para cada cliente

`Derive` cria uma chave para cada cliente ou finalidade a partir de um único segredo, para que os registros de um não possam ser cruzados com os de outro:

```go
s := anonimiza.NewSession(anonimiza.WithKey(key.Derive("cliente-42")), anonimiza.Irreversible())
```

O mesmo escopo devolve sempre a mesma chave.

## Como são calculados

O pseudônimo é o início do HMAC-SHA256 de `TIPO:valor normalizado`. Assim, qualquer outra ferramenta com a chave consegue calculá-lo:

```bash
printf 'CPF:52998224725' | openssl dgst -sha256 -hmac "$KEY" # os 16 primeiros dígitos, em maiúsculas
```

| Tipo | Valor normalizado |
|---|---|
| `CPF`, `CEP`, `CARTAO`, `PIS`, `CNH`, `TITULO` | só os dígitos |
| `CNPJ`, `RG`, `PLACA`, `CONTA`, `PASSAPORTE` | só letras e dígitos, em maiúsculas |
| `TELEFONE` | só os dígitos, sem código do país nem zero de longa distância |
| `EMAIL`, `PIX` | minúsculas |
| `NOME`, `CIDADE`, `ENDERECO` | minúsculas, sem acentos, apóstrofos nem espaços repetidos |
| `NASCIMENTO` | ano-mês-dia; um ano com dois dígitos fica como está |

Esse cálculo [faz parte do contrato](decisions/0004.md): os pseudônimos já gravados não mudam sem aviso.

Para criar uma chave, use um gerador aleatório, e não uma senha:

```go
secret := make([]byte, 32)
_, err := rand.Read(secret) // crypto/rand
```
