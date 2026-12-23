# Taxa de acerto

Medida com textos escritos antes das melhorias desta versão e não usados para ajustá-las:

| Medida | Padrão | Com contexto |
|---|---|---|
| Precisão: achados que estavam corretos | 88,9% (16 de 18) | 95,5% (64 de 67) |
| Recall: dados trocados por inteiro | 23,1% (15 de 65) | 98,5% (64 de 65) |
| F1: equilíbrio entre as duas | 36,6% | 97,0% |

A maior parte dos dados desses textos, como nomes, endereços e documentos, só é procurada com contexto. Por isso o recall padrão é baixo: **se seus textos têm nomes, ligue a detecção por contexto.** Nos mesmos textos, a v0.6.0 com contexto tinha precisão de 87,5%, recall de 52,3% e F1 de 65,5%.

**Não espere esses números nos seus textos.** O corpus é pequeno e sintético, e quem o escreveu também escreveu a detecção. Ele serve para perceber quando uma mudança piora a detecção, o que os testes recusam. Reproduza com `go test -run Corpus -v .`; os textos estão em [testdata/corpus](https://github.com/elencio-dev/anonimiza/tree/main/testdata/corpus).

### Conversas informais são mais difíceis

Em 82 conversas inventadas do dia a dia, com 110 dados, a detecção por contexto troca por inteiro 83,6% dos dados (92 de 110) e 83 dos 100 nomes, com precisão de 95,8%. Antes das melhorias para esse tipo de texto, trocava 71,8%. Essas conversas não foram usadas para melhorá-la, mas vêm de um modelo de IA que tinha lido as regras antigas. Com essa quantidade, a cobertura real pode estar entre 76% e 89%.

As melhorias vieram de outras 73 conversas, escritas para fazer a detecção falhar. Nelas, a cobertura foi de 50,8% para 79,4% (50 de 63).

O que ainda falha: nomes desconhecidos sem nenhuma pista, sobrenomes sozinhos e a maioria dos prenomes em minúsculas. Veja o [estudo](https://github.com/elencio-dev/anonimiza/blob/main/docs/research/informal-names-failures.md), em inglês.

## Meça nos seus textos

O comando `evaluate` compara a detecção com o que você marcou à mão. Ele roda offline, e o relatório só tem números, sem textos nem nomes de arquivos. É preciso ter o Go e uma cópia do [repositório](https://github.com/elencio-dev/anonimiza).

1. Coloque os textos em uma pasta **fora do repositório**, um por arquivo, em UTF-8. Escolha ao acaso, e não só os que você lembra como difíceis.
2. Crie cópias com o que a detecção encontrou já marcado:

    ```sh
    go run ./cmd/evaluate -prepare ~/avaliacao/marcados ~/avaliacao/textos
    ```

3. Leia cada cópia do início ao fim e corrija. Marque o que faltou, como `{{NOME:marina}}`, e desmarque o que estiver errado. Use `OUTRO` para dados de qualquer outro tipo.
4. Meça:

    ```sh
    go run ./cmd/evaluate ~/avaliacao/marcados
    ```

No relatório, *protected* são os dados trocados por inteiro; *partial*, os que ficaram com um pedaço visível; e *missed*, os que passaram. Os tipos que só a detecção por contexto procura sempre contam como *missed* no modo padrão (*Default*). As marcas sugeridas facilitam deixar passar o que a detecção não viu, então leia os textos como se elas não existissem.

Para ver quais ela errou, use `-show` antes da pasta. **Essa saída tem dados pessoais.** Apague as cópias quando terminar.

## Velocidade

Em uma máquina de desenvolvimento, com um texto que tem dados em todas as frases:

| Texto | Padrão | Com contexto |
|---|---|---|
| 1 KB, uma mensagem | 0,3 ms | 3,2 ms |
| 64 KB, um documento longo | 16 ms | 155 ms |

Reverter um pedaço de uma resposta em streaming leva cerca de 2 µs. Compare na sua máquina com `go test -run '^$' -bench . -benchmem .`

## De onde vêm os nomes

As listas de nomes foram escritas à mão. Parte dos prenomes foi vista no ranking do [Nomes no Brasil](https://censo2022.ibge.gov.br/nomes/), do IBGE. Usamos só os nomes, não as contagens. O [Decreto 8.777, de 2016](https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2016/decreto/d8777.htm), diz no artigo 4º que os dados disponibilizados pelo Poder Executivo federal são de livre utilização. Não achamos termos próprios desse serviço.
