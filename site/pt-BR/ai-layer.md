# Camada para APIs de IA

O pacote `protect` anonimiza os pedidos e reverte as respostas de qualquer cliente HTTP, inclusive o de SDKs que aceitam um `*http.Client`:

```go
client := &http.Client{Transport: &protect.Transport{
	NewSession: func() *anonimiza.Session {
		return anonimiza.NewSession(anonimiza.WithContextDetection())
	},
}}
```

- **Isolamento:** cada pedido usa uma sessão própria. Para manter os marcadores em uma conversa, use `protect.WithSession(ctx, session)`.
- **Autorização:** o campo `Authorize` decide quais respostas podem ser revertidas.
- **Pedidos que não podem ser examinados não saem:** uploads, corpos comprimidos, JSON inválido, textos que não estão em UTF-8 e conexões WebSocket devolvem `ErrNotInspectable`.
- **Contexto no JSON:** o nome de cada campo ajuda a detecção, como em `"nome": "Zuleica"`, e JSON dentro de textos também é examinado.
- **Marcadores alterados:** variações como `[cpf 1]`, `[CPF\_1]` e `CPF_1`, sem colchetes, também são revertidas. Fora da camada, use `RestoreResponse`.
- **Ferramentas:** ajuda pedir que a IA copie os marcadores exatamente, com os colchetes. Antes de executar uma ferramenta, confira se os argumentos são válidos: a IA ainda pode alterar um marcador a ponto de não ser reconhecido.
- **Erros:** respostas com código de erro continuam com os marcadores, porque as aplicações costumam gravá-las em logs.

## Streaming

Para reverter uma resposta enquanto ela chega, acrescente os adaptadores dos [provedores conhecidos](https://pkg.go.dev/github.com/elencio-dev/anonimiza/protect/providers):

```go
&protect.Transport{Adapters: providers.All()}
```

Eles cobrem OpenAI (Chat Completions e Responses), Anthropic, Gemini, Ollama e servidores compatíveis com a OpenAI, como vLLM e LM Studio. Para outro provedor, escreva um [`protect.Adapter`](https://pkg.go.dev/github.com/elencio-dev/anonimiza/protect#Adapter). Sem adaptadores, as respostas em streaming chegam com os marcadores.

Os formatos foram testados com os eventos documentados de cada serviço e com um modelo em um Ollama local. Os serviços comerciais em si ainda não foram testados.

## Limites e registros

| Campo | Efeito |
|---|---|
| `Strict` | Recusa pedidos com dados pessoais no endereço ou arquivos embutidos no JSON |
| `MaxBytes` | Recusa corpos maiores, que sem isso ficam na memória sem limite |
| `Audit` | Recebe, de cada pedido, o servidor, o código, a duração e quantos dados de cada tipo a sessão conhece, nunca os valores |

## Aplicações web

O middleware dá a cada pedido a sessão do seu usuário. As chamadas à IA feitas com o contexto desse pedido a usam:

```go
store := anonimiza.NewStore(30 * time.Minute)
handler := protect.Middleware(store, func(r *http.Request) string { return userID(r) })(mux)
```

Há um exemplo completo em [examples/webapp](https://github.com/elencio-dev/anonimiza/tree/main/examples/webapp).

## Um cliente para vários provedores

Se você não usa a biblioteca de um provedor, um cliente mínimo pergunta a todos do mesmo jeito:

```go
client := providers.Client{Provider: providers.Ollama("")} // ou OpenAI, Anthropic, Gemini
answer, err := client.Send(ctx, providers.Request{
	Model:    "gemma3",
	Messages: []providers.Message{{Role: providers.User, Text: "Resuma: Ana, CPF 529.982.247-25"}},
})
```

Ele não cobre ferramentas, imagens nem streaming. Veja [examples/conversation](https://github.com/elencio-dev/anonimiza/tree/main/examples/conversation).

## O que ela não faz

- Não acompanha uma conversa guardada pelo serviço, como com `previous_response_id` na OpenAI: cada pedido tem a sua sessão, e o `[CPF_1]` de um anterior pode voltar como o CPF de outra pessoa. Use a mesma sessão com `protect.WithSession` ou uma [chave](pseudonyms.md).
- Não examina os cabeçalhos. Só examina o endereço com `Strict`.
- Não examina imagens, arquivos e assinaturas embutidos no JSON em Base64: eles são enviados sem alteração, a menos que `Strict` os recuse. As assinaturas são sempre enviadas.
- Não funciona se o corpo for assinado antes dela, como na AWS. Assine no `Transport.Base`.
- Não preserva o tipo de um número do JSON que pareça um dado pessoal: ele vira texto. Chaves também são trocadas.

!!! warning "Links nas respostas"

    A resposta de uma IA não é confiável. Se ela puser um marcador dentro de um link ou imagem, a reversão colocará o dado nesse endereço. Não carregue links e imagens de respostas revertidas sem verificar o destino.
