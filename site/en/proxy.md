# Other languages and agents

`anonimiza-proxy` offers the [layer for AI APIs](ai-layer.md) to programs in any language. It runs on your machine: the program sends requests to it, and it sends them to the service with the personal data it detects replaced by markers.

The [download](https://github.com/elencio-dev/anonimiza/releases) of the command line tool already has it. With Go:

```sh
go install github.com/elencio-dev/anonimiza/cmd/anonimiza-proxy@latest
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
| `-pseudonyms` | Uses markers that are the same across requests, computed with the [key](pseudonyms.md) in the `ANONIMIZA_KEY` environment variable |
| `-strict` | Refuses requests with personal data in the URL or embedded files |
| `-max-bytes` | Refuses larger bodies. The default is 32 MiB |
| `-quiet` | Does not write a line for each request. Warnings are still written |
| `-version` | Shows the version |

The line of each request has the method, the result and how many values of each kind were replaced. It never has the values or the path.

## What was tested

The official Python libraries of OpenAI and Anthropic, with complete and streaming answers, against a model in a local Ollama. A recorder between the proxy and the model did not receive any of the original values. The commercial services themselves have not been tested yet.

## Limits

- When it stops, it waits up to 30 seconds for the answers still arriving. A second Ctrl+C ends it at once.
- It has no login. Keep it on `127.0.0.1`: whoever reaches the address can use it, and the connection to it is not encrypted.
- It refuses requests from web pages and WebSocket connections, such as those of realtime APIs.
- Each request uses its own session. AI clients send the whole conversation every time, so the markers stay the same.

## Conversations kept by the service

Some APIs keep the conversation, as OpenAI does with `previous_response_id` and `conversation`. There, `[CPF_1]` of an earlier request may be another person's, and the answer could show one person's data in place of another's. **The proxy refuses requests with one of these two fields**, with status 422, and nothing is sent. It does not recognize other ways of continuing a conversation, such as an address with its identifier.

For these APIs, send the whole conversation in each request or use `-pseudonyms`. A marker from an earlier request then stays in the answer as it is, instead of becoming the data of someone else. In return, the service can tell that two requests are about the same person. Use a different key from the one of your logs, so that they cannot be matched. The original comes back with the first spelling seen in the request: `52998224725` may return as `529.982.247-25`.
