# Conversas

Use uma sessão para manter os mesmos marcadores entre mensagens:

```go
s := anonimiza.NewSession()
defer s.Discard()
s.Anonymize("a@b.com")           // [EMAIL_1]
s.Anonymize("c@d.com e a@b.com") // [EMAIL_2] e [EMAIL_1]
```

Crie uma sessão por conversa ou usuário. Compartilhá-la entre usuários permitiria reverter dados de outra pessoa. `Discard` faz a sessão esquecer os valores originais e sobrescreve a memória que eles usavam.

## Muitos usuários

Em uma aplicação web, `Store` guarda uma sessão por usuário ou conversa e descarta as que ficam algum tempo sem uso:

```go
store := anonimiza.NewStore(30 * time.Minute, anonimiza.WithContextDetection())
s := store.Session(userID) // sempre a mesma para este usuário
store.Forget(userID)       // quando o usuário sai
```

O identificador precisa vir do login. Se o usuário pudesse escolhê-lo, escolheria os dados de quem reverter. Com a [camada para IA](ai-layer.md#aplicacoes-web), um middleware faz isso em cada pedido.

Se seus logs usam UUID v4 como identificador, desligue o Pix: `anonimiza.NewSession(anonimiza.Ignore(anonimiza.Pix))`.

## O que a sessão garante

- O mesmo valor recebe o mesmo marcador, e valores diferentes nunca dividem um. Isso também vale quando várias goroutines usam a sessão.
- Um marcador que alguém escreveu em um texto, como `[CPF_1]`, não é emitido depois para outro dado.
- Após `Discard`, os marcadores antigos não são revertidos nem reutilizados, e a sessão continua utilizável. Com uma [chave](pseudonyms.md), o marcador vem do dado: se o mesmo dado aparecer de novo, os marcadores antigos dele voltam a ser reversíveis.

Se alguém escrever um marcador que a sessão **já** emitiu, `Restore` o substitui. É isso que permite reenviar o histórico a cada mensagem, e é mais um motivo para não compartilhar a sessão entre usuários.

Quando vários textos forem lidos juntos, chame `Reserve` com todos antes de anonimizar o primeiro. A [camada para IA](ai-layer.md) faz isso em cada pedido.

Uma sessão nunca esquece valores sozinha. Em um programa que fica muito tempo no ar, use `Store` ou chame `Discard` no fim de cada conversa.

## Texto que chega em pedaços

Uma resposta exibida enquanto é escrita pode dividir um marcador, como em `[CPF` e `_1]`. `Stream` segura só o que pode ser parte de um:

```go
st := s.Stream()
for piece := range pieces {
	fmt.Print(st.Write(piece))
}
fmt.Print(st.Flush())
```

Use `StreamJSON` para pedaços de um documento JSON, como os argumentos de uma ferramenta: ele escapa os valores.
