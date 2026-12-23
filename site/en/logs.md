# Logs

Package `logs` removes personal data from what is written with `log/slog`. It requires Go 1.21:

```go
slog.SetDefault(slog.New(logs.NewHandler(slog.NewJSONHandler(os.Stderr, nil))))
slog.Info("payment refused", "customer", "ana@x.com.br")
// "msg":"payment refused","customer":"[EMAIL_1]"
```

Messages and attributes are examined; the names of attributes are not. Bytes, as in `[]byte` and `json.RawMessage`, are examined and written as text, or as their size if they are not UTF-8 text: do not log secrets in them. Lists of `rune` or `uint16` and a `slog.Attr` inside a list are still written as numbers. The original values are not kept.

Markers only tell apart the data in the same record. To follow the same person across the log, use a [key](pseudonyms.md):

```go
logs.NewHandler(next, anonimiza.WithKey(key), anonimiza.WithContextDetection())
```

For files that already exist, use the [command line](cli.md).
