package anonimiza_test

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/elencio-dev/anonimiza"
)

// The public API. If this stops compiling, the change breaks whoever uses the
// package: see docs/adr/0004.
var (
	_ func(string, ...anonimiza.Option) (string, *anonimiza.Session) = anonimiza.Anonymize
	_ func(...anonimiza.Option) *anonimiza.Session                   = anonimiza.NewSession
	_ func([]byte) (anonimiza.Key, error)                            = anonimiza.NewKey
	_ func(...anonimiza.Kind) anonimiza.Option                       = anonimiza.Ignore
	_ func() anonimiza.Option                                        = anonimiza.WithContextDetection
	_ func(anonimiza.Key) anonimiza.Option                           = anonimiza.WithKey
	_ func() anonimiza.Option                                        = anonimiza.Irreversible
	_ func(...anonimiza.Kind) anonimiza.Option                       = anonimiza.Redact
	_ func(anonimiza.Kind, *regexp.Regexp) anonimiza.Option          = anonimiza.WithPattern
	_ func(time.Duration, ...anonimiza.Option) *anonimiza.Store      = anonimiza.NewStore
	_ func() []anonimiza.Kind                                        = anonimiza.Kinds
	_ func(string) anonimiza.Key                                     = new(anonimiza.Key).Derive

	_ interface {
		Anonymize(string) string
		Restore(string) string
		RestoreResponse(string) string
		Reserve(string)
		Counts() map[anonimiza.Kind]int
		Discard()
		Detect(string) []anonimiza.Finding
		Stream() *anonimiza.Stream
		StreamJSON() *anonimiza.Stream
		fmt.Formatter
	} = (*anonimiza.Session)(nil)
	_ fmt.Formatter = anonimiza.Key{}
	_ interface {
		Session(string) *anonimiza.Session
		Forget(string)
		ForgetAll()
		Len() int
	} = (*anonimiza.Store)(nil)
	_ interface {
		Write(string) string
		Flush() string
	} = (*anonimiza.Stream)(nil)
	_ = anonimiza.Finding{Kind: anonimiza.CPF, Start: 0, End: 0}
)

// Kinds are written in markers, so their values are part of the API.
func TestKindValues(t *testing.T) {
	for kind, want := range map[anonimiza.Kind]string{
		anonimiza.CPF: "CPF", anonimiza.CNPJ: "CNPJ", anonimiza.Email: "EMAIL", anonimiza.Phone: "TELEFONE",
		anonimiza.Pix: "PIX", anonimiza.Name: "NOME", anonimiza.City: "CIDADE", anonimiza.Address: "ENDERECO",
		anonimiza.CEP: "CEP", anonimiza.RG: "RG", anonimiza.BirthDate: "NASCIMENTO", anonimiza.Card: "CARTAO",
		anonimiza.PIS: "PIS", anonimiza.CNH: "CNH", anonimiza.VoterID: "TITULO", anonimiza.Plate: "PLACA",
		anonimiza.Account: "CONTA", anonimiza.Passport: "PASSAPORTE",
	} {
		if string(kind) != want {
			t.Errorf("got %q, want %q", kind, want)
		}
	}
}

func ExampleOption() {
	options := []anonimiza.Option{anonimiza.Ignore(anonimiza.Pix), anonimiza.WithContextDetection()}
	safe, _ := anonimiza.Anonymize("Cliente Zuleica Prado", options...)
	fmt.Println(safe)
	// Output: Cliente [NOME_1]
}
