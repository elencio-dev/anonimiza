package protect_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/elencio-dev/anonimiza"
	"github.com/elencio-dev/anonimiza/protect"
)

// service mimics an external API: it keeps what it received and replies with respond.
type service struct {
	*httptest.Server
	received []string
}

func newService(t *testing.T, kind string, respond func(body string) string) *service {
	t.Helper()
	s := &service{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.ContentLength != int64(len(b)) {
			t.Errorf("Content-Length %d for a body of %d bytes", r.ContentLength, len(b))
		}
		s.received = append(s.received, string(b))
		w.Header().Set("Content-Type", kind)
		io.WriteString(w, respond(string(b)))
	}))
	t.Cleanup(s.Close)
	return s
}

func echo(body string) string { return body }

func send(t *testing.T, tr *protect.Transport, ctx context.Context, url, kind, body string) (string, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", kind)
	resp, err := (&http.Client{Transport: tr}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}

func TestServiceGetsNoDataAndApplicationGetsOriginals(t *testing.T) {
	s := newService(t, "application/json; charset=utf-8", func(string) string {
		return `{"content":[{"text":"Avisei <[EMAIL_1]> \u0026 [CPF_1]"}]}`
	})
	in := `{ "model": "x-1", "temperature": 0.70, "messages": [{"role":"user","content":"CPF 529.982.247-25,\n\"ana@x.com\""}] }`
	got, err := send(t, &protect.Transport{}, context.Background(), s.URL, "application/json", in)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{ "model": "x-1", "temperature": 0.70, "messages": [{"role":"user","content":"CPF [CPF_1],\n\"[EMAIL_1]\""}] }`; s.received[0] != want {
		t.Errorf("service got\n%s\nwant\n%s", s.received[0], want)
	}
	if want := `{"content":[{"text":"Avisei <ana@x.com> & 529.982.247-25"}]}`; got != want {
		t.Errorf("application got %s, want %s", got, want)
	}
}

func TestJSONNumbersAndKeysAreProtected(t *testing.T) {
	s := newService(t, "application/json", echo)
	got, err := send(t, &protect.Transport{}, context.Background(), s.URL, "application/json",
		`{"cpf":52998224725,"ana@x.com":true,"n":-1.5e3}`)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"cpf":"[CPF_1]","[EMAIL_1]":true,"n":-1.5e3}`; s.received[0] != want {
		t.Errorf("service got %s, want %s", s.received[0], want)
	}
	if want := `{"cpf":"52998224725","ana@x.com":true,"n":-1.5e3}`; got != want {
		t.Errorf("application got %s, want %s", got, want)
	}
}

func TestPlainText(t *testing.T) {
	s := newService(t, "text/plain", echo)
	got, err := send(t, &protect.Transport{}, context.Background(), s.URL, "text/plain", "ana@x.com")
	if err != nil || got != "ana@x.com" || s.received[0] != "[EMAIL_1]" {
		t.Errorf("received %q, returned %q, error %v", s.received, got, err)
	}
}

func TestUninspectableRequestIsNotSent(t *testing.T) {
	for _, c := range []struct{ kind, encoding, body string }{
		{"multipart/form-data; boundary=x", "", "ana@x.com"},
		{"application/octet-stream", "", "ana@x.com"},
		{"", "", "ana@x.com"},
		{"application/json", "", `{"a":"ana@x.com"`},
		{"application/json", "gzip", `{"a":"ana@x.com"}`},
	} {
		s := newService(t, "application/json", echo)
		req, _ := http.NewRequest("POST", s.URL, strings.NewReader(c.body))
		req.Header.Set("Content-Type", c.kind)
		if c.encoding != "" {
			req.Header.Set("Content-Encoding", c.encoding)
		}
		_, err := (&http.Client{Transport: &protect.Transport{}}).Do(req)
		if !errors.Is(err, protect.ErrNotInspectable) || len(s.received) != 0 {
			t.Errorf("%+v: error %v, service got %q", c, err, s.received)
		}
		if err != nil && strings.Contains(err.Error(), "ana@x.com") {
			t.Errorf("error exposes the data: %v", err)
		}
	}
}

func TestRequestsWithoutSessionAreIsolated(t *testing.T) {
	s := newService(t, "text/plain", func(string) string { return "[EMAIL_1]" })
	tr := &protect.Transport{}
	send(t, tr, context.Background(), s.URL, "text/plain", "ana@x.com")
	got, _ := send(t, tr, context.Background(), s.URL, "text/plain", "quem escreveu antes?")
	if got != "[EMAIL_1]" {
		t.Errorf("a request got data from another: %q", got)
	}
}

func TestContextSessionKeepsMarkers(t *testing.T) {
	s := newService(t, "text/plain", echo)
	ctx := protect.WithSession(context.Background(), anonimiza.NewSession())
	tr := &protect.Transport{}
	send(t, tr, ctx, s.URL, "text/plain", "ana@x.com")
	send(t, tr, ctx, s.URL, "text/plain", "bia@x.com e ana@x.com")
	if s.received[1] != "[EMAIL_2] e [EMAIL_1]" {
		t.Error(s.received[1])
	}
}

func TestNewSessionConfiguresDetection(t *testing.T) {
	s := newService(t, "text/plain", echo)
	tr := &protect.Transport{NewSession: func() *anonimiza.Session {
		return anonimiza.NewSession(anonimiza.WithContextDetection())
	}}
	send(t, tr, context.Background(), s.URL, "text/plain", "cliente João")
	if s.received[0] != "cliente [NOME_1]" {
		t.Error(s.received[0])
	}
}

func TestDeniedRestoration(t *testing.T) {
	s := newService(t, "text/plain", echo)
	tr := &protect.Transport{Authorize: func(r *http.Request) bool { return r.Header.Get("X-Role") == "agent" }}
	if got, _ := send(t, tr, context.Background(), s.URL, "text/plain", "ana@x.com"); got != "[EMAIL_1]" {
		t.Errorf("restored without authorization: %q", got)
	}
}

func TestMarkersAlteredByAI(t *testing.T) {
	s := newService(t, "text/plain", func(string) string { return `\[EMAIL\_1\], [email_1], [Email 1], [EMAIL_9], [nota 1]` })
	got, _ := send(t, &protect.Transport{}, context.Background(), s.URL, "text/plain", "a@b.com")
	if want := "a@b.com, a@b.com, a@b.com, [EMAIL_9], [nota 1]"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestResponsesNotRestoredPassIntact(t *testing.T) {
	for kind, body := range map[string]string{
		"text/event-stream": "data: {\"t\":\"[EMAIL_1]\"}\n\n",
		"image/png":         "\x89PNG[EMAIL_1]",
		"application/json":  `{"cortado":"[EMAIL_1]`,
	} {
		s := newService(t, kind, func(string) string { return body })
		if got, err := send(t, &protect.Transport{}, context.Background(), s.URL, "text/plain", "a@b.com"); err != nil || got != body {
			t.Errorf("%s: got %q, error %v", kind, got, err)
		}
	}
}

func TestOriginalRequestDoesNotChange(t *testing.T) {
	s := newService(t, "text/plain", echo)
	req, _ := http.NewRequest("POST", s.URL, strings.NewReader("ana@x.com"))
	req.Header.Set("Content-Type", "text/plain")
	resp, err := (&protect.Transport{}).RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if req.ContentLength != 9 {
		t.Errorf("ContentLength of the original request became %d", req.ContentLength)
	}
}

func TestRequestWithoutBody(t *testing.T) {
	s := newService(t, "application/json", func(string) string { return `{"ok":true}` })
	resp, err := (&http.Client{Transport: &protect.Transport{}}).Get(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if b, _ := io.ReadAll(resp.Body); string(b) != `{"ok":true}` {
		t.Errorf("%s", b)
	}
}

type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, errors.New("connection lost") }
func (brokenBody) Close() error             { return nil }

type brokenBase struct{}

func (brokenBase) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{Header: http.Header{"Content-Type": {"text/plain"}}, Body: brokenBody{}}, nil
}

func TestFailureReadingResponseReturnsNoResponse(t *testing.T) {
	req, _ := http.NewRequest("GET", "http://example.invalid", nil)
	resp, err := (&protect.Transport{Base: brokenBase{}}).RoundTrip(req)
	if resp != nil || err == nil {
		t.Errorf("response %v, error %v", resp, err)
	}
}

func contextSession() *anonimiza.Session {
	return anonimiza.NewSession(anonimiza.WithContextDetection())
}

func TestJSONKeyGivesContext(t *testing.T) {
	s := newService(t, "application/json", echo)
	in := `{"nome":"Zuleica Prado","cidade": "Ouro Preto","rg":"12.345.678-9","data_nascimento":"1990-02-01","outro":"Ouro Preto"}`
	got, err := send(t, &protect.Transport{NewSession: contextSession}, context.Background(), s.URL, "application/json", in)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"nome":"[NOME_1]","cidade": "[CIDADE_1]","rg":"[RG_1]","data_nascimento":"[NASCIMENTO_1]","outro":"Ouro Preto"}`; s.received[0] != want {
		t.Errorf("service got\n%s\nwant\n%s", s.received[0], want)
	}
	if got != in {
		t.Errorf("application got %s", got)
	}
}

func TestJSONInsideString(t *testing.T) {
	s := newService(t, "application/json", echo)
	in := `{"arguments":"{\"nome\":\"Jo\\u00e3o da Silva\",\"n\":1}"}`
	got, err := send(t, &protect.Transport{NewSession: contextSession}, context.Background(), s.URL, "application/json", in)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"arguments":"{\"nome\":\"[NOME_1]\",\"n\":1}"}`; s.received[0] != want {
		t.Errorf("service got %s, want %s", s.received[0], want)
	}
	if want := `{"arguments":"{\"nome\":\"João da Silva\",\"n\":1}"}`; got != want {
		t.Errorf("application got %s, want %s", got, want)
	}
}

func TestOtherEncodingsAreNotSent(t *testing.T) {
	utf16 := strings.Join(strings.Split("ana@x.com", ""), "\x00") + "\x00"
	for _, h := range []http.Header{
		{"Content-Type": {"text/plain; charset=utf-16le"}},
		{"Content-Type": {"text/plain; charset=iso-8859-1"}},
		{"Content-Type": {"text/plain"}, "Content-Encoding": {"identity", "gzip"}},
	} {
		s := newService(t, "text/plain", echo)
		req, _ := http.NewRequest("POST", s.URL, strings.NewReader(utf16))
		req.Header = h
		if _, err := (&protect.Transport{}).RoundTrip(req); !errors.Is(err, protect.ErrNotInspectable) || len(s.received) != 0 {
			t.Errorf("%v: error %v, service got %q", h, err, s.received)
		}
	}
	s := newService(t, "text/plain", echo)
	if _, err := send(t, &protect.Transport{}, context.Background(), s.URL, "text/plain", "ana@x.com \xe3"); !errors.Is(err, protect.ErrNotInspectable) {
		t.Errorf("invalid UTF-8: error %v", err)
	}
}

// Happens when the application resends, as history, a response not restored.
func TestLiteralMarkerDoesNotPointToSomeoneElse(t *testing.T) {
	for _, literal := range []string{"[EMAIL_1]", "[email 1]"} {
		s := newService(t, "application/json", echo)
		in := `[{"content":"Avisei ` + literal + `"},{"content":"agora bia@x.com"}]`
		got, _ := send(t, &protect.Transport{}, context.Background(), s.URL, "application/json", in)
		if want := `[{"content":"Avisei ` + literal + `"},{"content":"agora [EMAIL_2]"}]`; s.received[0] != want {
			t.Errorf("service got %s, want %s", s.received[0], want)
		}
		if got != in {
			t.Errorf("application got %s", got)
		}
	}
}

func TestCompressedResponseIsRestored(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			io.WriteString(w, "[EMAIL_1]")
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		z := gzip.NewWriter(w)
		io.WriteString(z, "[EMAIL_1]")
		z.Close()
	}))
	defer s.Close()
	req, _ := http.NewRequest("POST", s.URL, strings.NewReader("a@b.com"))
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := (&protect.Transport{}).RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if b, _ := io.ReadAll(resp.Body); string(b) != "a@b.com" {
		t.Errorf("application got %q", b)
	}
}

func TestToolArgumentsWithoutBrackets(t *testing.T) {
	s := newService(t, "application/json", func(string) string {
		return `{"tool_calls":[{"function":{"arguments":"{\"cpf\":\"CPF_1\"}"}}]}`
	})
	got, err := send(t, &protect.Transport{}, context.Background(), s.URL, "application/json", `{"content":"529.982.247-25"}`)
	if want := `{"tool_calls":[{"function":{"arguments":"{\"cpf\":\"529.982.247-25\"}"}}]}`; err != nil || got != want {
		t.Errorf("got %q, error %v, want %q", got, err, want)
	}
}

// Signatures and embedded files are Base64. A piece that looks like a CNPJ must
// not be replaced, or the service refuses the request.
func TestEncodedValuesPassIntact(t *testing.T) {
	encoded := strings.Repeat("aB3x", 20) + "/11222333000181+"
	long := strings.Repeat("aB3x", 300) + "/11222333000181+"
	s := newService(t, "text/plain", func(string) string { return "" })
	for _, body := range []string{
		`{"type":"thinking","signature":"` + encoded + `"}`,
		`{"type":"redacted_thinking","data":"` + encoded + `"}`,
		`{"thoughtSignature":"` + encoded + `ab=="}`,
		`{"image_url":{"url":"data:image/png;base64,` + encoded + `"}}`,
		`{"images":["` + long + `"]}`,
	} {
		send(t, &protect.Transport{}, context.Background(), s.URL, "application/json", body)
		if got := s.received[len(s.received)-1]; got != body {
			t.Errorf("sent %q, want %q", got, body)
		}
	}
}

func TestOnlyEncodedValuesPassIntact(t *testing.T) {
	encoded := strings.Repeat("aB3x", 20) + "/11222333000181+"
	s := newService(t, "text/plain", func(string) string { return "" })
	for _, body := range []string{
		`{"signature":"Ana, CNPJ 11222333000181"}`,
		`{"signature":"11222333000181"}`,
		`{"signature":"` + strings.Repeat("aB3x ", 20) + `/11222333000181+"}`,
		`{"content":"` + encoded + `"}`,
		`{"content":"data:image/png;base64,` + encoded + ` 11222333000181"}`,
		`{"url":"data:image/png;name=11222333000181.png;base64,` + strings.Repeat("aB3x", 20) + `"}`,
		`{"content":"` + strings.Repeat("contrato/", 200) + `11222333000181"}`,
	} {
		send(t, &protect.Transport{}, context.Background(), s.URL, "application/json", body)
		if got := s.received[len(s.received)-1]; strings.Contains(got, "11222333000181") {
			t.Errorf("leaked: %q", got)
		}
	}
}

// echoBase answers each request with its own body, like an AI that repeats it.
type echoBase struct{ sent func([]byte) }

func (b echoBase) RoundTrip(req *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	if b.sent != nil {
		b.sent(body)
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(bytes.NewReader(body)), Request: req}, nil
}

func echoJSON(t *testing.T, tr http.RoundTripper, ctx context.Context, body []byte) []byte {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, "POST", "http://ai.test/", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Error(err)
		return nil
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Error(err)
	}
	return out
}

// Users share the http.Client, each with a session. Nobody sees another's data.
func TestConcurrentConversationsAreIsolated(t *testing.T) {
	tr := &protect.Transport{Base: echoBase{sent: func(b []byte) {
		if bytes.Contains(b, []byte("@")) {
			t.Errorf("sent unprotected: %s", b)
		}
	}}}
	var wg sync.WaitGroup
	for u := 0; u < 8; u++ {
		ctx := protect.WithSession(context.Background(), anonimiza.NewSession())
		for g := 0; g < 2; g++ { // each user makes simultaneous requests
			wg.Add(1)
			go func(u, g int) {
				defer wg.Done()
				for i := 0; i < 25; i++ {
					body := fmt.Sprintf(`{"input":"u%d-%d-%d@x.com"}`, u, g, i)
					if got := echoJSON(t, tr, ctx, []byte(body)); string(got) != body {
						t.Errorf("got %s, want %s", got, body)
					}
				}
			}(u, g)
		}
	}
	wg.Wait()
}

func FuzzJSONRoundTrip(f *testing.F) {
	f.Add("content", "CPF 529.982.247-25 [CPF_1]", `C:\ana@x.com`)
	f.Add("nome", "Zuleica Prado", "CPF_1")
	f.Fuzz(func(t *testing.T, key, first, second string) {
		for _, s := range []string{first, second} {
			// Text with JSON inside may come back with other escapes.
			if s = strings.TrimSpace(s); strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
				t.Skip()
			}
		}
		body, err := json.Marshal([]any{map[string]string{key: first}, second})
		if err != nil {
			t.Fatal(err)
		}
		var want, got any
		if err := json.Unmarshal(body, &want); err != nil {
			t.Fatal(err)
		}
		out := echoJSON(t, &protect.Transport{Base: echoBase{}, NewSession: contextSession}, context.Background(), body)
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatalf("%s became invalid: %s", body, out)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("sent %s, got back %s", body, out)
		}
	})
}
