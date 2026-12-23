# Threats and protections

What each part protects, and what remains with whoever integrates it.

| Threat | What the library does | What remains with you |
|---|---|---|
| Personal data reaches the AI | Replaces what it detects and refuses bodies it cannot read | Measure [detection](accuracy.md) on your texts and decide what to do with the rest |
| One user receives another's data | Each request has its own session; `Store` separates sessions by user | Identify the user by the login, never by something they can choose |
| Data leaks into logs | Errors, `Event` and the proxy's log do not have values; sessions and keys print hidden | Do not record the texts before anonymizing or after restoring |
| Data stays in memory | `Discard` overwrites the stored values; `Store` discards idle sessions | Texts given to and returned by the library belong to the application |
| Someone reverses a pseudonym | Uses HMAC-SHA256 with a key of at least 32 bytes | Keep the key in a secret store. With it, a CPF can be found by trying them all |
| Two databases are matched by pseudonyms | `Key.Derive` gives each customer or purpose its own key | Choose the scopes |
| The answer sends data to another address | Nothing: a marker inside a link is restored too | Do not load links or images from restored answers without checking them |
| Someone writes a marker to obtain data | Only restores markers of that session | Do not share sessions between users |
| Very large bodies use up memory | `MaxBytes` limits requests, responses and events | Set it: by default, only streaming events have a limit |
| Data in the URL, headers or files | `Strict` refuses data in the URL and embedded files | Headers are never examined |

Report a vulnerability in private, as explained in [SECURITY.md](https://github.com/elencio-dev/anonimiza/blob/main/SECURITY.md).

## How this is tested

- Each threat with a protection has automated tests, including a server that records everything it receives.
- Random texts look for values that leak or do not come back, in the detection, sessions, JSON and streams.
- The project has no dependencies, and its workflows only use actions fixed by their commit.

There was no independent audit.
