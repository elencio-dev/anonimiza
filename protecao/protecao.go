// Package protecao encaixa o anonimiza entre uma aplicação e um serviço
// externo, como uma API de IA. Os pedidos saem anonimizados e as respostas
// voltam com os valores originais:
//
//	cliente := &http.Client{Transport: &protecao.Transporte{}}
//
// Só o corpo é protegido: endereço e cabeçalhos do pedido saem como estão.
package protecao

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/seu-usuario/anonimiza"
)

// ErrNaoInspecionavel indica um pedido que não foi enviado porque seu corpo não
// pôde ser examinado: não é JSON válido nem texto, ou está comprimido.
var ErrNaoInspecionavel = errors.New("protecao: corpo do pedido não inspecionável; nada foi enviado")

// Transporte é um http.RoundTripper que protege corpos JSON e de texto. O valor
// zero está pronto para uso. É seguro para uso concorrente.
//
// Respostas em streaming (text/event-stream) passam sem reversão, com os
// marcadores visíveis.
type Transporte struct {
	// Base envia os pedidos já protegidos. Se for nil, usa
	// http.DefaultTransport. Quem assina o corpo do pedido deve ficar aqui.
	Base http.RoundTripper

	// NovaSessao cria a sessão dos pedidos que não têm uma, definida com
	// ComSessao. Deve devolver uma sessão nova a cada chamada, para que um
	// usuário não receba dados de outro. Se for nil, usa anonimiza.NovaSessao.
	NovaSessao func() *anonimiza.Sessao

	// Autorizar decide se a resposta ao pedido pode ser revertida. Se for nil,
	// todas são.
	Autorizar func(*http.Request) bool
}

type chaveDeContexto struct{}

// ComSessao faz os pedidos com este contexto usarem a sessão dada. Use uma por
// conversa, para que os marcadores se mantenham entre os pedidos.
func ComSessao(ctx context.Context, s *anonimiza.Sessao) context.Context {
	return context.WithValue(ctx, chaveDeContexto{}, s)
}

func (t *Transporte) sessao(ctx context.Context) *anonimiza.Sessao {
	if s, _ := ctx.Value(chaveDeContexto{}).(*anonimiza.Sessao); s != nil {
		return s
	}
	if t.NovaSessao != nil {
		return t.NovaSessao()
	}
	return anonimiza.NovaSessao()
}

// RoundTrip implementa http.RoundTripper.
func (t *Transporte) RoundTrip(req *http.Request) (*http.Response, error) {
	sessao := t.sessao(req.Context())
	protegido, err := proteger(req, sessao)
	if err != nil {
		return nil, err
	}
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(protegido)
	if err != nil {
		return nil, err
	}
	if t.Autorizar != nil && !t.Autorizar(req) {
		return resp, nil
	}
	if err := reverter(resp, sessao); err != nil {
		return nil, err
	}
	return resp, nil
}

// proteger devolve uma cópia do pedido com o corpo anonimizado. O corpo original
// é sempre fechado, como exige http.RoundTripper.
func proteger(req *http.Request, s *anonimiza.Sessao) (*http.Request, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return req, nil
	}
	defer req.Body.Close()
	corpo, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	corpo, ok := transformar(req.Header, corpo, s.Anonimizar)
	if !ok {
		return nil, ErrNaoInspecionavel
	}
	copia := req.Clone(req.Context())
	copia.ContentLength = int64(len(corpo))
	copia.TransferEncoding = nil
	copia.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(corpo)), nil
	}
	copia.Body, _ = copia.GetBody()
	return copia, nil
}

// reverter troca o corpo da resposta, se souber lê-lo.
func reverter(resp *http.Response, s *anonimiza.Sessao) error {
	if formatoDe(resp.Header) == desconhecido {
		return nil
	}
	defer resp.Body.Close()
	corpo, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if novo, ok := transformar(resp.Header, corpo, s.ReverterResposta); ok && len(corpo) > 0 {
		corpo = novo
		resp.ContentLength = int64(len(corpo))
		resp.Header.Del("Content-Length")
	}
	resp.Body = io.NopCloser(bytes.NewReader(corpo))
	return nil
}

type formato int

const (
	desconhecido formato = iota
	texto
	jsonUnico
)

func formatoDe(h http.Header) formato {
	if c := h.Get("Content-Encoding"); c != "" && !strings.EqualFold(c, "identity") {
		return desconhecido
	}
	tipo, _, _ := mime.ParseMediaType(h.Get("Content-Type"))
	switch {
	case tipo == "application/json" || strings.HasSuffix(tipo, "+json"):
		return jsonUnico
	case strings.HasPrefix(tipo, "text/") && tipo != "text/event-stream":
		return texto
	}
	return desconhecido
}

// transformar aplica f ao conteúdo. O segundo resultado é falso se o corpo não
// pôde ser examinado.
func transformar(h http.Header, corpo []byte, f func(string) string) ([]byte, bool) {
	switch formatoDe(h) {
	case texto:
		return []byte(f(string(corpo))), true
	case jsonUnico:
		if len(corpo) == 0 {
			return corpo, true
		}
		if json.Valid(corpo) {
			return transformarJSON(corpo, f), true
		}
	}
	return nil, false
}

// transformarJSON aplica f a cada texto, chave e número de um JSON válido. O que
// f não altera é preservado byte a byte. Um número alterado vira texto.
func transformarJSON(doc []byte, f func(string) string) []byte {
	var out bytes.Buffer
	out.Grow(len(doc))
	for i := 0; i < len(doc); {
		inicio := i
		var valor string
		switch c := doc[i]; {
		case c == '"':
			for i++; doc[i] != '"'; i++ {
				if doc[i] == '\\' {
					i++
				}
			}
			i++
			_ = json.Unmarshal(doc[inicio:i], &valor) // doc é válido
		case c == '-' || c >= '0' && c <= '9':
			for i < len(doc) && strings.IndexByte("+-.0123456789eE", doc[i]) >= 0 {
				i++
			}
			valor = string(doc[inicio:i])
		default:
			out.WriteByte(c)
			i++
			continue
		}
		if novo := f(valor); novo != valor {
			out.Write(textoJSON(novo))
		} else {
			out.Write(doc[inicio:i])
		}
	}
	return out.Bytes()
}

func textoJSON(s string) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(s) // um texto sempre pode ser codificado
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}
