# Pseudonyms

With a key, markers are computed with HMAC-SHA256. The same data always gets the same pseudonym, even if punctuation, case or accents differ (`529.982.247-25` and `52998224725`):

```go
key, err := anonimiza.NewKey(secret) // 32 bytes or more
s := anonimiza.NewSession(anonimiza.WithKey(key), anonimiza.Irreversible())
s.Anonymize("CPF 529.982.247-25") // CPF [CPF_365A5FA9B655A3E9], depending on the key
```

- `Irreversible` does not store the original values. It is the recommended option for logs.
- Without it, `Restore` returns the first spelling seen in the session.
- Keep the key out of the code. Whoever has it can find CPFs and phones by trying every combination.
- Abbreviations count as different data: `Rua Augusta` and `R. Augusta` get different pseudonyms.
- Changing the key changes every pseudonym.
