# Taxa de acerto

| Medida | Padrão | Com contexto |
|---|---|---|
| Precisão: achados que estavam corretos | 95,5% (21 de 22) | 95,8% (46 de 48) |
| Recall: dados que foram encontrados | 77,8% (21 de 27) | 80,7% (46 de 57) |
| F1: equilíbrio entre as duas | 85,7% | 87,6% |

A segunda coluna usa mais textos, então as duas não são comparáveis entre si. O corpus é pequeno, sintético, escrito por quem fez a detecção e inclui de propósito casos que a biblioteca não reconhece. Os números servem para acompanhar a evolução, não para prever o acerto nos seus textos. Reproduza com `go test -run Evaluation -v .`
