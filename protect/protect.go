// Package protect fits anonimiza between an application and an external service,
// such as an AI API. Requests leave anonymized and responses come back with the
// original values:
//
//	client := &http.Client{Transport: &protect.Transport{}}
//
// Only the body is protected: the request URL and headers are sent as they are. Set
// Transport.Strict to refuse requests with personal data in the URL.
package protect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/elencio-dev/anonimiza"
)

// ErrNotInspectable reports a request that was not sent because its body could
// not be examined: it is neither valid JSON nor text in UTF-8, or is compressed. Requests
// to upgrade the connection, such as WebSocket, are also refused.
var ErrNotInspectable = errors.New("protect: request body cannot be inspected; nothing was sent")

// These errors report requests that were not sent and responses that were not
// delivered. None of them has personal data.
var (
	ErrTooLarge          = errors.New("protect: body larger than MaxBytes")
	ErrPersonalDataInURL = errors.New("protect: personal data in the URL; nothing was sent")
	ErrEmbeddedFile      = errors.New("protect: request with an embedded file, which cannot be inspected; nothing was sent")
)

// Transport is an http.RoundTripper that protects JSON and text bodies. The zero
// value is ready to use. It is safe for concurrent use.
//
// Responses with an error status are not restored, since applications usually log
// them. Streaming responses are only restored if there are Adapters.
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

	// Adapters restore streaming responses (text/event-stream and
	// application/x-ndjson) as they arrive. The first one that recognizes an event
	// is used. See package providers.
	Adapters []Adapter

	// MaxBytes limits the bodies that are kept in memory, and the events of
	// streaming responses, which otherwise are limited to 64 MiB. If zero, the
	// other bodies have no limit.
	MaxBytes int64

	// Strict refuses what would leave without protection: personal data in the URL
	// and files embedded in JSON as Base64. Headers are not examined.
	Strict bool

	// Audit is called once for each request, after the response headers or the
	// error. It must be safe for concurrent use.
	Audit func(Event)
}

// Event describes a request without any personal data, so that it can be recorded.
type Event struct {
	Method, Host string
	Status       int // zero if there was no response
	// Counts has the number of distinct values of each kind that the session knows,
	// including those of earlier requests.
	Counts   map[anonimiza.Kind]int
	Restored bool // whether the original values were put back in the response
	Err      error
	Duration time.Duration // until the response headers or, if it was read, its end
}

type sessionInContext struct{}

// WithSession makes requests with this context use the given session. Use one
// per conversation, so that markers are kept across requests.
func WithSession(ctx context.Context, s *anonimiza.Session) context.Context {
	return context.WithValue(ctx, sessionInContext{}, s)
}

func (t *Transport) session(ctx context.Context) *anonimiza.Session {
	if s := SessionFrom(ctx); s != nil {
		return s
	}
	if t.NewSession != nil {
		return t.NewSession()
	}
	return anonimiza.NewSession()
}

// RoundTrip implements http.RoundTripper.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	session := t.session(req.Context())
	resp, restored, err := t.roundTrip(req, session)
	if t.Audit != nil {
		e := Event{Method: req.Method, Host: req.URL.Host, Counts: session.Counts(), Restored: restored, Err: err,
			Duration: time.Since(start)}
		if resp != nil {
			e.Status = resp.StatusCode
		}
		t.Audit(e)
	}
	return resp, err
}

func (t *Transport) roundTrip(req *http.Request, session *anonimiza.Session) (resp *http.Response, restored bool, err error) {
	if t.Strict && personalDataInURL(req.URL, session) {
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, false, ErrPersonalDataInURL
	}
	protected, err := t.anonymizeRequest(req, session)
	if err != nil {
		return nil, false, err
	}
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err = base.RoundTrip(protected)
	if err != nil {
		return nil, false, err
	}
	if resp.StatusCode >= 400 || t.Authorize != nil && !t.Authorize(req) {
		return resp, false, nil
	}
	restored, err = t.restoreResponse(resp, session)
	if err != nil {
		return nil, false, err
	}
	return resp, restored, nil
}

// personalDataInURL ignores UUIDs, which are identifiers in URLs, and not Pix keys.
func personalDataInURL(u *url.URL, s *anonimiza.Session) bool {
	texts := []string{u.Path}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil { // some of it is missing from query
		raw := strings.NewReplacer("%40", "@", "+", " ", "%20", " ").Replace(u.RawQuery)
		texts = append(texts, raw)
	}
	for key, values := range query {
		for _, v := range values {
			texts = append(texts, key+": "+v)
		}
	}
	for _, text := range texts {
		for _, f := range s.Detect(text) {
			if f.Kind != anonimiza.Pix {
				return true
			}
		}
	}
	return false
}

// readAll reads a body that has at most limit bytes, if there is a limit.
func readAll(body io.Reader, limit int64) ([]byte, error) {
	if limit <= 0 || limit == math.MaxInt64 {
		return io.ReadAll(body)
	}
	b, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err == nil && int64(len(b)) > limit {
		return nil, ErrTooLarge
	}
	return b, err
}

// digestHeaders are no longer true for a body that was changed.
var digestHeaders = []string{"Content-Digest", "Content-Md5", "Digest", "Repr-Digest"}

func deleteDigests(h http.Header) {
	for _, name := range digestHeaders {
		h.Del(name)
	}
}

// anonymizeRequest returns a copy of the request with an anonymized body. The
// original body is always closed, as http.RoundTripper requires.
func (t *Transport) anonymizeRequest(req *http.Request, s *anonimiza.Session) (*http.Request, error) {
	if req.Header.Get("Upgrade") != "" { // what comes after it would not be protected
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, ErrNotInspectable
	}
	clone := req.Clone(req.Context())
	// Without this header, http.Transport decompresses the response, which can
	// then be restored.
	clone.Header.Del("Accept-Encoding")
	if req.Body == nil || req.Body == http.NoBody {
		return clone, nil
	}
	defer req.Body.Close()
	body, err := readAll(req.Body, t.MaxBytes)
	if err != nil {
		return nil, err
	}
	// The whole body first, so that a marker already written in it does not end
	// up pointing to someone else.
	reserve := func(text string) string { s.Reserve(text); return text }
	hasFile := false
	encoded := func(key string) { hasFile = hasFile || !signatures[key] }
	if _, ok := transform(req.Header, body, visitor{reserve, encoded}); !ok {
		return nil, ErrNotInspectable
	}
	if t.Strict && hasFile {
		return nil, ErrEmbeddedFile
	}
	anonymized, _ := transform(req.Header, body, visitor{text: s.Anonymize})
	if !bytes.Equal(anonymized, body) {
		deleteDigests(clone.Header)
	}
	body = anonymized
	clone.ContentLength = int64(len(body))
	clone.TransferEncoding = nil
	clone.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}
	clone.Body, _ = clone.GetBody()
	return clone, nil
}

// restoreResponse replaces the response body and reports whether it knows how to
// read it.
func (t *Transport) restoreResponse(resp *http.Response, s *anonimiza.Session) (bool, error) {
	switch f := formatOf(resp.Header); f {
	case unknown:
		return false, nil
	case eventStream, jsonLines:
		if len(t.Adapters) == 0 {
			return false, nil
		}
		resp.Body = newRestoredStream(resp.Body, s, t.Adapters, t.MaxBytes, f == jsonLines)
		resp.ContentLength = -1
		resp.Header.Del("Content-Length")
		deleteDigests(resp.Header)
		return true, nil
	}
	defer resp.Body.Close()
	body, err := readAll(resp.Body, t.MaxBytes)
	if err != nil {
		return false, err
	}
	restored, ok := transform(resp.Header, body, visitor{text: s.RestoreResponse})
	if ok && !bytes.Equal(restored, body) {
		body = restored
		resp.ContentLength = int64(len(body))
		resp.Header.Del("Content-Length")
		deleteDigests(resp.Header)
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return ok, nil
}

type format int

const (
	unknown format = iota
	plainText
	jsonDocument
	eventStream
	jsonLines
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
	case mediaType == "text/event-stream":
		return eventStream
	case mediaType == "application/x-ndjson" || mediaType == "application/jsonl":
		return jsonLines
	case strings.HasPrefix(mediaType, "text/"):
		return plainText
	}
	return unknown
}

// visitor receives what transform finds. Only encoded is optional.
type visitor struct {
	text    func(string) string
	encoded func(key string) // called for values in Base64, which do not change
}

// transform applies v to the content. The second result is false if the body
// could not be examined.
func transform(h http.Header, body []byte, v visitor) ([]byte, bool) {
	if !utf8.Valid(body) {
		return nil, false
	}
	switch formatOf(h) {
	case plainText:
		return []byte(v.text(string(body))), true
	case jsonDocument:
		if len(body) == 0 {
			return body, true
		}
		if json.Valid(body) {
			return transformJSON(body, v), true
		}
	}
	return nil, false
}

// transformJSON applies v to every string, key and number in a valid JSON
// document. What v does not change is preserved byte by byte. A changed number
// becomes a string.
//
// Each value is examined along with its key, which gives context to detection,
// and a string that contains JSON is examined as JSON.
func transformJSON(doc []byte, v visitor) []byte {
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
		changed := transformValue(key, value, v)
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

func transformValue(key, value string, v visitor) string {
	if isEncoded(key, value) {
		if v.encoded != nil {
			v.encoded(key)
		}
		return value
	}
	if s := strings.TrimSpace(value); strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
		if json.Valid([]byte(value)) {
			return string(transformJSON([]byte(value), v))
		}
	}
	if key != "" {
		prefix := key + ": "
		if changed := v.text(prefix + value); strings.HasPrefix(changed, prefix) {
			return changed[len(prefix):]
		}
	}
	return v.text(value)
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
//
// The first ones are signatures, which only the service that issued them can read. The
// others may be files.
var encodedFields = map[string]bool{
	"signature": true, "thoughtSignature": true, "thought_signature": true,
	"encrypted_content": true, "data": true, "b64_json": true,
}

var signatures = map[string]bool{
	"signature": true, "thoughtSignature": true, "thought_signature": true, "encrypted_content": true,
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
