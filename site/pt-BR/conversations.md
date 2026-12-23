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

## O que a sessão garante

- O mesmo valor recebe o mesmo marcador, e valores diferentes nunca dividem um. Isso também vale quando várias goroutines usam a sessão.
- Um marcador que alguém escreveu em um texto, como `[CPF_1]`, não é emitido depois para outro dado.
- Após `Discard`, os marcadores antigos não são revertidos nem reutilizados, e a sessão continua utilizável. Com uma [chave](pseudonyms.md), o marcador vem do dado: se o mesmo dado aparecer de novo, os marcadores antigos dele voltam a ser reversíveis.

Se alguém escrever um marcador que a sessão **já** emitiu, `Restore` o substitui. É isso que permite reenviar o histórico a cada mensagem, e é mais um motivo para não compartilhar a sessão entre usuários.

Quando vários textos forem lidos juntos, chame `Reserve` com todos antes de anonimizar o primeiro. A [camada para IA](ai-layer.md) faz isso em cada pedido.

A sessão nunca esquece valores sozinha. Em um programa que fica muito tempo no ar, chame `Discard` no fim de cada conversa ou deixe de usar a sessão.
