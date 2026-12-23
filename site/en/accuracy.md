# Accuracy

| Measure | Default | With context |
|---|---|---|
| Precision: findings that were correct | 95.5% (21 of 22) | 95.8% (46 of 48) |
| Recall: data that was found | 77.8% (21 of 27) | 80.7% (46 of 57) |
| F1: balance between the two | 85.7% | 87.6% |

The second column uses more texts, so the two are not comparable. The corpus is small, synthetic, written by the author of the detection, and purposely includes cases the library does not recognize. The numbers are meant to track progress, not to predict accuracy on your texts. Reproduce them with `go test -run Evaluation -v .`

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
