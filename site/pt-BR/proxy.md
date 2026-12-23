# Outras linguagens e agentes

O `anonimiza-proxy` oferece a [camada para APIs de IA](ai-layer.md) a programas em qualquer linguagem. Ele roda na sua máquina: o programa envia os pedidos a ele, e ele os envia ao serviço sem os dados pessoais.

```sh
go install github.com/elencio-dev/anonimiza/cmd/anonimiza-proxy@main
anonimiza-proxy -context -to https://api.openai.com
```

No programa, mude só o endereço base. A chave continua no programa e passa pelo proxy nos cabeçalhos:

```python
client = OpenAI(base_url="http://127.0.0.1:8787/v1")
client = Anthropic(base_url="http://127.0.0.1:8787")  # com -to https://api.anthropic.com
```

Isso também atende frameworks de agentes e ferramentas que deixam escolher o endereço base. Cada proxy envia a um serviço: para um segundo, execute outro com um `-listen` diferente.

| Opção | Efeito |
|---|---|
| `-to` | Endereço do serviço, sem o caminho que o programa já acrescenta |
| `-listen` | Onde receber os pedidos. O padrão é `127.0.0.1:8787` |
| `-context` | Detecta também nomes, endereços e outros dados, com mais erros |
| `-strict` | Recusa pedidos com dados pessoais no endereço ou arquivos embutidos |
| `-max-bytes` | Recusa corpos maiores. O padrão é 32 MiB |
| `-quiet` | Não escreve uma linha por pedido |

A linha de cada pedido tem o método, o resultado e quantos dados de cada tipo foram trocados. Ela nunca tem os valores nem o caminho.

## O que foi testado

As bibliotecas oficiais em Python da OpenAI e da Anthropic, com respostas completas e em streaming, contra um modelo em um Ollama local. Um gravador entre o proxy e o modelo não recebeu nenhum dos valores originais. Os serviços comerciais em si ainda não foram testados.

## Limites

- Ele não tem login. Mantenha-o em `127.0.0.1`: quem alcança o endereço consegue usá-lo, e a conexão até ele não é criptografada.
- Ele recusa pedidos de páginas web e conexões WebSocket, como as de APIs em tempo real.
- Cada pedido usa uma sessão própria. Os clientes de IA enviam a conversa inteira a cada vez, então os marcadores se mantêm. APIs que guardam o histórico do lado delas podem misturar marcadores de pedidos diferentes.
