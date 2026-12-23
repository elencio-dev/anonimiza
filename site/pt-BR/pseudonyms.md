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
