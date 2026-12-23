# Layer for AI APIs

Package `protect` anonymizes requests and restores responses for any Go HTTP client, including those of SDKs that accept an `*http.Client`:

```go
client := &http.Client{Transport: &protect.Transport{
	NewSession: func() *anonimiza.Session {
		return anonimiza.NewSession(anonimiza.WithContextDetection())
	},
}}
```

- **Isolation:** each request uses its own session. To keep markers throughout a conversation, use `protect.WithSession(ctx, session)`.
- **Authorization:** the `Authorize` field decides which responses may be restored.
- **Requests that cannot be examined are not sent:** uploads, compressed bodies, invalid JSON, text not in UTF-8 and WebSocket connections return `ErrNotInspectable`.
- **Context in JSON:** field names help detection, as in `"nome": "Zuleica"`, and JSON inside strings is examined too.
- **Altered markers:** variations such as `[cpf 1]`, `[CPF\_1]` and `CPF_1`, without brackets, are also restored. Outside the layer, use `RestoreResponse`.
- **Tools:** asking the AI to copy markers exactly, with brackets, helps. Before running a tool, check that its arguments are valid: the AI may still alter a marker beyond recognition.
- **Errors:** responses with an error status keep their markers, because applications usually write them to logs.

## Streaming

To restore an answer while it arrives, add the adapters of the [known providers](https://pkg.go.dev/github.com/elencio-dev/anonimiza/protect/providers):

```go
&protect.Transport{Adapters: providers.All()}
```

They cover OpenAI (Chat Completions and Responses), Anthropic, Gemini, Ollama and servers compatible with OpenAI, such as vLLM and LM Studio. For another provider, write a [`protect.Adapter`](https://pkg.go.dev/github.com/elencio-dev/anonimiza/protect#Adapter). Without adapters, streaming answers arrive with the markers.

The formats were tested with the documented events of each service and with a model in a local Ollama. The commercial services themselves have not been tested yet.

## Limits and records

| Field | Effect |
|---|---|
| `Strict` | Refuses requests with personal data in the URL or files embedded in the JSON |
| `MaxBytes` | Refuses larger bodies, which otherwise are kept in memory without a limit |
| `Audit` | Receives, for each request, the host, status, duration and how many values of each kind the session knows, never the values |

## Web applications

The middleware gives each request the session of its user. Calls to the AI made with that request's context use it:

```go
store := anonimiza.NewStore(30 * time.Minute)
handler := protect.Middleware(store, func(r *http.Request) string { return userID(r) })(mux)
```

There is a complete example in [examples/webapp](https://github.com/elencio-dev/anonimiza/tree/main/examples/webapp).

## A client for several providers

If you do not use a provider's library, a minimal client asks all of them in the same way:

```go
client := providers.Client{Provider: providers.Ollama("")} // or OpenAI, Anthropic, Gemini
answer, err := client.Send(ctx, providers.Request{
	Model:    "gemma3",
	Messages: []providers.Message{{Role: providers.User, Text: "Resuma: Ana, CPF 529.982.247-25"}},
})
```

It does not cover tools, images or streaming. See [examples/conversation](https://github.com/elencio-dev/anonimiza/tree/main/examples/conversation).

## What it does not do

- It does not follow a conversation kept by the service, as with `previous_response_id` in OpenAI: each request has its own session, and `[CPF_1]` of an earlier one may come back as someone else's CPF. Use the same session with `protect.WithSession`, or a [key](pseudonyms.md).
- It does not examine headers. It only examines the URL with `Strict`.
- It does not examine images, files and signatures embedded in the JSON as Base64: they are sent unchanged, unless `Strict` refuses them. Signatures are always sent.
- It does not work if the body is signed before it, as on AWS. Sign in `Transport.Base`.
- It does not keep the type of a JSON number that looks like personal data: it becomes a string. Keys are replaced too.

!!! warning "Links in responses"

    An AI response is not trustworthy. If it puts a marker inside a link or image, restoring will put the data in that address. Do not load links and images from restored responses without checking where they go.
