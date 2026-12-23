More data detected, streaming answers, and a proxy for programs that are not in Go. Markers and pseudonyms already recorded do not change.

In 82 made-up informal conversations that were not used to tune it, context detection now fully replaces 83.6% of the data, with a precision of 95.8%. [How this was measured](https://elencio-dev.github.io/anonimiza/accuracy/).

**New**
- Kinds that depend on context: PIS, CNH, voter ID, plate, bank account and passport.
- `WithPattern`, for your own data; `Redact`, for data that must not come back; `Detect`, to see without replacing.
- `Store`, one session for each user, discarded when idle; `Key.Derive`, one key for each customer.
- `Session.Stream` and package `protect/providers`: streaming answers from OpenAI, Anthropic, Gemini, Ollama and compatible servers.
- `anonimiza-proxy`, for other languages and agents, included in the downloads.
- Package `logs`, for `log/slog`; `protect.Middleware`, for web applications.
- `Transport.Strict`, `MaxBytes` and `Audit`.

**Changes in behavior**
- Context detection finds more names, cities and addresses, and the new kinds. Common first names are now replaced even when alone, as in "a Zuleica", and so are nicknames, people who are greeted or introduce themselves, and the other mentions of a name in the same text. Use `Ignore` to turn any off.
- After the word CPF, any 11 digits are replaced, even with wrong check digits. After words such as "tel", numbers without area code are too.
- An unformatted phone after words such as "pedido" and "protocolo" is no longer replaced.
- Responses with an error status keep their markers.
- Requests to open a WebSocket return `ErrNotInspectable`. Before, what came next was sent unprotected.
- `RestoreResponse` does not restore a marker cut at the end of the text: `[CPF_1` may have been `[CPF_12]`.
- `Discard` overwrites the stored values.
