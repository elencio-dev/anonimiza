# Accuracy

Measured with texts written before the improvements of this version and not used to tune them:

| Measure | Default | With context |
|---|---|---|
| Precision: findings that were correct | 88.9% (16 of 18) | 95.5% (64 of 67) |
| Recall: data that was fully replaced | 23.1% (15 of 65) | 98.5% (64 of 65) |
| F1: balance between the two | 36.6% | 97.0% |

Most of the data in these texts, such as names, addresses and documents, is only looked for with context. That is why the default recall is low: **if your texts have names, turn on context detection.** In the same texts, v0.6.0 with context had a precision of 87.5%, a recall of 52.3% and an F1 of 65.5%.

**Do not expect these numbers on your texts.** The corpus is small and synthetic, and whoever wrote it also wrote the detection. It is meant to notice when a change makes detection worse, which the tests refuse. Reproduce it with `go test -run Corpus -v .`; the texts are in [testdata/corpus](https://github.com/elencio-dev/anonimiza/tree/main/testdata/corpus).

### Informal conversations are harder

In 82 made-up everyday conversations, with 110 pieces of data, context detection fully replaces 83.6% of the data (92 of 110) and 83 of the 100 names, with a precision of 95.8%. Before the improvements for this kind of text, it replaced 71.8%. These conversations were not used to improve it, but they come from an AI model that had read the earlier rules. With this many, recall could be anywhere from 76% to 89%.

The improvements came from another 73 chats, written to make detection fail. In those, it went from 50.8% to 79.4% (50 of 63).

What still fails: unknown names without a clue, surnames alone, and most first names in lower case. See the [study](https://github.com/elencio-dev/anonimiza/blob/main/docs/research/informal-names-failures.md).

## Measure it on your texts

The `evaluate` command compares detection with what you marked by hand. It runs offline, and its report only has numbers, without texts or file names. It requires Go and a copy of the [repository](https://github.com/elencio-dev/anonimiza).

1. Put the texts in a directory **outside the repository**, one per file, in UTF-8. Choose them at random, not only the ones you remember as difficult.
2. Create copies with what detection found already marked:

    ```sh
    go run ./cmd/evaluate -prepare ~/evaluation/marked ~/evaluation/texts
    ```

3. Read each copy from start to end and correct it. Mark what is missing, such as `{{NOME:marina}}`, and unmark what is wrong. Use `OUTRO` for data of any other kind.
4. Measure:

    ```sh
    go run ./cmd/evaluate ~/evaluation/marked
    ```

*Protected* means that the whole value was replaced; *partial*, that a piece was left visible. Kinds that only context detection looks for always count as missed in the default mode. The suggested marks make it easy to overlook what detection missed, so read the texts as if they had none.

To see which ones it got wrong, add `-show` before the directory. **That output has personal data.** Delete the copies when you finish.

## Speed

On a development machine, with a text that has data in every sentence:

| Text | Default | With context |
|---|---|---|
| 1 KB, a message | 0.3 ms | 3.2 ms |
| 64 KB, a long document | 16 ms | 155 ms |

Restoring a piece of a streaming answer takes about 2 µs. Compare on your machine with `go test -run '^$' -bench . -benchmem .`

## Where the names come from

The lists of names were written by hand. Some of the first names were seen in the ranking of [Nomes no Brasil](https://censo2022.ibge.gov.br/nomes/), by IBGE, the Brazilian statistics office. We only use the names, not their counts. [Decree 8,777 of 2016](https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2016/decreto/d8777.htm) says, in article 4, that data made available by the federal Executive is free to use. We did not find specific terms for this service.
