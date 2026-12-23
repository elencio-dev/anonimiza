# Conversas

Use uma sessão para manter os mesmos marcadores entre mensagens:

```go
s := anonimiza.NewSession()
defer s.Discard()
s.Anonymize("a@b.com")           // [EMAIL_1]
s.Anonymize("c@d.com e a@b.com") // [EMAIL_2] e [EMAIL_1]
```

Crie uma sessão por conversa ou usuário. Compartilhá-la entre usuários permitiria reverter dados de outra pessoa. `Discard` faz a sessão esquecer os valores originais.

Se seus logs usam UUID v4 como identificador, desligue o Pix: `anonimiza.NewSession(anonimiza.Ignore(anonimiza.Pix))`.
