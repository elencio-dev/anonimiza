# Other languages and agents

`anonimiza-proxy` offers the [layer for AI APIs](ai-layer.md) to programs in any language. It runs on your machine: the program sends requests to it, and it sends them to the service without the personal data.

```sh
go install github.com/elencio-dev/anonimiza/cmd/anonimiza-proxy@main
anonimiza-proxy -context -to https://api.openai.com
```

In the program, change only the base URL. The key stays in the program and goes through the proxy in the headers:

```python
client = OpenAI(base_url="http://127.0.0.1:8787/v1")
client = Anthropic(base_url="http://127.0.0.1:8787")  # with -to https://api.anthropic.com
```

This also serves agent frameworks and tools that let you choose the base URL. Each proxy sends to one service: run another, with a different `-listen`, for a second one.

| Option | Effect |
|---|---|
| `-to` | Address of the service, without the path that the program already adds |
| `-listen` | Where to receive requests. The default is `127.0.0.1:8787` |
| `-context` | Also detects names, addresses and other data, with more mistakes |
| `-strict` | Refuses requests with personal data in the URL or embedded files |
| `-max-bytes` | Refuses larger bodies. The default is 32 MiB |
| `-quiet` | Does not write a line for each request |

The line of each request has the method, the result and how many values of each kind were replaced. It never has the values or the path.

## What was tested

The official Python libraries of OpenAI and Anthropic, with complete and streaming answers, against a model in a local Ollama. A recorder between the proxy and the model did not receive any of the original values. The commercial services themselves have not been tested yet.

## Limits

- It has no login. Keep it on `127.0.0.1`: whoever reaches the address can use it, and the connection to it is not encrypted.
- It refuses requests from web pages and WebSocket connections, such as those of realtime APIs.
- Each request uses its own session. AI clients send the whole conversation every time, so the markers stay the same. APIs that keep the history on their side may mix markers of different requests.
