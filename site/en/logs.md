# Logs

Package `logs` removes personal data from what is written with `log/slog`. It requires Go 1.21:

```go
slog.SetDefault(slog.New(logs.NewHandler(slog.NewJSONHandler(os.Stderr, nil))))
slog.Info("payment refused", "customer", "ana@x.com.br")
// "msg":"payment refused","customer":"[EMAIL_1]"
```

Messages and attributes are examined; the names of attributes are not. The original values are not kept.

Markers only tell apart the data in the same record. To follow the same person across the log, use a [key](pseudonyms.md):

```go
logs.NewHandler(next, anonimiza.WithKey(key), anonimiza.WithContextDetection())
```

For files that already exist, use the [command line](cli.md).
