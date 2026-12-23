package anonimiza

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
)

const (
	minimoDaChave = 32 // bytes
	// 64 bits tornam desprezível a chance de duas pessoas terem o mesmo
	// pseudônimo, mesmo com milhões de registros. Ver docs/adr/0001.
	bytesDoPseudonimo = 8
)

// Chave é o segredo que determina os pseudônimos. Ela não aparece ao ser
// impressa. Quem a obtém consegue descobrir, por tentativa, dados de formato
// curto como CPF e telefone.
type Chave struct {
	// fmt não chama Format em campos não exportados de outras estruturas, mas
	// também não mostra o que uma função captura.
	segredo func() []byte
}

// NovaChave cria uma Chave a partir de pelo menos 32 bytes aleatórios.
func NovaChave(segredo []byte) (Chave, error) {
	if len(segredo) < minimoDaChave {
		return Chave{}, errors.New("anonimiza: a chave precisa de pelo menos 32 bytes")
	}
	copia := append([]byte(nil), segredo...)
	return Chave{func() []byte { return copia }}, nil
}

// Format impede que o segredo apareça em logs com o pacote fmt.
func (Chave) Format(f fmt.State, _ rune) { fmt.Fprint(f, "anonimiza.Chave(oculta)") }

// ComChave troca os marcadores numerados por pseudônimos, como
// [CPF_0A1B2C3D4E5F6071], calculados com HMAC-SHA256. O mesmo dado recebe o
// mesmo pseudônimo em qualquer sessão com a mesma chave, mesmo escrito de outra
// forma. Por isso, Reverter devolve a primeira grafia vista na sessão.
//
// Causa pânico se a chave não vier de NovaChave.
func ComChave(c Chave) Opcao {
	if c.segredo == nil {
		panic("anonimiza: chave vazia; use NovaChave")
	}
	return func(s *Sessao) { s.chave = c }
}

// SemReversao impede que a sessão guarde os valores originais. Exige ComChave:
// sem ela, NovaSessao causa pânico.
func SemReversao() Opcao {
	return func(s *Sessao) { s.semReversao = true }
}

func (c Chave) pseudonimo(t Tipo, valor string) string {
	h := hmac.New(sha256.New, c.segredo())
	fmt.Fprintf(h, "%s:%s", t, normalizar(t, valor))
	return fmt.Sprintf("[%s_%X]", t, h.Sum(nil)[:bytesDoPseudonimo])
}

// normalizar iguala as grafias de um mesmo dado.
func normalizar(t Tipo, valor string) string {
	switch t {
	case CPF, CEP, Cartao:
		return somente(valor, digito)
	case CNPJ, RG:
		return strings.ToUpper(somente(valor, alfanumericoASCII))
	case Telefone:
		numero, _ := semPrefixos(somente(valor, digito))
		return numero
	default:
		return strings.ToLower(strings.Join(strings.Fields(valor), " "))
	}
}
