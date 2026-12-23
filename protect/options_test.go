package protect_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/elencio-dev/anonimiza"
	"github.com/elencio-dev/anonimiza/protect"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func notSent(t *testing.T) roundTripper {
	return func(*http.Request) (*http.Response, error) {
		t.Error("the request was sent")
		return nil, errors.New("sent")
	}
}

func post(tr *protect.Transport, url, body string) (*http.Response, error) {
	req, err := http.NewRequest("POST", url, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return tr.RoundTrip(req)
}

func TestStrict(t *testing.T) {
	file := strings.Repeat("aB3/", 20)
	refused := &protect.Transport{Base: notSent(t), Strict: true}
	for _, c := range []struct {
		url, body string
		want      error
	}{
		{"http://x/?email=ana@x.com", "{}", protect.ErrPersonalDataInURL},
		{"http://x/?telefone=1133334444", "{}", protect.ErrPersonalDataInURL},
		{"http://x/clientes/529.982.247-25", "{}", protect.ErrPersonalDataInURL},
		{"http://x/?q=ana@x.com;b=1", "{}", protect.ErrPersonalDataInURL},
		{"http://x/?q=ana%40x.com&b=%zz", "{}", protect.ErrPersonalDataInURL},
		{"http://x/", `{"data":"` + file + `"}`, protect.ErrEmbeddedFile},
		{"http://x/", `{"url":"data:image/png;base64,` + file + `"}`, protect.ErrEmbeddedFile},
		{"http://x/", `{"arguments":"{\"data\":\"` + file + `\"}"}`, protect.ErrEmbeddedFile},
	} {
		_, err := post(refused, c.url, c.body)
		if err != c.want {
			t.Errorf("%s %s: error %v", c.url, c.body, err)
		} else if strings.Contains(err.Error(), "ana@") {
			t.Error("data in the error")
		}
	}

	accepted := &protect.Transport{Base: echoBase{}, Strict: true}
	for _, c := range [][2]string{
		{"http://x/threads/123e4567-e89b-42d3-a456-426614174000?limit=10", "{}"},
		{"http://x/", `{"signature":"` + file + `"}`},
	} {
		if _, err := post(accepted, c[0], c[1]); err != nil {
			t.Errorf("%v: %v", c, err)
		}
	}
	// Without Strict, nothing changes.
	if _, err := post(&protect.Transport{Base: echoBase{}}, "http://x/?email=ana@x.com", `{"data":"`+file+`"}`); err != nil {
		t.Error(err)
	}
}

func TestMaxBytes(t *testing.T) {
	if _, err := post(&protect.Transport{Base: notSent(t), MaxBytes: 10}, "http://x/", `{"a":"1234567890"}`); err != protect.ErrTooLarge {
		t.Errorf("request: %v", err)
	}
	answer := func(kind, body string) *protect.Transport {
		return &protect.Transport{MaxBytes: 10, Base: roundTripper(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(strings.NewReader(body))}, nil
		}), Adapters: []protect.Adapter{func(map[string]any) ([]protect.Fragment, []string) { return nil, nil }}}
	}
	if _, err := post(answer("application/json", `"123456789"`), "http://x/", `{}`); err != protect.ErrTooLarge {
		t.Errorf("response: %v", err)
	}
	if resp, err := post(answer("application/json", `"12345678"`), "http://x/", `{}`); err != nil {
		t.Errorf("response with the exact size: %v", err)
	} else if b, _ := io.ReadAll(resp.Body); string(b) != `"12345678"` {
		t.Errorf("%s", b)
	}
	resp, err := post(answer("text/event-stream", "data: 1\n\ndata: 123456\n\n"), "http://x/", `{}`)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := io.ReadAll(resp.Body); err != protect.ErrTooLarge || string(b) != "data: 1\n\n" {
		t.Errorf("stream: %q, %v", b, err)
	}
}

func TestLargestMaxBytes(t *testing.T) {
	resp, err := post(&protect.Transport{Base: echoBase{}, MaxBytes: math.MaxInt64}, "http://x/", `{"a":"ana@x.com"}`)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := io.ReadAll(resp.Body); string(b) != `{"a":"ana@x.com"}` {
		t.Errorf("got %s", b)
	}
}

// What goes through a WebSocket cannot be examined.
func TestUpgradeIsNotSent(t *testing.T) {
	req, _ := http.NewRequest("GET", "http://x/v1/realtime", nil)
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	if _, err := (&protect.Transport{Base: notSent(t)}).RoundTrip(req); err != protect.ErrNotInspectable {
		t.Errorf("error %v", err)
	}
}

func TestErrorResponsesAreNotRestored(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		io.Copy(w, r.Body)
	}))
	defer s.Close()
	resp, err := post(&protect.Transport{}, s.URL, `{"email":"ana@x.com"}`)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if b, _ := io.ReadAll(resp.Body); string(b) != `{"email":"[EMAIL_1]"}` || resp.StatusCode != 400 {
		t.Errorf("%d %s", resp.StatusCode, b)
	}
}

func TestHeaders(t *testing.T) {
	var got http.Header
	tr := &protect.Transport{Base: roundTripper(func(r *http.Request) (*http.Response, error) {
		got = r.Header.Clone()
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`"[EMAIL_1]"`)), Header: http.Header{
			"Content-Type": {"application/json"}, "Content-Digest": {"x"}, "Content-Length": {"11"}, "X-Request-Id": {"r1"}, "Set-Cookie": {"a", "b"}}}, nil
	})}
	for body, digest := range map[string]string{`"ana@x.com"`: "", `"nada"`: "sha-256=:x:"} {
		req, _ := http.NewRequest("POST", "http://x/", strings.NewReader(body))
		for k, v := range map[string]string{"Content-Type": "application/json", "Authorization": "Bearer k", "X-Custom": "1", "Content-Digest": "sha-256=:x:", "Idempotency-Key": "i"} {
			req.Header.Set(k, v)
		}
		resp, err := tr.RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		if got.Get("Authorization") != "Bearer k" || got.Get("X-Custom") != "1" || got.Get("Idempotency-Key") != "i" || got.Get("Content-Digest") != digest {
			t.Errorf("%s: service got %v", body, got)
		}
		if req.Header.Get("Content-Digest") == "" {
			t.Error("the original request changed")
		}
		if digest == "" && (resp.Header.Get("Content-Digest") != "" || resp.Header.Get("Content-Length") != "") {
			t.Errorf("headers of the old body: %v", resp.Header)
		}
		if resp.Header.Get("X-Request-Id") != "r1" || len(resp.Header["Set-Cookie"]) != 2 {
			t.Errorf("application got %v", resp.Header)
		}
	}
}

func TestAudit(t *testing.T) {
	var events []protect.Event
	tr := &protect.Transport{Base: echoBase{}, Strict: true, Audit: func(e protect.Event) { events = append(events, e) }}
	post(tr, "http://ia.exemplo/v1?chave=1", `{"a":"ana@x.com e bia@x.com, CPF 529.982.247-25"}`)
	post(tr, "http://ia.exemplo/ana@x.com", `{}`)
	if len(events) != 2 {
		t.Fatalf("%d events", len(events))
	}
	e := events[0]
	if e.Host != "ia.exemplo" || e.Method != "POST" || e.Status != 200 || !e.Restored || e.Err != nil || e.Duration <= 0 ||
		e.Counts[anonimiza.Email] != 2 || e.Counts[anonimiza.CPF] != 1 {
		t.Errorf("%+v", e)
	}
	if e = events[1]; e.Status != 0 || e.Restored || e.Err != protect.ErrPersonalDataInURL {
		t.Errorf("%+v", e)
	}
	if log := fmt.Sprintf("%+v", events); strings.Contains(log, "@x.com") || strings.Contains(log, "529") {
		t.Errorf("personal data in %s", log)
	}
}

func TestMiddleware(t *testing.T) {
	store := anonimiza.NewStore(time.Hour)
	var mu sync.Mutex
	var sent []string
	client := &http.Client{Transport: &protect.Transport{Base: roundTripper(func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		sent = append(sent, string(b))
		mu.Unlock()
		// The service tries to get the first e-mail of whoever asks.
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/plain"}}, Body: io.NopCloser(strings.NewReader("[EMAIL_1]"))}, nil
	})}}
	var temporary *anonimiza.Session
	app := protect.Middleware(store, func(r *http.Request) string { return r.Header.Get("X-User") })(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-User") == "" {
				temporary = protect.SessionFrom(r.Context())
			}
			req, _ := http.NewRequestWithContext(r.Context(), "POST", "http://ia", r.Body)
			req.Header.Set("Content-Type", "text/plain")
			resp, err := client.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			io.Copy(w, resp.Body)
		}))
	call := func(user, body string) string {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		r.Header.Set("X-User", user)
		app.ServeHTTP(w, r)
		return w.Body.String()
	}
	for _, c := range [][3]string{
		{"ana", "ana@x.com", "ana@x.com"}, {"bia", "bia@x.com", "bia@x.com"},
		{"ana", "oi", "ana@x.com"}, {"", "eva@x.com", "eva@x.com"}, {"", "oi", "[EMAIL_1]"},
	} {
		if got := call(c[0], c[1]); got != c[2] {
			t.Errorf("user %q sent %q: got %q, want %q", c[0], c[1], got, c[2])
		}
	}
	if store.Len() != 2 {
		t.Errorf("%d sessions", store.Len())
	}
	if got := temporary.Restore("[EMAIL_1]"); got != "[EMAIL_1]" {
		t.Errorf("the temporary session was not discarded: %q", got)
	}
	if all := strings.Join(sent, ""); strings.Contains(all, "@") {
		t.Errorf("service got %s", all)
	}
	if protect.SessionFrom(context.Background()) != nil {
		t.Error("session without WithSession")
	}
}
