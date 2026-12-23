package protecao_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/seu-usuario/anonimiza"
	"github.com/seu-usuario/anonimiza/protecao"
)

// servico imita uma API externa: guarda o que recebeu e responde com responder.
type servico struct {
	*httptest.Server
	recebidos []string
}

func novoServico(t *testing.T, tipo string, responder func(corpo string) string) *servico {
	t.Helper()
	s := &servico{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.ContentLength != int64(len(b)) {
			t.Errorf("Content-Length %d para um corpo de %d bytes", r.ContentLength, len(b))
		}
		s.recebidos = append(s.recebidos, string(b))
		w.Header().Set("Content-Type", tipo)
		io.WriteString(w, responder(string(b)))
	}))
	t.Cleanup(s.Close)
	return s
}

func eco(corpo string) string { return corpo }

func enviar(t *testing.T, tr *protecao.Transporte, ctx context.Context, url, tipo, corpo string) (string, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", tipo)
	resp, err := (&http.Client{Transport: tr}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}

func TestServicoNaoRecebeDadosEAplicacaoRecebeOriginais(t *testing.T) {
	s := novoServico(t, "application/json; charset=utf-8", func(string) string {
		return `{"content":[{"text":"Avisei <[EMAIL_1]> \u0026 [CPF_1]"}]}`
	})
	in := `{ "model": "x-1", "temperature": 0.70, "messages": [{"role":"user","content":"CPF 529.982.247-25,\n\"ana@x.com\""}] }`
	got, err := enviar(t, &protecao.Transporte{}, context.Background(), s.URL, "application/json", in)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{ "model": "x-1", "temperature": 0.70, "messages": [{"role":"user","content":"CPF [CPF_1],\n\"[EMAIL_1]\""}] }`; s.recebidos[0] != want {
		t.Errorf("serviço recebeu\n%s\nqueria\n%s", s.recebidos[0], want)
	}
	if want := `{"content":[{"text":"Avisei <ana@x.com> & 529.982.247-25"}]}`; got != want {
		t.Errorf("aplicação recebeu %s, queria %s", got, want)
	}
}

func TestNumerosEChavesDoJSONSaoProtegidos(t *testing.T) {
	s := novoServico(t, "application/json", eco)
	got, err := enviar(t, &protecao.Transporte{}, context.Background(), s.URL, "application/json",
		`{"cpf":52998224725,"ana@x.com":true,"n":-1.5e3}`)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"cpf":"[CPF_1]","[EMAIL_1]":true,"n":-1.5e3}`; s.recebidos[0] != want {
		t.Errorf("serviço recebeu %s, queria %s", s.recebidos[0], want)
	}
	if want := `{"cpf":"52998224725","ana@x.com":true,"n":-1.5e3}`; got != want {
		t.Errorf("aplicação recebeu %s, queria %s", got, want)
	}
}

func TestTextoSimples(t *testing.T) {
	s := novoServico(t, "text/plain", eco)
	got, err := enviar(t, &protecao.Transporte{}, context.Background(), s.URL, "text/plain", "ana@x.com")
	if err != nil || got != "ana@x.com" || s.recebidos[0] != "[EMAIL_1]" {
		t.Errorf("recebido %q, devolvido %q, erro %v", s.recebidos, got, err)
	}
}

func TestPedidoNaoInspecionavelNaoSai(t *testing.T) {
	for _, c := range []struct{ tipo, codificacao, corpo string }{
		{"multipart/form-data; boundary=x", "", "ana@x.com"},
		{"application/octet-stream", "", "ana@x.com"},
		{"", "", "ana@x.com"},
		{"application/json", "", `{"a":"ana@x.com"`},
		{"application/json", "gzip", `{"a":"ana@x.com"}`},
	} {
		s := novoServico(t, "application/json", eco)
		req, _ := http.NewRequest("POST", s.URL, strings.NewReader(c.corpo))
		req.Header.Set("Content-Type", c.tipo)
		if c.codificacao != "" {
			req.Header.Set("Content-Encoding", c.codificacao)
		}
		_, err := (&http.Client{Transport: &protecao.Transporte{}}).Do(req)
		if !errors.Is(err, protecao.ErrNaoInspecionavel) || len(s.recebidos) != 0 {
			t.Errorf("%+v: erro %v, serviço recebeu %q", c, err, s.recebidos)
		}
		if err != nil && strings.Contains(err.Error(), "ana@x.com") {
			t.Errorf("erro expõe o dado: %v", err)
		}
	}
}

func TestPedidosSemSessaoFicamIsolados(t *testing.T) {
	s := novoServico(t, "text/plain", func(string) string { return "[EMAIL_1]" })
	tr := &protecao.Transporte{}
	enviar(t, tr, context.Background(), s.URL, "text/plain", "ana@x.com")
	got, _ := enviar(t, tr, context.Background(), s.URL, "text/plain", "quem escreveu antes?")
	if got != "[EMAIL_1]" {
		t.Errorf("um pedido recebeu dados de outro: %q", got)
	}
}

func TestSessaoDoContextoMantemMarcadores(t *testing.T) {
	s := novoServico(t, "text/plain", eco)
	ctx := protecao.ComSessao(context.Background(), anonimiza.NovaSessao())
	tr := &protecao.Transporte{}
	enviar(t, tr, ctx, s.URL, "text/plain", "ana@x.com")
	enviar(t, tr, ctx, s.URL, "text/plain", "bia@x.com e ana@x.com")
	if s.recebidos[1] != "[EMAIL_2] e [EMAIL_1]" {
		t.Error(s.recebidos[1])
	}
}

func TestNovaSessaoConfiguraADeteccao(t *testing.T) {
	s := novoServico(t, "text/plain", eco)
	tr := &protecao.Transporte{NovaSessao: func() *anonimiza.Sessao {
		return anonimiza.NovaSessao(anonimiza.ComContexto())
	}}
	enviar(t, tr, context.Background(), s.URL, "text/plain", "cliente João")
	if s.recebidos[0] != "cliente [NOME_1]" {
		t.Error(s.recebidos[0])
	}
}

func TestReversaoNegada(t *testing.T) {
	s := novoServico(t, "text/plain", eco)
	tr := &protecao.Transporte{Autorizar: func(r *http.Request) bool { return r.Header.Get("X-Papel") == "atendente" }}
	if got, _ := enviar(t, tr, context.Background(), s.URL, "text/plain", "ana@x.com"); got != "[EMAIL_1]" {
		t.Errorf("reverteu sem autorização: %q", got)
	}
}

func TestMarcadoresAlteradosPelaIA(t *testing.T) {
	s := novoServico(t, "text/plain", func(string) string { return `\[EMAIL\_1\], [email_1], [Email 1], [EMAIL_9], [nota 1]` })
	got, _ := enviar(t, &protecao.Transporte{}, context.Background(), s.URL, "text/plain", "a@b.com")
	if want := "a@b.com, a@b.com, a@b.com, [EMAIL_9], [nota 1]"; got != want {
		t.Errorf("obteve %q, queria %q", got, want)
	}
}

func TestRespostasQueNaoSaoRevertidasPassamIntactas(t *testing.T) {
	for tipo, corpo := range map[string]string{
		"text/event-stream": "data: {\"t\":\"[EMAIL_1]\"}\n\n",
		"image/png":         "\x89PNG[EMAIL_1]",
		"application/json":  `{"cortado":"[EMAIL_1]`,
	} {
		s := novoServico(t, tipo, func(string) string { return corpo })
		if got, err := enviar(t, &protecao.Transporte{}, context.Background(), s.URL, "text/plain", "a@b.com"); err != nil || got != corpo {
			t.Errorf("%s: obteve %q, erro %v", tipo, got, err)
		}
	}
}

func TestPedidoOriginalNaoMuda(t *testing.T) {
	s := novoServico(t, "text/plain", eco)
	req, _ := http.NewRequest("POST", s.URL, strings.NewReader("ana@x.com"))
	req.Header.Set("Content-Type", "text/plain")
	resp, err := (&protecao.Transporte{}).RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if req.ContentLength != 9 {
		t.Errorf("ContentLength do pedido original virou %d", req.ContentLength)
	}
}

func TestPedidoSemCorpo(t *testing.T) {
	s := novoServico(t, "application/json", func(string) string { return `{"ok":true}` })
	resp, err := (&http.Client{Transport: &protecao.Transporte{}}).Get(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if b, _ := io.ReadAll(resp.Body); string(b) != `{"ok":true}` {
		t.Errorf("%s", b)
	}
}

type corpoQuebrado struct{}

func (corpoQuebrado) Read([]byte) (int, error) { return 0, errors.New("conexão caiu") }
func (corpoQuebrado) Close() error             { return nil }

type baseQuebrada struct{}

func (baseQuebrada) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{Header: http.Header{"Content-Type": {"text/plain"}}, Body: corpoQuebrado{}}, nil
}

func TestFalhaAoLerARespostaNaoDevolveResposta(t *testing.T) {
	req, _ := http.NewRequest("GET", "http://exemplo.invalid", nil)
	resp, err := (&protecao.Transporte{Base: baseQuebrada{}}).RoundTrip(req)
	if resp != nil || err == nil {
		t.Errorf("resposta %v, erro %v", resp, err)
	}
}
