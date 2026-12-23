# Logs

O pacote `logs` tira os dados pessoais do que é escrito com `log/slog`. Ele exige o Go 1.21:

```go
slog.SetDefault(slog.New(logs.NewHandler(slog.NewJSONHandler(os.Stderr, nil))))
slog.Info("pagamento recusado", "cliente", "ana@x.com.br")
// "msg":"pagamento recusado","cliente":"[EMAIL_1]"
```

As mensagens e os atributos são examinados; os nomes dos atributos, não. Bytes, como em `[]byte` e `json.RawMessage`, são examinados e escritos como texto, ou só com o tamanho se não forem texto em UTF-8: não registre segredos neles. Listas de `rune` ou `uint16` e um `slog.Attr` dentro de uma lista ainda são escritos como números. Os valores originais não são guardados.

Os marcadores só distinguem os dados do mesmo registro. Para acompanhar a mesma pessoa ao longo do log, use uma [chave](pseudonyms.md):

```go
logs.NewHandler(next, anonimiza.WithKey(key), anonimiza.WithContextDetection())
```

Para arquivos que já existem, use o [terminal](cli.md).
