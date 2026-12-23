# anonimiza

Troca dados pessoais brasileiros por marcadores antes que o texto vá para uma IA, um log ou outro sistema. Funciona offline, sem dependências, e permite reverter.

```go
seguro, sessao := anonimiza.Anonimizar("Ana, CPF 529.982.247-25, ana@x.com.br")
// Ana, CPF [CPF_1], [EMAIL_1]

resposta := chamarIA(seguro)
fmt.Println(sessao.Reverter(resposta))
```

## Instalação

Antes de publicar, troque `github.com/seu-usuario/anonimiza` pelo endereço do seu repositório em `go.mod` e em `cmd/anonimiza/main.go`. Depois:

```sh
go get github.com/seu-usuario/anonimiza
```

Para testar agora, dentro da pasta:

```sh
go test ./...
echo "CPF 529.982.247-25" | go run ./cmd/anonimiza
```

## O que detecta

| Tipo | Regra |
|---|---|
| CPF | Máscara completa, ou 11 dígitos com verificador válido |
| CNPJ | Numérico e alfanumérico, com a mesma regra |
| E-mail | Formato usual |
| Telefone | Fixo e celular com DDD válido; celular sem DDD só com hífen |
| Pix | Chave aleatória (UUID v4). As outras chaves entram nos tipos acima |

## Conversas

Use uma sessão para manter os mesmos marcadores entre mensagens:

```go
s := anonimiza.NovaSessao()
s.Anonimizar("a@b.com")           // [EMAIL_1]
s.Anonimizar("c@d.com e a@b.com") // [EMAIL_2] e [EMAIL_1]
```

Crie uma sessão por conversa ou usuário. Compartilhá-la entre usuários permitiria reverter dados de outra pessoa.

Se seus logs usam UUID v4 como identificador, desligue o Pix: `anonimiza.NovaSessao(anonimiza.Ignorar(anonimiza.Pix))`.

## Taxa de acerto

| Medida | Resultado |
|---|---|
| Precisão | 95,5% (21 de 22 achados estavam corretos) |
| Cobertura | 77,8% (21 de 27 dados foram encontrados) |

O corpus é pequeno, sintético e inclui de propósito casos que a biblioteca não reconhece. Os números servem para acompanhar a evolução, não para prever o acerto nos seus textos. Reproduza com `go test -run Avaliacao -v .`

## Limitações

- **Não detecta nomes, endereços, RG, datas de nascimento, cartões ou dados bancários.**
- Não detecta dados por extenso ("arroba", "cinco dois nove") nem dígitos separados um a um.
- Não detecta telefone fixo sem DDD, fixo de dez dígitos sem formatação nem celular sem DDD e sem hífen.
- O mesmo CPF com e sem máscara recebe marcadores diferentes, para que a reversão devolva o texto exato.
- A sessão guarda os valores originais em memória. Quem tem a sessão consegue reverter os dados.
- Como há reversão, o resultado é tecnicamente uma pseudonimização. Usar a biblioteca não garante, sozinha, conformidade com a LGPD.

## Alternativas

Verificado em dezembro de 2026, pela documentação e, nas duas em Go, por leitura de parte do código:

- [alcatraz](https://github.com/hoophq/alcatraz) (Go): cobre mais documentos brasileiros. O reconhecedor de CNPJ só aceita dígitos.
- [wuming](https://github.com/taoq-ai/wuming) (Go): cobre vários países e já numera marcadores. O detector de CNPJ só aceita dígitos.
- [tarja](https://pypi.org/project/tarja/) (Python): cobre CNPJ alfanumérico e tem reversão. Não detecta e-mail.
