# Outras linguagens e agentes

O `anonimiza-proxy` oferece a [camada para APIs de IA](ai-layer.md) a programas em qualquer linguagem. Ele roda na sua máquina: o programa envia os pedidos a ele, e ele os envia ao serviço com os dados pessoais que detecta trocados por marcadores.

O [download](https://github.com/elencio-dev/anonimiza/releases) do comando de terminal já o inclui. Com o Go:

```sh
go install github.com/elencio-dev/anonimiza/cmd/anonimiza-proxy@latest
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
| `-pseudonyms` | Usa marcadores iguais entre pedidos, calculados com a [chave](pseudonyms.md) da variável de ambiente `ANONIMIZA_KEY` |
| `-strict` | Recusa pedidos com dados pessoais no endereço ou arquivos embutidos |
| `-max-bytes` | Recusa corpos maiores. O padrão é 32 MiB |
| `-quiet` | Não escreve uma linha por pedido. Os avisos continuam |
| `-version` | Mostra a versão |

A linha de cada pedido tem o método, o resultado e quantos dados de cada tipo foram trocados. Ela nunca tem os valores nem o caminho.

## O que foi testado

As bibliotecas oficiais em Python da OpenAI e da Anthropic, com respostas completas e em streaming, contra um modelo em um Ollama local. Um gravador entre o proxy e o modelo não recebeu nenhum dos valores originais. Os serviços comerciais em si ainda não foram testados.

## Limites

- Ao parar, ele espera até 30 segundos pelas respostas que ainda estão chegando. Um segundo Ctrl+C o encerra na hora.
- Ele não tem login. Mantenha-o em `127.0.0.1`: quem alcança o endereço consegue usá-lo, e a conexão até ele não é criptografada.
- Ele recusa pedidos de páginas web e conexões WebSocket, como as de APIs em tempo real.
- Cada pedido usa uma sessão própria. Os clientes de IA enviam a conversa inteira a cada vez, então os marcadores se mantêm.

## Conversas guardadas pelo serviço

Algumas APIs guardam a conversa, como a OpenAI com `previous_response_id` e `conversation`. Nelas, o `[CPF_1]` de um pedido anterior pode ser de outra pessoa, e a resposta poderia mostrar o dado de uma no lugar do da outra. **O proxy recusa pedidos com um desses dois campos**, com o código 422, e nada é enviado. Ele não reconhece outras formas de continuar uma conversa, como um endereço com o identificador dela.

Para essas APIs, envie a conversa inteira em cada pedido ou use `-pseudonyms`. O marcador de um pedido anterior então fica na resposta como está, em vez de virar o dado de outra pessoa. Em troca, o serviço consegue saber que dois pedidos falam da mesma pessoa. Use uma chave diferente da dos seus logs, para que eles não possam ser cruzados. O original volta com a primeira grafia vista no pedido: `52998224725` pode voltar como `529.982.247-25`.
