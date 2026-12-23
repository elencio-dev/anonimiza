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
- **Pedidos que não podem ser examinados não saem:** uploads, corpos comprimidos, JSON inválido e textos que não estão em UTF-8 devolvem `ErrNotInspectable`.
- **Contexto no JSON:** o nome de cada campo ajuda a detecção, como em `"nome": "Zuleica"`, e JSON dentro de textos também é examinado.
- **Marcadores alterados:** variações como `[cpf 1]`, `[CPF\_1]` e `CPF_1`, sem colchetes, também são revertidas. Fora da camada, use `RestoreResponse`.
- **Ferramentas:** ajuda pedir que a IA copie os marcadores exatamente, com os colchetes. Antes de executar uma ferramenta, confira se os argumentos são válidos: a IA ainda pode alterar um marcador a ponto de não ser reconhecido.

## O que ela não faz

- Não examina o endereço nem os cabeçalhos do pedido.
- Não examina imagens, arquivos e assinaturas embutidos no JSON em Base64: eles são enviados sem alteração.
- Não reverte respostas em streaming: elas chegam com os marcadores. Junte o texto e chame `RestoreResponse`.
- Não funciona se o corpo for assinado antes dela, como na AWS. Assine no `Transport.Base`.
- Não preserva o tipo de um número do JSON que pareça um dado pessoal: ele vira texto. Chaves também são trocadas.

!!! warning "Links nas respostas"

    A resposta de uma IA não é confiável. Se ela puser um marcador dentro de um link ou imagem, a reversão colocará o dado nesse endereço. Não carregue links e imagens de respostas revertidas sem verificar o destino.
