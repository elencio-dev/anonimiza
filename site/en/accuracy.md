# Accuracy

| Measure | Default | With context |
|---|---|---|
| Precision: findings that were correct | 95.5% (21 of 22) | 95.8% (46 of 48) |
| Recall: data that was found | 77.8% (21 of 27) | 80.7% (46 of 57) |
| F1: balance between the two | 85.7% | 87.6% |

The second column uses more texts, so the two are not comparable. The corpus is small, synthetic, written by the author of the detection, and purposely includes cases the library does not recognize. The numbers are meant to track progress, not to predict accuracy on your texts. Reproduce them with `go test -run Evaluation -v .`
