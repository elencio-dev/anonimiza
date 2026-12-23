package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type buffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *buffer) Write(p []byte) (int, error) { b.mu.Lock(); defer b.mu.Unlock(); return b.b.Write(p) }
func (b *buffer) String() string              { b.mu.Lock(); defer b.mu.Unlock(); return b.b.String() }

func start(t *testing.T, args ...string) (address string, logs *buffer) {
	t.Helper()
	ctx, stop := context.WithCancel(context.Background())
	output, logs := &buffer{}, &buffer{}
	done := make(chan int)
	go func() { done <- run(ctx, append(args, "-listen", "127.0.0.1:0"), output, logs) }()
	t.Cleanup(func() {
		stop()
		if code := <-done; code != 0 {
			t.Errorf("exit code %d: %s", code, logs)
		}
	})
	for i := 0; i < 500; i++ {
		if m := regexp.MustCompile(`http://127\.0\.0\.1:\d+`).FindString(output.String()); m != "" {
			return m, logs
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the proxy did not start")
	return "", nil
}

func TestProxy(t *testing.T) {
	var got *http.Request
	var body string
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got, body = r, string(b)
		if r.URL.Path == "/api/v1/stream" {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, `data: {"choices":[{"index":0,"delta":{"content":"oi [NOM"}}]}`+"\n\n"+
				`data: {"choices":[{"index":0,"delta":{"content":"E_1]"}}]}`+"\n\ndata: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"text":"oi [NOME_1]"}`)
	}))
	defer service.Close()
	address, logs := start(t, "-to", service.URL+"/api", "-context", "-strict")

	send := func(path, body string, headers ...string) (int, string) {
		req, _ := http.NewRequest("POST", address+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer k")
		for i := 0; i < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}

	const in = `{"messages":[{"role":"user","content":"Sou o cliente Zuleica Prado"}]}`
	if status, out := send("/v1/chat?x=1", in); status != 200 || out != `{"text":"oi Zuleica Prado"}` {
		t.Errorf("%d %s", status, out)
	}
	if got.URL.String() != "/api/v1/chat?x=1" || got.Header.Get("Authorization") != "Bearer k" || "http://"+got.Host != service.URL ||
		got.Header.Get("X-Forwarded-For") != "" || body != `{"messages":[{"role":"user","content":"Sou o cliente [NOME_1]"}]}` {
		t.Errorf("service got %s %s %v\n%s", got.Host, got.URL, got.Header, body)
	}
	if _, out := send("/v1/stream", in); !strings.Contains(out, "Zuleica Prado") || strings.Contains(out, "NOM") {
		t.Errorf("stream: %s", out)
	}
	got = nil
	for name, c := range map[string]struct {
		path, body string
		headers    []string
		status     int
	}{
		"url":     {"/v1/ana@x.com", in, nil, 422},
		"invalid": {"/v1/chat", `{"a`, nil, 422},
		"page":    {"/v1/chat", in, []string{"Origin", "https://exemplo.com"}, 403},
	} {
		if status, out := send(c.path, c.body, c.headers...); status != c.status || strings.Contains(out, "ana@x.com") {
			t.Errorf("%s: %d %s", name, status, out)
		}
	}
	if got != nil {
		t.Error("a refused request was sent")
	}
	if l := logs.String(); !strings.Contains(l, "POST 200 replaced=[NOME:1]") || strings.Contains(l, "Zuleica") || strings.Contains(l, "ana@") {
		t.Errorf("logs: %s", l)
	}
}

func TestServiceThatDoesNotAnswer(t *testing.T) {
	address, logs := start(t, "-to", "http://127.0.0.1:1", "-quiet")
	resp, err := http.Post(address, "text/plain", strings.NewReader("a"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 502 || logs.String() != notLookedFor {
		t.Errorf("%d, logs %q", resp.StatusCode, logs)
	}
}

func TestIncorrectUsage(t *testing.T) {
	for _, args := range [][]string{
		{}, {"-to", "ftp://x"}, {"-to", "x"}, {"-to", "http://u:p@x"}, {"-nada"}, {"-to", "http://x", "extra"}, {"-to", "http://x", "-max-bytes", "0"},
	} {
		if code := run(context.Background(), args, io.Discard, io.Discard); code != 2 {
			t.Errorf("%v: exit code %d", args, code)
		}
	}
	var out bytes.Buffer
	if code := run(context.Background(), []string{"-h"}, &out, io.Discard); code != 0 || out.String() != usage {
		t.Errorf("help: %d %s", code, out.String())
	}
	if code := run(context.Background(), []string{"-to", "http://x", "-listen", "256.0.0.1:1"}, io.Discard, io.Discard); code != 1 {
		t.Errorf("invalid address: exit code %d", code)
	}
}

func TestVersion(t *testing.T) {
	var out bytes.Buffer
	if code := run(context.Background(), []string{"-version"}, &out, io.Discard); code != 0 || !strings.HasPrefix(out.String(), "anonimiza-proxy ") {
		t.Errorf("code %d, output %q", code, out.String())
	}
}

func TestWhatWasNotLookedFor(t *testing.T) {
	if _, logs := start(t, "-to", "http://127.0.0.1:1", "-context"); strings.Contains(logs.String(), notLookedFor) {
		t.Errorf("with context, logs %q", logs)
	}
}

// historyService keeps the last input, as services with previous_response_id do, and
// answers with it.
func historyService(t *testing.T) *httptest.Server {
	var kept string
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Input string }
		json.NewDecoder(r.Body).Decode(&request)
		answer, _ := json.Marshal(kept + request.Input)
		kept = request.Input
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"output":[{"type":"message","content":[{"type":"output_text","text":%s}]}]}`, answer)
	}))
	t.Cleanup(service.Close)
	return service
}

func send(t *testing.T, address, body string) string {
	t.Helper()
	resp, err := http.Post(address+"/v1/responses", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func TestPseudonymsDoNotMixPeople(t *testing.T) {
	t.Setenv("ANONIMIZA_KEY", strings.Repeat("k", 32))
	address, _ := start(t, "-to", historyService(t).URL, "-pseudonyms")
	if a := send(t, address, `{"input":"CPF 529.982.247-25;"}`); !strings.Contains(a, "529.982.247-25") {
		t.Errorf("not restored in the same request: %s", a)
	}
	b := send(t, address, `{"previous_response_id":"r1","input":"CPF 111.444.777-35;"}`)
	if strings.Count(b, "111.444.777-35") != 1 || !strings.Contains(b, "[CPF_") {
		t.Errorf("answer with the data of someone else: %s", b)
	}
}

func TestPseudonymsWithoutValidKey(t *testing.T) {
	for _, key := range []string{"", "too-short"} {
		t.Setenv("ANONIMIZA_KEY", key)
		var errOutput bytes.Buffer
		code := run(context.Background(), []string{"-to", "http://x", "-listen", "127.0.0.1:0", "-pseudonyms"}, io.Discard, &errOutput)
		if code != 1 || !strings.Contains(errOutput.String(), "ANONIMIZA_KEY") || key != "" && strings.Contains(errOutput.String(), key) {
			t.Errorf("code %d, errors %q", code, errOutput.String())
		}
	}
}

func TestHistoryKeptByTheServiceIsRefused(t *testing.T) {
	var received atomic.Int32
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { received.Add(1) }))
	defer service.Close()
	address, logs := start(t, "-to", service.URL)
	for _, body := range []string{
		`{"input":"ana@x.com","previous_response_id":"r-secret"}`, `{"input":"a","conversation":"r-secret"}`, `{"input":"a","conversation":{"id":"r-secret"}}`, `{"conversation":1e999,"previous_response_id":"r-secret"}`,
	} {
		resp, err := http.Post(address, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		answer, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 422 || !strings.Contains(string(answer), "-pseudonyms") {
			t.Errorf("%s: %d %s", body, resp.StatusCode, answer)
		}
	}
	if n := received.Load(); n != 0 {
		t.Errorf("the service received %d requests", n)
	}
	if l := logs.String(); !strings.Contains(l, "-pseudonyms") || strings.Contains(l, "secret") || strings.Contains(l, "ana@") {
		t.Errorf("logs %q", l)
	}
	for _, body := range []string{
		`{"input":"a"}`, `{"previous_response_id":null}`, `{"conversation":""}`, `{"conversation":{}}`, `{"conversation":[]}`, `{"conversation":false}`, `{"conversation":[{"role":"user","content":"oi"}]}`, `{"input":"previous_response_id"}`, `[1]`,
	} {
		if send(t, address, body); received.Swap(0) != 1 {
			t.Errorf("%s: not sent", body)
		}
	}
}

func TestStopWaitsForAnswers(t *testing.T) {
	defer func(d time.Duration) { stopLimit = d }(stopLimit)
	for _, tt := range []struct {
		limit time.Duration
		cut   bool
	}{{10 * time.Second, false}, {50 * time.Millisecond, true}} {
		stopLimit = tt.limit
		started, finish := make(chan bool), make(chan bool)
		service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			io.WriteString(w, "a")
			w.(http.Flusher).Flush()
			started <- true
			<-finish
			io.WriteString(w, "b")
		}))
		ctx, stop := context.WithCancel(context.Background())
		output, logs, done := &buffer{}, &buffer{}, make(chan int, 1)
		go func() {
			done <- run(ctx, []string{"-to", service.URL, "-listen", "127.0.0.1:0", "-context"}, output, logs)
		}()
		var address string
		for address == "" {
			time.Sleep(5 * time.Millisecond)
			address = regexp.MustCompile(`http://127\.0\.0\.1:\d+`).FindString(output.String())
		}
		answer := make(chan string, 1)
		go func() {
			resp, err := http.Get(address)
			if err != nil {
				answer <- ""
				return
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			answer <- string(b)
		}()
		<-started
		stop()
		if !tt.cut {
			time.Sleep(50 * time.Millisecond)
			close(finish)
		}
		if a := <-answer; (a == "ab") == tt.cut {
			t.Errorf("limit %v: answer %q", tt.limit, a)
		}
		if code := <-done; code != 0 || strings.Contains(logs.String(), "stopped before") != tt.cut {
			t.Errorf("limit %v: code %d, logs %q", tt.limit, code, logs)
		}
		if tt.cut {
			close(finish)
		}
		service.Close()
	}
}
