package providers_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/elencio-dev/anonimiza"
	"github.com/elencio-dev/anonimiza/protect"
	"github.com/elencio-dev/anonimiza/protect/providers"
)

func quote(s string) string { b, _ := json.Marshal(s); return string(b) }

func pieces(s string, size int) []string {
	var all []string
	r := []rune(s)
	for len(r) > size {
		all = append(all, string(r[:size]))
		r = r[size:]
	}
	return append(all, string(r))
}

// format writes an answer and the arguments of a tool as a service would, and reads
// them back as its client would.
type format struct {
	name, kind string
	write      func(answer, arguments []string) string
	read       func(event map[string]any) (answer, arguments string)
}

func get(v any, path ...any) any {
	for _, p := range path {
		switch p := p.(type) {
		case string:
			o, _ := v.(map[string]any)
			v = o[p]
		case int:
			l, _ := v.([]any)
			if p >= len(l) {
				return nil
			}
			v = l[p]
		}
	}
	return v
}

func str(v any) string { s, _ := v.(string); return s }

func sse(b *strings.Builder, event, format string, args ...any) {
	if event != "" {
		fmt.Fprintf(b, "event: %s\n", event)
	}
	fmt.Fprintf(b, "data: "+format+"\n\n", args...)
}

var formats = []format{
	{"openai", "text/event-stream; charset=utf-8",
		func(answer, arguments []string) string {
			var b strings.Builder
			sse(&b, "", `{"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","content":""},"finish_reason":null}]}`)
			for _, p := range answer {
				sse(&b, "", `{"id":"c1","choices":[{"index":0,"delta":{"content":%s},"finish_reason":null}]}`, quote(p))
			}
			sse(&b, "", `{"id":"c1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"t","type":"function","function":{"name":"f","arguments":""}}]}}]}`)
			for _, p := range arguments {
				sse(&b, "", `{"id":"c1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":%s}}]}}]}`, quote(p))
			}
			sse(&b, "", `{"id":"c1","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`)
			sse(&b, "", `{"id":"c1","choices":[],"usage":{"total_tokens":12345678901234567890}}`)
			sse(&b, "", `[DONE]`)
			return b.String()
		},
		func(e map[string]any) (string, string) {
			delta := get(e, "choices", 0, "delta")
			return str(get(delta, "content")), str(get(delta, "tool_calls", 0, "function", "arguments"))
		}},
	{"openai responses", "text/event-stream",
		func(answer, arguments []string) string {
			var b strings.Builder
			for _, p := range answer {
				sse(&b, "response.output_text.delta", `{"type":"response.output_text.delta","item_id":"m","content_index":0,"delta":%s}`, quote(p))
			}
			sse(&b, "response.output_text.done", `{"type":"response.output_text.done","item_id":"m","content_index":0,"text":%s}`, quote(strings.Join(answer, "")))
			for _, p := range arguments {
				sse(&b, "x", `{"type":"response.function_call_arguments.delta","item_id":"f","delta":%s}`, quote(p))
			}
			sse(&b, "x", `{"type":"response.function_call_arguments.done","item_id":"f","arguments":%s}`, quote(strings.Join(arguments, "")))
			sse(&b, "response.completed", `{"type":"response.completed","response":{"status":"completed"}}`)
			return b.String()
		},
		func(e map[string]any) (string, string) {
			switch e["type"] {
			case "response.output_text.delta":
				return str(e["delta"]), ""
			case "response.function_call_arguments.delta":
				return "", str(e["delta"])
			}
			return "", ""
		}},
	{"anthropic", "text/event-stream",
		func(answer, arguments []string) string {
			var b strings.Builder
			sse(&b, "message_start", `{"type":"message_start","message":{"id":"m","content":[]}}`)
			sse(&b, "content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
			for _, p := range answer {
				sse(&b, "content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%s}}`, quote(p))
			}
			sse(&b, "content_block_stop", `{"type":"content_block_stop","index":0}`)
			for _, p := range arguments {
				sse(&b, "content_block_delta", `{"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":%s}}`, quote(p))
			}
			sse(&b, "content_block_stop", `{"type":"content_block_stop","index":1}`)
			sse(&b, "message_stop", `{"type":"message_stop"}`)
			return b.String()
		},
		func(e map[string]any) (string, string) {
			return str(get(e, "delta", "text")), str(get(e, "delta", "partial_json"))
		}},
	{"gemini", "text/event-stream",
		func(answer, _ []string) string {
			var b strings.Builder
			for i, p := range answer {
				finish := ""
				if i == len(answer)-1 {
					finish = `,"finishReason":"STOP"`
				}
				sse(&b, "", `{"candidates":[{"content":{"parts":[{"text":%s}],"role":"model"}%s}]}`, quote(p), finish)
			}
			return strings.ReplaceAll(b.String(), "\n", "\r\n")
		},
		func(e map[string]any) (string, string) {
			return str(get(e, "candidates", 0, "content", "parts", 0, "text")), ""
		}},
	{"ollama", "application/x-ndjson",
		func(answer, _ []string) string {
			var b strings.Builder
			for _, p := range answer {
				fmt.Fprintf(&b, `{"model":"m","message":{"role":"assistant","content":%s},"done":false}`+"\n", quote(p))
			}
			return b.String() + `{"model":"m","message":{"role":"assistant","content":""},"done":true,"done_reason":"stop"}` + "\n"
		},
		func(e map[string]any) (string, string) { return str(get(e, "message", "content")), "" }},
}

type fixed struct{ kind, body string }

func (f fixed) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		io.Copy(io.Discard, req.Body)
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {f.kind}}, Request: req,
		Body: io.NopCloser(iotest.OneByteReader(strings.NewReader(f.body)))}, nil
}

const question = `{"messages":[{"role":"user","content":"ana@x.com, CPF 529.982.247-25"}]}`

func ask(t *testing.T, base http.RoundTripper) *http.Response {
	t.Helper()
	tr := &protect.Transport{Base: base, Adapters: providers.All()}
	req, _ := http.NewRequest("POST", "http://ai.invalid", strings.NewReader(question))
	req.Header.Set("Content-Type", "application/json")
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func readStream(t *testing.T, f format, body io.Reader) (answer, arguments string) {
	t.Helper()
	lines := bufio.NewScanner(body)
	for lines.Scan() {
		doc := strings.TrimPrefix(lines.Text(), "data: ")
		if doc == "" || doc == "[DONE]" || strings.HasPrefix(doc, "event: ") {
			continue
		}
		var e map[string]any
		if err := json.Unmarshal([]byte(doc), &e); err != nil {
			t.Fatalf("%s: invalid event %q", f.name, doc)
		}
		a, b := f.read(e)
		answer, arguments = answer+a, arguments+b
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	return answer, arguments
}

// The answer is the same whatever the pieces in which it arrives.
func TestStreams(t *testing.T) {
	const (
		answer        = "Avisei [EMAIL_1] e \\[CPF\\_1\\], não [EMAIL_9]. Fim: CPF_1"
		wantAnswer    = "Avisei ana@x.com e 529.982.247-25, não [EMAIL_9]. Fim: 529.982.247-25"
		arguments     = `{"to":"[EMAIL_1]","n":1.50}`
		wantArguments = `{"to":"ana@x.com","n":1.50}`
	)
	for _, f := range formats {
		for size := 1; size <= len(answer); size++ {
			body := f.write(pieces(answer, size), pieces(arguments, size))
			resp := ask(t, fixed{f.kind, body})
			gotAnswer, gotArguments := readStream(t, f, resp.Body)
			if gotAnswer != wantAnswer {
				t.Errorf("%s in pieces of %d: got %q", f.name, size, gotAnswer)
			}
			if gotArguments != wantArguments && gotArguments != "" || gotArguments == "" && strings.Contains(body, "partial_json") {
				t.Errorf("%s in pieces of %d: arguments %q", f.name, size, gotArguments)
			}
		}
	}
}

func TestStreamKeepsWhatItDoesNotChange(t *testing.T) {
	body := ": comment\n\nid: 7\nevent: ping\ndata: {\"type\": \"ping\",  \"n\": 1.0}\n\ndata: not json\n\n" +
		"data: {\"choices\": [{\"index\": 0, \"delta\": {\"content\": \"olá <b>\"}}], \"n\": 12345678901234567890}\n\ndata: [DONE]\n\n"
	b, err := io.ReadAll(ask(t, fixed{"text/event-stream", body}).Body)
	if err != nil || string(b) != body {
		t.Errorf("error %v, got\n%s", err, b)
	}
}

// Full texts, such as the ones in "done" events, are restored too.
func TestUnknownEventsAreRestored(t *testing.T) {
	b, _ := io.ReadAll(ask(t, fixed{"text/event-stream", "data: {\"novo\":\"[EMAIL_1]\"}\n\ndata: [\"[EMAIL_1]\"]\n\n"}).Body)
	if want := "data: {\"novo\":\"ana@x.com\"}\n\ndata: [\"ana@x.com\"]\n\n"; string(b) != want {
		t.Errorf("got %s", b)
	}
}

// Some services send tool calls complete, next to a text.
func TestCompleteToolCalls(t *testing.T) {
	b, _ := io.ReadAll(ask(t, fixed{"application/x-ndjson",
		`{"message":{"content":"","tool_calls":[{"function":{"arguments":{"to":"[EMAIL_1]"}}}]},"done":false}` + "\n"}).Body)
	if want := `{"done":false,"message":{"content":"","tool_calls":[{"function":{"arguments":{"to":"ana@x.com"}}}]}}` + "\n"; string(b) != want {
		t.Errorf("got %s", b)
	}
}

// What was held back is written in a new event, which must not repeat a tool call.
func TestToolCallsAreNotRepeated(t *testing.T) {
	b, _ := io.ReadAll(ask(t, fixed{"text/event-stream",
		`data: {"candidates":[{"content":{"parts":[{"text":"EMAIL_1"},{"functionCall":{"name":"f","args":{"to":"[EMAIL_1]"}}}]}}]}` + "\n\n" +
			`data: {"candidates":[{"finishReason":"STOP"}]}` + "\n\n"}).Body)
	want := `data: {"candidates":[{"content":{"parts":[{"text":""},{"functionCall":{"args":{"to":"ana@x.com"},"name":"f"}}]}}]}` + "\n\n" +
		`data: {"candidates":[{"content":{"parts":[{"text":"ana@x.com"}]}}]}` + "\n\n" +
		`data: {"candidates":[{"finishReason":"STOP"}]}` + "\n\n"
	if string(b) != want {
		t.Errorf("got\n%s", b)
	}
}

func TestLegacyCompletions(t *testing.T) {
	event := `data: {"choices":[{"index":0,"text":%q}]}` + "\n\n"
	b, _ := io.ReadAll(ask(t, fixed{"text/event-stream", fmt.Sprintf(event+event, "oi [CPF", "_1]")}).Body)
	if want := fmt.Sprintf(event+event, "oi ", "529.982.247-25"); string(b) != want {
		t.Errorf("got %s", b)
	}
}

func TestInterleavedTexts(t *testing.T) {
	event := `data: {"choices":[{"delta":{"content":%[2]q},"index":%[1]d}]}` + "\n\n"
	stream := func(first, second, third, fourth string) string {
		return fmt.Sprintf(event, 0, first) + fmt.Sprintf(event, 1, second) + fmt.Sprintf(event, 0, third) + fmt.Sprintf(event, 1, fourth)
	}
	body := stream("[EMA", "[CP", "IL_1]", "F_1]")
	b, _ := io.ReadAll(ask(t, fixed{"text/event-stream", body}).Body)
	if want := stream("", "", "ana@x.com", "529.982.247-25"); string(b) != want {
		t.Errorf("got\n%s", b)
	}
}

// An interrupted response gives what arrived and the error.
func TestInterruptedStream(t *testing.T) {
	broken := roundTripper(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(io.MultiReader(
			strings.NewReader(`data: {"choices":[{"index":0,"delta":{"content":"oi [EMAIL"}}]}`+"\n\ndata: {\"cho"), iotest.ErrReader(io.ErrUnexpectedEOF)))}, nil
	})
	b, err := io.ReadAll(ask(t, broken).Body)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("error %v", err)
	}
	if !strings.Contains(string(b), `"content":"oi "`) || !strings.Contains(string(b), `"content":"[EMAIL"`) {
		t.Errorf("got\n%s", b)
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Events must be delivered as they arrive, and not only at the end.
func TestStreamDoesNotWaitForTheEnd(t *testing.T) {
	next := make(chan string)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "text/event-stream")
		for e := range next {
			fmt.Fprintf(w, `data: {"choices":[{"index":0,"delta":{"content":%q}}]}`+"\n\n", e)
			w.(http.Flusher).Flush()
		}
	}))
	defer s.Close()
	client := &http.Client{Transport: &protect.Transport{Adapters: providers.All()}, Timeout: 10 * time.Second}
	go func() { next <- "ana [EMAIL_1]" }()
	resp, err := client.Post(s.URL, "application/json", strings.NewReader(question))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lines := bufio.NewReader(resp.Body)
	first, err := lines.ReadString('\n')
	if err != nil || !strings.Contains(first, "ana@x.com") {
		t.Errorf("got %q, error %v", first, err)
	}
	close(next)
}

func TestClient(t *testing.T) {
	const reply = "Anotado, [NOME_1]."
	q := providers.Request{Model: "m-1", System: "Seja breve.", MaxTokens: 50, Messages: []providers.Message{
		{Role: providers.User, Text: "Sou o cliente Zuleica Prado"}, {Role: providers.Assistant, Text: "Olá, Zuleica Prado"}, {Role: providers.User, Text: "Anote"},
	}}
	for _, c := range []struct {
		name     string
		provider func(url string) providers.Provider
		path     string
		header   [2]string
		sent     string
		answer   string
		finish   string
	}{
		{"openai", func(u string) providers.Provider { return providers.OpenAI("k", u+"/") }, "/chat/completions", [2]string{"Authorization", "Bearer k"},
			`{"model":"m-1","messages":[{"role":"system","content":"Seja breve."},{"role":"user","content":"Sou o cliente [NOME_1]"},{"role":"assistant","content":"Olá, [NOME_1]"},{"role":"user","content":"Anote"}],"max_completion_tokens":50}`,
			`{"choices":[{"message":{"role":"assistant","content":%s,"refusal":null},"finish_reason":"stop"}]}`, "stop"},
		{"anthropic", func(u string) providers.Provider { return providers.Anthropic("k", u) }, "/v1/messages", [2]string{"X-Api-Key", "k"},
			`{"model":"m-1","system":"Seja breve.","messages":[{"role":"user","content":"Sou o cliente [NOME_1]"},{"role":"assistant","content":"Olá, [NOME_1]"},{"role":"user","content":"Anote"}],"max_tokens":50}`,
			`{"content":[{"type":"thinking","thinking":"x"},{"type":"text","text":%s}],"stop_reason":"end_turn"}`, "end_turn"},
		{"gemini", func(u string) providers.Provider { return providers.Gemini("k", u) }, "/models/m-1:generateContent", [2]string{"X-Goog-Api-Key", "k"},
			`{"systemInstruction":{"parts":[{"text":"Seja breve."}]},"contents":[{"role":"user","parts":[{"text":"Sou o cliente [NOME_1]"}]},{"role":"model","parts":[{"text":"Olá, [NOME_1]"}]},{"role":"user","parts":[{"text":"Anote"}]}],"generationConfig":{"maxOutputTokens":50}}`,
			`{"candidates":[{"content":{"parts":[{"text":"hm","thought":true},{"text":%s}]},"finishReason":"STOP"}]}`, "STOP"},
		{"ollama", providers.Ollama, "/api/chat", [2]string{"Content-Type", "application/json"},
			`{"messages":[{"role":"system","content":"Seja breve."},{"role":"user","content":"Sou o cliente [NOME_1]"},{"role":"assistant","content":"Olá, [NOME_1]"},{"role":"user","content":"Anote"}],"model":"m-1","options":{"num_predict":50},"stream":false}`,
			`{"message":{"role":"assistant","content":%s},"done":true,"done_reason":"stop"}`, "stop"},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, answer := 200, fmt.Sprintf(c.answer, quote(reply))
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				if string(b) != c.sent || r.URL.Path != c.path || r.Header.Get(c.header[0]) != c.header[1] {
					t.Errorf("service got %s %v\n%s\nwant\n%s", r.URL.Path, r.Header, b, c.sent)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				io.WriteString(w, answer)
			}))
			defer s.Close()
			client := &providers.Client{Provider: c.provider(s.URL), Transport: &protect.Transport{
				NewSession: func() *anonimiza.Session { return anonimiza.NewSession(anonimiza.WithContextDetection()) }}}
			got, err := client.Send(context.Background(), q)
			if want := (providers.Response{Text: "Anotado, Zuleica Prado.", Finish: c.finish}); err != nil || got != want {
				t.Errorf("got %+v, error %v", got, err)
			}

			status, answer = 429, `{"error":"[NOME_1]"}`
			_, err = client.Send(context.Background(), q)
			var se *providers.StatusError
			if !errors.As(err, &se) || se.Status != 429 || strings.Contains(err.Error(), "NOME") {
				t.Errorf("error %v", err)
			}
			for _, answer = range []string{`{}`, `<html>`, ``} {
				status = 200
				if _, err := client.Send(context.Background(), q); err == nil {
					t.Errorf("accepted the answer %q", answer)
				}
			}
			if log := fmt.Sprintf("%v %+v %#v", client.Provider, *client, client.Provider); strings.Contains(log, "Bearer") {
				t.Errorf("key in %s", log)
			}
		})
	}
	if _, err := (&providers.Client{}).Send(context.Background(), q); err == nil {
		t.Error("accepted a client without provider")
	}
}

// Some servers send an empty reason in every event, which does not end the answer.
func TestEmptyFinishReason(t *testing.T) {
	const openAI, gemini = `{"choices":[{"index":%d,"delta":{"content":%s},"finish_reason":%q}]}`, `{"candidates":[{"index":%d,"content":{"parts":[{"text":%s}]},"finishReason":%q}]}`
	for name, event := range map[string]string{"OpenAI": openAI, "Gemini": gemini} {
		service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, piece := range []string{"[CPF", "_1", "]"} {
				for index := 0; index < 2; index++ { // two answers at the same time
					fmt.Fprintf(w, "data: "+event+"\n\n", index, quote(piece), "")
				}
			}
			for index := 0; index < 2; index++ {
				fmt.Fprintf(w, "data: "+event+"\n\n", index, quote(""), "stop")
			}
		}))
		client := &http.Client{Transport: &protect.Transport{Adapters: providers.All()}}
		resp, err := client.Post(service.URL+"/v1/chat/completions", "application/json", strings.NewReader(`{"input":"CPF 529.982.247-25"}`))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		service.Close()
		if strings.Count(string(b), "529.982.247-25") != 2 {
			t.Errorf("%s: %s", name, b)
		}
	}
}
