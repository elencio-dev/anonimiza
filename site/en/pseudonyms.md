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

## How they are computed

The pseudonym is the start of the HMAC-SHA256 of `KIND:normalized value`, so any other tool with the key can compute it:

```bash
printf 'CPF:52998224725' | openssl dgst -sha256 -hmac "$KEY" # the first 16 digits, in upper case
```

| Kind | Normalized value |
|---|---|
| `CPF`, `CEP`, `CARTAO` | digits only |
| `CNPJ`, `RG` | letters and digits only, in upper case |
| `TELEFONE` | digits only, without country code or long-distance zero |
| `EMAIL`, `PIX` | lower case |
| `NOME`, `CIDADE`, `ENDERECO` | lower case, without accents, apostrophes or repeated spaces |
| `NASCIMENTO` | year-month-day; a two-digit year stays that way |

This computation is [part of the contract](decisions/0004.md): pseudonyms already recorded do not change without notice.

To create a key, use a random generator, not a password:

```go
secret := make([]byte, 32)
_, err := rand.Read(secret) // crypto/rand
```
