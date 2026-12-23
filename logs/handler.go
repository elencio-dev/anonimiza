//go:build go1.21

package logs

import (
	"context"
	"log/slog"
	"strings"

	"github.com/elencio-dev/anonimiza"
)

type handler struct {
	next    slog.Handler
	options []anonimiza.Option
	// used has the attributes of WithAttrs already anonymized. Their markers are not
	// issued again in a record, where they would seem to be the same person.
	used string
}

// NewHandler returns a handler that anonymizes messages and attributes before next
// receives them. The original values are not kept: each record is anonymized in a
// session of its own. The names of the attributes are not examined.
//
// Markers only distinguish the data in the same record. Use anonimiza.WithKey to give
// the same data the same marker in all of them.
func NewHandler(next slog.Handler, options ...anonimiza.Option) slog.Handler {
	anonimiza.NewSession(options...) // panics now if the options are not valid
	return &handler{next: next, options: append([]anonimiza.Option(nil), options...)}
}

func (h *handler) Enabled(ctx context.Context, l slog.Level) bool { return h.next.Enabled(ctx, l) }

func (h *handler) Handle(ctx context.Context, r slog.Record) error {
	s := anonimiza.NewSession(h.options...)
	defer s.Discard()
	s.Reserve(h.used)
	clean := slog.NewRecord(r.Time, r.Level, s.Anonymize(r.Message), r.PC)
	r.Attrs(func(a slog.Attr) bool {
		clean.AddAttrs(anonymize(s, a))
		return true
	})
	return h.next.Handle(ctx, clean)
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	s := anonimiza.NewSession(h.options...)
	defer s.Discard()
	s.Reserve(h.used)
	used := h.used
	clean := make([]slog.Attr, len(attrs))
	for i, a := range attrs {
		clean[i] = anonymize(s, a)
		used += " " + clean[i].Value.String()
	}
	return &handler{h.next.WithAttrs(clean), h.options, used}
}

func (h *handler) WithGroup(name string) slog.Handler {
	return &handler{h.next.WithGroup(name), h.options, h.used}
}

func anonymize(s *anonimiza.Session, a slog.Attr) slog.Attr {
	v := a.Value.Resolve()
	switch v.Kind() {
	case slog.KindGroup:
		var clean []slog.Attr
		for _, inner := range v.Group() {
			clean = append(clean, anonymize(s, inner))
		}
		return slog.Attr{Key: a.Key, Value: slog.GroupValue(clean...)}
	case slog.KindBool, slog.KindDuration, slog.KindFloat64, slog.KindTime:
		return slog.Attr{Key: a.Key, Value: v}
	}
	var text string
	if err, ok := v.Any().(error); ok {
		text = errorText(err)
		v = slog.StringValue(text)
	} else if v.Kind() == slog.KindAny {
		// With the names of the fields, which give context to detection.
		text = describe(v.Any())
	} else {
		text = v.String()
	}
	// The key also gives context, as in "cpf: 52998224725".
	prefix := a.Key + ": "
	clean := s.Anonymize(prefix + text)
	if rest := strings.TrimPrefix(clean, prefix); rest != clean {
		clean = rest
	} else {
		clean = s.Anonymize(text)
	}
	if clean == text {
		if v.Kind() == slog.KindAny && mayHide(v.Any()) {
			return slog.String(a.Key, clean)
		}
		return slog.Attr{Key: a.Key, Value: v} // keeps numbers and structures
	}
	return slog.String(a.Key, clean)
}

// mayHide reports whether the next handler could write more than what was examined.
// JSON handlers follow pointers, which fmt shows as addresses, and call MarshalJSON.
func mayHide(v any) bool {
	switch v.(type) {
	case []string, map[string]string, []int, nil:
		return false
	}
	return true
}
