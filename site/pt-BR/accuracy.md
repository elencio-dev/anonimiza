# Taxa de acerto

| Medida | Padrão | Com contexto |
|---|---|---|
| Precisão: achados que estavam corretos | 95,5% (21 de 22) | 95,8% (46 de 48) |
| Recall: dados que foram encontrados | 77,8% (21 de 27) | 80,7% (46 de 57) |
| F1: equilíbrio entre as duas | 85,7% | 87,6% |

A segunda coluna usa mais textos, então as duas não são comparáveis entre si. O corpus é pequeno, sintético, escrito por quem fez a detecção e inclui de propósito casos que a biblioteca não reconhece. Os números servem para acompanhar a evolução, não para prever o acerto nos seus textos. Reproduza com `go test -run Evaluation -v .`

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
