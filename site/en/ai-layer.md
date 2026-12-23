# Layer for AI APIs

Package `protect` anonymizes requests and restores responses for any HTTP client, including those of SDKs that accept an `*http.Client`:

```go
client := &http.Client{Transport: &protect.Transport{
	NewSession: func() *anonimiza.Session {
		return anonimiza.NewSession(anonimiza.WithContextDetection())
	},
}}
```

- **Isolation:** each request uses its own session. To keep markers throughout a conversation, use `protect.WithSession(ctx, session)`.
- **Authorization:** the `Authorize` field decides which responses may be restored.
- **Requests that cannot be examined are not sent:** uploads, compressed bodies, invalid JSON and text not in UTF-8 return `ErrNotInspectable`.
- **Context in JSON:** field names help detection, as in `"nome": "Zuleica"`, and JSON inside strings is examined too.
- **Altered markers:** variations such as `[cpf 1]`, `[CPF\_1]` and `CPF_1`, without brackets, are also restored. Outside the layer, use `RestoreResponse`.
- **Tools:** asking the AI to copy markers exactly, with brackets, helps. Before running a tool, check that its arguments are valid: the AI may still alter a marker beyond recognition.

## What it does not do

- It does not examine the request URL or headers.
- It does not examine images, files and signatures embedded in the JSON as Base64: they are sent unchanged.
- It does not restore streaming responses: they arrive with the markers. Join the text and call `RestoreResponse`.
- It does not work if the body is signed before it, as on AWS. Sign in `Transport.Base`.
- It does not keep the type of a JSON number that looks like personal data: it becomes a string. Keys are replaced too.

!!! warning "Links in responses"

    An AI response is not trustworthy. If it puts a marker inside a link or image, restoring will put the data in that address. Do not load links and images from restored responses without checking where they go.
