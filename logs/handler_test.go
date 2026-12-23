//go:build go1.21

package logs_test

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/elencio-dev/anonimiza"
	"github.com/elencio-dev/anonimiza/logs"
)

type client struct{ Name, CPF string }

type hidden struct{ email *string }

func (h hidden) MarshalJSON() ([]byte, error) { return []byte(`"` + *h.email + `"`), nil }

type lazy string

func (l lazy) LogValue() slog.Value { return slog.StringValue(string(l)) }

func newLogger(options ...anonimiza.Option) (*slog.Logger, *bytes.Buffer) {
	var b bytes.Buffer
	remove := func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}
	return slog.New(logs.NewHandler(slog.NewJSONHandler(&b, &slog.HandlerOptions{ReplaceAttr: remove}), options...)), &b
}

func TestHandler(t *testing.T) {
	email := "ana@x.com"
	for name, c := range map[string]struct {
		log  func(*slog.Logger)
		want string
	}{
		"message": {func(l *slog.Logger) { l.Info("falhou para ana@x.com") }, `{"level":"INFO","msg":"falhou para [EMAIL_1]"}`},
		"values": {func(l *slog.Logger) { l.Info("m", "email", email, "n", 3, "ok", true, "d", time.Second, "f", 1.5) },
			`{"level":"INFO","msg":"m","email":"[EMAIL_1]","n":3,"ok":true,"d":1000000000,"f":1.5}`},
		"number":         {func(l *slog.Logger) { l.Info("m", "cpf", 52998224725) }, `{"level":"INFO","msg":"m","cpf":"[CPF_1]"}`},
		"error":          {func(l *slog.Logger) { l.Error("m", "err", errors.New("sem "+email)) }, `{"level":"ERROR","msg":"m","err":"sem [EMAIL_1]"}`},
		"harmless error": {func(l *slog.Logger) { l.Error("m", "err", errors.New("falhou")) }, `{"level":"ERROR","msg":"m","err":"falhou"}`},
		"struct":         {func(l *slog.Logger) { l.Info("m", "c", client{"Ana", "529.982.247-25"}) }, `{"level":"INFO","msg":"m","c":"{Name:Ana CPF:[CPF_1]}"}`},
		"lazy value":     {func(l *slog.Logger) { l.Info("m", "e", lazy(email)) }, `{"level":"INFO","msg":"m","e":"[EMAIL_1]"}`},
		"group":          {func(l *slog.Logger) { l.Info("m", slog.Group("g", "e", email)) }, `{"level":"INFO","msg":"m","g":{"e":"[EMAIL_1]"}}`},
		"different people": {func(l *slog.Logger) { l.With("a", email).With("b", "bia@x.com").Info("m", "c", "eva@x.com") },
			`{"level":"INFO","msg":"m","a":"[EMAIL_1]","b":"[EMAIL_2]","c":"[EMAIL_3]"}`},
		"with": {func(l *slog.Logger) { l.With("e", email).WithGroup("g").Info("m", "a", email) }, `{"level":"INFO","msg":"m","e":"[EMAIL_1]","g":{"a":"[EMAIL_2]"}}`},
	} {
		l, b := newLogger()
		c.log(l)
		if got := strings.TrimSpace(b.String()); got != c.want {
			t.Errorf("%s: got %s, want %s", name, got, c.want)
		}
	}

	l, b := newLogger()
	l.Info("m", "h", hidden{&email}, "p", &client{"Ana", "529.982.247-25"}, "pp", map[string]*client{"a": {"Ana", "529.982.247-25"}})
	if got := b.String(); strings.Contains(got, "ana@x.com") || strings.Contains(got, "529.982") {
		t.Errorf("personal data in %s", got)
	}
}

func TestHandlerWithKey(t *testing.T) {
	key, err := anonimiza.NewKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	l, b := newLogger(anonimiza.WithKey(key), anonimiza.Irreversible(), anonimiza.WithContextDetection())
	l.Info("cliente Zuleica Prado entrou")
	l.Info("m", "cliente", "Zuleica Prado")
	lines := strings.Split(b.String(), "\n")
	i := strings.Index(lines[0], "[NOME_")
	if i < 0 || !strings.Contains(lines[1], lines[0][i:i+23]) {
		t.Errorf("got %s", b.String())
	}
}

func TestLevels(t *testing.T) {
	var b bytes.Buffer
	l := slog.New(logs.NewHandler(slog.NewTextHandler(&b, &slog.HandlerOptions{Level: slog.LevelWarn})))
	l.Info("não")
	if b.Len() > 0 {
		t.Error(b.String())
	}
}
