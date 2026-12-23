# anonimiza

[English](README.md) · **Português** · [Teste no navegador](https://elencio-dev.github.io/anonimiza/pt-BR/)

Troca dados pessoais brasileiros por marcadores antes que o texto vá para uma IA, um log ou outro sistema. Funciona offline, sem dependências, e permite reverter.

```go
safe, session := anonimiza.Anonymize("Ana, CPF 529.982.247-25, ana@x.com.br")
// Ana, CPF [CPF_1], [EMAIL_1]

response := callAI(safe)
fmt.Println(session.Restore(response))
```

## Instalação

```sh
go get github.com/elencio-dev/anonimiza
go install github.com/elencio-dev/anonimiza/cmd/anonimiza@latest # comando de terminal
```

Sem o Go, baixe o comando de terminal na [página de releases](https://github.com/elencio-dev/anonimiza/releases): as versões após a v0.5.2 o incluem para Linux, macOS e Windows.

## O que detecta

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

## Conversas

Use uma sessão para manter os mesmos marcadores entre mensagens:

```go
s := anonimiza.NewSession()
defer s.Discard()
s.Anonymize("a@b.com")           // [EMAIL_1]
s.Anonymize("c@d.com e a@b.com") // [EMAIL_2] e [EMAIL_1]
```

Crie uma sessão por conversa ou usuário. Compartilhá-la entre usuários permitiria reverter dados de outra pessoa. `Discard` faz a sessão esquecer os valores originais.

Se seus logs usam UUID v4 como identificador, desligue o Pix: `anonimiza.NewSession(anonimiza.Ignore(anonimiza.Pix))`.

## Pseudônimos iguais entre sessões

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

## Camada para APIs de IA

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

O que a camada **não** faz:

- Não examina o endereço nem os cabeçalhos do pedido.
- Não examina imagens, arquivos e assinaturas embutidos no JSON em Base64: eles são enviados sem alteração.
- Não reverte respostas em streaming: elas chegam com os marcadores. Junte o texto e chame `RestoreResponse`.
- Não funciona se o corpo for assinado antes dela, como na AWS. Assine no `Transport.Base`.
- Não preserva o tipo de um número do JSON que pareça um dado pessoal: ele vira texto. Chaves também são trocadas.

A resposta de uma IA não é confiável. Se ela puser um marcador dentro de um link ou imagem, a reversão colocará o dado nesse endereço. Não carregue links e imagens de respostas revertidas sem verificar o destino.

## Terminal

```sh
anonimiza arquivo.txt
anonimiza -context < entrada.txt > saida.txt
ANONIMIZA_KEY="$(cat chave.txt)" anonimiza -pseudonyms app.log
```

O texto vai para a saída padrão e as quantidades, para a saída de erros. O código de saída é 0 em caso de sucesso, 1 em caso de falha e 2 em caso de uso incorreto. O comando não reverte: a sessão termina com ele.

## Taxa de acerto

| Medida | Padrão | Com contexto |
|---|---|---|
| Precisão: achados que estavam corretos | 95,5% (21 de 22) | 95,8% (46 de 48) |
| Recall: dados que foram encontrados | 77,8% (21 de 27) | 80,7% (46 de 57) |
| F1: equilíbrio entre as duas | 85,7% | 87,6% |

A segunda coluna usa mais textos, então as duas não são comparáveis entre si. O corpus é pequeno, sintético, escrito por quem fez a detecção e inclui de propósito casos que a biblioteca não reconhece. Os números servem para acompanhar a evolução, não para prever o acerto nos seus textos. Reproduza com `go test -run Evaluation -v .`

## Limitações

- **Por padrão, não detecta nomes, endereços, RG, datas de nascimento nem cartões.** Com `WithContextDetection`, detecta parte deles.
- Mesmo com contexto, não detecta nomes em minúsculas, prenomes isolados, nomes incomuns sem uma palavra que os anuncie nem cidades soltas.
- Não detecta nomes com acentos em forma de escape (`Jo\u00e3o`) em texto comum. Em JSON, a camada os decodifica.
- Não detecta dados bancários, de saúde ou outros dados sensíveis.
- Não detecta dados por extenso ("arroba", "cinco dois nove") nem dígitos separados um a um.
- Não detecta telefone fixo sem DDD, fixo de dez dígitos sem formatação nem celular sem DDD e sem hífen.
- Sem chave, o mesmo CPF com e sem máscara recebe marcadores diferentes, para que a reversão devolva o texto exato.
- A sessão guarda os valores originais em memória. Quem tem a sessão consegue reverter os dados. `Discard` libera essa memória, mas não a sobrescreve.

## Responsabilidades e LGPD

O resultado é uma pseudonimização, não uma anonimização: há reversão, e o restante do texto ainda pode identificar alguém. Usar a biblioteca não garante, sozinha, conformidade com a LGPD. Cabe a quem a integra:

- avaliar o acerto da detecção com textos reais do próprio caso;
- isolar sessões, proteger a chave e definir quem pode reverter;
- decidir se o que não é detectado pode ser enviado ao serviço externo.

## Alternativas

Verificado em dezembro de 2026, pela documentação e, nas duas em Go, por leitura de parte do código:

- [alcatraz](https://github.com/hoophq/alcatraz) (Go): cobre mais documentos brasileiros. O reconhecedor de CNPJ só aceita dígitos.
- [wuming](https://github.com/taoq-ai/wuming) (Go): cobre vários países e já numera marcadores. O detector de CNPJ só aceita dígitos.
- [tarja](https://pypi.org/project/tarja/) (Python): cobre CNPJ alfanumérico e tem reversão. Não detecta e-mail.

## Licença

[MIT](LICENSE)
