# Arquivos e imagens ficam de fora

A biblioteca examina texto. Ela não abre arquivos PDF, Word ou planilhas, nem lê texto em imagens ou áudio.

Abrir documentos exigiria dependências grandes e um leitor para cada formato, exposto a arquivos de origem desconhecida. Ler imagens exige um modelo, cujos erros se somariam aos da detecção. Nos dois casos, recolocar o texto protegido no arquivo original é outro problema, com formas próprias de vazar: metadados, camadas ocultas e revisões anteriores.

Quem precisar deve extrair o texto com a ferramenta que preferir, anonimizá-lo e enviar o texto no lugar do arquivo. Por padrão, arquivos embutidos são enviados sem alteração, como decidido no ADR 0003. `Strict` recusa os pedidos que os têm, para quem prefere um erro a um arquivo que ninguém examinou.
