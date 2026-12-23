// Package protect fits anonimiza between an application and an external service,
// such as an AI API. Requests leave anonymized and responses come back with the
// original values:
//
//	client := &http.Client{Transport: &protect.Transport{}}
//
// Only the body is protected: the request URL and headers are sent as they are.
package protect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/elencio-dev/anonimiza"
)

// ErrNotInspectable reports a request that was not sent because its body could
// not be examined: it is neither valid JSON nor text in UTF-8, or is compressed.
var ErrNotInspectable = errors.New("protect: request body cannot be inspected; nothing was sent")

// Transport is an http.RoundTripper that protects JSON and text bodies. The zero
// value is ready to use. It is safe for concurrent use.
//
// Streaming responses (text/event-stream) are not restored: their markers remain
// visible.
type Transport struct {
	// Base sends the protected requests. If nil, http.DefaultTransport is used.
	// Anything that signs the request body must go here.
	Base http.RoundTripper

	// NewSession creates the session for requests that do not have one set by
	// WithSession. It must return a new session on each call, so that one user
	// does not receive another's data. If nil, anonimiza.NewSession is used.
	NewSession func() *anonimiza.Session

	// Authorize decides whether the response to a request may be restored. If
	// nil, all of them are.
	Authorize func(*http.Request) bool
}

type sessionInContext struct{}

// WithSession makes requests with this context use the given session. Use one
// per conversation, so that markers are kept across requests.
func WithSession(ctx context.Context, s *anonimiza.Session) context.Context {
	return context.WithValue(ctx, sessionInContext{}, s)
}

func (t *Transport) session(ctx context.Context) *anonimiza.Session {
	if s, _ := ctx.Value(sessionInContext{}).(*anonimiza.Session); s != nil {
		return s
	}
	if t.NewSession != nil {
		return t.NewSession()
	}
	return anonimiza.NewSession()
}

// RoundTrip implements http.RoundTripper.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	session := t.session(req.Context())
	protected, err := anonymizeRequest(req, session)
	if err != nil {
		return nil, err
	}
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(protected)
	if err != nil {
		return nil, err
	}
	if t.Authorize != nil && !t.Authorize(req) {
		return resp, nil
	}
	if err := restoreResponse(resp, session); err != nil {
		return nil, err
	}
	return resp, nil
}

// anonymizeRequest returns a copy of the request with an anonymized body. The
// original body is always closed, as http.RoundTripper requires.
func anonymizeRequest(req *http.Request, s *anonimiza.Session) (*http.Request, error) {
	clone := req.Clone(req.Context())
	// Without this header, http.Transport decompresses the response, which can
	// then be restored.
	clone.Header.Del("Accept-Encoding")
	if req.Body == nil || req.Body == http.NoBody {
		return clone, nil
	}
	defer req.Body.Close()
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	// The whole body first, so that a marker already written in it does not end
	// up pointing to someone else.
	reserve := func(text string) string { s.Reserve(text); return text }
	if _, ok := transform(req.Header, body, reserve); !ok {
		return nil, ErrNotInspectable
	}
	body, _ = transform(req.Header, body, s.Anonymize)
	clone.ContentLength = int64(len(body))
	clone.TransferEncoding = nil
	clone.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}
	clone.Body, _ = clone.GetBody()
	return clone, nil
}

// restoreResponse replaces the response body, if it knows how to read it.
func restoreResponse(resp *http.Response, s *anonimiza.Session) error {
	if formatOf(resp.Header) == unknown {
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if restored, ok := transform(resp.Header, body, s.RestoreResponse); ok && len(body) > 0 {
		body = restored
		resp.ContentLength = int64(len(body))
		resp.Header.Del("Content-Length")
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return nil
}

type format int

const (
	unknown format = iota
	plainText
	jsonDocument
)

func formatOf(h http.Header) format {
	for _, c := range h.Values("Content-Encoding") {
		if c != "" && !strings.EqualFold(c, "identity") {
			return unknown
		}
	}
	mediaType, params, _ := mime.ParseMediaType(h.Get("Content-Type"))
	switch strings.ToLower(params["charset"]) {
	case "", "utf-8", "us-ascii":
	default:
		return unknown
	}
	switch {
	case mediaType == "application/json" || strings.HasSuffix(mediaType, "+json"):
		return jsonDocument
	case strings.HasPrefix(mediaType, "text/") && mediaType != "text/event-stream":
		return plainText
	}
	return unknown
}

// transform applies f to the content. The second result is false if the body
// could not be examined.
func transform(h http.Header, body []byte, f func(string) string) ([]byte, bool) {
	if !utf8.Valid(body) {
		return nil, false
	}
	switch formatOf(h) {
	case plainText:
		return []byte(f(string(body))), true
	case jsonDocument:
		if len(body) == 0 {
			return body, true
		}
		if json.Valid(body) {
			return transformJSON(body, f), true
		}
	}
	return nil, false
}

// transformJSON applies f to every string, key and number in a valid JSON
// document. What f does not change is preserved byte by byte. A changed number
// becomes a string.
//
// Each value is examined along with its key, which gives context to detection,
// and a string that contains JSON is examined as JSON.
func transformJSON(doc []byte, f func(string) string) []byte {
	var out bytes.Buffer
	out.Grow(len(doc))
	key := "" // of the value that comes next
	for i := 0; i < len(doc); {
		start := i
		var value string
		switch c := doc[i]; {
		case c == '"':
			for i++; doc[i] != '"'; i++ {
				if doc[i] == '\\' {
					i++
				}
			}
			i++
			_ = json.Unmarshal(doc[start:i], &value) // doc is valid
		case c == '-' || c >= '0' && c <= '9':
			for i < len(doc) && strings.IndexByte("+-.0123456789eE", doc[i]) >= 0 {
				i++
			}
			value = string(doc[start:i])
		default:
			if c == '{' || c == '[' || c == ',' {
				key = ""
			}
			out.WriteByte(c)
			i++
			continue
		}
		changed := transformValue(key, value, f)
		if bytes.HasPrefix(bytes.TrimLeft(doc[i:], " \t\r\n"), []byte(":")) {
			key = value
		}
		if changed != value {
			out.Write(encodeString(changed))
		} else {
			out.Write(doc[start:i])
		}
	}
	return out.Bytes()
}

func transformValue(key, value string, f func(string) string) string {
	if isEncoded(key, value) {
		return value
	}
	if v := strings.TrimSpace(value); strings.HasPrefix(v, "{") || strings.HasPrefix(v, "[") {
		if json.Valid([]byte(value)) {
			return string(transformJSON([]byte(value), f))
		}
	}
	if key != "" {
		prefix := key + ": "
		if changed := f(prefix + value); strings.HasPrefix(changed, prefix) {
			return changed[len(prefix):]
		}
	}
	return f(value)
}

func encodeString(s string) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(s) // a string can always be encoded
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

// encodedFields are the fields in which AI services exchange Base64 values, such
// as reasoning signatures and files. Sending them altered makes requests fail.
var encodedFields = map[string]bool{
	"signature": true, "thoughtSignature": true, "thought_signature": true,
	"encrypted_content": true, "data": true, "b64_json": true,
}

// reDataURL does not accept parameters, such as a file name, because they may
// contain personal data.
var reDataURL = regexp.MustCompile(`^data:[a-z]+/[A-Za-z0-9.+-]+;base64,`)

// isEncoded reports whether a value is binary data in Base64, in which any
// personal data found would be a coincidence. Looking like Base64 is not enough,
// since a file path also may: the value must be in a data URL, in one of
// encodedFields or be too long to be anything else.
func isEncoded(key, value string) bool {
	minimum := 1024
	if encodedFields[key] {
		minimum = 64
	}
	if header := reDataURL.FindString(value); header != "" {
		value, minimum = value[len(header):], 64
	}
	return len(value) >= minimum && isBase64(value)
}

// isBase64 accepts the standard and URL alphabets, with or without padding, and
// requires the mix of characters that encoded binary data has.
func isBase64(s string) bool {
	digits := strings.TrimRight(s, "=")
	if len(s)-len(digits) > 2 || len(digits)%4 == 1 {
		return false
	}
	var upper, lower, number int
	for i := 0; i < len(digits); i++ {
		switch c := digits[i]; {
		case c >= 'A' && c <= 'Z':
			upper++
		case c >= 'a' && c <= 'z':
			lower++
		case c >= '0' && c <= '9':
			number++
		case c != '+' && c != '/' && c != '-' && c != '_':
			return false
		}
	}
	return upper > 0 && lower > 0 && number > 0
}
