# Ameaças e proteções

O que cada parte protege e o que continua com quem integra a biblioteca.

| Ameaça | O que a biblioteca faz | O que fica com você |
|---|---|---|
| Dados pessoais chegam à IA | Troca o que detecta e recusa corpos que não consegue ler | Medir a [detecção](accuracy.md) nos seus textos e decidir o que fazer com o restante |
| Um usuário recebe os dados de outro | Cada pedido tem a própria sessão; `Store` separa as sessões por usuário | Identificar o usuário pelo login, nunca por algo que ele possa escolher |
| Dados vazam em logs | Erros, `Event` e o log do proxy não têm valores; sessões e chaves são impressas ocultas | Não registrar os textos antes de anonimizar nem depois de reverter |
| Dados continuam na memória | `Discard` sobrescreve os valores guardados; `Store` descarta sessões paradas | Os textos entregues à biblioteca e devolvidos por ela são da aplicação |
| Alguém reverte um pseudônimo | Usa HMAC-SHA256 com chave de pelo menos 32 bytes | Guardar a chave em um cofre de segredos. Com ela, dá para achar um CPF testando todos |
| Duas bases são cruzadas pelos pseudônimos | `Key.Derive` dá a cada cliente ou finalidade a própria chave | Escolher os escopos |
| A resposta envia dados a outro endereço | Nada: um marcador dentro de um link também é revertido | Não carregar links nem imagens de respostas revertidas sem conferir |
| Alguém escreve um marcador para obter dados | Só reverte marcadores daquela sessão | Não compartilhar sessões entre usuários |
| Corpos muito grandes esgotam a memória | `MaxBytes` limita pedidos, respostas e eventos | Definir o limite: por padrão, só os eventos de streaming têm um |
| Dados no endereço, em cabeçalhos ou arquivos | `Strict` recusa dados no endereço e arquivos embutidos | Os cabeçalhos nunca são examinados |

Relate uma vulnerabilidade em particular, como explica o [guia de segurança](https://github.com/elencio-dev/anonimiza/blob/main/docs/pt-BR/SEGURANCA.md).

## Como isso é testado

- Cada ameaça com proteção tem testes automatizados, inclusive com um servidor que grava tudo o que recebe.
- Textos aleatórios procuram valores que vazem ou não voltem, na detecção, nas sessões, no JSON e no streaming.
- O projeto não tem dependências, e as automações só usam ações fixadas pelo commit.

Não houve auditoria independente.
