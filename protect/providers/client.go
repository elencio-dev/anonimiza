package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/elencio-dev/anonimiza/protect"
)

// Role is who wrote a message.
type Role string

const (
	User      Role = "user"
	Assistant Role = "assistant"
)

// Message is one turn of a conversation.
type Message struct {
	Role Role
	Text string
}

// Request is a question to any of the services.
type Request struct {
	Model     string
	System    string // instructions, optional
	Messages  []Message
	MaxTokens int // of the answer. If zero, the service decides, except Anthropic's, which gets 4096.
}

// Response is the answer of any of the services.
type Response struct {
	Text string
	// Finish is why the answer ended, in the words of the service, such as "stop",
	// "end_turn" or "length". The answer may be incomplete or have been refused.
	Finish string
}

// StatusError reports an answer with an error status. It does not have the body, which
// may repeat what was sent.
type StatusError struct{ Status int }

func (e *StatusError) Error() string {
	return fmt.Sprintf("providers: the service answered %d %s", e.Status, http.StatusText(e.Status))
}

// Provider is how to talk to a service. Use one of the functions that return it.
type Provider struct {
	name    string
	baseURL string
	headers map[string]string
	path    func(Request) string
	body    func(Request) any
	answer  func(io.Reader) (Response, error)
}

// Client sends questions with their personal data protected.
type Client struct {
	Provider Provider
	// Transport protects the requests. If nil, a zero protect.Transport is used.
	Transport *protect.Transport
}

// Send sends a question and waits for the complete answer. Use protect.WithSession in
// the context to keep the same markers in a conversation.
func (c *Client) Send(ctx context.Context, q Request) (Response, error) {
	if c.Provider.path == nil {
		return Response{}, errors.New("providers: Client without Provider")
	}
	body, err := json.Marshal(c.Provider.body(q))
	if err != nil {
		return Response{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Provider.baseURL+c.Provider.path(q), bytes.NewReader(body))
	if err != nil {
		return Response{}, errors.New("providers: invalid service address")
	}
	req.Header.Set("Content-Type", "application/json")
	for name, value := range c.Provider.headers {
		req.Header.Set(name, value)
	}
	transport := c.Transport
	if transport == nil {
		transport = &protect.Transport{}
	}
	client := http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse // the key must not follow to another address
	}}
	resp, err := client.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Response{}, &StatusError{resp.StatusCode}
	}
	answer, err := c.Provider.answer(resp.Body)
	if err != nil {
		return Response{}, fmt.Errorf("providers: %s sent an unexpected answer", c.Provider.name)
	}
	return answer, nil
}

// Format keeps the key out of logs.
func (p Provider) Format(f fmt.State, _ rune) { fmt.Fprintf(f, "providers.Provider(%s)", p.name) }

func base(custom, standard string) string {
	if custom == "" {
		custom = standard
	}
	return strings.TrimRight(custom, "/")
}

type turn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func turns(q Request, withSystem bool) []turn {
	var all []turn
	if withSystem && q.System != "" {
		all = append(all, turn{"system", q.System})
	}
	for _, m := range q.Messages {
		all = append(all, turn{string(m.Role), m.Text})
	}
	return all
}

var errNoAnswer = errors.New("no answer")

// OpenAI returns the Chat Completions API. Give baseURL to use a compatible server,
// such as http://localhost:11434/v1, or leave it empty.
func OpenAI(key, baseURL string) Provider {
	p := Provider{name: "OpenAI", baseURL: base(baseURL, "https://api.openai.com/v1"), headers: map[string]string{}}
	if key != "" { // local servers do not need one
		p.headers["Authorization"] = "Bearer " + key
	}
	p.path = func(Request) string { return "/chat/completions" }
	p.body = func(q Request) any {
		return struct {
			Model     string `json:"model"`
			Messages  []turn `json:"messages"`
			MaxTokens int    `json:"max_completion_tokens,omitempty"`
		}{q.Model, turns(q, true), q.MaxTokens}
	}
	p.answer = func(r io.Reader) (Response, error) {
		var a struct {
			Choices []struct {
				Message struct{ Content, Refusal string }
				Finish  string `json:"finish_reason"`
			}
		}
		if err := json.NewDecoder(r).Decode(&a); err != nil {
			return Response{}, err
		}
		if len(a.Choices) == 0 {
			return Response{}, errNoAnswer
		}
		c := a.Choices[0]
		return Response{c.Message.Content + c.Message.Refusal, c.Finish}, nil
	}
	return p
}

// Anthropic returns the Messages API.
func Anthropic(key, baseURL string) Provider {
	return Provider{
		name: "Anthropic", baseURL: base(baseURL, "https://api.anthropic.com"),
		headers: map[string]string{"X-Api-Key": key, "Anthropic-Version": "2023-06-01"},
		path:    func(Request) string { return "/v1/messages" },
		body: func(q Request) any {
			if q.MaxTokens == 0 {
				q.MaxTokens = 4096 // the service requires it
			}
			return struct {
				Model     string `json:"model"`
				System    string `json:"system,omitempty"`
				Messages  []turn `json:"messages"`
				MaxTokens int    `json:"max_tokens"`
			}{q.Model, q.System, turns(q, false), q.MaxTokens}
		},
		answer: func(r io.Reader) (Response, error) {
			var a struct {
				Content []struct{ Type, Text string }
				Finish  string `json:"stop_reason"`
			}
			if err := json.NewDecoder(r).Decode(&a); err != nil {
				return Response{}, err
			}
			if a.Finish == "" {
				return Response{}, errNoAnswer
			}
			var text strings.Builder
			for _, c := range a.Content {
				text.WriteString(c.Text) // empty in blocks of other types
			}
			return Response{text.String(), a.Finish}, nil
		},
	}
}

// Gemini returns the generateContent API.
func Gemini(key, baseURL string) Provider {
	type part struct {
		Text    string `json:"text"`
		Thought bool   `json:"thought,omitempty"`
	}
	type content struct {
		Role  string `json:"role,omitempty"`
		Parts []part `json:"parts"`
	}
	return Provider{
		name: "Gemini", baseURL: base(baseURL, "https://generativelanguage.googleapis.com/v1beta"),
		headers: map[string]string{"X-Goog-Api-Key": key},
		path:    func(q Request) string { return "/models/" + url.PathEscape(q.Model) + ":generateContent" },
		body: func(q Request) any {
			var b struct {
				System   *content       `json:"systemInstruction,omitempty"`
				Contents []content      `json:"contents"`
				Config   map[string]int `json:"generationConfig,omitempty"`
			}
			if q.System != "" {
				b.System = &content{Parts: []part{{Text: q.System}}}
			}
			for _, m := range q.Messages {
				role := string(m.Role)
				if m.Role == Assistant {
					role = "model"
				}
				b.Contents = append(b.Contents, content{role, []part{{Text: m.Text}}})
			}
			if q.MaxTokens > 0 {
				b.Config = map[string]int{"maxOutputTokens": q.MaxTokens}
			}
			return b
		},
		answer: func(r io.Reader) (Response, error) {
			var a struct {
				Candidates []struct {
					Content content
					Finish  string `json:"finishReason"`
				}
			}
			if err := json.NewDecoder(r).Decode(&a); err != nil {
				return Response{}, err
			}
			if len(a.Candidates) == 0 {
				return Response{}, errNoAnswer
			}
			var text strings.Builder
			for _, p := range a.Candidates[0].Content.Parts {
				if !p.Thought {
					text.WriteString(p.Text)
				}
			}
			return Response{text.String(), a.Candidates[0].Finish}, nil
		},
	}
}

// Ollama returns the API of a local Ollama, by default at http://localhost:11434.
func Ollama(baseURL string) Provider {
	return Provider{
		name: "Ollama", baseURL: base(baseURL, "http://localhost:11434"),
		path: func(Request) string { return "/api/chat" },
		body: func(q Request) any {
			b := map[string]any{"model": q.Model, "messages": turns(q, true), "stream": false}
			if q.MaxTokens > 0 {
				b["options"] = map[string]int{"num_predict": q.MaxTokens}
			}
			return b
		},
		answer: func(r io.Reader) (Response, error) {
			var a struct {
				Message *struct{ Content string }
				Finish  string `json:"done_reason"`
			}
			if err := json.NewDecoder(r).Decode(&a); err != nil {
				return Response{}, err
			}
			if a.Message == nil {
				return Response{}, errNoAnswer
			}
			return Response{a.Message.Content, a.Finish}, nil
		},
	}
}
