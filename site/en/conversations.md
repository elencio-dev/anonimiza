# Conversations

Use a session to keep the same markers across messages:

```go
s := anonimiza.NewSession()
defer s.Discard()
s.Anonymize("a@b.com")           // [EMAIL_1]
s.Anonymize("c@d.com e a@b.com") // [EMAIL_2] e [EMAIL_1]
```

Create one session per conversation or user. Sharing it between users would allow restoring someone else's data. `Discard` makes the session forget the original values.

If your logs use UUID v4 as identifiers, turn Pix off: `anonimiza.NewSession(anonimiza.Ignore(anonimiza.Pix))`.
