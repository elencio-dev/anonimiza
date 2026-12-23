// Package logs keeps personal data out of logs written with log/slog:
//
//	slog.SetDefault(slog.New(logs.NewHandler(slog.NewJSONHandler(os.Stderr, nil))))
//
// It requires Go 1.21. In earlier versions, the package is empty.
package logs
