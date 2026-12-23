# Logs

O pacote `logs` tira os dados pessoais do que é escrito com `log/slog`. Ele exige o Go 1.21:

```go
slog.SetDefault(slog.New(logs.NewHandler(slog.NewJSONHandler(os.Stderr, nil))))
slog.Info("pagamento recusado", "cliente", "ana@x.com.br")
// "msg":"pagamento recusado","cliente":"[EMAIL_1]"
```

As mensagens e os atributos são examinados; os nomes dos atributos, não. Os valores originais não são guardados.

Os marcadores só distinguem os dados do mesmo registro. Para acompanhar a mesma pessoa ao longo do log, use uma [chave](pseudonyms.md):

```go
logs.NewHandler(next, anonimiza.WithKey(key), anonimiza.WithContextDetection())
```

Para arquivos que já existem, use o [terminal](cli.md).
